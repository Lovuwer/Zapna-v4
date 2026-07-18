package uploads

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func TestS3StorageProcessedVariantReadUsesAuthenticatedExactVersion(t *testing.T) {
	body := &trackingReadCloser{Reader: strings.NewReader("png")}
	storage, client, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, validProcessedVariantGetOutput(referenceContextDigest, body), nil)

	object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, 3)
	if err != nil {
		t.Fatalf("OpenProcessedVariant: %v", err)
	}
	if object.ContentType != MIMEImagePNG || object.ContentLength != 3 || object.SHA256 != referenceContext.SHA256 || object.ETag != `"variant-etag"` || object.Body == nil {
		t.Fatalf("processed variant object = %#v", object)
	}
	if client.getInput == nil || aws.ToString(client.getInput.Bucket) != "private" ||
		aws.ToString(client.getInput.Key) != "variants/staging/"+referenceContext.OpaqueRef ||
		aws.ToString(client.getInput.VersionId) != "variant-version" ||
		client.getInput.ChecksumMode != types.ChecksumModeEnabled {
		t.Fatalf("GetObject input = %#v", client.getInput)
	}
	content, err := io.ReadAll(object.Body)
	if err != nil || string(content) != "png" {
		t.Fatalf("read processed variant = %q, %v", content, err)
	}
	if err := object.Body.Close(); err != nil || !body.closed {
		t.Fatalf("close processed variant = %v, closed=%v", err, body.closed)
	}
}

func TestS3StorageProcessedVariantReadRejectsProviderDriftAndClosesBody(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*s3.GetObjectOutput)
	}{
		{name: "missing version", mutate: func(output *s3.GetObjectOutput) { output.VersionId = nil }},
		{name: "different version", mutate: func(output *s3.GetObjectOutput) { output.VersionId = aws.String("different-version") }},
		{name: "reserved null version", mutate: func(output *s3.GetObjectOutput) { output.VersionId = aws.String("null") }},
		{name: "missing metadata", mutate: func(output *s3.GetObjectOutput) { output.Metadata = nil }},
		{name: "content hash metadata drift", mutate: func(output *s3.GetObjectOutput) { output.Metadata["content-sha256"] = strings.Repeat("cd", 32) }},
		{name: "kind metadata drift", mutate: func(output *s3.GetObjectOutput) { output.Metadata["kind"] = string(KindStockSheet) }},
		{name: "variant metadata drift", mutate: func(output *s3.GetObjectOutput) { output.Metadata["variant"] = string(VariantDetail) }},
		{name: "unexpected metadata", mutate: func(output *s3.GetObjectOutput) { output.Metadata["provider-added"] = "value" }},
		{name: "missing content type", mutate: func(output *s3.GetObjectOutput) { output.ContentType = nil }},
		{name: "unsafe content type", mutate: func(output *s3.GetObjectOutput) { output.ContentType = aws.String(MIMEImageWebP) }},
		{name: "missing content length", mutate: func(output *s3.GetObjectOutput) { output.ContentLength = nil }},
		{name: "empty content", mutate: func(output *s3.GetObjectOutput) { output.ContentLength = aws.Int64(0) }},
		{name: "caller maximum exceeded", mutate: func(output *s3.GetObjectOutput) { output.ContentLength = aws.Int64(4) }},
		{name: "product image maximum exceeded", mutate: func(output *s3.GetObjectOutput) { output.ContentLength = aws.Int64(MaxProductImageBytes + 1) }},
		{name: "missing checksum", mutate: func(output *s3.GetObjectOutput) { output.ChecksumSHA256 = nil }},
		{name: "malformed checksum", mutate: func(output *s3.GetObjectOutput) { output.ChecksumSHA256 = aws.String("not-base64") }},
		{name: "checksum drift", mutate: func(output *s3.GetObjectOutput) {
			output.ChecksumSHA256 = aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xcd}, 32)))
		}},
		{name: "wrong encryption", mutate: func(output *s3.GetObjectOutput) { output.ServerSideEncryption = types.ServerSideEncryptionAes256 }},
		{name: "missing KMS authority", mutate: func(output *s3.GetObjectOutput) { output.SSEKMSKeyId = nil }},
		{name: "different KMS authority", mutate: func(output *s3.GetObjectOutput) { output.SSEKMSKeyId = aws.String("openbao/transit/other") }},
		{name: "missing ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = nil }},
		{name: "empty ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("") }},
		{name: "unquoted ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("variant-etag") }},
		{name: "weak ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`W/"variant-etag"`) }},
		{name: "empty quoted ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`""`) }},
		{name: "unterminated ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`"variant-etag`) }},
		{name: "trailing ETag data", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`"variant-etag"junk`) }},
		{name: "embedded quote", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`"variant"etag"`) }},
		{name: "carriage return", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("\"variant\retag\"") }},
		{name: "line feed", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("\"variant\netag\"") }},
		{name: "tab", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("\"variant\tetag\"") }},
		{name: "space", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`"variant etag"`) }},
		{name: "nul", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("\"variant\x00etag\"") }},
		{name: "unit separator", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("\"variant\x1fetag\"") }},
		{name: "delete control", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String("\"variant\x7fetag\"") }},
		{name: "non-ASCII", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`"variant-étag"`) }},
		{name: "noncanonical ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(" \"variant-etag\" ") }},
		{name: "oversized ETag", mutate: func(output *s3.GetObjectOutput) { output.ETag = aws.String(`"` + strings.Repeat("e", 1023) + `"`) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := &trackingReadCloser{Reader: strings.NewReader("png")}
			output := validProcessedVariantGetOutput(referenceContextDigest, body)
			test.mutate(output)
			storage, _, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, output, nil)

			object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, 3)
			if err == nil || object.Body != nil {
				t.Fatalf("OpenProcessedVariant object=%#v error=%v", object, err)
			}
			if !body.closed {
				t.Fatal("rejected provider response body was not closed")
			}
			if strings.Contains(err.Error(), "openbao") || strings.Contains(err.Error(), "variant-version") || strings.Contains(err.Error(), referenceContext.OpaqueRef) {
				t.Fatalf("storage error disclosed provider authority: %v", err)
			}
		})
	}
}

func TestS3StorageProcessedVariantReadPreservesStrongProviderETag(t *testing.T) {
	body := &trackingReadCloser{Reader: strings.NewReader("png")}
	output := validProcessedVariantGetOutput(referenceContextDigest, body)
	output.ETag = aws.String(`"0123456789abcdef-2"`)
	storage, _, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, output, nil)

	object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, 3)
	if err != nil {
		t.Fatalf("OpenProcessedVariant: %v", err)
	}
	if object.ETag != `"0123456789abcdef-2"` {
		t.Fatalf("processed variant ETag = %q", object.ETag)
	}
	if err := object.Body.Close(); err != nil || !body.closed {
		t.Fatalf("close processed variant = %v, closed=%v", err, body.closed)
	}
}

func TestOpenProcessedVariantRejectsUntrustedInputsBeforeProvider(t *testing.T) {
	tests := []struct {
		name          string
		maximumBytes  int64
		mutateContext func(*variantStorageReferenceContext)
		mutateSealed  func([]byte)
	}{
		{name: "zero maximum", maximumBytes: 0},
		{name: "negative maximum", maximumBytes: -1},
		{name: "unbounded maximum", maximumBytes: MaxProductImageBytes + 1},
		{name: "cross-context envelope", maximumBytes: 3, mutateContext: func(value *variantStorageReferenceContext) { value.UploadID = "55555555-5555-4555-8555-555555555555" }},
		{name: "tampered envelope", maximumBytes: 3, mutateSealed: func(value []byte) { value[len(value)-1] ^= 0x01 }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage, client, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, validProcessedVariantGetOutput(referenceContextDigest, &trackingReadCloser{Reader: strings.NewReader("png")}), nil)
			if test.mutateContext != nil {
				test.mutateContext(&referenceContext)
			}
			if test.mutateSealed != nil {
				test.mutateSealed(sealed)
			}

			object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, test.maximumBytes)
			if err == nil || object.Body != nil {
				t.Fatalf("OpenProcessedVariant object=%#v error=%v", object, err)
			}
			if client.getInput != nil {
				t.Fatalf("untrusted input reached provider: %#v", client.getInput)
			}
		})
	}
}

func TestS3StorageProcessedVariantReadRejectsProviderErrorsAndNilBodies(t *testing.T) {
	t.Run("provider error", func(t *testing.T) {
		body := &trackingReadCloser{Reader: strings.NewReader("png")}
		storage, _, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, validProcessedVariantGetOutput(referenceContextDigest, body), errors.New("provider endpoint and bucket secret"))

		object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, 3)
		if err == nil || object.Body != nil || strings.Contains(err.Error(), "endpoint") || strings.Contains(err.Error(), "bucket") {
			t.Fatalf("OpenProcessedVariant object=%#v error=%v", object, err)
		}
		if !body.closed {
			t.Fatal("provider-error response body was not closed")
		}
	})

	t.Run("nil body", func(t *testing.T) {
		storage, _, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, validProcessedVariantGetOutput(referenceContextDigest, nil), nil)
		object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, 3)
		if err == nil || object.Body != nil {
			t.Fatalf("OpenProcessedVariant object=%#v error=%v", object, err)
		}
	})
}

func TestS3StorageProcessedVariantReadBoundsUnexpectedBodyGrowth(t *testing.T) {
	body := &trackingReadCloser{Reader: strings.NewReader("png-extra")}
	storage, _, referenceContext, sealed := newS3ProcessedVariantReadTestStorage(t, validProcessedVariantGetOutput(referenceContextDigest, body), nil)

	object, err := storage.OpenProcessedVariant(context.Background(), referenceContext, sealed, 3)
	if err != nil {
		t.Fatalf("OpenProcessedVariant: %v", err)
	}
	content, err := io.ReadAll(object.Body)
	if err != nil {
		t.Fatalf("read bounded body: %v", err)
	}
	if len(content) != 4 || int64(len(content)) <= object.ContentLength {
		t.Fatalf("bounded read length = %d, declared=%d", len(content), object.ContentLength)
	}
	if err := object.Body.Close(); err != nil || !body.closed {
		t.Fatalf("close bounded body = %v, closed=%v", err, body.closed)
	}
}

const referenceContextDigest = "abababababababababababababababababababababababababababababababab"

func newS3ProcessedVariantReadTestStorage(
	t *testing.T,
	getOutput *s3.GetObjectOutput,
	getErr error,
) (*s3Storage, *recordingS3ObjectClient, variantStorageReferenceContext, []byte) {
	t.Helper()
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x46}, 32)})
	client := &recordingS3ObjectClient{getOutput: getOutput, getErr: getErr}
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "openbao/transit/zapna-uploads", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
	}, client, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x47}, 32)), time.Now)
	if err != nil {
		t.Fatalf("new processed-variant read storage: %v", err)
	}
	referenceContext := variantStorageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444", VariantName: VariantThumbnail,
		SHA256: referenceContextDigest, PublicRef: "/variants/staging/" + strings.Repeat("c", 64), OpaqueRef: strings.Repeat("c", 64),
	}
	sealed, err := keyring.sealVariant(referenceContext, storageReference{
		Provider: "s3", Bucket: "private", ObjectKey: "variants/staging/" + referenceContext.OpaqueRef, VersionID: "variant-version",
	})
	if err != nil {
		t.Fatalf("seal processed-variant authority: %v", err)
	}
	return storage, client, referenceContext, sealed
}

func validProcessedVariantGetOutput(digest string, body io.ReadCloser) *s3.GetObjectOutput {
	return &s3.GetObjectOutput{
		Body: body, ContentType: aws.String(MIMEImagePNG), ContentLength: aws.Int64(3), VersionId: aws.String("variant-version"),
		ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))),
		ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
		Metadata: map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
		ETag:     aws.String(`"variant-etag"`),
	}
}
