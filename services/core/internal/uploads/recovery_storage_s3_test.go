package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

func TestS3RecoveryAdapterRestoresFinalizedWithExactProviderVerification(t *testing.T) {
	body := []byte("sku,stock\none,4\n")
	digest := sha256.Sum256(body)
	checksum := base64.StdEncoding.EncodeToString(digest[:])
	scope := recoveryS3TestScope()
	referenceContext := storageReferenceContext{
		Scope: scope, UploadID: "44444444-4444-4444-8444-444444444444",
		Kind: KindStockSheet, Phase: storageReferenceFinalized,
	}
	client := &recoveryS3Client{
		recordingS3ObjectClient: recordingS3ObjectClient{
			headOutputs: []*s3.HeadObjectOutput{nil, recoveryRawHead(referenceContext, "version-new", int64(len(body)), MIMETextCSV, checksum)},
			headErrs:    []error{&smithy.GenericAPIError{Code: "NotFound"}, nil},
			putOutput: &s3.PutObjectOutput{
				VersionId: aws.String("version-new"), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
				SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
			},
			getOutput: recoveryRawGet(referenceContext, body, "version-new", MIMETextCSV, checksum),
		},
	}
	adapter, keyring := newRecoveryS3TestAdapter(t, client)

	sealed, err := adapter.RestoreFinalized(context.Background(), referenceContext, RecoveryObjectInput{
		Body: bytes.NewReader(body), Present: true, SizeBytes: int64(len(body)),
		SHA256: hex.EncodeToString(digest[:]), ContentType: MIMETextCSV,
	})
	if err != nil {
		t.Fatalf("restore finalized: %v", err)
	}
	reference, err := keyring.open(referenceContext, sealed)
	if err != nil {
		t.Fatalf("open restored reference: %v", err)
	}
	if reference.VersionID != "version-new" ||
		!strings.HasPrefix(reference.ObjectKey, "raw/recovery/") ||
		len(strings.TrimPrefix(reference.ObjectKey, "raw/recovery/")) != 64 {
		t.Fatalf("restored reference = %#v", reference)
	}
	if client.putInput == nil || aws.ToString(client.putInput.ChecksumSHA256) != checksum ||
		client.putInput.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		aws.ToString(client.putInput.SSEKMSKeyId) != "openbao/transit/zapna-uploads" {
		t.Fatalf("put input = %#v", client.putInput)
	}
	if len(client.headInputs) != 2 ||
		aws.ToString(client.headInputs[1].VersionId) != "version-new" ||
		client.getInput == nil || aws.ToString(client.getInput.VersionId) != "version-new" {
		t.Fatalf("provider verification head=%#v get=%#v", client.headInputs, client.getInput)
	}
}

func TestS3RecoveryAdapterResealsAbsentPendingWithoutProviderWrite(t *testing.T) {
	referenceContext := storageReferenceContext{
		Scope: recoveryS3TestScope(), UploadID: "44444444-4444-4444-8444-444444444444",
		Kind: KindStockSheet, Phase: storageReferencePending,
	}
	client := &recoveryS3Client{
		recordingS3ObjectClient: recordingS3ObjectClient{
			headErr: &smithy.GenericAPIError{Code: "NotFound"},
		},
	}
	adapter, keyring := newRecoveryS3TestAdapter(t, client)

	sealed, err := adapter.RestoreAbsentPending(context.Background(), referenceContext)
	if err != nil {
		t.Fatalf("restore absent pending: %v", err)
	}
	reference, err := keyring.open(referenceContext, sealed)
	if err != nil {
		t.Fatalf("open absent pending reference: %v", err)
	}
	if reference.VersionID != "" ||
		!strings.HasPrefix(reference.ObjectKey, "raw/recovery/") ||
		len(strings.TrimPrefix(reference.ObjectKey, "raw/recovery/")) != 64 {
		t.Fatalf("absent pending reference = %#v", reference)
	}
	if len(client.headInputs) != 1 || client.putInput != nil || client.deleteInput != nil {
		t.Fatalf("absent pending touched provider bytes: head=%d put=%#v delete=%#v",
			len(client.headInputs), client.putInput, client.deleteInput)
	}
}

func TestS3RecoveryAdapterDeletesCapturedVersionWhenVerificationFails(t *testing.T) {
	body := []byte("sku,stock\none,4\n")
	digest := sha256.Sum256(body)
	referenceContext := storageReferenceContext{
		Scope: recoveryS3TestScope(), UploadID: "44444444-4444-4444-8444-444444444444",
		Kind: KindStockSheet, Phase: storageReferenceFinalized,
	}
	client := &recoveryS3Client{
		recordingS3ObjectClient: recordingS3ObjectClient{
			headOutputs: []*s3.HeadObjectOutput{nil, {
				VersionId: aws.String("version-new"), ContentLength: aws.Int64(int64(len(body))),
				ContentType: aws.String(MIMETextCSV), ChecksumSHA256: aws.String(base64.StdEncoding.EncodeToString(digest[:])),
				ServerSideEncryption: types.ServerSideEncryptionAwsKms,
				SSEKMSKeyId:          aws.String("wrong-kms-authority"),
				Metadata:             recoveryRawMetadata(referenceContext),
			}},
			headErrs: []error{&smithy.GenericAPIError{Code: "NotFound"}, nil},
			putOutput: &s3.PutObjectOutput{
				VersionId: aws.String("version-new"), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
				SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
			},
			deleteOutput: &s3.DeleteObjectOutput{},
		},
	}
	adapter, _ := newRecoveryS3TestAdapter(t, client)

	if _, err := adapter.RestoreFinalized(context.Background(), referenceContext, RecoveryObjectInput{
		Body: bytes.NewReader(body), Present: true, SizeBytes: int64(len(body)),
		SHA256: hex.EncodeToString(digest[:]), ContentType: MIMETextCSV,
	}); err == nil {
		t.Fatal("restore succeeded without exact KMS verification")
	}
	if client.deleteInput == nil || aws.ToString(client.deleteInput.VersionId) != "version-new" ||
		aws.ToString(client.deleteInput.Key) == "" {
		t.Fatalf("cleanup input = %#v", client.deleteInput)
	}
}

func TestS3RecoveryAdapterNeverDiscardsReusedProviderVersion(t *testing.T) {
	body := []byte("sku,stock\none,4\n")
	digest := sha256.Sum256(body)
	checksum := base64.StdEncoding.EncodeToString(digest[:])
	referenceContext := storageReferenceContext{
		Scope: recoveryS3TestScope(), UploadID: "44444444-4444-4444-8444-444444444444",
		Kind: KindStockSheet, Phase: storageReferenceFinalized,
	}
	client := &recoveryS3Client{
		recordingS3ObjectClient: recordingS3ObjectClient{
			headOutput:   recoveryRawHead(referenceContext, "version-existing", int64(len(body)), MIMETextCSV, checksum),
			getOutput:    recoveryRawGet(referenceContext, body, "version-existing", MIMETextCSV, checksum),
			deleteOutput: &s3.DeleteObjectOutput{},
		},
	}
	adapter, _ := newRecoveryS3TestAdapter(t, client)
	sealed, err := adapter.RestoreFinalized(context.Background(), referenceContext, RecoveryObjectInput{
		Body: bytes.NewReader(body), Present: true, SizeBytes: int64(len(body)),
		SHA256: hex.EncodeToString(digest[:]), ContentType: MIMETextCSV,
	})
	if err != nil {
		t.Fatalf("reuse finalized: %v", err)
	}
	if err := adapter.DiscardRestored(context.Background(), sealed); err == nil {
		t.Fatal("discard accepted a provider version not created by this invocation")
	}
	if client.deleteInput != nil {
		t.Fatalf("reused provider version was deleted: %#v", client.deleteInput)
	}
}

func TestS3RecoveryAdapterRestoresAndDiscardsProcessedVariantVersion(t *testing.T) {
	body := []byte("synthetic-png")
	digest := sha256.Sum256(body)
	sha := hex.EncodeToString(digest[:])
	checksum := base64.StdEncoding.EncodeToString(digest[:])
	scope := recoveryS3TestScope()
	uploadID := "44444444-4444-4444-8444-444444444444"
	objectKey, err := processedVariantObjectKey("variants", storageReferenceContext{
		Scope: scope, UploadID: uploadID, Kind: KindProductImage, Phase: storageReferenceFinalized,
	}, processedVariantWrite{Name: VariantThumbnail, SHA256: sha})
	if err != nil {
		t.Fatalf("variant object key: %v", err)
	}
	opaque := processedVariantOpaqueReference(objectKey)
	referenceContext := variantStorageReferenceContext{
		Scope: scope, UploadID: uploadID, VariantName: VariantThumbnail,
		SHA256: sha, PublicRef: "/" + objectKey, OpaqueRef: opaque,
	}
	metadata := map[string]string{
		"kind": string(KindProductImage), "variant": string(VariantThumbnail), "content-sha256": sha,
	}
	client := &recoveryS3Client{
		recordingS3ObjectClient: recordingS3ObjectClient{
			headOutputs: []*s3.HeadObjectOutput{nil, {
				VersionId: aws.String("variant-version"), ContentLength: aws.Int64(int64(len(body))),
				ContentType: aws.String(MIMEImagePNG), ChecksumSHA256: aws.String(checksum),
				ServerSideEncryption: types.ServerSideEncryptionAwsKms,
				SSEKMSKeyId:          aws.String("openbao/transit/zapna-uploads"),
				Metadata:             metadata,
			}},
			headErrs: []error{&smithy.GenericAPIError{Code: "NotFound"}, nil},
			putOutput: &s3.PutObjectOutput{
				VersionId: aws.String("variant-version"), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
				SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
			},
			getOutput: &s3.GetObjectOutput{
				Body: io.NopCloser(bytes.NewReader(body)), VersionId: aws.String("variant-version"),
				ContentLength: aws.Int64(int64(len(body))), ContentType: aws.String(MIMEImagePNG),
				ChecksumSHA256: aws.String(checksum), ETag: aws.String(`"strong-etag"`),
				ServerSideEncryption: types.ServerSideEncryptionAwsKms,
				SSEKMSKeyId:          aws.String("openbao/transit/zapna-uploads"),
				Metadata:             metadata,
			},
			deleteOutput: &s3.DeleteObjectOutput{},
		},
	}
	adapter, _ := newRecoveryS3TestAdapter(t, client)

	sealed, err := adapter.RestoreProcessedVariant(context.Background(), referenceContext, RecoveryObjectInput{
		Body: bytes.NewReader(body), Present: true, SizeBytes: int64(len(body)),
		SHA256: sha, ContentType: MIMEImagePNG,
	})
	if err != nil {
		t.Fatalf("restore variant: %v", err)
	}
	if err := adapter.DiscardRestored(context.Background(), sealed); err != nil {
		t.Fatalf("discard restored variant: %v", err)
	}
	if client.deleteInput == nil ||
		aws.ToString(client.deleteInput.Key) != objectKey ||
		aws.ToString(client.deleteInput.VersionId) != "variant-version" {
		t.Fatalf("discard input = %#v", client.deleteInput)
	}
	if err := adapter.DiscardRestored(context.Background(), sealed); err == nil {
		t.Fatal("discard accepted an already removed recovery handle")
	}
}

func TestS3RecoveryAdapterObservesAndOpensExactPendingVersion(t *testing.T) {
	body := []byte("sku,stock\none,4\n")
	digest := sha256.Sum256(body)
	checksum := base64.StdEncoding.EncodeToString(digest[:])
	referenceContext := storageReferenceContext{
		Scope: recoveryS3TestScope(), UploadID: "44444444-4444-4444-8444-444444444444",
		Kind: KindStockSheet, Phase: storageReferencePending,
	}
	client := &recoveryS3Client{
		recordingS3ObjectClient: recordingS3ObjectClient{
			headOutput: recoveryRawHead(referenceContext, "version-source", int64(len(body)), MIMETextCSV, checksum),
			getOutput:  recoveryRawGet(referenceContext, body, "version-source", MIMETextCSV, checksum),
		},
	}
	adapter, keyring := newRecoveryS3TestAdapter(t, client)
	sealed, err := keyring.seal(referenceContext, storageReference{
		Provider: "s3", Bucket: "zapna-private-uploads", ObjectKey: "raw/source-object",
	})
	if err != nil {
		t.Fatalf("seal pending: %v", err)
	}

	observation, err := adapter.ObservePending(context.Background(), referenceContext, sealed, MaxStockSheetBytes)
	if err != nil {
		t.Fatalf("observe pending: %v", err)
	}
	if !observation.Present || observation.VersionID != "version-source" ||
		observation.ContentType != MIMETextCSV || observation.SizeBytes != int64(len(body)) ||
		observation.SHA256 != hex.EncodeToString(digest[:]) {
		t.Fatalf("pending observation = %#v", observation)
	}
	opened, err := adapter.OpenPendingExact(
		context.Background(), referenceContext, sealed, "version-source", MaxStockSheetBytes,
	)
	if err != nil {
		t.Fatalf("open pending: %v", err)
	}
	defer opened.Close()
	got, err := io.ReadAll(opened)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("opened body = %q, err=%v", got, err)
	}
	if client.getInput == nil || aws.ToString(client.getInput.VersionId) != "version-source" {
		t.Fatalf("get input = %#v", client.getInput)
	}
}

func TestS3RecoveryAdapterRequiresAnEmptyOrCompatibleVersionedTarget(t *testing.T) {
	client := &recoveryS3Client{
		listOutputs: []*s3.ListObjectVersionsOutput{
			{}, {},
			{Versions: []types.ObjectVersion{{
				Key: aws.String("raw/recovery/" + strings.Repeat("a", 64)), VersionId: aws.String("version-one"),
				IsLatest: aws.Bool(true),
			}}},
		},
	}
	adapter, _ := newRecoveryS3TestAdapter(t, client)
	if err := adapter.ValidateRecoveryTarget(context.Background(), recoveryS3TestScope(), true); err != nil {
		t.Fatalf("empty target rejected: %v", err)
	}
	if err := adapter.ValidateRecoveryTarget(context.Background(), recoveryS3TestScope(), true); err == nil {
		t.Fatal("non-empty target accepted as empty")
	}
}

func recoveryRawHead(
	referenceContext storageReferenceContext,
	version string,
	size int64,
	contentType string,
	checksum string,
) *s3.HeadObjectOutput {
	return &s3.HeadObjectOutput{
		VersionId: aws.String(version), ContentLength: aws.Int64(size),
		ContentType: aws.String(contentType), ChecksumSHA256: aws.String(checksum),
		ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId:          aws.String("openbao/transit/zapna-uploads"),
		Metadata:             recoveryRawMetadata(referenceContext),
	}
}

func recoveryRawGet(
	referenceContext storageReferenceContext,
	body []byte,
	version string,
	contentType string,
	checksum string,
) *s3.GetObjectOutput {
	return &s3.GetObjectOutput{
		Body: io.NopCloser(bytes.NewReader(body)), VersionId: aws.String(version),
		ContentLength: aws.Int64(int64(len(body))), ContentType: aws.String(contentType),
		ChecksumSHA256: aws.String(checksum), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"), Metadata: recoveryRawMetadata(referenceContext),
	}
}

func recoveryRawMetadata(referenceContext storageReferenceContext) map[string]string {
	return map[string]string{
		"tenant-id": referenceContext.Scope.TenantID,
		"store-id":  referenceContext.Scope.StoreID,
		"outlet-id": referenceContext.Scope.OutletID,
		"upload-id": referenceContext.UploadID,
		"kind":      string(referenceContext.Kind),
	}
}

func recoveryS3TestScope() Scope {
	return Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
}

func newRecoveryS3TestAdapter(t *testing.T, client *recoveryS3Client) (*S3RecoveryAdapter, *storageReferenceKeyring) {
	t.Helper()
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x41}, 32)},
	)
	storage, err := newS3Storage(
		S3StorageConfig{
			Region: "ap-south-1", Bucket: "zapna-private-uploads",
			KMSKeyID: "openbao/transit/zapna-uploads", RawPrefix: "raw", VariantPrefix: "variants",
			TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
		},
		client, &recordingPostPresigner{}, keyring,
		bytes.NewReader(bytes.Repeat([]byte{0x52}, 64)), time.Now,
	)
	if err != nil {
		t.Fatalf("new S3 storage: %v", err)
	}
	adapter, err := newS3RecoveryAdapter(storage)
	if err != nil {
		t.Fatalf("new recovery adapter: %v", err)
	}
	return adapter, keyring
}

type recoveryS3Client struct {
	recordingS3ObjectClient
	listInputs  []*s3.ListObjectVersionsInput
	listOutputs []*s3.ListObjectVersionsOutput
	listErrs    []error
}

func (client *recoveryS3Client) ListObjectVersions(
	_ context.Context,
	input *s3.ListObjectVersionsInput,
	_ ...func(*s3.Options),
) (*s3.ListObjectVersionsOutput, error) {
	client.listInputs = append(client.listInputs, input)
	index := len(client.listInputs) - 1
	var output *s3.ListObjectVersionsOutput
	var err error
	if index < len(client.listOutputs) {
		output = client.listOutputs[index]
	}
	if index < len(client.listErrs) {
		err = client.listErrs[index]
	}
	return output, err
}
