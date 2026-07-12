//go:build integration

package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func TestS3StorageIntegration(t *testing.T) {
	endpoint := strings.TrimSpace(os.Getenv("ZAPNA_TEST_S3_ENDPOINT"))
	if endpoint == "" {
		t.Skip("ZAPNA_TEST_S3_ENDPOINT is required")
	}
	bucket := strings.TrimSpace(os.Getenv("ZAPNA_TEST_S3_BUCKET"))
	kmsKeyID := strings.TrimSpace(os.Getenv("ZAPNA_TEST_S3_KMS_KEY_ID"))
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x71}, 32)})
	storageBoundary, err := NewS3Storage(context.Background(), S3StorageConfig{
		Region: "ap-south-1", Bucket: bucket, KMSKeyID: kmsKeyID, RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", Endpoint: endpoint, UsePathStyle: true,
	}, keyring)
	if err != nil {
		t.Fatalf("NewS3Storage: %v", err)
	}
	storage := storageBoundary.(*s3Storage)
	t.Run("signed policy rejects every authoritative field mutation", func(t *testing.T) {
		badContext := storageReferenceContext{
			Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
			UploadID: "44444444-4444-7444-8444-444444444445", Kind: KindStockSheet, Phase: storageReferencePending,
		}
		expected := []byte("sku,qty\nopaque,1\n")
		sealed, err := storage.CreatePendingReference(context.Background(), badContext)
		if err != nil {
			t.Fatal(err)
		}
		target, err := storage.SignTransferTarget(context.Background(), badContext, sealed, uploadTransferConstraints{
			ContentType: MIMETextCSV, SizeBytes: int64(len(expected)), SHA256: sha256HexBytes(expected),
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range []struct {
			name   string
			body   []byte
			mutate func(map[string]string)
		}{
			{name: "key", body: expected, mutate: func(fields map[string]string) { fields["key"] += "-other" }},
			{name: "content type", body: expected, mutate: func(fields map[string]string) { fields["Content-Type"] = MIMEImagePNG }},
			{name: "size", body: append(append([]byte(nil), expected...), 'x')},
			{name: "checksum", body: expected, mutate: func(fields map[string]string) { fields["x-amz-checksum-sha256"] = strings.Repeat("A", 44) }},
			{name: "sse", body: expected, mutate: func(fields map[string]string) { fields["x-amz-server-side-encryption"] = "AES256" }},
			{name: "kms", body: expected, mutate: func(fields map[string]string) { fields["x-amz-server-side-encryption-aws-kms-key-id"] = "other-key" }},
			{name: "tenant metadata", body: expected, mutate: func(fields map[string]string) {
				fields["x-amz-meta-tenant-id"] = "99999999-9999-4999-8999-999999999999"
			}},
			{name: "kind metadata", body: expected, mutate: func(fields map[string]string) { fields["x-amz-meta-kind"] = string(KindProductImage) }},
		} {
			t.Run(test.name, func(t *testing.T) {
				fields := cloneStringMap(target.Fields)
				if test.mutate != nil {
					test.mutate(fields)
				}
				if status := submitPresignedPostFields(t, target.URL, fields, test.body); status < 400 {
					t.Fatalf("policy-mutated POST status = %d", status)
				}
			})
		}
	})
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-7444-8444-444444444444", Kind: KindStockSheet, Phase: storageReferencePending,
	}
	body := []byte("sku,qty\nopaque,1\n")
	digest := sha256HexBytes(body)
	sealed, err := storage.CreatePendingReference(context.Background(), refContext)
	if err != nil {
		t.Fatal(err)
	}
	target, err := storage.SignTransferTarget(context.Background(), refContext, sealed, uploadTransferConstraints{
		ContentType: MIMETextCSV, SizeBytes: int64(len(body)), SHA256: digest,
	})
	if err != nil {
		t.Fatal(err)
	}
	if status := submitPresignedPost(t, target, body); status < 200 || status >= 300 {
		t.Fatalf("presigned POST status = %d", status)
	}
	inspection, err := storage.InspectPending(context.Background(), refContext, sealed)
	if err != nil {
		reference, openErr := keyring.open(refContext, sealed)
		if openErr != nil {
			t.Fatalf("InspectPending: %v; open reference: %v", err, openErr)
		}
		head, headErr := storage.client.HeadObject(context.Background(), &s3.HeadObjectInput{
			Bucket: aws.String(reference.Bucket), Key: aws.String(reference.ObjectKey), ChecksumMode: types.ChecksumModeEnabled,
		})
		if headErr != nil || head == nil {
			t.Fatalf("InspectPending: %v; bounded HEAD diagnostic unavailable=%v", err, headErr != nil)
		}
		fieldKeys := make([]string, 0, len(target.Fields))
		for key := range target.Fields {
			fieldKeys = append(fieldKeys, key)
		}
		sort.Strings(fieldKeys)
		t.Fatalf("InspectPending: %v; version=%t length=%t checksum_valid=%t sse=%s kms_value=%s kms_match=%t metadata_match=%t form_keys=%v",
			err, head.VersionId != nil && strings.TrimSpace(*head.VersionId) != "", head.ContentLength != nil,
			validProviderChecksum(aws.ToString(head.ChecksumSHA256)), head.ServerSideEncryption,
			aws.ToString(head.SSEKMSKeyId), kmsKeyAuthorityMatches(storage.config, aws.ToString(head.SSEKMSKeyId)), inspectionMetadataMatches(head.Metadata, refContext), fieldKeys)
	}
	finalContext := refContext
	finalContext.Phase = storageReferenceFinalized
	finalized, err := storage.SealFinalizedReference(refContext, finalContext, sealed, inspection.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := storage.OpenFinalized(context.Background(), finalContext, finalized, MaxStockSheetBytes)
	if err != nil {
		t.Fatal(err)
	}
	opened, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil || closeErr != nil || !bytes.Equal(opened, body) {
		t.Fatalf("version-pinned GET body=%q read=%v close=%v", opened, readErr, closeErr)
	}
	reference, err := keyring.open(refContext, sealed)
	if err != nil {
		t.Fatalf("open pending reference for provider assertions: %v", err)
	}
	overwriteBody := []byte("sku,qty\nopaque,9\n")
	overwriteTarget, err := storage.SignTransferTarget(context.Background(), refContext, sealed, uploadTransferConstraints{
		ContentType: MIMETextCSV, SizeBytes: int64(len(overwriteBody)), SHA256: sha256HexBytes(overwriteBody),
	})
	if err != nil {
		t.Fatalf("sign overwrite target: %v", err)
	}
	if status := submitPresignedPost(t, overwriteTarget, overwriteBody); status < 200 || status >= 300 {
		t.Fatalf("overwrite POST status = %d", status)
	}
	versionPinnedReader, err := storage.OpenFinalized(context.Background(), finalContext, finalized, MaxStockSheetBytes)
	if err != nil {
		t.Fatalf("open pinned version after overwrite: %v", err)
	}
	versionPinnedBody, err := io.ReadAll(versionPinnedReader)
	closeErr = versionPinnedReader.Close()
	if err != nil || closeErr != nil || !bytes.Equal(versionPinnedBody, body) {
		t.Fatalf("pinned version changed after overwrite: body=%q read=%v close=%v", versionPinnedBody, err, closeErr)
	}
	detected, result := DetectUploadContent(bytes.NewReader(opened), KindStockSheet)
	if !result.OK() || detected.ContentType != MIMETextCSV || detected.SHA256 != digest {
		t.Fatalf("detection=%#v problems=%#v", detected, result.Issues)
	}
	if err := storage.DeleteFinalized(context.Background(), finalContext, finalized); err != nil {
		t.Fatalf("DeleteFinalized: %v", err)
	}
	if _, err := storage.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(reference.Bucket), Key: aws.String(reference.ObjectKey), VersionId: aws.String(inspection.VersionID),
	}); err == nil {
		t.Fatal("deleted finalized version remained readable")
	}
	imageContext := finalContext
	imageContext.UploadID = "44444444-4444-7444-8444-444444444446"
	imageContext.Kind = KindProductImage
	variantBody := []byte("processed-png")
	variantReference, err := storage.PutProcessedVariant(context.Background(), imageContext, processedVariantWrite{
		Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: int64(len(variantBody)), SHA256: sha256HexBytes(variantBody), Body: bytes.NewReader(variantBody),
	})
	if err != nil || !strings.HasPrefix(variantReference, "/variants/") {
		t.Fatalf("PutProcessedVariant reference=%q error=%v", variantReference, err)
	}
	variantKey := strings.TrimPrefix(variantReference, "/")
	variantHead, err := storage.client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(variantKey), ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || variantHead == nil || variantHead.ContentLength == nil || *variantHead.ContentLength != int64(len(variantBody)) ||
		variantHead.Metadata["upload-id"] != imageContext.UploadID || variantHead.Metadata["variant"] != string(VariantThumbnail) {
		t.Fatalf("processed variant HEAD = %#v, error=%v", variantHead, err)
	}
	variantObject, err := storage.client.GetObject(context.Background(), &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(variantKey)})
	if err != nil || variantObject == nil || variantObject.Body == nil {
		t.Fatalf("processed variant GET unavailable: %v", err)
	}
	variantOpened, readErr := io.ReadAll(variantObject.Body)
	closeErr = variantObject.Body.Close()
	if readErr != nil || closeErr != nil || !bytes.Equal(variantOpened, variantBody) {
		t.Fatalf("processed variant body=%q read=%v close=%v", variantOpened, readErr, closeErr)
	}
	abandonContext := refContext
	abandonContext.UploadID = "44444444-4444-7444-8444-444444444447"
	abandonBody := []byte("sku,qty\nabandon,1\n")
	abandonSealed, err := storage.CreatePendingReference(context.Background(), abandonContext)
	if err != nil {
		t.Fatal(err)
	}
	abandonTarget, err := storage.SignTransferTarget(context.Background(), abandonContext, abandonSealed, uploadTransferConstraints{
		ContentType: MIMETextCSV, SizeBytes: int64(len(abandonBody)), SHA256: sha256HexBytes(abandonBody),
	})
	if err != nil {
		t.Fatal(err)
	}
	if status := submitPresignedPost(t, abandonTarget, abandonBody); status < 200 || status >= 300 {
		t.Fatalf("abandon presigned POST status = %d", status)
	}
	abandonInspection, err := storage.InspectPending(context.Background(), abandonContext, abandonSealed)
	if err != nil {
		t.Fatalf("inspect object before abandon: %v", err)
	}
	if err := storage.AbandonPending(context.Background(), abandonContext, abandonSealed, abandonInspection.VersionID); err != nil {
		t.Fatalf("AbandonPending: %v", err)
	}
	abandonReference, err := keyring.open(abandonContext, abandonSealed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storage.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(abandonReference.Bucket), Key: aws.String(abandonReference.ObjectKey), VersionId: aws.String(abandonInspection.VersionID),
	}); err == nil {
		t.Fatal("abandoned pending version remained readable")
	}

	t.Run("AEAD context and primary rotation remain exact", func(t *testing.T) {
		rotated := mustStorageReferenceKeyring(t,
			storageReferenceKey{ID: "next", Material: bytes.Repeat([]byte{0x72}, 32)},
			storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x71}, 32)},
		)
		rotatedStorage := *storage
		rotatedStorage.keyring = rotated
		if _, err := rotatedStorage.InspectPending(context.Background(), refContext, sealed); err != nil {
			t.Fatalf("retained decrypt-only key could not authenticate provider object: %v", err)
		}
		wrongScope := refContext
		wrongScope.Scope.StoreID = "99999999-9999-4999-8999-999999999999"
		if _, err := rotatedStorage.InspectPending(context.Background(), wrongScope, sealed); err == nil {
			t.Fatal("cross-store AEAD context substitution authenticated")
		}
		newContext := refContext
		newContext.UploadID = "44444444-4444-7444-8444-444444444448"
		newSealed, err := rotatedStorage.CreatePendingReference(context.Background(), newContext)
		if err != nil {
			t.Fatal(err)
		}
		envelope, err := parseStorageReferenceEnvelope(newSealed)
		if err != nil || envelope.KeyID != "next" {
			t.Fatalf("rotated write key = %q, error=%v", envelope.KeyID, err)
		}
	})

	t.Run("full-container adversarial corpus fails closed", func(t *testing.T) {
		badJPEG := append(buildJPEGFixture(), 0)
		badPNG := buildPNGFixture()
		badPNG[len(badPNG)-5] ^= 0x01
		badWebP := buildWebPFixture()
		badWebP[4]++
		for _, fixture := range []struct {
			name string
			kind UploadKind
			body []byte
		}{
			{name: "embedded ZIP CSV", kind: KindStockSheet, body: []byte("sku,qty\nopaque,1\nPK\x03\x04archive")},
			{name: "trailing XLSX", kind: KindStockSheet, body: append(buildXLSXFixture(t, nil), 0)},
			{name: "alternate Office part", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{
				"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`),
			})},
			{name: "JPEG trailing bytes", kind: KindProductImage, body: badJPEG},
			{name: "PNG CRC", kind: KindProductImage, body: badPNG},
			{name: "WebP length", kind: KindProductImage, body: badWebP},
		} {
			t.Run(fixture.name, func(t *testing.T) {
				if _, result := DetectUploadContent(bytes.NewReader(fixture.body), fixture.kind); result.OK() {
					t.Fatal("adversarial full container was accepted")
				}
			})
		}
	})
}

func submitPresignedPost(t *testing.T, target signedTransferTarget, body []byte) int {
	t.Helper()
	return submitPresignedPostFields(t, target.URL, target.Fields, body)
}

func submitPresignedPostFields(t *testing.T, targetURL string, fields map[string]string, body []byte) int {
	t.Helper()
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := writer.CreateFormFile("file", "upload.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, targetURL, &requestBody)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	return response.StatusCode
}

func sha256HexBytes(body []byte) string {
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:])
}
