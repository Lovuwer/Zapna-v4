package importparser

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

const (
	ParseRunWorkerActor            = "service:v2-033-import-parser-worker"
	ParseRunWorkerIdempotencyScope = "import.parser.worker.v1"
	parseRunWorkerAuditEvent       = "import.parser.worker.staged"
	parseRunTerminalTimeout        = 5 * time.Second
)

var (
	ErrParseRunWorkerConfiguration    = errors.New("import parser worker configuration is invalid")
	ErrParseRunWorkerAuthority        = errors.New("import parser worker authority mismatch")
	errParseRunWorkerEmergencyStop    = errors.New("import parser emergency stop")
	errParseRunWorkerInProgress       = errors.New("import parser worker is already in progress")
	errParseRunWorkerKeyReuse         = errors.New("import parser worker idempotency conflict")
	errParseRunWorkerChecksumMismatch = errors.New("import parser worker checksum mismatch")
)

type ParseRunWorkerJob struct {
	ParseRunID     string
	RequestRef     string
	IdempotencyRef string
	TableSelection *ParseTableSelection
	Attempt        int
	MaxAttempts    int
}

type ParseRunWorkerAuthority struct {
	ParseRunID    string
	Scope         uploads.Scope
	UploadID      string
	UploadSHA256  string
	ImportKind    ImportKind
	ParserVersion string
	SourceFormat  SourceFormat
	State         RunState
	Version       int64
}

type ReadyStockSheetSourceOpener interface {
	Open(context.Context, uploads.UploadRequestContext, string) (uploads.ReadyStockSheetSource, error)
}

type ParseRunWorkerStore interface {
	ResolveParseRun(context.Context, string, string, string) (ParseRunWorkerAuthority, error)
	WithParseRunTenant(context.Context, ParseRunWorkerAuthority, string, string, func(context.Context, ParseRunWorkerTransaction) error) error
	RecordTerminal(context.Context, ParseRunWorkerAuthority, string, string, RunState) error
}

type ParseRunWorkerTransaction interface {
	ReloadParseRun(context.Context, ParseRunWorkerAuthority) (ParseRunWorkerAuthority, error)
	GuardSnapshot(context.Context, uploads.Scope) (GuardSnapshot, error)
	BeginIdempotency(context.Context, idempotency.Record) (idempotency.BeginResult, error)
	Transition(context.Context, ParseRunWorkerAuthority, RunState) (ParseRunWorkerAuthority, error)
	InsertRow(context.Context, ParseRunWorkerAuthority, ParsedRow) error
	Finalize(context.Context, ParseRunWorkerAuthority, int) (ParseRunWorkerAuthority, error)
	CompleteIdempotency(context.Context, string, string, string) error
	WriteAudit(context.Context, audit.Entry) error
}

type ParseRunWorkerConfig struct {
	Store     ParseRunWorkerStore
	Readiness UploadReadinessReader
	Source    ReadyStockSheetSourceOpener
	Limits    ParserLimits
	TempRoot  string
	Now       func() time.Time
}

type ParseRunWorker struct {
	store     ParseRunWorkerStore
	readiness UploadReadinessReader
	source    ReadyStockSheetSourceOpener
	limits    ParserLimits
	tempRoot  string
	now       func() time.Time
}

type parseRunWorkerOutcome struct {
	counts parserRowCounts
	replay bool
}

func NewParseRunWorker(config ParseRunWorkerConfig) *ParseRunWorker {
	limits := config.Limits
	if limits == (ParserLimits{}) {
		limits = DefaultParserLimits()
	}
	now := config.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &ParseRunWorker{store: config.Store, readiness: config.Readiness, source: config.Source, limits: limits, tempRoot: config.TempRoot, now: now}
}

func (worker *ParseRunWorker) Run(ctx context.Context, job ParseRunWorkerJob) error {
	startedAt := time.Now()
	if worker == nil || worker.store == nil || worker.readiness == nil || worker.source == nil || worker.now == nil ||
		!canonicalWorkerUUID(job.ParseRunID) || strings.TrimSpace(job.RequestRef) == "" || strings.TrimSpace(job.IdempotencyRef) == "" ||
		job.Attempt < 1 || job.MaxAttempts < job.Attempt {
		return ErrParseRunWorkerConfiguration
	}
	requestID := uuid.NewString()
	authority, err := worker.store.ResolveParseRun(ctx, job.ParseRunID, requestID, ParseRunWorkerActor)
	if err != nil {
		recordParserSecurityError(err)
		return err
	}
	if !authority.validFor(job.ParseRunID) {
		return ErrParseRunWorkerAuthority
	}
	identity, err := NewKindParserIdentity(authority.ParserVersion, HeaderDictionaryVersionV1, authority.ImportKind)
	if err != nil {
		return ErrParseRunWorkerAuthority
	}

	outcome := parseRunWorkerOutcome{}
	err = worker.store.WithParseRunTenant(ctx, authority, requestID, ParseRunWorkerActor, func(ctx context.Context, tx ParseRunWorkerTransaction) error {
		return worker.runTenant(ctx, tx, authority, identity, job.TableSelection, requestID, &outcome)
	})
	if err == nil {
		if outcome.replay {
			_ = recordParserIdempotency("idempotency_replay", "replay")
			_ = recordParserTelemetry(parserTelemetry{
				EventName: "import_parser.idempotency", RequestID: requestID,
				ParseRunRef: "parse_run:" + authority.ParseRunID, UploadRef: "upload:" + authority.UploadID,
				ParserVersion: authority.ParserVersion, ImportKind: authority.ImportKind, State: authority.State,
				Code: "idempotency_replay", Result: "replay", Duration: time.Since(startedAt),
				DigestPrefix: parserDigestPrefix(authority.UploadSHA256),
			})
			return nil
		}
		emitParserRunOutcome(authority.SourceFormat, RunStateStaged, "none", "success", parserTelemetry{
			EventName: "import_parser.worker", RequestID: requestID,
			ParseRunRef: "parse_run:" + authority.ParseRunID, UploadRef: "upload:" + authority.UploadID,
			ParserVersion: authority.ParserVersion, ImportKind: authority.ImportKind, Duration: time.Since(startedAt),
			DigestPrefix: parserDigestPrefix(authority.UploadSHA256),
		}, &outcome.counts)
		return nil
	}
	terminal, ok := parseRunWorkerTerminalState(err, job.Attempt, job.MaxAttempts)
	if !ok {
		code, result := parserTelemetryOutcome(err, job.Attempt, job.MaxAttempts)
		emitParserRunOutcome(authority.SourceFormat, authority.State, code, result, parserTelemetry{
			EventName: "import_parser.worker", RequestID: requestID,
			ParseRunRef: "parse_run:" + authority.ParseRunID, UploadRef: "upload:" + authority.UploadID,
			ParserVersion: authority.ParserVersion, ImportKind: authority.ImportKind, Duration: time.Since(startedAt),
			DigestPrefix: parserDigestPrefix(authority.UploadSHA256),
		}, nil)
		if code == "idempotency_conflict" {
			_ = recordParserIdempotency(code, result)
		}
		recordParserSecurityOutcome(code, result)
		return err
	}
	terminalCtx, cancelTerminal := context.WithTimeout(context.WithoutCancel(ctx), parseRunTerminalTimeout)
	defer cancelTerminal()
	if terminalErr := worker.store.RecordTerminal(terminalCtx, authority, requestID, ParseRunWorkerActor, terminal); terminalErr != nil {
		recordParserSecurityError(terminalErr)
		return errors.Join(err, terminalErr)
	}
	code, result := parserTelemetryOutcome(err, job.Attempt, job.MaxAttempts)
	emitParserRunOutcome(authority.SourceFormat, terminal, code, result, parserTelemetry{
		EventName: "import_parser.worker", RequestID: requestID,
		ParseRunRef: "parse_run:" + authority.ParseRunID, UploadRef: "upload:" + authority.UploadID,
		ParserVersion: authority.ParserVersion, ImportKind: authority.ImportKind, Duration: time.Since(startedAt),
		DigestPrefix: parserDigestPrefix(authority.UploadSHA256),
	}, nil)
	if code == "emergency_stop" {
		_ = recordParserEmergencyCancellation(code, result)
	}
	recordParserSecurityOutcome(code, result)
	return nil
}

func (worker *ParseRunWorker) runTenant(ctx context.Context, tx ParseRunWorkerTransaction, authority ParseRunWorkerAuthority, identity ParserIdentity, tableSelection *ParseTableSelection, requestID string, outcome *parseRunWorkerOutcome) error {
	if tx == nil {
		return ErrParseRunWorkerConfiguration
	}
	current, err := tx.ReloadParseRun(ctx, authority)
	if err != nil {
		return err
	}
	if !current.sameIdentity(authority) {
		return ErrParseRunWorkerAuthority
	}
	idempotencyKey := parseRunWorkerIdempotencyKey(authority)
	begin, err := tx.BeginIdempotency(ctx, parseRunWorkerIdempotencyRecord(authority, requestID, worker.now().UTC()))
	if err != nil {
		return err
	}
	switch begin.Outcome {
	case idempotency.BeginReplay:
		outcome.replay = true
		return nil
	case idempotency.BeginInProgress:
		return errParseRunWorkerInProgress
	case idempotency.BeginKeyReuse:
		return errParseRunWorkerKeyReuse
	case idempotency.BeginStarted:
	default:
		return ErrParseRunWorkerConfiguration
	}

	request := uploads.UploadRequestContext{
		Scope: authority.Scope, ActorType: "service", ActorID: ParseRunWorkerActor, RequestID: requestID,
	}
	readiness, err := worker.readiness.ReadyForParse(ctx, request, authority.UploadID)
	if err != nil {
		return mapUploadReadinessError(err)
	}
	if err := validateWorkerReadiness(readiness, request, authority); err != nil {
		return err
	}
	guards, err := tx.GuardSnapshot(ctx, authority.Scope)
	if err != nil {
		return err
	}
	if !guards.AllowsWorkerCheckpoint() {
		return errParseRunWorkerEmergencyStop
	}
	if authority.SourceFormat == SourceFormatXLSX && !guards[GuardXLSXEnabled] {
		return ProblemFeatureDisabled
	}

	current, err = transitionParseRunToParsing(ctx, tx, current)
	if err != nil {
		return err
	}
	source, err := worker.source.Open(ctx, request, authority.UploadID)
	if err != nil {
		return normalizeWorkerSourceError(err)
	}
	if err := validateWorkerReadiness(source.Readiness, request, authority); err != nil {
		if source.Body != nil {
			err = errors.Join(err, source.Body.Close())
		}
		return err
	}
	checkpoint := func(checkpointCtx context.Context) error {
		return worker.checkpoint(checkpointCtx, tx, authority.Scope)
	}
	spool, err := spoolVerifiedSource(ctx, source.Body, worker.limits.MaxFileBytes, worker.tempRoot, checkpoint)
	if err != nil {
		return normalizeWorkerSourceError(err)
	}
	consumer := parseRunRowConsumer{tx: tx, authority: current, checkpoint: checkpoint}
	counts, parseErr := worker.parse(ctx, spool, source.Readiness.FinalSizeBytes, identity, authority.SourceFormat, tableSelection, consumer)
	closeErr := spool.Close()
	if parseErr != nil || closeErr != nil {
		return errors.Join(parseErr, closeErr)
	}
	if err := worker.checkpoint(ctx, tx, authority.Scope); err != nil {
		return err
	}
	finalized, err := tx.Finalize(ctx, current, counts.Physical)
	if err != nil {
		return err
	}
	if err := tx.WriteAudit(ctx, parseRunWorkerAudit(authority, finalized, requestID, idempotencyKey, counts.Physical, worker.now().UTC())); err != nil {
		return err
	}
	if err := tx.CompleteIdempotency(ctx, authority.Scope.TenantID, ParseRunWorkerIdempotencyScope, idempotencyKey); err != nil {
		return err
	}
	outcome.counts = counts
	return nil
}

func (worker *ParseRunWorker) checkpoint(ctx context.Context, tx ParseRunWorkerTransaction, scope uploads.Scope) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	guards, err := tx.GuardSnapshot(ctx, scope)
	if err != nil {
		return err
	}
	if !guards.AllowsWorkerCheckpoint() {
		return errParseRunWorkerEmergencyStop
	}
	return nil
}

func (worker *ParseRunWorker) parse(ctx context.Context, spool *seekableSpool, size int64, identity ParserIdentity, format SourceFormat, tableSelection *ParseTableSelection, consumer ParsedRowConsumer) (parserRowCounts, error) {
	switch format {
	case SourceFormatCSV:
		var headerRow uint64
		if tableSelection != nil {
			headerRow = tableSelection.HeaderRowNumber
		}
		result, err := ParseCSVWithKind(ctx, CSVInput{Reader: spool, SizeBytes: size}, identity.ImportKind, CSVParseOptions{Identity: identity, Limits: worker.limits, Consumer: consumer, HeaderRowNumber: headerRow})
		return parserRowCounts{Physical: result.RowCountTotal, Staged: result.RowCountStaged, Error: result.RowCountError}, err
	case SourceFormatXLSX:
		var sheet string
		var headerRow uint64
		if tableSelection != nil {
			sheet, headerRow = tableSelection.SourceSheetName, tableSelection.HeaderRowNumber
		}
		result, err := ParseXLSXWithKind(ctx, XLSXInput{Reader: spool, SizeBytes: size}, identity.ImportKind, XLSXParseOptions{Identity: identity, Limits: worker.limits, Consumer: consumer, SourceSheetName: sheet, HeaderRowNumber: headerRow})
		return parserRowCounts{Physical: result.RowCountTotal, Staged: result.RowCountStaged, Error: result.RowCountError}, err
	default:
		return parserRowCounts{}, ProblemUnsupportedFileType
	}
}

type parseRunRowConsumer struct {
	tx         ParseRunWorkerTransaction
	authority  ParseRunWorkerAuthority
	checkpoint func(context.Context) error
}

func (consumer parseRunRowConsumer) Consume(ctx context.Context, row ParsedRow) error {
	if err := consumer.checkpoint(ctx); err != nil {
		return err
	}
	return consumer.tx.InsertRow(ctx, consumer.authority, row)
}

func (parseRunRowConsumer) Commit(context.Context) error { return nil }
func (parseRunRowConsumer) Abort(context.Context, error) {}

func transitionParseRunToParsing(ctx context.Context, tx ParseRunWorkerTransaction, current ParseRunWorkerAuthority) (ParseRunWorkerAuthority, error) {
	var err error
	if current.State == RunStateCreated {
		current, err = tx.Transition(ctx, current, RunStateUploadVerified)
		if err != nil {
			return ParseRunWorkerAuthority{}, err
		}
	}
	if current.State != RunStateUploadVerified {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
	}
	return tx.Transition(ctx, current, RunStateParsing)
}

func validateWorkerReadiness(readiness uploads.StockSheetReadiness, request uploads.UploadRequestContext, authority ParseRunWorkerAuthority) error {
	importKind, format, err := validatedImportSource(readiness, request, authority.UploadID)
	if err != nil {
		return err
	}
	if importKind != authority.ImportKind || format != authority.SourceFormat {
		return ProblemUploadNotReady
	}
	if readiness.ContentSHA256 != authority.UploadSHA256 {
		return errors.Join(ProblemUploadNotReady, errParseRunWorkerChecksumMismatch)
	}
	return nil
}

func normalizeWorkerSourceError(err error) error {
	if errors.Is(err, uploads.ErrReadyStockSheetSourceVerification) || errors.Is(err, errInputTooLarge) {
		return ProblemUploadNotReady
	}
	return mapUploadReadinessError(err)
}

func parseRunWorkerTerminalState(err error, attempt, maxAttempts int) (RunState, bool) {
	if errors.Is(err, errParseRunWorkerEmergencyStop) || errors.Is(err, context.Canceled) {
		return RunStateCancelled, true
	}
	if errors.Is(err, ProblemFeatureDisabled) {
		return RunStateCancelled, true
	}
	if errors.Is(err, ProblemUploadNotReady) || errors.Is(err, ProblemWrongStoreOrOutlet) || errors.Is(err, ProblemFileTooLarge) || errors.Is(err, ProblemUnsupportedFileType) {
		return RunStateFailedUploadNotReady, true
	}
	if errors.Is(err, ProblemUnsafeXLSXFeatures) {
		return RunStateFailedUnsafeFile, true
	}
	if attempt >= maxAttempts && parserExecutionError(err) {
		return RunStateFailedParserError, true
	}
	return "", false
}

func parserExecutionError(err error) bool {
	if _, ok := CSVErrorCodeOf(err); ok {
		return true
	}
	for _, code := range []ProblemCode{ProblemTooManyRows, ProblemDuplicateHeaders, ProblemNoDataRows} {
		if errors.Is(err, code) {
			return true
		}
	}
	return false
}

func parseRunWorkerIdempotencyKey(authority ParseRunWorkerAuthority) string {
	identity := authority.ParseRunID + "\x00" + authority.ParserVersion + "\x00" + authority.UploadSHA256
	// Stock-sheet runs predate import_kind. Preserve their deployed key so a
	// retry crossing the rollout still observes the original in-progress or
	// completed fence. Fresh-produce runs use a distinct kind-bound identity.
	if authority.ImportKind != ImportKindStockSheet {
		identity += "\x00" + string(authority.ImportKind)
	}
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:])
}

func parseRunWorkerIdempotencyRecord(authority ParseRunWorkerAuthority, requestID string, now time.Time) idempotency.Record {
	key := parseRunWorkerIdempotencyKey(authority)
	return idempotency.Record{
		TenantID: authority.Scope.TenantID, Scope: ParseRunWorkerIdempotencyScope, Key: key,
		RequestHash: "sha256:" + key, ActorType: "service", ActorID: ParseRunWorkerActor,
		RequestID: requestID, ExpiresAt: now.UTC().Add(24 * time.Hour),
	}
}

func parseRunWorkerAudit(authority, finalized ParseRunWorkerAuthority, requestID, idempotencyKey string, total int, now time.Time) audit.Entry {
	return audit.Entry{
		TenantID: authority.Scope.TenantID, RequestID: requestID, ActorType: "service", ActorID: ParseRunWorkerActor,
		Capability: authz.CapabilityImportParserWorkerParse, Action: parseRunWorkerAuditEvent,
		TargetType: "stock_import_parse_run", TargetID: authority.ParseRunID, Decision: "allow", Reason: string(finalized.State),
		IdempotencyScope: ParseRunWorkerIdempotencyScope, IdempotencyKey: audit.SafeIdempotencyReference(idempotencyKey),
		SafeDiff:       map[string]any{"row_count_total": total, "upload_sha256": "sha256:" + authority.UploadSHA256, "import_kind": string(authority.ImportKind)},
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: now, OperationID: ParseRunRiverJobKind, HighRiskAbortable: true,
	}
}

func parseRunWorkerTerminalAudit(authority ParseRunWorkerAuthority, terminal RunState, requestID, idempotencyKey string, now time.Time) audit.Entry {
	return audit.Entry{
		TenantID: authority.Scope.TenantID, RequestID: requestID, ActorType: "service", ActorID: ParseRunWorkerActor,
		Capability: authz.CapabilityImportParserWorkerParse, Action: "import.parser.worker.terminal",
		TargetType: "stock_import_parse_run", TargetID: authority.ParseRunID, Decision: "allow", Reason: string(terminal),
		IdempotencyScope: ParseRunWorkerIdempotencyScope, IdempotencyKey: audit.SafeIdempotencyReference(idempotencyKey),
		SafeDiff:       map[string]any{"terminal_state": string(terminal), "upload_sha256": "sha256:" + authority.UploadSHA256, "import_kind": string(authority.ImportKind)},
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: now.UTC(), OperationID: ParseRunRiverJobKind, HighRiskAbortable: true,
	}
}

func (authority ParseRunWorkerAuthority) validFor(parseRunID string) bool {
	return authority.ParseRunID == parseRunID && canonicalWorkerUUID(authority.ParseRunID) &&
		canonicalWorkerUUID(authority.Scope.TenantID) && canonicalWorkerUUID(authority.Scope.StoreID) && canonicalWorkerUUID(authority.Scope.OutletID) &&
		canonicalWorkerUUID(authority.UploadID) && readinessSHA256Pattern.MatchString(authority.UploadSHA256) &&
		validImportKind(authority.ImportKind) && (authority.SourceFormat == SourceFormatCSV || authority.SourceFormat == SourceFormatXLSX) && authority.Version > 0
}

func (authority ParseRunWorkerAuthority) sameIdentity(expected ParseRunWorkerAuthority) bool {
	return authority.ParseRunID == expected.ParseRunID && authority.Scope == expected.Scope && authority.UploadID == expected.UploadID &&
		authority.UploadSHA256 == expected.UploadSHA256 && authority.ParserVersion == expected.ParserVersion &&
		authority.SourceFormat == expected.SourceFormat && authority.ImportKind == expected.ImportKind && authority.Version > 0
}

func canonicalWorkerUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}
