package uploads

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func TestS3StorageCreatesOpaquePendingReferenceAndPolicyBoundPostTarget(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x41}, 32)},
	)
	presigner := &recordingPostPresigner{
		result: &s3.PresignedPostRequest{
			URL:    "https://uploads.example.test/",
			Values: map[string]string{"policy": "opaque-policy", "x-amz-signature": "opaque-signature"},
		},
	}
	now := time.Date(2026, 7, 12, 5, 0, 0, 0, time.UTC)
	storage, err := newS3Storage(
		S3StorageConfig{
			Region:        "ap-south-1",
			Bucket:        "zapna-private-uploads",
			KMSKeyID:      "arn:aws:kms:ap-south-1:111122223333:key/example",
			RawPrefix:     "raw",
			VariantPrefix: "variants",
			TransferTTL:   10 * time.Minute,
			Environment:   "test",
		},
		nil,
		presigner,
		keyring,
		bytes.NewReader(bytes.Repeat([]byte{0x52}, 32)),
		func() time.Time { return now },
	)
	if err != nil {
		t.Fatalf("new S3 storage: %v", err)
	}
	refContext := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindStockSheet,
		Phase:    storageReferencePending,
	}
	sealed, err := storage.CreatePendingReference(context.Background(), refContext)
	if err != nil {
		t.Fatalf("create pending reference: %v", err)
	}
	reference, err := keyring.open(refContext, sealed)
	if err != nil {
		t.Fatalf("open pending reference: %v", err)
	}
	if reference.Bucket != "zapna-private-uploads" || !strings.HasPrefix(reference.ObjectKey, "raw/") {
		t.Fatalf("pending reference = %#v", reference)
	}
	for _, forbidden := range []string{refContext.Scope.TenantID, refContext.Scope.StoreID, refContext.Scope.OutletID, refContext.UploadID} {
		if strings.Contains(reference.ObjectKey, forbidden) {
			t.Fatalf("object key leaked scoped identifier %q: %q", forbidden, reference.ObjectKey)
		}
	}

	target, err := storage.SignTransferTarget(context.Background(), refContext, sealed, uploadTransferConstraints{
		ContentType: "text/csv",
		SizeBytes:   1024,
		SHA256:      strings.Repeat("ab", 32),
	})
	if err != nil {
		t.Fatalf("sign transfer target: %v", err)
	}
	if target.URL != presigner.result.URL || !target.ExpiresAt.Equal(now.Add(10*time.Minute)) {
		t.Fatalf("signed target = %#v", target)
	}
	if target.Fields["policy"] != "opaque-policy" || target.Fields["x-amz-signature"] != "opaque-signature" {
		t.Fatalf("signed fields = %#v", target.Fields)
	}
	input := presigner.input
	if input == nil || input.Bucket == nil || *input.Bucket != reference.Bucket || input.Key == nil || *input.Key != reference.ObjectKey {
		t.Fatalf("presign input = %#v", input)
	}
	if input.ContentType == nil || *input.ContentType != "text/csv" || input.ContentLength == nil || *input.ContentLength != 1024 {
		t.Fatalf("presign content constraints = %#v", input)
	}
	if input.ChecksumSHA256 == nil || *input.ChecksumSHA256 != "q6urq6urq6urq6urq6urq6urq6urq6urq6urq6urq6s=" {
		t.Fatalf("presign checksum = %#v", input.ChecksumSHA256)
	}
	if input.SSEKMSKeyId == nil || *input.SSEKMSKeyId != storage.config.KMSKeyID || string(input.ServerSideEncryption) != "aws:kms" {
		t.Fatalf("presign encryption = %#v", input)
	}
	if input.Metadata["upload-id"] != refContext.UploadID || input.Metadata["tenant-id"] != refContext.Scope.TenantID {
		t.Fatalf("presign metadata = %#v", input.Metadata)
	}
	if presigner.options.Expires != 10*time.Minute {
		t.Fatalf("presign expiry = %s", presigner.options.Expires)
	}
	if !containsPostCondition(presigner.options.Conditions, []any{"content-length-range", int64(1024), int64(1024)}) {
		t.Fatalf("presign conditions = %#v", presigner.options.Conditions)
	}

	target.Fields["policy"] = "mutated"
	if presigner.result.Values["policy"] != "opaque-policy" {
		t.Fatal("signed target fields alias provider result")
	}
}

func TestS3StorageRejectsUnsafeProductionEndpointConfiguration(t *testing.T) {
	base := S3StorageConfig{
		Region:        "ap-south-1",
		Bucket:        "zapna-private-uploads",
		KMSKeyID:      "kms-key",
		RawPrefix:     "raw",
		VariantPrefix: "variants",
		TransferTTL:   10 * time.Minute,
		Environment:   "production",
	}
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x61}, 32)},
	)
	for name, mutate := range map[string]func(*S3StorageConfig){
		"custom endpoint": func(config *S3StorageConfig) { config.Endpoint = "https://s3-proxy.example.test" },
		"path style":      func(config *S3StorageConfig) { config.UsePathStyle = true },
		"wrong ttl":       func(config *S3StorageConfig) { config.TransferTTL = 11 * time.Minute },
	} {
		t.Run(name, func(t *testing.T) {
			config := base
			mutate(&config)
			if _, err := newS3Storage(config, nil, &recordingPostPresigner{}, keyring, bytes.NewReader(make([]byte, 32)), time.Now); err == nil {
				t.Fatal("unsafe S3 configuration was accepted")
			}
		})
	}
}

func TestS3StorageInspectsResealsOpensAndDeletesOnePinnedVersion(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x71}, 32)},
	)
	pendingContext := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindProductImage,
		Phase:    storageReferencePending,
	}
	client := &recordingS3ObjectClient{
		headOutput: &s3.HeadObjectOutput{
			ContentLength:        int64Pointer(6),
			ContentType:          stringPointer("image/png"),
			ChecksumSHA256:       stringPointer(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x42}, 32))),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms,
			SSEKMSKeyId:          stringPointer("kms-key"),
			VersionId:            stringPointer("version-1"),
			Metadata: map[string]string{
				"tenant-id": pendingContext.Scope.TenantID,
				"store-id":  pendingContext.Scope.StoreID,
				"outlet-id": pendingContext.Scope.OutletID,
				"upload-id": pendingContext.UploadID,
				"kind":      string(pendingContext.Kind),
			},
		},
		getOutput:    &s3.GetObjectOutput{Body: io.NopCloser(strings.NewReader("abcdef"))},
		deleteOutput: &s3.DeleteObjectOutput{},
	}
	storage, err := newS3Storage(
		S3StorageConfig{
			Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key",
			RawPrefix: "raw", VariantPrefix: "variants", TransferTTL: 10 * time.Minute,
			Environment: "test",
		},
		client,
		&recordingPostPresigner{result: &s3.PresignedPostRequest{URL: "https://example.test", Values: map[string]string{"policy": "opaque"}}},
		keyring,
		bytes.NewReader(bytes.Repeat([]byte{0x72}, 64)),
		time.Now,
	)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := storage.CreatePendingReference(context.Background(), pendingContext)
	if err != nil {
		t.Fatal(err)
	}
	inspection, err := storage.InspectPending(context.Background(), pendingContext, pending)
	if err != nil {
		t.Fatalf("inspect pending: %v", err)
	}
	if inspection.VersionID != "version-1" || inspection.ContentLength != 6 || inspection.DeclaredContentType != "image/png" {
		t.Fatalf("inspection = %#v", inspection)
	}
	if inspection.DeclaredMetadata["upload-id"] != pendingContext.UploadID {
		t.Fatalf("inspection metadata = %#v", inspection.DeclaredMetadata)
	}
	if client.headInput == nil || client.headInput.ChecksumMode != types.ChecksumModeEnabled || client.headInput.VersionId != nil {
		t.Fatalf("head input = %#v", client.headInput)
	}

	finalizedContext := pendingContext
	finalizedContext.Phase = storageReferenceFinalized
	finalized, err := storage.SealFinalizedReference(pendingContext, finalizedContext, pending, inspection.VersionID)
	if err != nil {
		t.Fatalf("seal finalized: %v", err)
	}
	reader, err := storage.OpenFinalized(context.Background(), finalizedContext, finalized, 4)
	if err != nil {
		t.Fatalf("open finalized: %v", err)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if string(body) != "abcde" {
		t.Fatalf("bounded body = %q, want limit plus one byte", body)
	}
	if client.getInput == nil || client.getInput.VersionId == nil || *client.getInput.VersionId != "version-1" || client.getInput.ChecksumMode != types.ChecksumModeEnabled {
		t.Fatalf("get input = %#v", client.getInput)
	}

	if err := storage.DeleteFinalized(context.Background(), finalizedContext, finalized); err != nil {
		t.Fatalf("delete finalized: %v", err)
	}
	if client.deleteInput == nil || client.deleteInput.VersionId == nil || *client.deleteInput.VersionId != "version-1" {
		t.Fatalf("delete input = %#v", client.deleteInput)
	}
}

type recordingPostPresigner struct {
	input   *s3.PutObjectInput
	options s3.PresignPostOptions
	result  *s3.PresignedPostRequest
	err     error
}

type recordingS3ObjectClient struct {
	headInput    *s3.HeadObjectInput
	headOutput   *s3.HeadObjectOutput
	headErr      error
	getInput     *s3.GetObjectInput
	getOutput    *s3.GetObjectOutput
	getErr       error
	deleteInput  *s3.DeleteObjectInput
	deleteOutput *s3.DeleteObjectOutput
	deleteErr    error
}

func (client *recordingS3ObjectClient) HeadObject(_ context.Context, input *s3.HeadObjectInput, _ ...func(*s3.Options)) (*s3.HeadObjectOutput, error) {
	client.headInput = input
	return client.headOutput, client.headErr
}

func (client *recordingS3ObjectClient) GetObject(_ context.Context, input *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	client.getInput = input
	return client.getOutput, client.getErr
}

func (client *recordingS3ObjectClient) DeleteObject(_ context.Context, input *s3.DeleteObjectInput, _ ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	client.deleteInput = input
	return client.deleteOutput, client.deleteErr
}

func (presigner *recordingPostPresigner) PresignPostObject(_ context.Context, input *s3.PutObjectInput, optionFunctions ...func(*s3.PresignPostOptions)) (*s3.PresignedPostRequest, error) {
	presigner.input = input
	for _, option := range optionFunctions {
		option(&presigner.options)
	}
	return presigner.result, presigner.err
}

func containsPostCondition(conditions []any, expected []any) bool {
	for _, condition := range conditions {
		candidate, ok := condition.([]any)
		if !ok || len(candidate) != len(expected) {
			continue
		}
		matches := true
		for index := range candidate {
			if candidate[index] != expected[index] {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}
	return false
}

func stringPointer(value string) *string { return &value }
func int64Pointer(value int64) *int64    { return &value }
