package uploads

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestUploadCreateResourceRefreshReplaysSameResourceWithFreshTransferTarget(t *testing.T) {
	storage := &recordingUploadStorage{}
	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	service := newUploadServiceForTest(t, transactions, storage)
	command := validCreateUploadCommand()

	first, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("first Create: %v", err)
	}
	second, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("replay Create: %v", err)
	}

	if first.UploadID != second.UploadID || first.UploadID == "" {
		t.Fatalf("resource IDs = %q, %q", first.UploadID, second.UploadID)
	}
	if first.Replayed || !second.Replayed {
		t.Fatalf("replayed flags = %v, %v", first.Replayed, second.Replayed)
	}
	if first.Transfer.URL == second.Transfer.URL {
		t.Fatalf("transfer target was stored/reused: %q", first.Transfer.URL)
	}
	if transactions.createCalls != 1 || transactions.completeCalls != 1 || storage.pendingCalls != 1 || storage.signCalls != 2 {
		t.Fatalf("calls create=%d complete=%d pending=%d sign=%d", transactions.createCalls, transactions.completeCalls, storage.pendingCalls, storage.signCalls)
	}
	if len(transactions.audits) != 1 {
		t.Fatalf("creation audits = %d, want 1", len(transactions.audits))
	}
	if transactions.idempotency.ResponseStatus != 0 || len(transactions.idempotency.ResponseBody) != 0 {
		t.Fatalf("resource replay persisted response bytes: %#v", transactions.idempotency)
	}
}

func TestUploadCreateSignerFailureRetriesCommittedResourceWithoutSecondInsert(t *testing.T) {
	storage := &recordingUploadStorage{signErrors: []error{errors.New("provider unavailable")}}
	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	service := newUploadServiceForTest(t, transactions, storage)
	command := validCreateUploadCommand()

	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrUploadTransferUnavailable) {
		t.Fatalf("first Create error = %v", err)
	}
	result, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("retry Create: %v", err)
	}
	if !result.Replayed || transactions.createCalls != 1 || storage.pendingCalls != 1 || storage.signCalls != 2 {
		t.Fatalf("retry result=%#v create=%d pending=%d sign=%d", result, transactions.createCalls, storage.pendingCalls, storage.signCalls)
	}
}

func TestUploadCreateSignsWhileTenantTransactionFenceIsHeld(t *testing.T) {
	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	storage := &recordingUploadStorage{
		signHook: func() error {
			if !transactions.inTransaction {
				return errors.New("maintenance fence released before signing")
			}
			return nil
		},
	}
	service := newUploadServiceForTest(t, transactions, storage)

	if _, err := service.Create(context.Background(), validCreateUploadCommand()); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestUploadCreateTransactionalFailureNeverSignsAndRollsBackResourceLink(t *testing.T) {
	for _, test := range []struct {
		name string
		fail string
	}{
		{name: "insert", fail: "create"},
		{name: "audit", fail: "audit"},
		{name: "idempotency completion", fail: "complete"},
	} {
		t.Run(test.name, func(t *testing.T) {
			storage := &recordingUploadStorage{}
			transactions := newMemoryUploadTransactions(healthyCreateGuards())
			transactions.failAt = test.fail
			service := newUploadServiceForTest(t, transactions, storage)

			if _, err := service.Create(context.Background(), validCreateUploadCommand()); err == nil {
				t.Fatal("Create unexpectedly succeeded")
			}
			if storage.signCalls != 0 {
				t.Fatalf("sign calls = %d, want 0", storage.signCalls)
			}
			if len(transactions.uploads) != 0 || transactions.idempotency.State == idempotency.StateCompleted {
				t.Fatalf("transaction was not rolled back: uploads=%d idempotency=%#v", len(transactions.uploads), transactions.idempotency)
			}
		})
	}
}

func TestUploadCreateReplayRequiresCurrentGuardAndTransferEligibleState(t *testing.T) {
	storage := &recordingUploadStorage{}
	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	service := newUploadServiceForTest(t, transactions, storage)
	command := validCreateUploadCommand()
	created, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	transactions.guards = CompiledGuardDefaults()
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrUploadGuardDisabled) {
		t.Fatalf("disabled replay error = %v", err)
	}
	transactions.guards = healthyCreateGuards()
	record := transactions.uploads[created.UploadID]
	record.State = StateFinalizePending
	transactions.uploads[created.UploadID] = record
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrUploadTransferIneligible) {
		t.Fatalf("ineligible replay error = %v", err)
	}
	if storage.signCalls != 1 {
		t.Fatalf("sign calls = %d, want 1", storage.signCalls)
	}
}

func TestUploadCreateRejectsKeyReuseAndInProgressWithoutSideEffects(t *testing.T) {
	for _, test := range []struct {
		name    string
		outcome string
		want    error
	}{
		{name: "key reuse", outcome: idempotency.BeginKeyReuse, want: ErrUploadIdempotencyKeyReuse},
		{name: "in progress", outcome: idempotency.BeginInProgress, want: ErrUploadIdempotencyInProgress},
	} {
		t.Run(test.name, func(t *testing.T) {
			storage := &recordingUploadStorage{}
			transactions := newMemoryUploadTransactions(healthyCreateGuards())
			transactions.forcedOutcome = test.outcome
			service := newUploadServiceForTest(t, transactions, storage)
			if _, err := service.Create(context.Background(), validCreateUploadCommand()); !errors.Is(err, test.want) {
				t.Fatalf("Create error = %v", err)
			}
			if transactions.createCalls != 0 || storage.pendingCalls != 0 || storage.signCalls != 0 {
				t.Fatalf("side effects create=%d pending=%d sign=%d", transactions.createCalls, storage.pendingCalls, storage.signCalls)
			}
		})
	}
}

func TestUploadCreateCompletesTheWinningIdempotencyAttempt(t *testing.T) {
	storage := &recordingUploadStorage{}
	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	command := validCreateUploadCommand()
	winningAttemptID := "00000000-0000-4000-8000-000000000079"
	transactions.forcedOutcome = idempotency.BeginStarted
	transactions.idempotency = idempotency.Record{
		TenantID: command.Creation.Scope.TenantID, Scope: stockSheetCreateScope,
		Key: command.IdempotencyKey, RequestHash: command.RequestHash,
		RequestID: winningAttemptID, State: idempotency.StateInProgress,
	}

	if _, err := newUploadServiceForTest(t, transactions, storage).Create(context.Background(), command); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if transactions.completeAttemptID != winningAttemptID {
		t.Fatalf("completed attempt = %q, want %q", transactions.completeAttemptID, winningAttemptID)
	}
}

func TestFreshProduceCreateReplayCannotCrossKind(t *testing.T) {
	storage := &recordingUploadStorage{}
	transactions := newMemoryUploadTransactions(ResolveGuardSnapshot([]GuardPolicyRow{
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardFreshProduceSheetEnabled, Enabled: true},
		{Key: GuardProductImageEnabled, Enabled: true},
	}, nil))
	service := newUploadServiceForTest(t, transactions, storage)
	fresh := validCreateUploadCommand()
	fresh.Creation.Kind = KindFreshProduceSheet
	fresh.Creation.OriginalFilename = "fresh.csv"
	fresh.IdempotencyKey = "create-sheet-cross-kind"

	first, err := service.Create(context.Background(), fresh)
	if err != nil {
		t.Fatalf("fresh Create: %v", err)
	}
	replayed, err := service.Create(context.Background(), fresh)
	if err != nil {
		t.Fatalf("fresh replay: %v", err)
	}
	stock := validCreateUploadCommand()
	stock.IdempotencyKey = fresh.IdempotencyKey
	stock.RequestHash = fresh.RequestHash
	if _, err := service.Create(context.Background(), stock); !errors.Is(err, ErrUploadTransferIneligible) {
		t.Fatalf("cross-kind replay error = %v, want %v", err, ErrUploadTransferIneligible)
	}
	if !replayed.Replayed || replayed.UploadID != first.UploadID || transactions.createCalls != 1 {
		t.Fatalf("fresh replay=%#v first=%#v create calls=%d", replayed, first, transactions.createCalls)
	}
}

func newUploadServiceForTest(t *testing.T, transactions UploadTransactions, storage UploadStorage) *UploadService {
	t.Helper()
	ids := []string{"018f0f52-8c17-7a2e-8c2f-67a18d63d001", "018f0f52-8c17-7a2e-8c2f-67a18d63d002"}
	return NewUploadService(UploadServiceConfig{
		Transactions: transactions,
		Storage:      storage,
		Now:          func() time.Time { return time.Date(2026, 7, 12, 8, 30, 0, 0, time.UTC) },
		NewUploadID: func() string {
			id := ids[0]
			ids = ids[1:]
			return id
		},
	})
}

func validCreateUploadCommand() CreateUploadCommand {
	return CreateUploadCommand{
		Creation: CreationInput{
			Scope:            Scope{TenantID: "00000000-0000-4000-8000-000000000029", StoreID: "00000000-0000-4000-8000-000000000039", OutletID: "00000000-0000-4000-8000-000000000049"},
			Kind:             KindStockSheet,
			OriginalFilename: "stock.csv",
			ContentType:      MIMETextCSV,
			SizeBytes:        17,
			SHA256:           strings.Repeat("a", 64),
		},
		ActorType:      "tenant_member",
		ActorID:        "00000000-0000-4000-8000-000000000059",
		RequestID:      "00000000-0000-4000-8000-000000000069",
		TraceID:        "trace-safe",
		IdempotencyKey: "create-stock-1",
		RequestHash:    "sha256:" + strings.Repeat("b", 64),
	}
}

func healthyCreateGuards() GuardSnapshot {
	return ResolveGuardSnapshot([]GuardPolicyRow{
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardProductImageEnabled, Enabled: true},
	}, nil)
}

type memoryUploadTransactions struct {
	guards            GuardSnapshot
	idempotency       idempotency.Record
	uploads           map[string]uploadRecord
	audits            []audit.Entry
	forcedOutcome     string
	failAt            string
	inTransaction     bool
	createCalls       int
	completeCalls     int
	completeAttemptID string
}

func newMemoryUploadTransactions(guards GuardSnapshot) *memoryUploadTransactions {
	return &memoryUploadTransactions{guards: guards, uploads: map[string]uploadRecord{}}
}

func (m *memoryUploadTransactions) WithTenant(_ context.Context, _ UploadRequestContext, fn func(context.Context, uploadTransaction) error) error {
	beforeID := m.idempotency
	beforeUploads := make(map[string]uploadRecord, len(m.uploads))
	for key, value := range m.uploads {
		beforeUploads[key] = value
	}
	beforeAudits := append([]audit.Entry(nil), m.audits...)
	m.inTransaction = true
	err := fn(context.Background(), m)
	m.inTransaction = false
	if err != nil {
		m.idempotency = beforeID
		m.uploads = beforeUploads
		m.audits = beforeAudits
	}
	return err
}

func (m *memoryUploadTransactions) GuardSnapshot(context.Context, Scope) GuardSnapshot {
	return m.guards
}

func (m *memoryUploadTransactions) BeginCreate(_ context.Context, record idempotency.Record) (idempotency.BeginResult, error) {
	if m.forcedOutcome != "" {
		return idempotency.BeginResult{Outcome: m.forcedOutcome, Record: m.idempotency}, nil
	}
	if m.idempotency.State == "" {
		record.State = idempotency.StateInProgress
		m.idempotency = record
		return idempotency.BeginResult{Outcome: idempotency.BeginStarted, Record: record}, nil
	}
	if m.idempotency.RequestHash != record.RequestHash {
		return idempotency.BeginResult{Outcome: idempotency.BeginKeyReuse, Record: m.idempotency}, nil
	}
	return idempotency.BeginResult{Outcome: idempotency.BeginReplay, Record: m.idempotency}, nil
}

func (m *memoryUploadTransactions) CreateUpload(_ context.Context, record uploadRecord) (uploadRecord, error) {
	m.createCalls++
	if m.failAt == "create" {
		return uploadRecord{}, errors.New("insert failed")
	}
	m.uploads[record.UploadID] = record
	return record, nil
}

func (m *memoryUploadTransactions) GetUploadForTransfer(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	record, ok := m.uploads[uploadID]
	if !ok || !record.Scope.Matches(scope) {
		return uploadRecord{}, ErrUploadNotFound
	}
	return record, nil
}

func (m *memoryUploadTransactions) WriteAudit(_ context.Context, entry audit.Entry) error {
	if m.failAt == "audit" {
		return errors.New("audit failed")
	}
	m.audits = append(m.audits, entry)
	return nil
}

func (m *memoryUploadTransactions) CompleteCreate(_ context.Context, completion idempotency.ResourceCompletion, attemptID string) error {
	m.completeCalls++
	if m.failAt == "complete" {
		return errors.New("completion failed")
	}
	m.completeAttemptID = attemptID
	if attemptID != m.idempotency.RequestID {
		return idempotency.ErrStaleAttempt
	}
	m.idempotency.State = idempotency.StateCompleted
	m.idempotency.ResourceType = completion.ResourceType
	m.idempotency.ResourceID = completion.ResourceID
	m.idempotency.ResponseStatus = 0
	m.idempotency.ResponseBody = nil
	return nil
}

type recordingUploadStorage struct {
	pendingCalls int
	signCalls    int
	signErrors   []error
	signHook     func() error
}

func (s *recordingUploadStorage) CreatePendingReference(context.Context, storageReferenceContext) ([]byte, error) {
	s.pendingCalls++
	return []byte("sealed-pending"), nil
}

func (s *recordingUploadStorage) SignTransferTarget(_ context.Context, _ storageReferenceContext, _ []byte, _ uploadTransferConstraints) (signedTransferTarget, error) {
	s.signCalls++
	if s.signHook != nil {
		if err := s.signHook(); err != nil {
			return signedTransferTarget{}, err
		}
	}
	if len(s.signErrors) > 0 {
		err := s.signErrors[0]
		s.signErrors = s.signErrors[1:]
		return signedTransferTarget{}, err
	}
	return signedTransferTarget{URL: "https://upload.invalid/" + string(rune('0'+s.signCalls)), Fields: map[string]string{"safe": "ephemeral"}, ExpiresAt: time.Now().Add(10 * time.Minute)}, nil
}

func (*recordingUploadStorage) InspectPending(context.Context, storageReferenceContext, []byte) (uploadObjectInspection, error) {
	return uploadObjectInspection{}, nil
}

func (*recordingUploadStorage) SealFinalizedReference(storageReferenceContext, storageReferenceContext, []byte, string) ([]byte, error) {
	return nil, nil
}

func (*recordingUploadStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	return nil, nil
}

func (*recordingUploadStorage) PutProcessedVariant(context.Context, storageReferenceContext, processedVariantWrite) (processedVariantWriteResult, error) {
	return processedVariantWriteResult{}, nil
}

func (*recordingUploadStorage) OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error) {
	return processedVariantObject{}, errStorageReferenceInvalid
}

func (*recordingUploadStorage) AbandonPending(context.Context, storageReferenceContext, []byte, string) error {
	return nil
}

func (*recordingUploadStorage) DeleteFinalized(context.Context, storageReferenceContext, []byte) error {
	return nil
}
