package idempotency

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	StateInProgress     = "in_progress"
	StateCompleted      = "completed"
	StateFailedRetry    = "failed_retryable"
	StateFailedTerminal = "failed_terminal"

	BeginStarted        = "started"
	BeginReplay         = "replay"
	BeginTerminalReplay = "terminal_replay"
	BeginInProgress     = "in_progress"
	BeginKeyReuse       = "key_reuse"

	replayDigestVersion    = "v2-004.idempotency-replay.v1"
	maxProofReferenceBytes = 256
)

var ErrRecordNotFound = errors.New("idempotency record not found")
var ErrStoredResponseCompletionMismatch = errors.New("stored response completion mismatch")
var ErrWrongRequestHash = errors.New("wrong_request_hash")
var ErrRestartNotAllowed = errors.New("restart_not_allowed")
var ErrProofReferenceInvalid = errors.New("proof_reference_invalid")
var ErrTerminalStateProtected = errors.New("terminal_state_protected")
var ErrDurableReplayUnverified = errors.New("durable_replay_unverified")
var ErrTenantIdentityInvalid = errors.New("tenant_identity_invalid")
var ErrStaleAttempt = errors.New("stale_attempt")

type Record struct {
	TenantID        string
	Scope           string
	Key             string
	RequestHash     string
	ResponseStatus  int
	ResponseBody    []byte
	ExecutionDigest []byte
	ResourceType    string
	ResourceID      string
	State           string
	ActorType       string
	ActorID         string
	RequestID       string
	ExpiresAt       time.Time
	restarted       bool
}

type ResourceCompletion struct {
	TenantID     string
	Scope        string
	Key          string
	ResourceType string
	ResourceID   string
}

type StoredResponseCompletion struct {
	TenantID        string
	Scope           string
	Key             string
	RequestHash     string
	AttemptID       string
	ResponseStatus  int
	ResponseBody    []byte
	ExecutionDigest []byte
}

type RetryableFailure struct {
	RequestHash       string
	ExpectedAttemptID string
	SafeStatus        int
	SafeResponse      []byte
	ProofReference    string
}

type RetryCASResult struct {
	Won    bool
	Record Record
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
func ContextWithStoredResponseExecution(ctx context.Context, tenantID string, scope string, key string, requestHash ...string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	hash := ""
	attemptID := ""
	if len(requestHash) > 0 {
		hash = requestHash[0]
	}
	if len(requestHash) > 1 {
		attemptID = requestHash[1]
		ctx = ContextWithIdempotencyAttempt(ctx, attemptID)
	} else if existingAttemptID, ok := idempotencyAttemptFromContext(ctx); ok {
		attemptID = existingAttemptID
	}
	return context.WithValue(ctx, storedResponseExecutionContextKey{}, &storedResponseExecution{
		identity: StoredResponseCompletion{TenantID: tenantID, Scope: scope, Key: key, RequestHash: hash, AttemptID: attemptID},
	})
}

type idempotencyAttemptContextKey struct{}

func ContextWithIdempotencyAttempt(ctx context.Context, attemptID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, idempotencyAttemptContextKey{}, attemptID)
}

func idempotencyAttemptFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	attemptID, ok := ctx.Value(idempotencyAttemptContextKey{}).(string)
	return attemptID, ok && validAttemptID(attemptID)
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
	if completion.RequestHash != "" {
		digest, err := replayDigest(completion.TenantID, completion.Scope, completion.Key, completion.RequestHash, status, body)
		if err != nil {
			return StoredResponseCompletion{}, false
		}
		completion.ExecutionDigest = append([]byte(nil), digest[:]...)
	}
	return completion, true
}

func PrepareStoredResponseCompletion(ctx context.Context, completion StoredResponseCompletion) error {
	execution, ok := storedResponseExecutionFromContext(ctx)
	if !ok {
		return ErrStoredResponseCompletionMismatch
	}
	if completion.RequestHash == "" {
		completion.RequestHash = execution.identity.RequestHash
	}
	if completion.AttemptID == "" {
		completion.AttemptID = execution.identity.AttemptID
	}
	if !sameStoredResponseIdentity(execution.identity, completion) || !validReplayResponse(completion.ResponseStatus, completion.ResponseBody) {
		return ErrStoredResponseCompletionMismatch
	}
	if completion.RequestHash != "" {
		digest, err := replayDigest(completion.TenantID, completion.Scope, completion.Key, completion.RequestHash, completion.ResponseStatus, completion.ResponseBody)
		if err != nil || (len(completion.ExecutionDigest) > 0 && !bytes.Equal(completion.ExecutionDigest, digest[:])) {
			return ErrStoredResponseCompletionMismatch
		}
		completion.ExecutionDigest = append([]byte(nil), digest[:]...)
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
	return left.TenantID == right.TenantID && left.Scope == right.Scope && left.Key == right.Key &&
		left.RequestHash == right.RequestHash && left.AttemptID == right.AttemptID
}

func equalStoredResponseCompletion(left StoredResponseCompletion, right StoredResponseCompletion) bool {
	return sameStoredResponseIdentity(left, right) && left.ResponseStatus == right.ResponseStatus &&
		bytes.Equal(left.ResponseBody, right.ResponseBody) && bytes.Equal(left.ExecutionDigest, right.ExecutionDigest)
}

func cloneStoredResponseCompletion(completion StoredResponseCompletion) StoredResponseCompletion {
	completion.ResponseBody = append([]byte(nil), completion.ResponseBody...)
	completion.ExecutionDigest = append([]byte(nil), completion.ExecutionDigest...)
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

type RetryStore interface {
	Store
	MarkFailedRetryable(context.Context, string, string, string, RetryableFailure) (RetryCASResult, error)
	RestartFailedRetryable(context.Context, string, string, string, string) (RetryCASResult, error)
	CompleteInProgressCAS(context.Context, string, string, string, string, string, int, []byte) error
	LoadStoredReplay(context.Context, string, string, string, string) (Record, error)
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
	if !validIdentity(record.TenantID, record.Scope, record.Key) {
		return BeginResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(record.RequestHash) {
		return BeginResult{}, ErrWrongRequestHash
	}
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
		if !validAttemptID(record.RequestID) {
			var err error
			record.RequestID, err = newAttemptID()
			if err != nil {
				return BeginResult{}, err
			}
		}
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
	if existing.State == StateFailedTerminal {
		return BeginResult{Outcome: BeginTerminalReplay, Record: existing}, nil
	}
	return BeginResult{Outcome: BeginInProgress, Record: existing}, nil
}

func (s *MemoryStore) currentTime() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func (s *MemoryStore) Complete(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	id := recordID(tenantID, scope, key)
	record, ok := s.records[id]
	if !ok {
		return ErrRecordNotFound
	}
	attemptID, ok := idempotencyAttemptFromContext(ctx)
	if !ok {
		if record.restarted {
			return ErrStaleAttempt
		}
		attemptID = record.RequestID
	}
	return s.completeInProgressCASLocked(id, record.RequestHash, attemptID, status, body)
}

func (s *MemoryStore) CompleteInProgress(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	id := recordID(tenantID, scope, key)
	record, ok := s.records[id]
	if !ok {
		return ErrRecordNotFound
	}
	attemptID, ok := idempotencyAttemptFromContext(ctx)
	if !ok {
		if record.restarted {
			return ErrStaleAttempt
		}
		attemptID = record.RequestID
	}
	return s.completeInProgressCASLocked(id, record.RequestHash, attemptID, status, body)
}

func (s *MemoryStore) CompleteInProgressCAS(_ context.Context, tenantID string, scope string, key string, requestHash string, expectedAttemptID string, status int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	if !validRequestHash(requestHash) {
		return ErrWrongRequestHash
	}
	if !validAttemptID(expectedAttemptID) {
		return ErrStaleAttempt
	}
	return s.completeInProgressCASLocked(recordID(tenantID, scope, key), requestHash, expectedAttemptID, status, body)
}

func (s *MemoryStore) completeInProgressCASLocked(id string, requestHash string, expectedAttemptID string, status int, body []byte) error {
	record, ok := s.records[id]
	if !ok {
		return ErrRecordNotFound
	}
	if record.RequestHash != requestHash {
		return ErrWrongRequestHash
	}
	if record.RequestID != expectedAttemptID {
		return ErrStaleAttempt
	}
	if record.State != StateInProgress {
		return ErrTerminalStateProtected
	}
	if !validReplayResponse(status, body) {
		return ErrDurableReplayUnverified
	}
	record.State = StateCompleted
	record.ResponseStatus = status
	record.ResponseBody = append([]byte(nil), body...)
	record.ExecutionDigest = nil
	s.records[id] = record
	return nil
}

func (s *MemoryStore) MarkFailedRetryable(_ context.Context, tenantID string, scope string, key string, failure RetryableFailure) (RetryCASResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validIdentity(tenantID, scope, key) {
		return RetryCASResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(failure.RequestHash) {
		return RetryCASResult{}, ErrWrongRequestHash
	}
	if !validAttemptID(failure.ExpectedAttemptID) {
		return RetryCASResult{}, ErrStaleAttempt
	}
	if !validProofReference(failure.ProofReference, tenantID, scope, key, failure.RequestHash, failure.SafeResponse) {
		return RetryCASResult{}, ErrProofReferenceInvalid
	}
	if !validReplayResponse(failure.SafeStatus, failure.SafeResponse) {
		return RetryCASResult{}, ErrDurableReplayUnverified
	}
	id := recordID(tenantID, scope, key)
	record, ok := s.records[id]
	if !ok {
		return RetryCASResult{}, ErrRecordNotFound
	}
	if record.RequestHash != failure.RequestHash {
		return RetryCASResult{Record: cloneRecord(record)}, ErrWrongRequestHash
	}
	if record.RequestID != failure.ExpectedAttemptID {
		return RetryCASResult{Record: cloneRecord(record)}, ErrStaleAttempt
	}
	if record.State != StateInProgress {
		return RetryCASResult{Record: cloneRecord(record)}, ErrTerminalStateProtected
	}
	record.State = StateFailedRetry
	record.ResponseStatus = failure.SafeStatus
	record.ResponseBody = append([]byte(nil), failure.SafeResponse...)
	record.ExecutionDigest = nil
	s.records[id] = record
	return RetryCASResult{Won: true, Record: cloneRecord(record)}, nil
}

func (s *MemoryStore) RestartFailedRetryable(_ context.Context, tenantID string, scope string, key string, requestHash string) (RetryCASResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validIdentity(tenantID, scope, key) {
		return RetryCASResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(requestHash) {
		return RetryCASResult{}, ErrWrongRequestHash
	}
	id := recordID(tenantID, scope, key)
	record, ok := s.records[id]
	if !ok {
		return RetryCASResult{}, ErrRecordNotFound
	}
	if record.RequestHash != requestHash {
		return RetryCASResult{Record: cloneRecord(record)}, ErrWrongRequestHash
	}
	switch record.State {
	case StateFailedRetry:
		nextAttemptID, err := newDistinctAttemptID(record.RequestID)
		if err != nil {
			return RetryCASResult{}, err
		}
		record.State = StateInProgress
		record.RequestID = nextAttemptID
		record.restarted = true
		record.ResponseStatus = 0
		record.ResponseBody = nil
		record.ExecutionDigest = nil
		s.records[id] = record
		return RetryCASResult{Won: true, Record: cloneRecord(record)}, nil
	case StateInProgress:
		return RetryCASResult{Record: cloneRecord(record)}, nil
	default:
		return RetryCASResult{Record: cloneRecord(record)}, ErrRestartNotAllowed
	}
}

func (s *MemoryStore) LoadStoredReplay(_ context.Context, tenantID string, scope string, key string, requestHash string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validIdentity(tenantID, scope, key) {
		return Record{}, ErrTenantIdentityInvalid
	}
	record, ok := s.records[recordID(tenantID, scope, key)]
	if !ok {
		return Record{}, ErrRecordNotFound
	}
	if record.RequestHash != requestHash {
		return Record{}, ErrWrongRequestHash
	}
	if record.State != StateCompleted && record.State != StateFailedTerminal {
		return Record{}, ErrDurableReplayUnverified
	}
	if !validReplayResponse(record.ResponseStatus, record.ResponseBody) {
		return Record{}, ErrDurableReplayUnverified
	}
	digest, err := replayDigest(tenantID, scope, key, requestHash, record.ResponseStatus, record.ResponseBody)
	if err != nil {
		return Record{}, ErrDurableReplayUnverified
	}
	record.ExecutionDigest = append([]byte(nil), digest[:]...)
	return cloneRecord(record), nil
}

func replayDigest(tenant, scope, key, requestHash string, status int, body []byte) ([32]byte, error) {
	var digest [32]byte
	if !validIdentity(tenant, scope, key) || requestHash == "" || !validReplayResponse(status, body) {
		return digest, ErrDurableReplayUnverified
	}
	h := sha256.New()
	for _, value := range [][]byte{
		[]byte(replayDigestVersion),
		[]byte("idempotency-replay"),
		[]byte(tenant),
		[]byte(scope),
		[]byte(key),
		[]byte(requestHash),
		[]byte(strconv.Itoa(status)),
		body,
	} {
		writeLengthDelimited(h, value)
	}
	copy(digest[:], h.Sum(nil))
	return digest, nil
}

func writeLengthDelimited(writer io.Writer, value []byte) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = writer.Write(length[:])
	_, _ = writer.Write(value)
}

func validIdentity(values ...string) bool {
	for _, value := range values {
		if value == "" || value != strings.TrimSpace(value) || hasControl(value) {
			return false
		}
	}
	return true
}

func validProofReference(value string, tenantID string, scope string, key string, requestHash string, response []byte) bool {
	if value == "" || len(value) > maxProofReferenceBytes || value != strings.TrimSpace(value) || hasControl(value) {
		return false
	}
	for _, sensitive := range []string{tenantID, scope, key, requestHash, string(response)} {
		if sensitive != "" && strings.Contains(value, sensitive) {
			return false
		}
	}
	return true
}

func validRequestHash(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && !hasControl(value)
}

func validAttemptID(value string) bool {
	return value != "" && len(value) <= 256 && value == strings.TrimSpace(value) && !hasControl(value)
}

func hasControl(value string) bool {
	for _, char := range value {
		if char < 0x20 || char == 0x7f {
			return true
		}
	}
	return false
}

func validReplayResponse(status int, body []byte) bool {
	if status < 100 || status > 599 {
		return false
	}
	noBody := status >= 100 && status < 200 || status == 204 || status == 205 || status == 304
	if noBody {
		return len(body) == 0
	}
	return len(body) > 0
}

func newAttemptID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = value[6]&0x0f | 0x40
	value[8] = value[8]&0x3f | 0x80
	encoded := make([]byte, 36)
	hex.Encode(encoded[0:8], value[0:4])
	encoded[8] = '-'
	hex.Encode(encoded[9:13], value[4:6])
	encoded[13] = '-'
	hex.Encode(encoded[14:18], value[6:8])
	encoded[18] = '-'
	hex.Encode(encoded[19:23], value[8:10])
	encoded[23] = '-'
	hex.Encode(encoded[24:36], value[10:16])
	return string(encoded), nil
}

func newDistinctAttemptID(current string) (string, error) {
	for {
		next, err := newAttemptID()
		if err != nil || next != current {
			return next, err
		}
	}
}

func cloneRecord(record Record) Record {
	record.ResponseBody = append([]byte(nil), record.ResponseBody...)
	record.ExecutionDigest = append([]byte(nil), record.ExecutionDigest...)
	return record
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
