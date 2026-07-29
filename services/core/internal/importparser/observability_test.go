package importparser

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

func TestV2033ObservabilityRecordsBoundedParserSignals(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)

	checks := []struct {
		name string
		run  func() error
	}{
		{
			name: "parse run",
			run: func() error {
				return recordParserRun(ImportKindStockSheet, SourceFormatCSV, RunStateCreated, "none", "accepted")
			},
		},
		{
			name: "duration",
			run: func() error {
				return recordParserDuration(ImportKindStockSheet, SourceFormatCSV, "success", 250*time.Millisecond)
			},
		},
		{
			name: "physical row",
			run: func() error {
				return recordParserRows(ImportKindStockSheet, parserRowCounts{Physical: 1})
			},
		},
		{
			name: "staged row",
			run: func() error {
				return recordParserRows(ImportKindStockSheet, parserRowCounts{Staged: 1})
			},
		},
		{
			name: "error row",
			run: func() error {
				return recordParserRows(ImportKindStockSheet, parserRowCounts{Error: 1})
			},
		},
		{
			name: "security event",
			run: func() error {
				return recordParserSecurityEvent("unsafe_file", "blocked")
			},
		},
		{
			name: "idempotency replay",
			run: func() error {
				return recordParserIdempotency("idempotency_replay", "replay")
			},
		},
		{
			name: "emergency cancellation",
			run: func() error {
				return recordParserEmergencyCancellation("emergency_stop", "cancelled")
			},
		},
		{
			name: "sample scrub",
			run: func() error {
				return recordParserSampleScrub("sample_scrubbed", "scrubbed")
			},
		},
		{
			name: "handoff denial",
			run: func() error {
				return recordParserHandoffDenial("handoff_denied", "denied")
			},
		},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if err := check.run(); err != nil {
				t.Fatalf("recording signal returned error: %v", err)
			}
		})
	}

	text := observability.StorefrontPrometheusMetricText()
	for _, expected := range []string{
		`import_parser_runs_total{import_kind="stock_sheet",format="csv",state="created",code="none",result="accepted"} 1`,
		`import_parser_duration_seconds_bucket{import_kind="stock_sheet",format="csv",result="success",le="0.25"} 1`,
		`import_parser_rows_total{import_kind="stock_sheet",result="physical"} 1`,
		`import_parser_rows_total{import_kind="stock_sheet",result="staged"} 1`,
		`import_parser_rows_total{import_kind="stock_sheet",result="error"} 1`,
		`import_parser_security_events_total{code="unsafe_file",result="blocked"} 1`,
		`import_parser_idempotency_total{code="idempotency_replay",result="replay"} 1`,
		`import_parser_emergency_cancellations_total{code="emergency_stop",result="cancelled"} 1`,
		`import_parser_sample_scrubs_total{code="sample_scrubbed",result="scrubbed"} 1`,
		`import_parser_handoff_denials_total{code="handoff_denied",result="denied"} 1`,
	} {
		if !strings.Contains(text, expected) {
			t.Fatalf("Prometheus output missing %q:\n%s", expected, text)
		}
	}
}

func TestV2033ObservabilityRejectsUnboundedParserSignals(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)

	checks := []struct {
		name string
		run  func() error
	}{
		{
			name: "missing import kind",
			run: func() error {
				return recordParserRun("", SourceFormatCSV, RunStateCreated, "none", "accepted")
			},
		},
		{
			name: "unknown import kind",
			run: func() error {
				return recordParserDuration("tenant-a", SourceFormatCSV, "success", time.Second)
			},
		},
		{
			name: "unknown format",
			run: func() error {
				return recordParserRun(ImportKindStockSheet, SourceFormat("pdf"), RunStateCreated, "none", "accepted")
			},
		},
		{
			name: "unknown state",
			run: func() error {
				return recordParserRun(ImportKindStockSheet, SourceFormatCSV, RunState("tenant-a"), "none", "accepted")
			},
		},
		{
			name: "raw code",
			run: func() error {
				return recordParserSecurityEvent("customer@example.com", "blocked")
			},
		},
		{
			name: "unknown result",
			run: func() error {
				return recordParserIdempotency("idempotency_replay", "upload-123")
			},
		},
		{
			name: "non row result",
			run: func() error {
				return recordParserRows(ImportKindStockSheet, parserRowCounts{Physical: -1})
			},
		},
		{
			name: "negative duration",
			run: func() error {
				return recordParserDuration(ImportKindStockSheet, SourceFormatCSV, "success", -time.Second)
			},
		},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if err := check.run(); err == nil {
				t.Fatalf("unbounded signal was accepted")
			}
		})
	}

	if samples := observability.StorefrontMetricSamples(); len(samples) != 0 {
		t.Fatalf("rejected signals emitted samples: %#v", samples)
	}
}

func TestV2033ImportKindTelemetrySeparatesClosedKindsAndDropsInvalidKind(t *testing.T) {
	resetParserTelemetry(t)

	for _, kind := range []ImportKind{ImportKindStockSheet, ImportKindFreshProduceSheet} {
		emitParserRunOutcome(SourceFormatCSV, RunStateStaged, "none", "success", parserTelemetry{
			EventName:  "import_parser.worker",
			RequestID:  "11111111-1111-4111-8111-111111111111",
			ImportKind: kind,
			Duration:   time.Second,
		}, &parserRowCounts{Physical: 1, Staged: 1})
		assertParserMetricCount(t, "import_parser_runs_total", map[string]string{
			"import_kind": string(kind), "format": "csv", "state": "staged", "code": "none", "result": "success",
		}, 1)
		assertParserMetricCount(t, "import_parser_rows_total", map[string]string{
			"import_kind": string(kind), "result": "physical",
		}, 1)
	}

	before := len(observability.StorefrontMetricSamples())
	emitParserRunOutcome(SourceFormatCSV, RunStateStaged, "none", "success", parserTelemetry{
		EventName:  "import_parser.worker",
		RequestID:  "11111111-1111-4111-8111-111111111111",
		ImportKind: "customer@example.com",
		Duration:   time.Second,
	}, &parserRowCounts{Physical: 1, Staged: 1})
	if after := len(observability.StorefrontMetricSamples()); after != before {
		t.Fatalf("invalid import kind emitted partial telemetry: before=%d after=%d", before, after)
	}
}

func TestV2033ObservabilityEmitsOnlyCommittedParseStart(t *testing.T) {
	resetParserTelemetry(t)
	start := func(store *parseStartStoreStub) error {
		ctx := idempotency.ContextWithStoredResponseExecution(
			context.Background(),
			parseTestTenantID,
			ParseRunCreateIdempotencyScope,
			"parse-observability-key",
		)
		_, err := testParseRunStarter(&parseStartReadinessStub{readiness: readyCSVUpload()}, store).Start(ctx, ParseRunStartCommand{
			Request: parseStartRequestContext(),
			Input: ParseRunCreateInput{
				UploadID: parseTestUploadID,
				StoreID:  parseTestStoreID,
				OutletID: parseTestOutletID,
			},
		})
		return err
	}

	if err := start(&parseStartStoreStub{guards: enabledParseGuards()}); err != nil {
		t.Fatalf("committed start: %v", err)
	}
	assertParserMetricCount(t, "import_parser_runs_total", map[string]string{
		"import_kind": "stock_sheet", "format": "csv", "state": "created", "code": "none", "result": "accepted",
	}, 1)

	observability.ResetStorefrontRuntimeTelemetryForTest()
	if err := start(&parseStartStoreStub{guards: enabledParseGuards(), enqueueErr: errors.New("enqueue failed")}); err == nil {
		t.Fatal("rollback fixture unexpectedly committed")
	}
	if samples := observability.StorefrontMetricSamples(); len(samples) != 0 {
		t.Fatalf("rolled-back start emitted telemetry: %#v", samples)
	}
}

func TestV2033ObservabilityEmitsCommittedWorkerCountsReplayAndEmergency(t *testing.T) {
	t.Run("committed counts", func(t *testing.T) {
		resetParserTelemetry(t)
		authority := workerTestAuthority(SourceFormatCSV)
		tx := &parseWorkerTxStub{
			authority: authority,
			begin:     idempotency.BeginResult{Outcome: idempotency.BeginStarted},
		}
		store := &parseWorkerStoreStub{authority: authority, tx: tx}
		source := &parseWorkerSourceStub{source: workerTestSource(t, authority)}
		worker := NewParseRunWorker(ParseRunWorkerConfig{
			Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.source.Readiness},
			Source: source, TempRoot: t.TempDir(),
		})
		if err := worker.Run(context.Background(), ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
		}); err != nil {
			t.Fatalf("worker: %v", err)
		}
		assertParserMetricCount(t, "import_parser_runs_total", map[string]string{
			"import_kind": "stock_sheet", "format": "csv", "state": "staged", "code": "none", "result": "success",
		}, 1)
		assertParserMetricCount(t, "import_parser_rows_total", map[string]string{"import_kind": "stock_sheet", "result": "physical"}, 3)
		assertParserMetricCount(t, "import_parser_rows_total", map[string]string{"import_kind": "stock_sheet", "result": "staged"}, 2)
		assertParserMetricCount(t, "import_parser_rows_total", map[string]string{"import_kind": "stock_sheet", "result": "error"}, 0)
	})

	t.Run("replay", func(t *testing.T) {
		resetParserTelemetry(t)
		authority := workerTestAuthority(SourceFormatCSV)
		tx := &parseWorkerTxStub{authority: authority, begin: idempotency.BeginResult{Outcome: idempotency.BeginReplay}}
		store := &parseWorkerStoreStub{authority: authority, tx: tx}
		source := &parseWorkerSourceStub{source: workerTestSource(t, authority)}
		worker := NewParseRunWorker(ParseRunWorkerConfig{
			Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.source.Readiness},
			Source: source, TempRoot: t.TempDir(),
		})
		if err := worker.Run(context.Background(), ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 2, MaxAttempts: 3,
		}); err != nil {
			t.Fatalf("replay: %v", err)
		}
		assertParserMetricCount(t, "import_parser_idempotency_total", map[string]string{
			"code": "idempotency_replay", "result": "replay",
		}, 1)
		if hasParserMetric("import_parser_rows_total") {
			t.Fatal("idempotent replay emitted row telemetry")
		}
	})

	t.Run("emergency terminal", func(t *testing.T) {
		resetParserTelemetry(t)
		authority := workerTestAuthority(SourceFormatCSV)
		tx := &parseWorkerTxStub{
			authority: authority,
			guards:    GuardSnapshot{GuardEmergencyStop: true},
			begin:     idempotency.BeginResult{Outcome: idempotency.BeginStarted},
		}
		store := &parseWorkerStoreStub{authority: authority, tx: tx}
		readiness := workerTestReadiness(authority)
		worker := NewParseRunWorker(ParseRunWorkerConfig{
			Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
			Source: &parseWorkerSourceStub{source: workerTestSource(t, authority)}, TempRoot: t.TempDir(),
		})
		if err := worker.Run(context.Background(), ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
		}); err != nil {
			t.Fatalf("emergency terminal: %v", err)
		}
		assertParserMetricCount(t, "import_parser_emergency_cancellations_total", map[string]string{
			"code": "emergency_stop", "result": "cancelled",
		}, 1)
	})
}

func TestV2033ObservabilityEmitsSampleScrubAndHandoffDenial(t *testing.T) {
	resetParserTelemetry(t)
	store := downstreamStoreFixture()
	service := NewParseRunReadService(ParseRunReadServiceConfig{
		Store: store, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("s", 32)),
	})
	if _, err := service.Sample(
		context.Background(),
		downstreamRequest(authz.CapabilityImportParserMappingSampleRead),
		parseTestRunID,
	); err != nil {
		t.Fatalf("sample: %v", err)
	}
	assertParserMetricCount(t, "import_parser_sample_scrubs_total", map[string]string{
		"code": "sample_scrubbed", "result": "scrubbed",
	}, 1)

	if _, err := service.Handoff(
		context.Background(),
		downstreamRequest(authz.CapabilityImportParserMappingSampleRead),
		parseTestRunID,
	); !errors.Is(err, ErrParseRunReadCapability) {
		t.Fatalf("handoff denial = %v", err)
	}
	assertParserMetricCount(t, "import_parser_handoff_denials_total", map[string]string{
		"code": "handoff_denied", "result": "denied",
	}, 1)
}

func TestV2033ObservabilityClassifiesOnlyExactStableOutcomes(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		attempt    int
		maxAttempt int
		code       string
		result     string
	}{
		{name: "emergency stop", err: errParseRunWorkerEmergencyStop, code: "emergency_stop", result: "cancelled"},
		{name: "ordinary cancellation", err: context.Canceled, code: "parser_failure", result: "cancelled"},
		{name: "checksum", err: errors.Join(ProblemUploadNotReady, errParseRunWorkerChecksumMismatch), code: "checksum_mismatch", result: "blocked"},
		{name: "RLS", err: parserSQLStateTestError{}, code: "rls_denied", result: "denied"},
		{name: "retry", err: newCSVError(CSVErrorMalformed, ErrorReasonCSVMalformed, 1, 1, 1), attempt: 1, maxAttempt: 3, code: "worker_retry", result: "retry"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			code, result := parserTelemetryOutcome(test.err, test.attempt, test.maxAttempt)
			if code != test.code || result != test.result {
				t.Fatalf("outcome = %s/%s, want %s/%s", code, result, test.code, test.result)
			}
		})
	}
}

func TestV2033ObservabilityNormalizesSecurityOutcomesForAlerting(t *testing.T) {
	resetParserTelemetry(t)

	recordParserSecurityOutcome("timeout", "failure")
	recordParserSecurityOutcome("scrubber_invariant", "failure")
	recordParserSecurityOutcome("rls_denied", "failure")

	assertParserMetricCount(t, "import_parser_security_events_total", map[string]string{
		"code": "timeout", "result": "blocked",
	}, 1)
	assertParserMetricCount(t, "import_parser_security_events_total", map[string]string{
		"code": "scrubber_invariant", "result": "blocked",
	}, 1)
	assertParserMetricCount(t, "import_parser_security_events_total", map[string]string{
		"code": "rls_denied", "result": "denied",
	}, 1)
}

func TestV2033ObservabilityRecordsRLSDenialOnceAtDatabaseBoundaries(t *testing.T) {
	t.Run("parse start", func(t *testing.T) {
		resetParserTelemetry(t)
		ctx := idempotency.ContextWithStoredResponseExecution(
			context.Background(),
			parseTestTenantID,
			ParseRunCreateIdempotencyScope,
			"parse-observability-rls",
		)
		_, err := testParseRunStarter(
			&parseStartReadinessStub{readiness: readyCSVUpload()},
			&parseStartStoreStub{guards: enabledParseGuards(), enqueueErr: parserSQLStateTestError{}},
		).Start(ctx, ParseRunStartCommand{
			Request: parseStartRequestContext(),
			Input: ParseRunCreateInput{
				UploadID: parseTestUploadID,
				StoreID:  parseTestStoreID,
				OutletID: parseTestOutletID,
			},
		})
		if err == nil {
			t.Fatal("parse start RLS fixture unexpectedly succeeded")
		}
		assertParserRLSDenialCount(t, 1)
	})

	for _, test := range []struct {
		name       string
		capability string
		run        func(*ParseRunReadService, ParseRunReadRequest) error
	}{
		{
			name:       "sample",
			capability: authz.CapabilityImportParserMappingSampleRead,
			run: func(service *ParseRunReadService, request ParseRunReadRequest) error {
				_, err := service.Sample(context.Background(), request, parseTestRunID)
				return err
			},
		},
		{
			name:       "handoff",
			capability: authz.CapabilityImportParserPublishHandoffRead,
			run: func(service *ParseRunReadService, request ParseRunReadRequest) error {
				_, err := service.Handoff(context.Background(), request, parseTestRunID)
				return err
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			resetParserTelemetry(t)
			service := NewParseRunReadService(ParseRunReadServiceConfig{
				Store:        &parseRunDownstreamStoreStub{err: parserSQLStateTestError{}},
				AuditWriter:  &audit.MemoryWriter{},
				CursorSecret: []byte(strings.Repeat("s", 32)),
			})
			if err := test.run(service, downstreamRequest(test.capability)); err == nil {
				t.Fatalf("%s RLS fixture unexpectedly succeeded", test.name)
			}
			assertParserRLSDenialCount(t, 1)
		})
	}

	for _, test := range []struct {
		name     string
		store    *parseRunReadStoreStub
		auditErr error
		options  ParseRunRowsOptions
		run      func(*ParseRunReadService, ParseRunReadRequest, ParseRunRowsOptions) error
	}{
		{
			name:  "summary",
			store: &parseRunReadStoreStub{summaryErr: parserSQLStateTestError{}},
			run: func(service *ParseRunReadService, request ParseRunReadRequest, _ ParseRunRowsOptions) error {
				_, err := service.Summary(context.Background(), request, parseTestRunID)
				return err
			},
		},
		{
			name:  "rows summary",
			store: &parseRunReadStoreStub{summaryErr: parserSQLStateTestError{}},
			run: func(service *ParseRunReadService, request ParseRunReadRequest, options ParseRunRowsOptions) error {
				_, err := service.Rows(context.Background(), request, parseTestRunID, options)
				return err
			},
		},
		{
			name:     "summary audit",
			store:    &parseRunReadStoreStub{summary: readSummary(RunStateStaged)},
			auditErr: parserSQLStateTestError{},
			run: func(service *ParseRunReadService, request ParseRunReadRequest, _ ParseRunRowsOptions) error {
				_, err := service.Summary(context.Background(), request, parseTestRunID)
				return err
			},
		},
		{
			name:     "rows audit",
			store:    &parseRunReadStoreStub{summary: readSummary(RunStateStaged)},
			auditErr: parserSQLStateTestError{},
			run: func(service *ParseRunReadService, request ParseRunReadRequest, options ParseRunRowsOptions) error {
				_, err := service.Rows(context.Background(), request, parseTestRunID, options)
				return err
			},
		},
		{
			name: "rows guard",
			store: &parseRunReadStoreStub{
				summary:  readSummary(RunStateStaged),
				guardErr: parserSQLStateTestError{},
			},
			options: ParseRunRowsOptions{IncludeRaw: true},
			run: func(service *ParseRunReadService, request ParseRunReadRequest, options ParseRunRowsOptions) error {
				request.ActorType = "tenant_member"
				request.Capabilities = append(request.Capabilities, authz.CapabilityImportParserRawValuesRead)
				_, err := service.Rows(context.Background(), request, parseTestRunID, options)
				return err
			},
		},
		{
			name: "rows query",
			store: &parseRunReadStoreStub{
				summary: readSummary(RunStateStaged),
				rowsErr: parserSQLStateTestError{},
			},
			run: func(service *ParseRunReadService, request ParseRunReadRequest, options ParseRunRowsOptions) error {
				_, err := service.Rows(context.Background(), request, parseTestRunID, options)
				return err
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			resetParserTelemetry(t)
			service := NewParseRunReadService(ParseRunReadServiceConfig{
				Store:        test.store,
				AuditWriter:  &audit.MemoryWriter{Err: test.auditErr},
				CursorSecret: []byte(strings.Repeat("s", 32)),
			})
			if err := test.run(service, downstreamRequest(authz.CapabilityImportParserParseRead), test.options); err == nil {
				t.Fatalf("%s RLS fixture unexpectedly succeeded", test.name)
			}
			assertParserRLSDenialCount(t, 1)
		})
	}

	t.Run("worker resolve", func(t *testing.T) {
		resetParserTelemetry(t)
		authority := workerTestAuthority(SourceFormatCSV)
		store := &parseWorkerStoreStub{authority: authority, resolveErr: parserSQLStateTestError{}}
		worker := NewParseRunWorker(ParseRunWorkerConfig{
			Store: store, Readiness: &parseWorkerReadinessStub{},
			Source: &parseWorkerSourceStub{}, TempRoot: t.TempDir(),
		})
		if err := worker.Run(context.Background(), ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
		}); err == nil {
			t.Fatal("worker resolve RLS fixture unexpectedly succeeded")
		}
		assertParserRLSDenialCount(t, 1)
	})

	t.Run("worker finalization", func(t *testing.T) {
		resetParserTelemetry(t)
		authority := workerTestAuthority(SourceFormatCSV)
		tx := &parseWorkerTxStub{
			authority:   authority,
			begin:       idempotency.BeginResult{Outcome: idempotency.BeginStarted},
			finalizeErr: parserSQLStateTestError{},
		}
		store := &parseWorkerStoreStub{authority: authority, tx: tx}
		source := &parseWorkerSourceStub{source: workerTestSource(t, authority)}
		worker := NewParseRunWorker(ParseRunWorkerConfig{
			Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.source.Readiness},
			Source: source, TempRoot: t.TempDir(),
		})
		if err := worker.Run(context.Background(), ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
		}); err == nil {
			t.Fatal("worker finalization RLS fixture unexpectedly succeeded")
		}
		assertParserRLSDenialCount(t, 1)
	})

	t.Run("worker terminal", func(t *testing.T) {
		resetParserTelemetry(t)
		authority := workerTestAuthority(SourceFormatCSV)
		tx := &parseWorkerTxStub{
			authority: authority,
			guards:    GuardSnapshot{GuardEmergencyStop: true},
			begin:     idempotency.BeginResult{Outcome: idempotency.BeginStarted},
		}
		store := &parseWorkerStoreStub{
			authority:   authority,
			tx:          tx,
			terminalErr: parserSQLStateTestError{},
		}
		readiness := workerTestReadiness(authority)
		worker := NewParseRunWorker(ParseRunWorkerConfig{
			Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
			Source: &parseWorkerSourceStub{source: workerTestSource(t, authority)}, TempRoot: t.TempDir(),
		})
		if err := worker.Run(context.Background(), ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
		}); err == nil {
			t.Fatal("worker terminal RLS fixture unexpectedly succeeded")
		}
		assertParserRLSDenialCount(t, 1)
	})
}

func TestV2033ObservabilityRecordsRawValueInvariantAtRedactionBoundary(t *testing.T) {
	resetParserTelemetry(t)
	store := &parseRunReadStoreStub{
		summary: readSummary(RunStateStaged),
		rows: []ParseRunReadRow{
			readRow("66666666-6666-4666-8666-666666666661", 1, map[string]string{"Item": "private"}),
		},
	}
	service := NewParseRunReadService(ParseRunReadServiceConfig{
		Store:        store,
		AuditWriter:  &audit.MemoryWriter{},
		CursorSecret: []byte(strings.Repeat("s", 32)),
	})
	result, err := service.Rows(
		context.Background(),
		downstreamRequest(authz.CapabilityImportParserParseRead),
		parseTestRunID,
		ParseRunRowsOptions{},
	)
	if err != nil {
		t.Fatalf("safe rows read: %v", err)
	}
	if len(result.Rows) != 1 || result.Rows[0].RawValues != nil {
		t.Fatalf("raw values crossed redaction boundary: %#v", result.Rows)
	}
	assertParserMetricCount(t, "import_parser_security_events_total", map[string]string{
		"code": "raw_value_invariant", "result": "blocked",
	}, 1)
}

type parserSQLStateTestError struct{}

func (parserSQLStateTestError) Error() string    { return "permission denied" }
func (parserSQLStateTestError) SQLState() string { return "42501" }

func resetParserTelemetry(t *testing.T) {
	t.Helper()
	observability.ResetStorefrontRuntimeTelemetryForTest()
	observability.ResetImportParserRuntimeLogsForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	t.Cleanup(observability.ResetImportParserRuntimeLogsForTest)
}

func assertParserMetricCount(t *testing.T, name string, labels map[string]string, want uint64) {
	t.Helper()
	for _, sample := range observability.StorefrontMetricSamples() {
		if sample.Name == name && sameParserLabels(sample.Labels, labels) {
			if sample.Count != want {
				t.Fatalf("%s count = %d, want %d", name, sample.Count, want)
			}
			return
		}
	}
	if want != 0 {
		t.Fatalf("missing metric %s with labels %#v", name, labels)
	}
}

func assertParserRLSDenialCount(t *testing.T, want uint64) {
	t.Helper()
	assertParserMetricCount(t, "import_parser_security_events_total", map[string]string{
		"code": "rls_denied", "result": "denied",
	}, want)
}

func sameParserLabels(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range right {
		if left[key] != value {
			return false
		}
	}
	return true
}

func hasParserMetric(name string) bool {
	for _, sample := range observability.StorefrontMetricSamples() {
		if sample.Name == name {
			return true
		}
	}
	return false
}

func TestV2033ObservabilityBuildsValidatedStructuredLogFields(t *testing.T) {
	fields, err := validatedParserTelemetryFields(parserTelemetry{
		EventName:        "import_parser.run",
		RequestID:        "11111111-1111-4111-8111-111111111111",
		Traceparent:      "00-11111111111111111111111111111111-1111111111111111-01",
		ParseRunRef:      "parse_run:22222222-2222-4222-8222-222222222222",
		UploadRef:        "upload:33333333-3333-4333-8333-333333333333",
		ParserVersion:    "v2-033-parser-v1",
		ImportKind:       ImportKindFreshProduceSheet,
		State:            RunStateStaged,
		Code:             "none",
		Result:           "success",
		RowCountPhysical: 3,
		RowCountStaged:   2,
		RowCountError:    1,
		Duration:         250 * time.Millisecond,
		DigestPrefix:     "sha256:abcdef1234567890",
	})
	if err != nil {
		t.Fatalf("valid parser telemetry returned error: %v", err)
	}
	if fields["row_count_physical"] != "3" || fields["duration_ms"] != "250" ||
		fields["import_kind"] != string(ImportKindFreshProduceSheet) {
		t.Fatalf("parser telemetry lost bounded counts or duration: %#v", fields)
	}

	if _, err := validatedParserTelemetryFields(parserTelemetry{
		EventName:  "import_parser.run",
		RequestID:  "11111111-1111-4111-8111-111111111111",
		ImportKind: "tenant-a",
		State:      RunStateCreated,
		Code:       "none",
		Result:     "accepted",
	}); err == nil {
		t.Fatal("unbounded parser telemetry import kind was accepted")
	}

	if _, err := validatedParserTelemetryFields(parserTelemetry{
		EventName:   "import_parser.run",
		RequestID:   "11111111-1111-4111-8111-111111111111",
		ParseRunRef: "parse_run:customer@example.com",
		State:       RunStateCreated,
		Code:        "none",
		Result:      "accepted",
	}); err == nil {
		t.Fatalf("unsafe parser telemetry was accepted")
	}
}
