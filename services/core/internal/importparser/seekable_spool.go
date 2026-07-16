package importparser

import (
	"context"
	"errors"
	"io"
	"os"
)

type seekableSpool struct {
	*os.File
	path   string
	closed bool
}

type redactedSpoolError struct{ cause error }

func (err *redactedSpoolError) Error() string { return "import parser seekable spool failed" }
func (err *redactedSpoolError) Unwrap() error { return err.cause }

func redactSpoolError(err error) error {
	if err == nil {
		return nil
	}
	var redacted *redactedSpoolError
	if errors.As(err, &redacted) {
		return err
	}
	return &redactedSpoolError{cause: err}
}

func spoolVerifiedSource(ctx context.Context, source io.ReadCloser, maxBytes int64, tempRoot string, checkpoints ...func(context.Context) error) (_ *seekableSpool, returnErr error) {
	defer func() { returnErr = redactSpoolError(returnErr) }()
	if ctx == nil {
		ctx = context.Background()
	}
	if source == nil || maxBytes <= 0 {
		var closeErr error
		if source != nil {
			closeErr = source.Close()
		}
		return nil, errors.Join(errors.New("import parser verified source is unavailable"), closeErr)
	}

	file, err := os.CreateTemp(tempRoot, "zapna-v2-033-parse-")
	if err != nil {
		return nil, errors.Join(err, source.Close())
	}
	spool := &seekableSpool{File: file, path: file.Name()}
	defer func() {
		if returnErr != nil {
			returnErr = errors.Join(returnErr, spool.Close())
		}
	}()
	if err := file.Chmod(0o600); err != nil {
		return nil, err
	}

	reader := contextReader{ctx: ctx, reader: source}
	if len(checkpoints) > 0 {
		reader.checkpoint = checkpoints[0]
	}
	written, copyErr := io.Copy(file, io.LimitReader(reader, maxBytes+1))
	closeErr := source.Close()
	if copyErr != nil || closeErr != nil {
		return nil, errors.Join(copyErr, closeErr)
	}
	if written > maxBytes {
		return nil, errInputTooLarge
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	return spool, nil
}

func (spool *seekableSpool) Close() error {
	if spool == nil || spool.closed {
		return nil
	}
	spool.closed = true
	closeErr := spool.File.Close()
	removeErr := os.Remove(spool.path)
	if errors.Is(removeErr, os.ErrNotExist) {
		removeErr = nil
	}
	return redactSpoolError(errors.Join(closeErr, removeErr))
}

type contextReader struct {
	ctx        context.Context
	reader     io.Reader
	checkpoint func(context.Context) error
}

func (reader contextReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	if reader.checkpoint != nil {
		if err := reader.checkpoint(reader.ctx); err != nil {
			return 0, err
		}
	}
	return reader.reader.Read(buffer)
}
