package uploadrollback

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const maximumReportBytes = 16 * 1024

var ErrReportWrite = errors.New("rollback drill report write failed")

func WriteReportExclusive(path string, report Report) error {
	if path == "" || !filepath.IsAbs(path) || filepath.Base(path) != "rollback-drill-report.json" {
		return ErrReportWrite
	}
	body, err := json.Marshal(report)
	if err != nil || len(body)+1 > maximumReportBytes {
		return ErrReportWrite
	}
	body = append(body, '\n')
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return ErrReportWrite
	}
	defer root.Close()
	name := filepath.Base(path)
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return ErrReportWrite
	}
	ok := false
	defer func() {
		_ = file.Close()
		if !ok {
			_ = root.Remove(name)
		}
	}()
	if _, err := file.Write(body); err != nil {
		return ErrReportWrite
	}
	if err := file.Sync(); err != nil {
		return ErrReportWrite
	}
	if err := file.Close(); err != nil {
		return ErrReportWrite
	}
	ok = true
	return nil
}
