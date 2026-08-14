package uploads

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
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
			Region:          "ap-south-1",
			Bucket:          "zapna-private-uploads",
			KMSKeyID:        "openbao/transit/zapna-uploads",
			RawPrefix:       "raw",
			VariantPrefix:   "variants",
			TransferTTL:     10 * time.Minute,
			Environment:     "test",
			AddressingStyle: S3AddressingVirtualHosted,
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
	for key, expected := range map[string]string{
		"acl":                          string(types.ObjectCannedACLPrivate),
		"Content-Type":                 "text/csv",
		"x-amz-checksum-sha256":        "q6urq6urq6urq6urq6urq6urq6urq6urq6urq6urq6s=",
		"x-amz-server-side-encryption": "aws:kms",
		"x-amz-server-side-encryption-aws-kms-key-id": storage.config.KMSKeyID,
		"x-amz-meta-upload-id":                        refContext.UploadID,
	} {
		if target.Fields[key] != expected {
			t.Fatalf("signed field %s = %q, want %q", key, target.Fields[key], expected)
		}
	}
	input := presigner.input
	if input == nil || input.Bucket == nil || *input.Bucket != reference.Bucket || input.Key == nil || *input.Key != reference.ObjectKey {
		t.Fatalf("presign input = %#v", input)
	}
	if input.ContentType == nil || *input.ContentType != "text/csv" || input.ContentLength == nil || *input.ContentLength != 1024 {
		t.Fatalf("presign content constraints = %#v", input)
	}
	if input.ACL != types.ObjectCannedACLPrivate {
		t.Fatalf("presign ACL = %q, want %q", input.ACL, types.ObjectCannedACLPrivate)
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
	if !containsPostMapCondition(presigner.options.Conditions, "acl", string(types.ObjectCannedACLPrivate)) ||
		!containsPostMapCondition(presigner.options.Conditions, "x-amz-server-side-encryption", "aws:kms") ||
		!containsPostMapCondition(presigner.options.Conditions, "x-amz-server-side-encryption-aws-kms-key-id", storage.config.KMSKeyID) ||
		!containsPostMapCondition(presigner.options.Conditions, "x-amz-meta-upload-id", refContext.UploadID) {
		t.Fatalf("presign exact conditions = %#v", presigner.options.Conditions)
	}

	target.Fields["policy"] = "mutated"
	if presigner.result.Values["policy"] != "opaque-policy" {
		t.Fatal("signed target fields alias provider result")
	}
}

func TestS3StorageRewritesSignedPostToTheConfiguredPublicEdge(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x41}, 32)},
	)
	presigner := &recordingPostPresigner{
		result: &s3.PresignedPostRequest{
			URL:    "https://storage-ingress:8333/zapna-private-uploads",
			Values: map[string]string{"policy": "opaque-policy", "x-amz-signature": "opaque-signature"},
		},
	}
	storage, err := newS3Storage(
		S3StorageConfig{
			Region:          "ap-south-1",
			Bucket:          "zapna-private-uploads",
			KMSKeyID:        "openbao/transit/zapna-uploads",
			RawPrefix:       "raw",
			VariantPrefix:   "variants",
			TransferTTL:     10 * time.Minute,
			Environment:     "staging",
			Endpoint:        "https://storage-ingress:8333",
			AddressingStyle: S3AddressingPath,
			PublicBaseURL:   "https://images.example.test",
		},
		nil,
		presigner,
		keyring,
		bytes.NewReader(bytes.Repeat([]byte{0x52}, 32)),
		time.Now,
	)
	if err != nil {
		t.Fatal(err)
	}
	referenceContext := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindStockSheet,
		Phase:    storageReferencePending,
	}
	sealed, err := storage.CreatePendingReference(context.Background(), referenceContext)
	if err != nil {
		t.Fatal(err)
	}
	target, err := storage.SignTransferTarget(context.Background(), referenceContext, sealed, uploadTransferConstraints{
		ContentType: MIMETextCSV,
		SizeBytes:   17,
		SHA256:      strings.Repeat("ab", 32),
	})
	if err != nil {
		t.Fatal(err)
	}
	if target.URL != "https://images.example.test/zapna-private-uploads" {
		t.Fatalf("public transfer URL = %q", target.URL)
	}

	presigner.result.URL = "https://attacker.example/zapna-private-uploads"
	if _, err := storage.SignTransferTarget(context.Background(), referenceContext, sealed, uploadTransferConstraints{
		ContentType: MIMETextCSV,
		SizeBytes:   17,
		SHA256:      strings.Repeat("ab", 32),
	}); !errors.Is(err, errS3StorageOperation) {
		t.Fatalf("mismatched presigner origin error = %v", err)
	}
}

func TestS3KMSAuthorityRequiresExactCanonicalConfiguredIdentifier(t *testing.T) {
	config := S3StorageConfig{
		KMSKeyID:    "openbao/transit/zapna-uploads",
		Endpoint:    "https://objects.internal.example",
		Environment: "test",
	}
	for _, test := range []struct {
		name     string
		observed string
		want     bool
	}{
		{name: "exact", observed: config.KMSKeyID, want: true},
		{name: "absent"},
		{name: "leading whitespace", observed: " " + config.KMSKeyID},
		{name: "trailing whitespace", observed: config.KMSKeyID + " "},
		{name: "different", observed: "openbao/transit/other"},
		{name: "AWS alias", observed: "arn:aws:kms:" + config.KMSKeyID},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := kmsKeyAuthorityMatches(config, test.observed); got != test.want {
				t.Fatalf("kmsKeyAuthorityMatches(%q) = %t, want %t", test.observed, got, test.want)
			}
		})
	}
}

func TestS3StorageConfigMapsAddressingAndEndpointToSDKOptions(t *testing.T) {
	for _, test := range []struct {
		name          string
		style         S3AddressingStyle
		wantPathStyle bool
	}{
		{name: "path", style: S3AddressingPath, wantPathStyle: true},
		{name: "virtual hosted", style: S3AddressingVirtualHosted},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := s3.Options{}
			applyS3StorageClientOptions(S3StorageConfig{
				Endpoint: "https://objects.internal.example", AddressingStyle: test.style,
			}, &options)
			if options.UsePathStyle != test.wantPathStyle {
				t.Fatalf("UsePathStyle = %t", options.UsePathStyle)
			}
			if options.BaseEndpoint == nil || *options.BaseEndpoint != "https://objects.internal.example" {
				t.Fatalf("BaseEndpoint = %#v", options.BaseEndpoint)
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
		getOutput: &s3.GetObjectOutput{
			Body:                 io.NopCloser(strings.NewReader("abcdef")),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms,
			SSEKMSKeyId:          stringPointer("kms-key"),
		},
		deleteOutput: &s3.DeleteObjectOutput{},
	}
	storage, err := newS3Storage(
		S3StorageConfig{
			Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key",
			RawPrefix: "raw", VariantPrefix: "variants", TransferTTL: 10 * time.Minute,
			Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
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
	if err := storage.AbandonPending(context.Background(), pendingContext, pending, inspection.VersionID); err != nil {
		t.Fatalf("abandon pending version: %v", err)
	}
	if client.deleteInput == nil || client.deleteInput.VersionId == nil || *client.deleteInput.VersionId != "version-1" {
		t.Fatalf("abandon input = %#v", client.deleteInput)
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

func TestS3StorageInspectionRejectsEncryptionAndMetadataAuthorityMismatch(t *testing.T) {
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindStockSheet, Phase: storageReferencePending,
	}
	baseHead := func() *s3.HeadObjectOutput {
		return &s3.HeadObjectOutput{
			ContentLength: int64Pointer(12), ContentType: stringPointer(MIMETextCSV),
			ChecksumSHA256:       stringPointer(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x42}, 32))),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: stringPointer("kms-key"), VersionId: stringPointer("version-1"),
			Metadata: map[string]string{
				"tenant-id": refContext.Scope.TenantID, "store-id": refContext.Scope.StoreID,
				"outlet-id": refContext.Scope.OutletID, "upload-id": refContext.UploadID, "kind": string(refContext.Kind),
			},
		}
	}
	for _, test := range []struct {
		name   string
		mutate func(*s3.HeadObjectOutput)
	}{
		{name: "missing version", mutate: func(output *s3.HeadObjectOutput) { output.VersionId = nil }},
		{name: "reserved null version", mutate: func(output *s3.HeadObjectOutput) { output.VersionId = stringPointer("null") }},
		{name: "missing content length", mutate: func(output *s3.HeadObjectOutput) { output.ContentLength = nil }},
		{name: "missing checksum", mutate: func(output *s3.HeadObjectOutput) { output.ChecksumSHA256 = nil }},
		{name: "malformed checksum", mutate: func(output *s3.HeadObjectOutput) { output.ChecksumSHA256 = stringPointer("not-base64") }},
		{name: "wrong encryption", mutate: func(output *s3.HeadObjectOutput) { output.ServerSideEncryption = types.ServerSideEncryptionAes256 }},
		{name: "missing KMS authority", mutate: func(output *s3.HeadObjectOutput) { output.SSEKMSKeyId = nil }},
		{name: "whitespace-mutated KMS authority", mutate: func(output *s3.HeadObjectOutput) { output.SSEKMSKeyId = stringPointer("kms-key ") }},
		{name: "wrong KMS authority", mutate: func(output *s3.HeadObjectOutput) { output.SSEKMSKeyId = stringPointer("other-key") }},
		{name: "AWS KMS alias", mutate: func(output *s3.HeadObjectOutput) { output.SSEKMSKeyId = stringPointer("arn:aws:kms:kms-key") }},
		{name: "wrong tenant metadata", mutate: func(output *s3.HeadObjectOutput) {
			output.Metadata["tenant-id"] = "99999999-9999-4999-8999-999999999999"
		}},
		{name: "wrong store metadata", mutate: func(output *s3.HeadObjectOutput) {
			output.Metadata["store-id"] = "99999999-9999-4999-8999-999999999999"
		}},
		{name: "wrong outlet metadata", mutate: func(output *s3.HeadObjectOutput) {
			output.Metadata["outlet-id"] = "99999999-9999-4999-8999-999999999999"
		}},
		{name: "wrong upload metadata", mutate: func(output *s3.HeadObjectOutput) {
			output.Metadata["upload-id"] = "99999999-9999-4999-8999-999999999999"
		}},
		{name: "wrong kind metadata", mutate: func(output *s3.HeadObjectOutput) { output.Metadata["kind"] = string(KindProductImage) }},
		{name: "missing kind metadata", mutate: func(output *s3.HeadObjectOutput) { delete(output.Metadata, "kind") }},
		{name: "extra metadata", mutate: func(output *s3.HeadObjectOutput) { output.Metadata["filename"] = "unsafe.csv" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			head := baseHead()
			test.mutate(head)
			storage, sealed := newS3InspectionTestStorage(t, refContext, head)
			if _, err := storage.InspectPending(context.Background(), refContext, sealed); err == nil {
				t.Fatal("authority-mismatched HEAD was accepted")
			}
		})
	}
}

func TestS3StorageRejectsReservedNullVersionBeforeOpenSealOrDelete(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x77}, 32)})
	finalizedContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindStockSheet, Phase: storageReferenceFinalized,
	}
	pendingContext := finalizedContext
	pendingContext.Phase = storageReferencePending
	client := &recordingS3ObjectClient{}
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
	}, client, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x78}, 32)), time.Now)
	if err != nil {
		t.Fatal(err)
	}

	plaintext, err := marshalStorageReferencePlaintext(storageReference{Provider: "s3", Bucket: "private", ObjectKey: "raw/object", VersionID: "null"})
	if err != nil {
		t.Fatal(err)
	}
	legacySealed, err := keyring.sealCanonicalReference(canonicalReferenceEnvelopeSpec{
		Domain: storageReferenceDomain, Algorithm: storageReferenceAlgorithm, Version: storageReferenceVersion,
	}, func(keyID string) ([]byte, error) { return storageReferenceAAD(finalizedContext, keyID) }, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if reader, err := storage.OpenFinalized(context.Background(), finalizedContext, legacySealed, MaxStockSheetBytes); reader != nil || !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("OpenFinalized reserved version reader=%#v error=%v", reader, err)
	}
	if err := storage.DeleteFinalized(context.Background(), finalizedContext, legacySealed); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("DeleteFinalized reserved version error=%v", err)
	}
	if client.getInput != nil || client.deleteInput != nil {
		t.Fatalf("reserved sealed version reached provider get=%#v delete=%#v", client.getInput, client.deleteInput)
	}

	pending, err := storage.CreatePendingReference(context.Background(), pendingContext)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storage.SealFinalizedReference(pendingContext, finalizedContext, pending, "null"); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("SealFinalizedReference reserved version error=%v", err)
	}
	if err := storage.AbandonPending(context.Background(), pendingContext, pending, "null"); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("AbandonPending reserved version error=%v", err)
	}
	if client.deleteInput != nil {
		t.Fatalf("reserved pending version reached provider delete=%#v", client.deleteInput)
	}
}

func TestS3StorageFinalizedOpenRejectsNonCanonicalKMSAuthorityAndClosesBody(t *testing.T) {
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindStockSheet, Phase: storageReferenceFinalized,
	}
	for _, test := range []struct {
		name       string
		encryption types.ServerSideEncryption
		observed   *string
	}{
		{name: "missing encryption", observed: stringPointer("openbao/transit/zapna-uploads")},
		{name: "wrong encryption", encryption: types.ServerSideEncryptionAes256, observed: stringPointer("openbao/transit/zapna-uploads")},
		{name: "absent authority", encryption: types.ServerSideEncryptionAwsKms},
		{name: "whitespace-mutated authority", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer(" openbao/transit/zapna-uploads")},
		{name: "different authority", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer("openbao/transit/other")},
		{name: "AWS alias", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer("arn:aws:kms:openbao/transit/zapna-uploads")},
	} {
		t.Run(test.name, func(t *testing.T) {
			keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x75}, 32)})
			sealed, err := keyring.seal(refContext, storageReference{
				Provider: "s3", Bucket: "private", ObjectKey: "raw/object", VersionID: "version-1",
			})
			if err != nil {
				t.Fatalf("seal finalized reference: %v", err)
			}
			body := &trackingReadCloser{Reader: strings.NewReader("stock")}
			storage, err := newS3Storage(S3StorageConfig{
				Region: "ap-south-1", Bucket: "private", KMSKeyID: "openbao/transit/zapna-uploads", RawPrefix: "raw", VariantPrefix: "variants",
				TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
			}, &recordingS3ObjectClient{getOutput: &s3.GetObjectOutput{
				Body: body, ServerSideEncryption: test.encryption, SSEKMSKeyId: test.observed,
			}}, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x76}, 32)), time.Now)
			if err != nil {
				t.Fatalf("new finalized-open storage: %v", err)
			}

			reader, err := storage.OpenFinalized(context.Background(), refContext, sealed, MaxStockSheetBytes)
			if reader != nil || !errors.Is(err, errS3StorageOperation) {
				t.Fatalf("OpenFinalized reader=%#v error=%v", reader, err)
			}
			if !body.closed {
				t.Fatal("rejected finalized object body was not closed")
			}
			if strings.Contains(err.Error(), "openbao") || strings.Contains(err.Error(), "arn:aws") {
				t.Fatalf("storage error disclosed key authority: %v", err)
			}
		})
	}
}

func newS3InspectionTestStorage(t *testing.T, refContext storageReferenceContext, head *s3.HeadObjectOutput) (*s3Storage, []byte) {
	t.Helper()
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x73}, 32)})
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
	}, &recordingS3ObjectClient{headOutput: head}, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x74}, 32)), time.Now)
	if err != nil {
		t.Fatalf("new inspection storage: %v", err)
	}
	sealed, err := storage.CreatePendingReference(context.Background(), refContext)
	if err != nil {
		t.Fatalf("create inspection reference: %v", err)
	}
	return storage, sealed
}

func TestS3StorageWritesProcessedVariantThroughPrivateServerBoundary(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x31}, 32)})
	digest := strings.Repeat("ab", 32)
	client := &recordingS3ObjectClient{
		headOutputs: []*s3.HeadObjectOutput{nil, {
			ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("variant-version"),
			ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("kms-key"),
			Metadata: map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
		}},
		headErrs: []error{&smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, nil},
		putOutput: &s3.PutObjectOutput{
			VersionId: aws.String("variant-version"), ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("kms-key"),
		},
	}
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted, PublicBaseURL: "https://images.example.test/base",
	}, client, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x32}, 32)), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindProductImage, Phase: storageReferenceFinalized,
	}
	reference, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
		Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(reference.PublicReference, "https://images.example.test/base/variants/") ||
		!reference.Created || client.putInput == nil {
		t.Fatalf("reference=%v input=%#v", reference, client.putInput)
	}
	parsedReference, err := url.Parse(reference.PublicReference)
	if err != nil || parsedReference.Path != "/base/variants/staging/"+reference.OpaqueReference || len(reference.PublicReference) > 2048 {
		t.Fatalf("persisted public reference = %q parsed path = %q error = %v", reference.PublicReference, parsedReference.Path, err)
	}
	if client.putInput.ContentLength == nil || *client.putInput.ContentLength != 3 || client.putInput.ChecksumSHA256 == nil ||
		client.putInput.ServerSideEncryption != types.ServerSideEncryptionAwsKms || aws.ToString(client.putInput.SSEKMSKeyId) != storage.config.KMSKeyID ||
		client.putInput.Metadata["variant"] != string(VariantThumbnail) {
		t.Fatalf("put input = %#v", client.putInput)
	}
}

func TestS3StorageProcessedVariantWriteReturnsSealedExactVersionAuthority(t *testing.T) {
	const digest = "abababababababababababababababababababababababababababababababab"
	checksum := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))
	verified := &s3.HeadObjectOutput{
		ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("variant-version"),
		ChecksumSHA256: aws.String(checksum), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
		Metadata:    map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
	}
	storage, client, refContext := newS3ProcessedVariantTestStorage(t, nil, nil, &s3.PutObjectOutput{
		VersionId: aws.String("variant-version"), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
	})
	client.headOutputs = []*s3.HeadObjectOutput{nil, verified}
	client.headErrs = []error{&smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, nil}

	result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
		Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png"),
	})
	if err != nil {
		t.Fatalf("PutProcessedVariant: %v", err)
	}
	if result.OpaqueReference == "" || len(result.OpaqueReference) != 64 || len(result.StorageReferenceEnvelope) < 64 {
		t.Fatalf("write authority = %#v", result)
	}
	if !strings.HasSuffix(result.PublicReference, "/variants/staging/"+result.OpaqueReference) {
		t.Fatalf("public reference %q does not preserve opaque token %q", result.PublicReference, result.OpaqueReference)
	}
	if len(client.headInputs) != 2 || aws.ToString(client.headInputs[1].VersionId) != "variant-version" ||
		client.headInputs[1].ChecksumMode != types.ChecksumModeEnabled {
		t.Fatalf("exact-version verification HEADs = %#v", client.headInputs)
	}
	variantContext := variantStorageReferenceContext{
		Scope: refContext.Scope, UploadID: refContext.UploadID, VariantName: VariantThumbnail,
		SHA256: digest, PublicRef: result.PublicReference, OpaqueRef: result.OpaqueReference,
	}
	authority, err := storage.keyring.openVariant(variantContext, result.StorageReferenceEnvelope)
	if err != nil {
		t.Fatalf("open write authority: %v", err)
	}
	if authority.VersionID != "variant-version" || authority.ObjectKey != "variants/staging/"+result.OpaqueReference {
		t.Fatalf("sealed authority = %#v", authority)
	}
}

func TestS3StorageProcessedVariantActivateStrictlyVerifiesLegacyAuthority(t *testing.T) {
	const digest = "abababababababababababababababababababababababababababababababab"
	checksum := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))
	storage, client, refContext := newS3ProcessedVariantTestStorage(t, &s3.HeadObjectOutput{
		ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("legacy-version"),
		ChecksumSHA256: aws.String(checksum), ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
		Metadata:    map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
	}, nil, nil)
	objectKey, err := processedVariantObjectKey("variants", refContext, processedVariantWrite{Name: VariantThumbnail, SHA256: digest})
	if err != nil {
		t.Fatal(err)
	}
	token := processedVariantOpaqueReference(objectKey)
	legacy := variantStorageReferenceContext{
		Scope: refContext.Scope, UploadID: refContext.UploadID, VariantName: VariantThumbnail, SHA256: digest,
		PublicRef: "/variants/staging/" + token, OpaqueRef: token,
	}
	result, err := storage.ActivateProcessedVariant(context.Background(), legacy)
	if err != nil {
		t.Fatalf("ActivateProcessedVariant: %v", err)
	}
	if result.PublicReference != legacy.PublicRef || result.OpaqueReference != token || len(result.StorageReferenceEnvelope) < 64 {
		t.Fatalf("activation authority = %#v", result)
	}
	if client.headInput == nil || aws.ToString(client.headInput.Key) != "variants/staging/"+token || client.headInput.ChecksumMode != types.ChecksumModeEnabled {
		t.Fatalf("activation HEAD = %#v", client.headInput)
	}
}

func TestS3StorageProcessedVariantActivateRejectsChangedObjectAndForgedReference(t *testing.T) {
	const digest = "abababababababababababababababababababababababababababababababab"
	validHead := &s3.HeadObjectOutput{
		ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("legacy-version"),
		ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))),
		ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
		Metadata: map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
	}
	for _, test := range []struct {
		name   string
		mutate func(*variantStorageReferenceContext, *s3.HeadObjectOutput)
	}{
		{name: "changed checksum", mutate: func(_ *variantStorageReferenceContext, head *s3.HeadObjectOutput) {
			head.ChecksumSHA256 = aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xcd}, 32)))
		}},
		{name: "changed size", mutate: func(_ *variantStorageReferenceContext, head *s3.HeadObjectOutput) { head.ContentLength = aws.Int64(0) }},
		{name: "forged path", mutate: func(ref *variantStorageReferenceContext, _ *s3.HeadObjectOutput) {
			ref.PublicRef = "/variants/staging/" + strings.Repeat("b", 64)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			head := *validHead
			head.Metadata = map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)}
			storage, _, refContext := newS3ProcessedVariantTestStorage(t, &head, nil, nil)
			objectKey, err := processedVariantObjectKey("variants", refContext, processedVariantWrite{Name: VariantThumbnail, SHA256: digest})
			if err != nil {
				t.Fatal(err)
			}
			token := processedVariantOpaqueReference(objectKey)
			legacy := variantStorageReferenceContext{Scope: refContext.Scope, UploadID: refContext.UploadID, VariantName: VariantThumbnail, SHA256: digest, PublicRef: "/variants/staging/" + token, OpaqueRef: token}
			test.mutate(&legacy, &head)
			if result, err := storage.ActivateProcessedVariant(context.Background(), legacy); !reflect.DeepEqual(result, processedVariantWriteResult{}) || err == nil {
				t.Fatalf("activation result=%#v error=%v, want fail closed", result, err)
			}
		})
	}
}

func TestS3StorageProcessedVariantPutRequiresExactKMSAuthority(t *testing.T) {
	for _, test := range []struct {
		name       string
		encryption types.ServerSideEncryption
		observed   *string
	}{
		{name: "absent authority", encryption: types.ServerSideEncryptionAwsKms},
		{name: "whitespace-mutated authority", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer("openbao/transit/zapna-uploads ")},
		{name: "different authority", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer("openbao/transit/other")},
		{name: "wrong encryption", encryption: types.ServerSideEncryptionAes256, observed: stringPointer("openbao/transit/zapna-uploads")},
	} {
		t.Run(test.name, func(t *testing.T) {
			storage, client, refContext := newS3ProcessedVariantTestStorage(t, &s3.HeadObjectOutput{}, &smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, &s3.PutObjectOutput{
				VersionId: aws.String("variant-version"), ServerSideEncryption: test.encryption, SSEKMSKeyId: test.observed,
			})
			result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
				Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: strings.Repeat("ab", 32), Body: strings.NewReader("png"),
			})
			if !reflect.DeepEqual(result, processedVariantWriteResult{}) || !errors.Is(err, errS3StorageOperation) {
				t.Fatalf("PutProcessedVariant result=%+v error=%v", result, err)
			}
			if client.putInput == nil || client.putInput.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
				aws.ToString(client.putInput.SSEKMSKeyId) != "openbao/transit/zapna-uploads" {
				t.Fatalf("PutObject encryption request = %#v", client.putInput)
			}
			if client.deleteInput == nil || aws.ToString(client.deleteInput.VersionId) != "variant-version" {
				t.Fatalf("rejected PutObject version cleanup = %#v", client.deleteInput)
			}
			if strings.Contains(err.Error(), "openbao") || strings.Contains(err.Error(), "arn:aws") {
				t.Fatalf("storage error disclosed key authority: %v", err)
			}
		})
	}
}

func TestS3StorageProcessedVariantIndeterminateVersionCleanupRemainsPossiblyRetained(t *testing.T) {
	for _, test := range []struct {
		name      string
		versionID *string
	}{
		{name: "missing version", versionID: nil},
		{name: "empty version", versionID: aws.String("")},
		{name: "noncanonical version", versionID: aws.String("variant-version ")},
	} {
		t.Run(test.name, func(t *testing.T) {
			storage, client, refContext := newS3ProcessedVariantTestStorage(t, &s3.HeadObjectOutput{}, &smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, &s3.PutObjectOutput{
				VersionId: test.versionID, ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
			})
			result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
				Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: strings.Repeat("ab", 32), Body: strings.NewReader("png"),
			})
			if !result.Created || !result.possiblyRetained() || !errors.Is(err, errS3StorageOperation) {
				t.Fatalf("PutProcessedVariant result=%+v error=%v, want possible retention", result, err)
			}
			if result.PublicReference != "" || result.OpaqueReference != "" || len(result.StorageReferenceEnvelope) != 0 {
				t.Fatalf("indeterminate cleanup disclosed authority: %+v", result)
			}
			if client.deleteInput == nil || aws.ToString(client.deleteInput.VersionId) != aws.ToString(test.versionID) {
				t.Fatalf("rejected PutObject cleanup = %#v, want version %q", client.deleteInput, aws.ToString(test.versionID))
			}
			if strings.Contains(err.Error(), "openbao") || strings.Contains(err.Error(), "arn:aws") {
				t.Fatalf("storage error disclosed key authority: %v", err)
			}
		})
	}
}

func TestS3StorageProcessedVariantCleanupFailureReportsPossibleRetentionWithoutAuthority(t *testing.T) {
	const digest = "abababababababababababababababababababababababababababababababab"
	for _, test := range []struct {
		name        string
		put         *s3.PutObjectOutput
		verified    *s3.HeadObjectOutput
		verifiedErr error
	}{
		{
			name: "put confirmation rejected",
			put:  &s3.PutObjectOutput{VersionId: aws.String("variant-version"), ServerSideEncryption: types.ServerSideEncryptionAes256},
		},
		{
			name:     "exact head and seal rejected",
			put:      &s3.PutObjectOutput{VersionId: aws.String("variant-version"), ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads")},
			verified: &s3.HeadObjectOutput{ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("different-version")},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			storage, client, refContext := newS3ProcessedVariantTestStorage(t, nil, nil, test.put)
			client.headOutputs = []*s3.HeadObjectOutput{nil, test.verified}
			client.headErrs = []error{&smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, test.verifiedErr}
			client.deleteErr = errors.New("injected delete failure with provider details")
			result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
				Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png"),
			})
			if err == nil || !result.Created || !result.possiblyRetained() {
				t.Fatalf("cleanup failure result=%#v error=%v, want bounded possible-retention outcome", result, err)
			}
			if result.PublicReference != "" || result.OpaqueReference != "" || result.StorageReferenceEnvelope != nil {
				t.Fatalf("cleanup outcome disclosed authority: %#v", result)
			}
			if strings.Contains(err.Error(), "provider details") || strings.Contains(err.Error(), "variant-version") {
				t.Fatalf("cleanup error disclosed provider authority: %v", err)
			}
		})
	}
}

func TestS3StorageRejectsReservedNullImmutableVersionsAcrossVariantFlows(t *testing.T) {
	const digest = "abababababababababababababababababababababababababababababababab"
	validHead := func(version string) *s3.HeadObjectOutput {
		return &s3.HeadObjectOutput{
			ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String(version),
			ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
			Metadata: map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
		}
	}
	t.Run("new write", func(t *testing.T) {
		storage, client, refContext := newS3ProcessedVariantTestStorage(t, nil, nil, &s3.PutObjectOutput{
			VersionId: aws.String("null"), ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("openbao/transit/zapna-uploads"),
		})
		client.headOutputs = []*s3.HeadObjectOutput{nil, validHead("null")}
		client.headErrs = []error{&smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, nil}
		if result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png")}); err == nil || result.PublicReference != "" {
			t.Fatalf("reserved new-write version result=%#v error=%v", result, err)
		}
	})
	t.Run("existing write", func(t *testing.T) {
		storage, _, refContext := newS3ProcessedVariantTestStorage(t, validHead("null"), nil, nil)
		if result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png")}); err == nil || result.PublicReference != "" {
			t.Fatalf("reserved existing version result=%#v error=%v", result, err)
		}
	})
	t.Run("legacy activation", func(t *testing.T) {
		storage, _, refContext := newS3ProcessedVariantTestStorage(t, validHead("null"), nil, nil)
		objectKey, err := processedVariantObjectKey("variants", refContext, processedVariantWrite{Name: VariantThumbnail, SHA256: digest})
		if err != nil {
			t.Fatal(err)
		}
		token := processedVariantOpaqueReference(objectKey)
		legacy := variantStorageReferenceContext{Scope: refContext.Scope, UploadID: refContext.UploadID, VariantName: VariantThumbnail, SHA256: digest, PublicRef: "/variants/staging/" + token, OpaqueRef: token}
		if result, err := storage.ActivateProcessedVariant(context.Background(), legacy); err == nil || result.PublicReference != "" {
			t.Fatalf("reserved activation version result=%#v error=%v", result, err)
		}
	})
}

func TestS3StorageProcessedVariantRetryRequiresExactKMSAuthority(t *testing.T) {
	const digest = "abababababababababababababababababababababababababababababababab"
	for _, test := range []struct {
		name       string
		encryption types.ServerSideEncryption
		observed   *string
	}{
		{name: "absent authority", encryption: types.ServerSideEncryptionAwsKms},
		{name: "whitespace-mutated authority", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer(" openbao/transit/zapna-uploads")},
		{name: "different authority", encryption: types.ServerSideEncryptionAwsKms, observed: stringPointer("openbao/transit/other")},
		{name: "wrong encryption", encryption: types.ServerSideEncryptionAes256, observed: stringPointer("openbao/transit/zapna-uploads")},
	} {
		t.Run(test.name, func(t *testing.T) {
			head := &s3.HeadObjectOutput{
				ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("existing-version"),
				ServerSideEncryption: test.encryption, SSEKMSKeyId: test.observed,
				Metadata: map[string]string{"content-sha256": digest, "kind": string(KindProductImage), "variant": string(VariantThumbnail)},
			}
			storage, client, refContext := newS3ProcessedVariantTestStorage(t, head, nil, nil)
			result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
				Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png"),
			})
			if !reflect.DeepEqual(result, processedVariantWriteResult{}) || !errors.Is(err, errS3StorageOperation) {
				t.Fatalf("PutProcessedVariant result=%+v error=%v", result, err)
			}
			if client.putInput != nil {
				t.Fatal("authority-mismatched retry attempted a replacement write")
			}
		})
	}
}

func newS3ProcessedVariantTestStorage(
	t *testing.T,
	head *s3.HeadObjectOutput,
	headErr error,
	put *s3.PutObjectOutput,
) (*s3Storage, *recordingS3ObjectClient, storageReferenceContext) {
	t.Helper()
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x34}, 32)})
	client := &recordingS3ObjectClient{headOutput: head, headErr: headErr, putOutput: put}
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "openbao/transit/zapna-uploads", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
	}, client, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x35}, 32)), time.Now)
	if err != nil {
		t.Fatalf("new processed-variant storage: %v", err)
	}
	return storage, client, storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindProductImage, Phase: storageReferenceFinalized,
	}
}

func TestS3StorageReusesExactDeterministicProcessedVariantAcrossRetry(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x31}, 32)})
	const digest = "abababababababababababababababababababababababababababababababab"
	client := &recordingS3ObjectClient{
		headOutput: &s3.HeadObjectOutput{
			ContentLength: aws.Int64(3), ContentType: aws.String(MIMEImagePNG), VersionId: aws.String("existing-version"),
			ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 32))),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms, SSEKMSKeyId: aws.String("kms-key"),
			Metadata: map[string]string{
				"content-sha256": digest,
				"kind":           string(KindProductImage),
				"variant":        string(VariantThumbnail),
			},
		},
		deleteOutput: &s3.DeleteObjectOutput{},
	}
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
	}, client, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x32}, 32)), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindProductImage, Phase: storageReferenceFinalized,
	}
	result, err := storage.PutProcessedVariant(context.Background(), refContext, processedVariantWrite{
		Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: digest, Body: strings.NewReader("png"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created || client.putInput != nil {
		t.Fatalf("reuse result=%+v put=%#v", result, client.putInput)
	}
}

func TestProcessedVariantIdentityIsStableAcrossWorkerTakeover(t *testing.T) {
	refContext := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindProductImage, Phase: storageReferenceFinalized,
	}
	first := processedVariantWrite{Name: VariantThumbnail, SHA256: strings.Repeat("ab", 32)}
	second := first
	firstKey, err := processedVariantObjectKey("variants", refContext, first)
	if err != nil {
		t.Fatal(err)
	}
	secondKey, err := processedVariantObjectKey("variants", refContext, second)
	if err != nil {
		t.Fatal(err)
	}
	if firstKey != secondKey {
		t.Fatalf("worker takeover changed deterministic retry identity: %q/%q", firstKey, secondKey)
	}
}

func TestS3StorageRejectsProcessedVariantWithoutExactFinalizedContext(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x31}, 32)})
	client := &recordingS3ObjectClient{
		headErr:   &smithy.GenericAPIError{Code: "NotFound", Message: "missing"},
		putOutput: &s3.PutObjectOutput{VersionId: aws.String("variant-version")},
	}
	storage, err := newS3Storage(S3StorageConfig{
		Region: "ap-south-1", Bucket: "private", KMSKeyID: "kms-key", RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", AddressingStyle: S3AddressingVirtualHosted,
	}, client, &recordingPostPresigner{}, keyring, bytes.NewReader(bytes.Repeat([]byte{0x32}, 32)), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	valid := storageReferenceContext{
		Scope:    Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"},
		UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindProductImage, Phase: storageReferenceFinalized,
	}
	variant := processedVariantWrite{Name: VariantThumbnail, ContentType: MIMEImagePNG, SizeBytes: 3, SHA256: strings.Repeat("ab", 32), Body: strings.NewReader("png")}
	for _, test := range []struct {
		name   string
		mutate func(*storageReferenceContext)
	}{
		{name: "missing tenant", mutate: func(context *storageReferenceContext) { context.Scope.TenantID = "" }},
		{name: "missing store", mutate: func(context *storageReferenceContext) { context.Scope.StoreID = "" }},
		{name: "missing outlet", mutate: func(context *storageReferenceContext) { context.Scope.OutletID = "" }},
		{name: "missing upload", mutate: func(context *storageReferenceContext) { context.UploadID = "" }},
		{name: "non-canonical upload", mutate: func(context *storageReferenceContext) { context.UploadID = " upload " }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			client.putInput = nil
			if _, err := storage.PutProcessedVariant(context.Background(), candidate, variant); !errors.Is(err, errStorageReferenceInvalid) {
				t.Fatalf("PutProcessedVariant error = %v", err)
			}
			if client.putInput != nil {
				t.Fatal("invalid context reached object storage")
			}
		})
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
	headInputs   []*s3.HeadObjectInput
	headOutputs  []*s3.HeadObjectOutput
	headErrs     []error
	headOutput   *s3.HeadObjectOutput
	headErr      error
	getInput     *s3.GetObjectInput
	getOutput    *s3.GetObjectOutput
	getErr       error
	deleteInput  *s3.DeleteObjectInput
	deleteOutput *s3.DeleteObjectOutput
	deleteErr    error
	putInput     *s3.PutObjectInput
	putOutput    *s3.PutObjectOutput
	putErr       error
}

func (client *recordingS3ObjectClient) HeadObject(_ context.Context, input *s3.HeadObjectInput, _ ...func(*s3.Options)) (*s3.HeadObjectOutput, error) {
	client.headInput = input
	client.headInputs = append(client.headInputs, input)
	if len(client.headOutputs) > 0 || len(client.headErrs) > 0 {
		index := len(client.headInputs) - 1
		var output *s3.HeadObjectOutput
		var err error
		if index < len(client.headOutputs) {
			output = client.headOutputs[index]
		}
		if index < len(client.headErrs) {
			err = client.headErrs[index]
		}
		return output, err
	}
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

func (client *recordingS3ObjectClient) PutObject(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	client.putInput = input
	return client.putOutput, client.putErr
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

func containsPostMapCondition(conditions []any, key string, value string) bool {
	for _, condition := range conditions {
		candidate, ok := condition.(map[string]string)
		if ok && candidate[key] == value {
			return true
		}
	}
	return false
}

func stringPointer(value string) *string { return &value }
func int64Pointer(value int64) *int64    { return &value }

type trackingReadCloser struct {
	io.Reader
	closed bool
}

func (reader *trackingReadCloser) Close() error {
	reader.closed = true
	return nil
}
