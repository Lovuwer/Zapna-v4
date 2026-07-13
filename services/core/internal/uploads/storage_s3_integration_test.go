//go:build integration

package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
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
	"github.com/google/uuid"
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
		TransferTTL: 10 * time.Minute, Environment: "test", Endpoint: endpoint, AddressingStyle: S3AddressingPath,
		AllowInsecureTestEndpoint: true,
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
		fieldKeys := make([]string, 0, len(target.Fields))
		for key := range target.Fields {
			fieldKeys = append(fieldKeys, key)
		}
		sort.Strings(fieldKeys)
		for _, key := range fieldKeys {
			t.Run("remove "+key, func(t *testing.T) {
				fields := cloneStringMap(target.Fields)
				delete(fields, key)
				if status := submitPresignedPostFields(t, target.URL, fields, expected); status < 400 {
					t.Fatalf("POST missing signed field %q returned %d", key, status)
				}
			})
			t.Run("mutate "+key, func(t *testing.T) {
				fields := cloneStringMap(target.Fields)
				fields[key] += "-mutated"
				if status := submitPresignedPostFields(t, target.URL, fields, expected); status < 400 {
					t.Fatalf("POST with mutated signed field %q returned %d", key, status)
				}
			})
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
			{name: "store metadata", body: expected, mutate: func(fields map[string]string) { fields["x-amz-meta-store-id"] = "99999999-9999-4999-8999-999999999999" }},
			{name: "outlet metadata", body: expected, mutate: func(fields map[string]string) {
				fields["x-amz-meta-outlet-id"] = "99999999-9999-4999-8999-999999999999"
			}},
			{name: "upload metadata", body: expected, mutate: func(fields map[string]string) {
				fields["x-amz-meta-upload-id"] = "99999999-9999-4999-8999-999999999999"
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
	if inspection.ContentLength != int64(len(body)) || inspection.DeclaredContentType != MIMETextCSV ||
		inspection.DeclaredChecksum != target.Fields["x-amz-checksum-sha256"] ||
		inspection.ServerSideEncryption != string(types.ServerSideEncryptionAwsKms) ||
		!kmsKeyAuthorityMatches(storage.config, inspection.KMSKeyID) || !inspectionMetadataMatches(inspection.DeclaredMetadata, refContext) {
		t.Fatalf("authoritative HEAD facts = %#v", inspection)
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
	imageContext.UploadID = uuid.NewString()
	imageContext.Kind = KindProductImage
	variantBody := []byte("processed-png")
	variantReference, err := storage.PutProcessedVariant(context.Background(), imageContext, processedVariantWrite{
		Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: int64(len(variantBody)), SHA256: sha256HexBytes(variantBody), Body: bytes.NewReader(variantBody),
	})
	if err != nil || !strings.HasPrefix(variantReference.PublicReference, "/variants/") {
		t.Fatalf("PutProcessedVariant reference=%v error=%v", variantReference, err)
	}
	reusedReference, err := storage.PutProcessedVariant(context.Background(), imageContext, processedVariantWrite{
		Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: int64(len(variantBody)), SHA256: sha256HexBytes(variantBody), Body: bytes.NewReader(variantBody),
	})
	if err != nil || reusedReference.Created || reusedReference.PublicReference != variantReference.PublicReference {
		t.Fatalf("retry reference=%v initial=%v error=%v", reusedReference, variantReference, err)
	}
	variantKey := strings.TrimPrefix(variantReference.PublicReference, "/")
	variantHead, err := storage.client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(variantKey), ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || variantHead == nil || variantHead.ContentLength == nil || *variantHead.ContentLength != int64(len(variantBody)) ||
		aws.ToString(variantHead.ContentType) != MIMEImagePNG ||
		aws.ToString(variantHead.ChecksumSHA256) != base64.StdEncoding.EncodeToString(mustDecodeHex(t, sha256HexBytes(variantBody))) ||
		variantHead.ServerSideEncryption != types.ServerSideEncryptionAwsKms || !kmsKeyAuthorityMatches(storage.config, aws.ToString(variantHead.SSEKMSKeyId)) ||
		len(variantHead.Metadata) != 3 || variantHead.Metadata["content-sha256"] != sha256HexBytes(variantBody) ||
		variantHead.Metadata["kind"] != string(KindProductImage) ||
		variantHead.Metadata["variant"] != string(VariantThumbnail) {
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
		for _, substitution := range []struct {
			name   string
			mutate func(*storageReferenceContext)
		}{
			{name: "tenant", mutate: func(candidate *storageReferenceContext) { candidate.Scope.TenantID = uuid.NewString() }},
			{name: "store", mutate: func(candidate *storageReferenceContext) { candidate.Scope.StoreID = uuid.NewString() }},
			{name: "outlet", mutate: func(candidate *storageReferenceContext) { candidate.Scope.OutletID = uuid.NewString() }},
			{name: "upload", mutate: func(candidate *storageReferenceContext) { candidate.UploadID = uuid.NewString() }},
			{name: "kind", mutate: func(candidate *storageReferenceContext) { candidate.Kind = KindProductImage }},
			{name: "phase", mutate: func(candidate *storageReferenceContext) { candidate.Phase = storageReferenceFinalized }},
		} {
			t.Run(substitution.name, func(t *testing.T) {
				candidate := refContext
				substitution.mutate(&candidate)
				if _, err := rotatedStorage.InspectPending(context.Background(), candidate, sealed); err == nil {
					t.Fatal("AEAD context substitution authenticated")
				}
			})
		}
		removed := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "next", Material: bytes.Repeat([]byte{0x72}, 32)})
		removedStorage := *storage
		removedStorage.keyring = removed
		if _, err := removedStorage.InspectPending(context.Background(), refContext, sealed); err == nil {
			t.Fatal("envelope authenticated after its decrypt key was removed")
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
		for _, fixture := range providerAdversarialFixtures(t) {
			t.Run(fixture.name, func(t *testing.T) {
				if fixture.wantContainerFailure != "" {
					err := validateXLSXContainer(fixture.body)
					if err == nil || err.Error() != fixture.wantContainerFailure {
						t.Fatalf("container failure = %v, want %q", err, fixture.wantContainerFailure)
					}
				}
				assertS3RoundTripDetectionRejects(t, storage, fixture.kind, fixture.body)
			})
		}
	})
}

type providerAdversarialFixture struct {
	name                 string
	kind                 UploadKind
	body                 []byte
	wantContainerFailure string
}

func providerAdversarialFixtures(t *testing.T) []providerAdversarialFixture {
	t.Helper()
	badPNG := buildPNGFixture()
	badPNG[len(badPNG)-5] ^= 0x01
	badWebP := buildWebPFixture()
	badWebP[4]++
	truncatedPNG := buildPNGFixture()[:20]
	truncatedJPEG := buildJPEGFixture()[:len(buildJPEGFixture())-1]
	xlsx := buildXLSXFixture(t, nil)
	xlsxForTotalOverflow := buildXLSXFixture(t, map[string][]byte{"xl/padding-a.bin": []byte("a"), "xl/padding-b.bin": []byte("b")})
	tooManyEntries := make(map[string][]byte, xlsxMaximumEntries)
	for index := 0; index < xlsxMaximumEntries; index++ {
		tooManyEntries[fmt.Sprintf("xl/padding/%04d.bin", index)] = nil
	}
	deep := strings.Repeat("<Level>", xlsxMetadataXMLMaximumDepth+1) + strings.Repeat("</Level>", xlsxMetadataXMLMaximumDepth+1)
	attributes := strings.Repeat(` a="x"`, xlsxMetadataXMLMaximumAttributes+1)
	largeValue := strings.Repeat("x", xlsxMetadataXMLMaximumValueBytes+1)
	manyTokens := strings.Repeat(`<Default Extension="x" ContentType="x"/>`, xlsxMetadataXMLMaximumTokens/2+1)
	return []providerAdversarialFixture{
		{name: "embedded ZIP CSV", kind: KindStockSheet, body: []byte("sku,qty\nopaque,1\nPK\x03\x04archive")},
		{name: "embedded WebP CSV", kind: KindStockSheet, body: []byte("sku,qty\nRIFF1234WEBP,1\n")},
		{name: "trailing XLSX", kind: KindStockSheet, body: append(append([]byte(nil), xlsx...), 0)},
		{name: "prefixed XLSX", kind: KindStockSheet, body: append([]byte("prefix"), xlsx...)},
		{name: "entry count overflow", kind: KindStockSheet, body: buildXLSXFixture(t, tooManyEntries)},
		{name: "per-entry declared overflow", kind: KindStockSheet, body: mutateZIPCentralUncompressedSizes(t, xlsx, []uint32{uint32(xlsxMaximumEntryUncompressed + 1)})},
		{name: "total declared overflow", kind: KindStockSheet, body: mutateZIPCentralUncompressedSizes(t, xlsxForTotalOverflow, []uint32{30 << 20, 30 << 20, 30 << 20, 30 << 20, 30 << 20})},
		{name: "aggregate expansion ratio", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"xl/padding.bin": bytes.Repeat([]byte{0}, 1<<20)})},
		{name: "forged central CRC", kind: KindStockSheet, body: mutateZIPByte(t, xlsx, true, 16)},
		{name: "forged local method", kind: KindStockSheet, body: mutateZIPByte(t, xlsx, false, 8)},
		{name: "metadata actual read overflow", kind: KindStockSheet, body: buildXLSXFixtureWithStoredContentTypes(t, []byte(`<Types xmlns="`+xlsxContentTypesNamespace+`">`+strings.Repeat(" ", int(xlsxMetadataXMLLimit)+1)+`</Types>`)), wantContainerFailure: "XLSX metadata XML byte limit"},
		{name: "XML token overflow", kind: KindStockSheet, body: buildXLSXFixtureWithStoredContentTypes(t, []byte(`<Types xmlns="`+xlsxContentTypesNamespace+`">`+manyTokens+`</Types>`)), wantContainerFailure: "XLSX metadata XML token limit"},
		{name: "XML depth overflow", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `">` + deep + `</Types>`)})},
		{name: "XML attribute count overflow", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"` + attributes + `></Types>`)})},
		{name: "XML attribute value overflow", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + largeValue + `"/></Types>`)})},
		{name: "XML text value overflow", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `">` + largeValue + `</Types>`)})},
		{name: "XML directive entity", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(`<!DOCTYPE Types [<!ENTITY x "y">]><Types xmlns="` + xlsxContentTypesNamespace + `">&x;</Types>`)})},
		{name: "XML trailing root", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(validContentTypesXML + `<Types xmlns="` + xlsxContentTypesNamespace + `"/>`)})},
		{name: "duplicate normalized entry", kind: KindStockSheet, body: buildXLSXFixtureWithDuplicate(t, "[Content_Types].xml", []byte(validContentTypesXML))},
		{name: "XLSB alternate main", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/><Override PartName="/xl/workbook.bin" ContentType="application/vnd.ms-excel.sheet.binary.macroEnabled.main"/></Types>`), "xl/workbook.bin": []byte("opaque")})},
		{name: "wrong workbook relationship", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"_rels/.rels": []byte(strings.Replace(validRootRelationshipsXML, "xl/workbook.xml", "xl/other.xml", 1))})},
		{name: "wrong workbook content type", kind: KindStockSheet, body: buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(strings.Replace(validContentTypesXML, xlsxWorkbookContentType, "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml", 1))})},
		{name: "JPEG truncation", kind: KindProductImage, body: truncatedJPEG},
		{name: "JPEG trailing bytes", kind: KindProductImage, body: append(buildJPEGFixture(), 0)},
		{name: "PNG truncation", kind: KindProductImage, body: truncatedPNG},
		{name: "PNG CRC", kind: KindProductImage, body: badPNG},
		{name: "WebP conflicting length", kind: KindProductImage, body: badWebP},
		{name: "WebP empty VP8 payload", kind: KindProductImage, body: buildExtendedWebPFixture("VP8 ", nil)},
		{name: "WebP trailing bytes", kind: KindProductImage, body: append(buildWebPFixture(), 0)},
	}
}

func assertS3RoundTripDetectionRejects(t *testing.T, storage *s3Storage, kind UploadKind, body []byte) {
	t.Helper()
	contentType := MIMETextCSV
	if kind == KindStockSheet && len(body) >= 4 && bytes.Equal(body[:4], []byte{'P', 'K', 0x03, 0x04}) {
		contentType = MIMEXLSX
	} else if kind == KindProductImage {
		switch {
		case len(body) >= 2 && body[0] == 0xff && body[1] == 0xd8:
			contentType = MIMEImageJPEG
		case len(body) >= 8 && bytes.Equal(body[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
			contentType = MIMEImagePNG
		default:
			contentType = MIMEImageWebP
		}
	}
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: uuid.NewString(), Kind: kind, Phase: storageReferencePending,
	}
	sealed, err := storage.CreatePendingReference(context.Background(), refContext)
	if err != nil {
		t.Fatal(err)
	}
	target, err := storage.SignTransferTarget(context.Background(), refContext, sealed, uploadTransferConstraints{ContentType: contentType, SizeBytes: int64(len(body)), SHA256: sha256HexBytes(body)})
	if err != nil {
		t.Fatal(err)
	}
	if status := submitPresignedPost(t, target, body); status < 200 || status >= 300 {
		t.Fatalf("adversarial fixture POST status = %d", status)
	}
	inspection, err := storage.InspectPending(context.Background(), refContext, sealed)
	if err != nil {
		t.Fatalf("adversarial fixture HEAD: %v", err)
	}
	finalContext := refContext
	finalContext.Phase = storageReferenceFinalized
	finalized, err := storage.SealFinalizedReference(refContext, finalContext, sealed, inspection.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := storage.OpenFinalized(context.Background(), finalContext, finalized, MaxBytesForKind(kind))
	if err != nil {
		t.Fatal(err)
	}
	_, result := DetectUploadContent(reader, kind)
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if result.OK() {
		t.Fatal("adversarial provider roundtrip was accepted")
	}
	if err := storage.DeleteFinalized(context.Background(), finalContext, finalized); err != nil {
		t.Fatalf("delete adversarial fixture: %v", err)
	}
}

func mutateZIPCentralUncompressedSizes(t *testing.T, body []byte, sizes []uint32) []byte {
	t.Helper()
	mutated := append([]byte(nil), body...)
	centralOffset, count, err := exactZIPCentralDirectory(mutated)
	if err != nil || len(sizes) > count {
		t.Fatalf("locate ZIP central directory: count=%d err=%v", count, err)
	}
	position := centralOffset
	for index, size := range sizes {
		if position+46 > len(mutated) || !bytes.Equal(mutated[position:position+4], []byte{'P', 'K', 0x01, 0x02}) {
			t.Fatalf("central record %d missing", index)
		}
		binary.LittleEndian.PutUint32(mutated[position+24:position+28], size)
		position += 46 + int(binary.LittleEndian.Uint16(mutated[position+28:position+30])) + int(binary.LittleEndian.Uint16(mutated[position+30:position+32])) + int(binary.LittleEndian.Uint16(mutated[position+32:position+34]))
	}
	return mutated
}

func mutateZIPByte(t *testing.T, body []byte, central bool, fieldOffset int) []byte {
	t.Helper()
	mutated := append([]byte(nil), body...)
	position := 0
	if central {
		var err error
		position, _, err = exactZIPCentralDirectory(mutated)
		if err != nil {
			t.Fatal(err)
		}
	}
	if position+fieldOffset >= len(mutated) {
		t.Fatal("ZIP mutation offset outside body")
	}
	mutated[position+fieldOffset] ^= 0x01
	return mutated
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

func mustDecodeHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}
