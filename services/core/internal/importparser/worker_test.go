package importparser

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

func TestImportParseWorkerCheckpointIgnoresOrdinaryDisable(t *testing.T) {
	if !(GuardSnapshot{GuardParserEnabled: false}).AllowsWorkerCheckpoint() {
		t.Fatal("an already leased worker stopped for ordinary parser disablement")
	}
	if (GuardSnapshot{GuardParserEnabled: true, GuardEmergencyStop: true}).AllowsWorkerCheckpoint() {
		t.Fatal("an already leased worker ignored emergency stop")
	}
}

func TestImportParseWorkerSpoolDrainsRewindsAndRemoves(t *testing.T) {
	root := t.TempDir()
	source := &trackingReadCloser{Reader: strings.NewReader("verified bytes")}
	spool, err := spoolVerifiedSource(context.Background(), source, 64, root)
	if err != nil {
		t.Fatalf("spool verified source: %v", err)
	}
	defer spool.Close()
	if !source.closed {
		t.Fatal("verified source was not closed before spool became usable")
	}
	info, err := spool.Stat()
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("spool mode = %v / %v, want 0600", info, err)
	}
	contents, err := io.ReadAll(spool)
	if err != nil || string(contents) != "verified bytes" {
		t.Fatalf("rewound spool contents = %q / %v", contents, err)
	}
	path := spool.Name()
	if err := spool.Close(); err != nil {
		t.Fatalf("close spool: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("spool path survived close: %v", err)
	}
	if matches, _ := filepath.Glob(filepath.Join(root, "*")); len(matches) != 0 {
		t.Fatalf("spool root retained files: %v", matches)
	}
}

func TestImportParseWorkerSpoolFailsClosedOnReadCloseLimitAndCancellation(t *testing.T) {
	for _, test := range []struct {
		name   string
		ctx    context.Context
		source io.ReadCloser
		limit  int64
	}{
		{name: "read", ctx: context.Background(), source: &trackingReadCloser{Reader: errorReader{}}, limit: 64},
		{name: "close", ctx: context.Background(), source: &trackingReadCloser{Reader: strings.NewReader("bytes"), closeErr: errors.New("close failed")}, limit: 64},
		{name: "limit", ctx: context.Background(), source: &trackingReadCloser{Reader: strings.NewReader("too many bytes")}, limit: 3},
		{name: "cancel", ctx: cancelledContext(), source: &trackingReadCloser{Reader: strings.NewReader("bytes")}, limit: 64},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			if spool, err := spoolVerifiedSource(test.ctx, test.source, test.limit, root); err == nil || spool != nil {
				t.Fatalf("spool/error = %#v / %v, want nil/error", spool, err)
			}
			if matches, _ := filepath.Glob(filepath.Join(root, "*")); len(matches) != 0 {
				t.Fatalf("failed spool retained files: %v", matches)
			}
		})
	}
}

func TestImportParseWorkerSpoolReportsCloseFailureBeforeFileCreation(t *testing.T) {
	closeFailure := errors.New("source close failed")
	for _, test := range []struct {
		name string
		root string
		max  int64
	}{
		{name: "invalid limit", root: t.TempDir(), max: 0},
		{name: "file creation", root: filepath.Join(t.TempDir(), "missing"), max: 64},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := &trackingReadCloser{Reader: strings.NewReader("bytes"), closeErr: closeFailure}
			spool, err := spoolVerifiedSource(context.Background(), source, test.max, test.root)
			if spool != nil || !errors.Is(err, closeFailure) || !source.closed {
				t.Fatalf("spool/error/closed = %#v / %v / %t", spool, err, source.closed)
			}
		})
	}
}

func TestImportParseWorkerCSVAndXLSXPersistIgnoredBlankEvidence(t *testing.T) {
	csvBody := []byte("ItemDesc,Rate\nTea,10.00\n,\nCoffee,20.00\n")
	csvRows := &recordingParsedRowConsumer{retain: true}
	csvResult, err := ParseCSV(context.Background(), CSVInput{Reader: bytes.NewReader(csvBody), SizeBytes: int64(len(csvBody))}, CSVParseOptions{
		Identity: csvTestIdentity(t), Limits: DefaultParserLimits(), Consumer: csvRows,
	})
	if err != nil || csvResult.RowCountTotal != 3 || len(csvRows.rows) != 3 || csvRows.rows[1].RowState != RowStateIgnoredBlank {
		t.Fatalf("CSV ignored-blank evidence = %#v rows=%#v err=%v", csvResult, csvRows.rows, err)
	}

	xlsxBody := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{
		{"ItemDesc", "Rate"}, {"Tea", "10.00"}, {"", ""}, {"Coffee", "20.00"},
	}}}})
	xlsxRows := &recordingParsedRowConsumer{retain: true}
	xlsxResult, err := ParseXLSX(context.Background(), XLSXInput{Reader: bytes.NewReader(xlsxBody), SizeBytes: int64(len(xlsxBody))}, XLSXParseOptions{
		Identity: xlsxTestIdentity(t), Limits: DefaultParserLimits(), Consumer: xlsxRows,
	})
	if err != nil || xlsxResult.RowCountTotal != 3 || len(xlsxRows.rows) != 3 || xlsxRows.rows[1].RowState != RowStateIgnoredBlank {
		t.Fatalf("XLSX ignored-blank evidence = %#v rows=%#v err=%v", xlsxResult, xlsxRows.rows, err)
	}
}

func TestImportParseWorkerReloadsExactAuthorityAndStagesCSVOrXLSX(t *testing.T) {
	for _, format := range []SourceFormat{SourceFormatCSV, SourceFormatXLSX} {
		t.Run(string(format), func(t *testing.T) {
			authority := workerTestAuthority(format)
			tx := &parseWorkerTxStub{authority: authority, guards: GuardSnapshot{GuardXLSXEnabled: true}, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}}
			store := &parseWorkerStoreStub{authority: authority, tx: tx}
			source := &parseWorkerSourceStub{source: workerTestSource(t, authority)}
			worker := NewParseRunWorker(ParseRunWorkerConfig{
				Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.source.Readiness}, Source: source,
				TempRoot: t.TempDir(), Now: func() time.Time { return time.Unix(1_800_000_000, 0).UTC() },
			})
			if err := worker.Run(context.Background(), ParseRunWorkerJob{
				ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
			}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if store.resolvedID != authority.ParseRunID || tx.reloads != 1 || !source.opened || tx.finalized != len(tx.rows) || !tx.completed {
				t.Fatalf("worker flow store=%#v tx=%#v source=%#v", store, tx, source)
			}
			if tx.authority.State != RunStateStaged || len(tx.rows) != 3 || tx.rows[1].RowState != RowStateIgnoredBlank {
				t.Fatalf("final authority/rows = %#v / %#v", tx.authority, tx.rows)
			}
		})
	}
}

func TestImportParseWorkerImportKindRejectsExactRunAndReadinessDrift(t *testing.T) {
	authority := workerTestAuthority(SourceFormatCSV)
	for _, test := range []struct {
		name      string
		mutateTx  func(*parseWorkerTxStub)
		readiness uploads.StockSheetReadiness
		terminal  RunState
	}{
		{name: "exact run", mutateTx: func(tx *parseWorkerTxStub) { tx.authority.ParseRunID = "00000000-0000-4000-8000-000000000099" }, readiness: workerTestReadiness(authority)},
		{name: "checksum", terminal: RunStateFailedUploadNotReady, readiness: func() uploads.StockSheetReadiness {
			value := workerTestReadiness(authority)
			value.ContentSHA256 = strings.Repeat("b", 64)
			return value
		}()},
		{name: "type", terminal: RunStateFailedUploadNotReady, readiness: func() uploads.StockSheetReadiness {
			value := workerTestReadiness(authority)
			value.DetectedContentType = "application/pdf"
			return value
		}()},
		{name: "readiness kind", terminal: RunStateFailedUploadNotReady, readiness: func() uploads.StockSheetReadiness {
			value := workerTestReadiness(authority)
			value.Kind = uploads.KindFreshProduceSheet
			return value
		}()},
	} {
		t.Run(test.name, func(t *testing.T) {
			tx := &parseWorkerTxStub{authority: authority, guards: GuardSnapshot{}, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}}
			if test.mutateTx != nil {
				test.mutateTx(tx)
			}
			store := &parseWorkerStoreStub{authority: authority, tx: tx}
			source := &parseWorkerSourceStub{source: uploads.ReadyStockSheetSource{Readiness: test.readiness, Body: &trackingReadCloser{Reader: strings.NewReader("unused")}}}
			worker := NewParseRunWorker(ParseRunWorkerConfig{Store: store, Readiness: &parseWorkerReadinessStub{readiness: test.readiness}, Source: source, TempRoot: t.TempDir()})
			err := worker.Run(context.Background(), ParseRunWorkerJob{ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: 1, MaxAttempts: 3})
			if len(tx.rows) != 0 || tx.completed || test.terminal == "" && err == nil || test.terminal != "" && (err != nil || len(store.terminals) != 1 || store.terminals[0] != test.terminal) {
				t.Fatalf("error/tx = %v / %#v", err, tx)
			}
		})
	}
}

func TestImportParseWorkerImportKindRejectsOpenedSourceKindDrift(t *testing.T) {
	authority := workerTestAuthority(SourceFormatCSV)
	readiness := workerTestReadiness(authority)
	opened := readiness
	opened.Kind = uploads.KindFreshProduceSheet
	tx := &parseWorkerTxStub{authority: authority, guards: GuardSnapshot{}, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}}
	store := &parseWorkerStoreStub{authority: authority, tx: tx}
	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
		Source: &parseWorkerSourceStub{source: uploads.ReadyStockSheetSource{
			Readiness: opened, Body: &trackingReadCloser{Reader: strings.NewReader("ItemDesc,Rate\nTea,10\n")},
		}}, TempRoot: t.TempDir(),
	})
	err := worker.Run(context.Background(), ParseRunWorkerJob{
		ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: 1, MaxAttempts: 3,
	})
	if err != nil || len(store.terminals) != 1 || store.terminals[0] != RunStateFailedUploadNotReady ||
		len(tx.rows) != 0 || tx.completed {
		t.Fatalf("opened-source kind drift err=%v terminals=%v rows=%d completed=%t", err, store.terminals, len(tx.rows), tx.completed)
	}
}

func TestImportParseWorkerImportKindSeparatesIdentityAndIdempotency(t *testing.T) {
	stock := workerTestAuthority(SourceFormatCSV)
	fresh := stock
	fresh.ImportKind = ImportKindFreshProduceSheet
	if stock.sameIdentity(fresh) {
		t.Fatal("cross-kind authorities alias")
	}
	if parseRunWorkerIdempotencyKey(stock) == parseRunWorkerIdempotencyKey(fresh) {
		t.Fatal("cross-kind worker idempotency keys alias")
	}
	legacyStockIdentity := stock.ParseRunID + "\x00" + stock.ParserVersion + "\x00" + stock.UploadSHA256
	legacyStockKey := sha256.Sum256([]byte(legacyStockIdentity))
	if parseRunWorkerIdempotencyKey(stock) != hex.EncodeToString(legacyStockKey[:]) {
		t.Fatal("stock-sheet rollout abandoned the deployed worker idempotency fence")
	}
	invalid := stock
	invalid.ImportKind = ""
	if invalid.validFor(invalid.ParseRunID) {
		t.Fatal("empty import kind accepted")
	}
}

func TestImportParseWorkerGuardsRetryAndTerminalFailureState(t *testing.T) {
	authority := workerTestAuthority(SourceFormatCSV)
	for _, test := range []struct {
		name         string
		guards       GuardSnapshot
		attempt      int
		readinessErr error
		terminal     RunState
	}{
		{name: "ordinary disable ignored", guards: GuardSnapshot{GuardParserEnabled: false}, attempt: 1},
		{name: "emergency cancel", guards: GuardSnapshot{GuardEmergencyStop: true}, attempt: 1, terminal: RunStateCancelled},
		{name: "readiness terminal", attempt: 1, readinessErr: uploads.ProblemScanPending, terminal: RunStateFailedUploadNotReady},
		{name: "parser retry", attempt: 1},
		{name: "parser exhausted", attempt: 3, terminal: RunStateFailedParserError},
	} {
		t.Run(test.name, func(t *testing.T) {
			tx := &parseWorkerTxStub{authority: authority, guards: test.guards, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}}
			store := &parseWorkerStoreStub{authority: authority, tx: tx}
			body := "Rate, rate \n10,20\n"
			if test.name == "ordinary disable ignored" {
				body = "ItemDesc,Rate\nTea,10.00\n"
			}
			readiness := workerTestReadiness(authority)
			worker := NewParseRunWorker(ParseRunWorkerConfig{
				Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness, err: test.readinessErr},
				Source: &parseWorkerSourceStub{source: uploads.ReadyStockSheetSource{Readiness: readiness, Body: &trackingReadCloser{Reader: strings.NewReader(body)}}}, TempRoot: t.TempDir(),
			})
			err := worker.Run(context.Background(), ParseRunWorkerJob{ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: test.attempt, MaxAttempts: 3})
			if test.terminal == "" && test.name == "ordinary disable ignored" && err != nil {
				t.Fatalf("ordinary disable stopped leased worker: %v", err)
			}
			if test.terminal != "" && (err != nil || len(store.terminals) != 1 || store.terminals[0] != test.terminal) {
				t.Fatalf("terminal result err=%v states=%v", err, store.terminals)
			}
			if test.name == "parser retry" && (err == nil || len(store.terminals) != 0) {
				t.Fatalf("retry result err=%v states=%v", err, store.terminals)
			}
		})
	}
}

func TestImportParseWorkerXLSXDisableRecoversAsCancelled(t *testing.T) {
	authority := workerTestAuthority(SourceFormatXLSX)
	tx := &parseWorkerTxStub{authority: authority, guards: GuardSnapshot{}, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}}
	store := &parseWorkerStoreStub{authority: authority, tx: tx}
	readiness := workerTestReadiness(authority)
	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
		Source: &parseWorkerSourceStub{source: workerTestSource(t, authority)}, TempRoot: t.TempDir(),
	})
	if err := worker.Run(context.Background(), ParseRunWorkerJob{ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: 3, MaxAttempts: 3}); err != nil {
		t.Fatalf("disabled XLSX recovery: %v", err)
	}
	if len(store.terminals) != 1 || store.terminals[0] != RunStateCancelled {
		t.Fatalf("disabled XLSX terminal states = %v", store.terminals)
	}
}

func TestImportParseWorkerEmergencyAfterLastRowPreventsFinalize(t *testing.T) {
	authority := workerTestAuthority(SourceFormatCSV)
	tx := &parseWorkerTxStub{
		authority: authority, guards: GuardSnapshot{}, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}, emergencyAfterRows: 3,
	}
	store := &parseWorkerStoreStub{authority: authority, tx: tx}
	source := workerTestSource(t, authority)
	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.Readiness},
		Source: &parseWorkerSourceStub{source: source}, TempRoot: t.TempDir(),
	})
	if err := worker.Run(context.Background(), ParseRunWorkerJob{ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: 1, MaxAttempts: 3}); err != nil {
		t.Fatalf("late emergency recovery: %v", err)
	}
	if tx.finalized != 0 || tx.completed || len(store.terminals) != 1 || store.terminals[0] != RunStateCancelled {
		t.Fatalf("late emergency committed: finalized=%d completed=%t terminals=%v", tx.finalized, tx.completed, store.terminals)
	}
}

func TestImportParseWorkerSpoolErrorsRedactFilesystemPaths(t *testing.T) {
	root := filepath.Join(t.TempDir(), "private-tenant-spool", "missing")
	_, err := spoolVerifiedSource(context.Background(), &trackingReadCloser{Reader: strings.NewReader("bytes")}, 64, root)
	if err == nil || strings.Contains(err.Error(), root) || strings.Contains(err.Error(), "zapna-v2-033-parse-") {
		t.Fatalf("spool error leaked filesystem path: %v", err)
	}
}

func TestImportParseWorkerIdempotentReplayDoesNotOpenBytes(t *testing.T) {
	authority := workerTestAuthority(SourceFormatCSV)
	tx := &parseWorkerTxStub{authority: authority, begin: idempotency.BeginResult{Outcome: idempotency.BeginReplay}}
	store := &parseWorkerStoreStub{authority: authority, tx: tx}
	source := &parseWorkerSourceStub{source: workerTestSource(t, authority)}
	worker := NewParseRunWorker(ParseRunWorkerConfig{Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.source.Readiness}, Source: source, TempRoot: t.TempDir()})
	if err := worker.Run(context.Background(), ParseRunWorkerJob{ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: 2, MaxAttempts: 3}); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if source.opened || len(tx.rows) != 0 {
		t.Fatalf("replay opened bytes or wrote rows: source=%#v rows=%v", source, tx.rows)
	}
}

func TestImportParseWorkerCancellationRollsBackBeforeTerminalRecord(t *testing.T) {
	authority := workerTestAuthority(SourceFormatCSV)
	tx := &parseWorkerTxStub{authority: authority, begin: idempotency.BeginResult{Outcome: idempotency.BeginStarted}}
	store := &parseWorkerStoreStub{authority: authority, tx: tx}
	readiness := workerTestReadiness(authority)
	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
		Source: &parseWorkerSourceStub{source: uploads.ReadyStockSheetSource{Readiness: readiness, Body: &trackingReadCloser{Reader: strings.NewReader("ItemDesc\nTea\n")}}}, TempRoot: t.TempDir(),
	})
	if err := worker.Run(cancelledContext(), ParseRunWorkerJob{ParseRunID: authority.ParseRunID, RequestRef: "r", IdempotencyRef: "i", Attempt: 1, MaxAttempts: 3}); err != nil {
		t.Fatalf("cancelled worker: %v", err)
	}
	if len(store.terminals) != 1 || store.terminals[0] != RunStateCancelled || len(tx.rows) != 0 || tx.completed {
		t.Fatalf("cancelled state/tx = %v / %#v", store.terminals, tx)
	}
}

type trackingReadCloser struct {
	io.Reader
	closeErr error
	closed   bool
}

func (source *trackingReadCloser) Close() error {
	source.closed = true
	return source.closeErr
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func cancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

type parseWorkerStoreStub struct {
	authority   ParseRunWorkerAuthority
	tx          *parseWorkerTxStub
	resolvedID  string
	resolveErr  error
	terminals   []RunState
	terminalErr error
}

func (store *parseWorkerStoreStub) ResolveParseRun(_ context.Context, parseRunID, _, _ string) (ParseRunWorkerAuthority, error) {
	store.resolvedID = parseRunID
	return store.authority, store.resolveErr
}

func (store *parseWorkerStoreStub) WithParseRunTenant(ctx context.Context, _ ParseRunWorkerAuthority, _, _ string, fn func(context.Context, ParseRunWorkerTransaction) error) error {
	return fn(ctx, store.tx)
}

func (store *parseWorkerStoreStub) RecordTerminal(_ context.Context, _ ParseRunWorkerAuthority, _, _ string, state RunState) error {
	store.terminals = append(store.terminals, state)
	return store.terminalErr
}

type parseWorkerTxStub struct {
	authority          ParseRunWorkerAuthority
	guards             GuardSnapshot
	begin              idempotency.BeginResult
	reloads            int
	rows               []ParsedRow
	finalized          int
	completed          bool
	emergencyAfterRows int
	finalizeErr        error
}

func (tx *parseWorkerTxStub) ReloadParseRun(context.Context, ParseRunWorkerAuthority) (ParseRunWorkerAuthority, error) {
	tx.reloads++
	return tx.authority, nil
}

func (tx *parseWorkerTxStub) GuardSnapshot(context.Context, uploads.Scope) (GuardSnapshot, error) {
	if tx.emergencyAfterRows > 0 && len(tx.rows) >= tx.emergencyAfterRows {
		return GuardSnapshot{GuardEmergencyStop: true}, nil
	}
	return tx.guards, nil
}

func (tx *parseWorkerTxStub) BeginIdempotency(context.Context, idempotency.Record) (idempotency.BeginResult, error) {
	return tx.begin, nil
}

func (tx *parseWorkerTxStub) Transition(_ context.Context, _ ParseRunWorkerAuthority, to RunState) (ParseRunWorkerAuthority, error) {
	tx.authority.State = to
	tx.authority.Version++
	return tx.authority, nil
}

func (tx *parseWorkerTxStub) InsertRow(_ context.Context, _ ParseRunWorkerAuthority, row ParsedRow) error {
	tx.rows = append(tx.rows, row)
	return nil
}

func (tx *parseWorkerTxStub) Finalize(_ context.Context, _ ParseRunWorkerAuthority, total int) (ParseRunWorkerAuthority, error) {
	if tx.finalizeErr != nil {
		return ParseRunWorkerAuthority{}, tx.finalizeErr
	}
	tx.finalized = total
	tx.authority.State = RunStateStaged
	tx.authority.Version++
	return tx.authority, nil
}

func (tx *parseWorkerTxStub) CompleteIdempotency(context.Context, string, string, string) error {
	tx.completed = true
	return nil
}

func (tx *parseWorkerTxStub) WriteAudit(context.Context, audit.Entry) error { return nil }

type parseWorkerReadinessStub struct {
	readiness uploads.StockSheetReadiness
	err       error
}

func (reader *parseWorkerReadinessStub) ReadyForParse(context.Context, uploads.UploadRequestContext, string) (uploads.StockSheetReadiness, error) {
	return reader.readiness, reader.err
}

type parseWorkerSourceStub struct {
	source uploads.ReadyStockSheetSource
	opened bool
}

func (source *parseWorkerSourceStub) Open(context.Context, uploads.UploadRequestContext, string) (uploads.ReadyStockSheetSource, error) {
	source.opened = true
	return source.source, nil
}

func workerTestAuthority(format SourceFormat) ParseRunWorkerAuthority {
	return ParseRunWorkerAuthority{
		ParseRunID: "00000000-0000-4000-8000-000000000011",
		Scope: uploads.Scope{
			TenantID: "00000000-0000-4000-8000-000000000012",
			StoreID:  "00000000-0000-4000-8000-000000000013", OutletID: "00000000-0000-4000-8000-000000000014",
		},
		UploadID: "00000000-0000-4000-8000-000000000015", UploadSHA256: strings.Repeat("a", 64),
		ImportKind: ImportKindStockSheet, ParserVersion: "v2-033-worker-v1", SourceFormat: format, State: RunStateCreated, Version: 1,
	}
}

func workerTestReadiness(authority ParseRunWorkerAuthority) uploads.StockSheetReadiness {
	contentType := "text/csv"
	if authority.SourceFormat == SourceFormatXLSX {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	kind := uploads.KindStockSheet
	if authority.ImportKind == ImportKindFreshProduceSheet {
		kind = uploads.KindFreshProduceSheet
	}
	return uploads.StockSheetReadiness{
		UploadID: authority.UploadID, Scope: authority.Scope, Kind: kind, State: uploads.StateReady,
		ContentSHA256: authority.UploadSHA256, DetectedContentType: contentType, FinalSizeBytes: 1, ReadyAt: time.Unix(1_700_000_000, 0).UTC(),
	}
}

func workerTestSource(t *testing.T, authority ParseRunWorkerAuthority) uploads.ReadyStockSheetSource {
	t.Helper()
	body := []byte("ItemDesc,Rate\nTea,10.00\n,\nCoffee,20.00\n")
	if authority.SourceFormat == SourceFormatXLSX {
		body = generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{
			{"ItemDesc", "Rate"}, {"Tea", "10.00"}, {"", ""}, {"Coffee", "20.00"},
		}}}})
	}
	readiness := workerTestReadiness(authority)
	readiness.FinalSizeBytes = int64(len(body))
	return uploads.ReadyStockSheetSource{Readiness: readiness, Body: &trackingReadCloser{Reader: bytes.NewReader(body)}}
}
