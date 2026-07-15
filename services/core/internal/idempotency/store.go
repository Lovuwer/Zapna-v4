package idempotency

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"time"
)

const (
	StateInProgress     = "in_progress"
	StateCompleted      = "completed"
	StateFailedRetry    = "failed_retryable"
	StateFailedTerminal = "failed_terminal"

	BeginStarted    = "started"
	BeginReplay     = "replay"
	BeginInProgress = "in_progress"
	BeginKeyReuse   = "key_reuse"
)

var ErrRecordNotFound = errors.New("idempotency record not found")
var ErrStoredResponseCompletionMismatch = errors.New("stored response completion mismatch")

type Record struct {
	TenantID       string
	Scope          string
	Key            string
	RequestHash    string
	ResponseStatus int
	ResponseBody   []byte
	ResourceType   string
	ResourceID     string
	State          string
	ActorType      string
	ActorID        string
	RequestID      string
	ExpiresAt      time.Time
}

type ResourceCompletion struct {
	TenantID     string
	Scope        string
	Key          string
	ResourceType string
	ResourceID   string
}

type StoredResponseCompletion struct {
	TenantID       string
	Scope          string
	Key            string
	ResponseStatus int
	ResponseBody   []byte
}

type storedResponseExecutionContextKey struct{}

type storedResponseExecution struct {
	mu        sync.RWMutex
	identity  StoredResponseCompletion
	prepared  *StoredResponseCompletion
	committed *StoredResponseCompletion
}

// ContextWithStoredResponseExecution carries the already-started durable
// record identity into a domain transaction so its terminal state and stored
// response can commit atomically.
func ContextWithStoredResponseExecution(ctx context.Context, tenantID string, scope string, key string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, storedResponseExecutionContextKey{}, &storedResponseExecution{
		identity: StoredResponseCompletion{TenantID: tenantID, Scope: scope, Key: key},
	})
}

func StoredResponseCompletionFromContext(ctx context.Context, status int, body []byte) (StoredResponseCompletion, bool) {
	if ctx == nil {
		return StoredResponseCompletion{}, false
	}
	execution, ok := ctx.Value(storedResponseExecutionContextKey{}).(*storedResponseExecution)
	if !ok || execution == nil {
		return StoredResponseCompletion{}, false
	}
	execution.mu.RLock()
	completion := execution.identity
	execution.mu.RUnlock()
	if completion.TenantID == "" || completion.Scope == "" || completion.Key == "" {
		return StoredResponseCompletion{}, false
	}
	completion.ResponseStatus = status
	completion.ResponseBody = append([]byte(nil), body...)
	return completion, true
}

func PrepareStoredResponseCompletion(ctx context.Context, completion StoredResponseCompletion) error {
	execution, ok := storedResponseExecutionFromContext(ctx)
	if !ok || !sameStoredResponseIdentity(execution.identity, completion) ||
		completion.ResponseStatus < 100 || completion.ResponseStatus > 599 || len(completion.ResponseBody) == 0 {
		return ErrStoredResponseCompletionMismatch
	}
	copy := cloneStoredResponseCompletion(completion)
	execution.mu.Lock()
	defer execution.mu.Unlock()
	if execution.prepared != nil && !equalStoredResponseCompletion(*execution.prepared, copy) {
		return ErrStoredResponseCompletionMismatch
	}
	execution.prepared = &copy
	return nil
}

func CommitStoredResponseCompletion(ctx context.Context) error {
	execution, ok := storedResponseExecutionFromContext(ctx)
	if !ok {
		return nil
	}
	execution.mu.Lock()
	defer execution.mu.Unlock()
	if execution.prepared == nil {
		return nil
	}
	copy := cloneStoredResponseCompletion(*execution.prepared)
	execution.committed = &copy
	return nil
}

func CommittedStoredResponseFromContext(ctx context.Context) (StoredResponseCompletion, bool) {
	execution, ok := storedResponseExecutionFromContext(ctx)
	if !ok {
		return StoredResponseCompletion{}, false
	}
	execution.mu.RLock()
	defer execution.mu.RUnlock()
	if execution.committed == nil {
		return StoredResponseCompletion{}, false
	}
	return cloneStoredResponseCompletion(*execution.committed), true
}

func PreparedStoredResponseFromContext(ctx context.Context) (StoredResponseCompletion, bool) {
	execution, ok := storedResponseExecutionFromContext(ctx)
	if !ok {
		return StoredResponseCompletion{}, false
	}
	execution.mu.RLock()
	defer execution.mu.RUnlock()
	if execution.prepared == nil {
		return StoredResponseCompletion{}, false
	}
	return cloneStoredResponseCompletion(*execution.prepared), true
}

func storedResponseExecutionFromContext(ctx context.Context) (*storedResponseExecution, bool) {
	if ctx == nil {
		return nil, false
	}
	execution, ok := ctx.Value(storedResponseExecutionContextKey{}).(*storedResponseExecution)
	return execution, ok && execution != nil
}

func sameStoredResponseIdentity(left StoredResponseCompletion, right StoredResponseCompletion) bool {
	return left.TenantID == right.TenantID && left.Scope == right.Scope && left.Key == right.Key
}

func equalStoredResponseCompletion(left StoredResponseCompletion, right StoredResponseCompletion) bool {
	return sameStoredResponseIdentity(left, right) && left.ResponseStatus == right.ResponseStatus && bytes.Equal(left.ResponseBody, right.ResponseBody)
}

func cloneStoredResponseCompletion(completion StoredResponseCompletion) StoredResponseCompletion {
	completion.ResponseBody = append([]byte(nil), completion.ResponseBody...)
	return completion
}

type BeginResult struct {
	Outcome string
	Record  Record
}

type Store interface {
	Begin(ctx context.Context, record Record) (BeginResult, error)
	Complete(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error
}

type inProgressCompleter interface {
	CompleteInProgress(context.Context, string, string, string, int, []byte) error
}

type MemoryStore struct {
	mu      sync.Mutex
	records map[string]Record
	now     func() time.Time
}

func NewMemoryStore() *MemoryStore {
	return NewMemoryStoreWithClock(func() time.Time { return time.Now().UTC() })
}

func NewMemoryStoreWithClock(now func() time.Time) *MemoryStore {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &MemoryStore{records: map[string]Record{}, now: now}
}

func (s *MemoryStore) Begin(_ context.Context, record Record) (BeginResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.records == nil {
		s.records = map[string]Record{}
	}
	id := recordID(record.TenantID, record.Scope, record.Key)
	existing, ok := s.records[id]
	if ok && recordExpiredForBegin(existing, record, s.currentTime()) {
		delete(s.records, id)
		ok = false
	}
	if !ok {
		record.State = StateInProgress
		s.records[id] = record
		return BeginResult{Outcome: BeginStarted, Record: record}, nil
	}
	if existing.RequestHash != record.RequestHash {
		return BeginResult{Outcome: BeginKeyReuse, Record: existing}, nil
	}
	if existing.State == StateCompleted {
		return BeginResult{Outcome: BeginReplay, Record: existing}, nil
	}
	return BeginResult{Outcome: BeginInProgress, Record: existing}, nil
}

func (s *MemoryStore) currentTime() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func (s *MemoryStore) Complete(_ context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := recordID(tenantID, scope, key)
	record, ok := s.records[id]
	if !ok {
		return ErrRecordNotFound
	}
	record.State = StateCompleted
	record.ResponseStatus = status
	record.ResponseBody = append([]byte(nil), body...)
	s.records[id] = record
	return nil
}

func (s *MemoryStore) CompleteInProgress(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := recordID(tenantID, scope, key)
	record, ok := s.records[id]
	if !ok || record.State != StateInProgress {
		return ErrRecordNotFound
	}
	record.State = StateCompleted
	record.ResponseStatus = status
	record.ResponseBody = append([]byte(nil), body...)
	s.records[id] = record
	return nil
}

func recordID(tenantID string, scope string, key string) string {
	return tenantID + "\x00" + scope + "\x00" + key
}

func recordExpired(record Record, now time.Time) bool {
	return !record.ExpiresAt.IsZero() && !now.Before(record.ExpiresAt)
}

func recordExpiredForBegin(existing Record, incoming Record, now time.Time) bool {
	if !recordExpired(existing, now) {
		return false
	}
	if incoming.ExpiresAt.IsZero() {
		return true
	}
	return incoming.ExpiresAt.After(existing.ExpiresAt)
}
