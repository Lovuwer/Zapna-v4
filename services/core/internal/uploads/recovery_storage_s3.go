package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type s3RecoveryObjectClient interface {
	s3ObjectClient
	ListObjectVersions(context.Context, *s3.ListObjectVersionsInput, ...func(*s3.Options)) (*s3.ListObjectVersionsOutput, error)
}

type S3RecoveryAdapter struct {
	*s3Storage
	recoveryClient s3RecoveryObjectClient
	cleanupMu      sync.Mutex
	cleanup        map[string]restoredVersionHandle
}

type restoredVersionHandle struct {
	reference storageReference
	created   bool
}

var (
	_ recoveryStorageAdapter = (*S3RecoveryAdapter)(nil)
	_ recoveryExportStorage  = (*S3RecoveryAdapter)(nil)
)

func NewS3RecoveryAdapter(
	ctx context.Context,
	config S3StorageConfig,
	keyring *StorageReferenceKeyring,
) (*S3RecoveryAdapter, error) {
	ordinary, err := NewS3Storage(ctx, config, keyring)
	if err != nil {
		return nil, err
	}
	storage, ok := ordinary.(*s3Storage)
	if !ok {
		return nil, errS3StorageConfiguration
	}
	return newS3RecoveryAdapter(storage)
}

func newS3RecoveryAdapter(storage *s3Storage) (*S3RecoveryAdapter, error) {
	if storage == nil || storage.keyring == nil {
		return nil, errS3StorageConfiguration
	}
	client, ok := storage.client.(s3RecoveryObjectClient)
	if !ok {
		return nil, errS3StorageConfiguration
	}
	return &S3RecoveryAdapter{
		s3Storage: storage, recoveryClient: client, cleanup: make(map[string]restoredVersionHandle),
	}, nil
}

func (adapter *S3RecoveryAdapter) ValidateRecoveryTarget(
	ctx context.Context,
	scope Scope,
	requireEmpty bool,
) error {
	if adapter == nil || adapter.recoveryClient == nil || !scope.CanonicalUUIDs() {
		return ErrRecoveryProvider
	}
	for _, prefix := range []string{adapter.config.RawPrefix + "/", adapter.config.VariantPrefix + "/"} {
		keyMarker := ""
		versionMarker := ""
		for {
			input := &s3.ListObjectVersionsInput{
				Bucket: aws.String(adapter.config.Bucket), Prefix: aws.String(prefix),
			}
			if keyMarker != "" {
				input.KeyMarker = aws.String(keyMarker)
				input.VersionIdMarker = aws.String(versionMarker)
			}
			output, err := adapter.recoveryClient.ListObjectVersions(ctx, input)
			if err != nil || output == nil || len(output.DeleteMarkers) != 0 {
				return ErrRecoveryProvider
			}
			if requireEmpty && len(output.Versions) != 0 {
				return ErrRecoveryProvider
			}
			if !requireEmpty {
				for _, version := range output.Versions {
					if !adapter.compatibleRecoveryTargetVersion(ctx, scope, prefix, version) {
						return ErrRecoveryProvider
					}
				}
			}
			if !aws.ToBool(output.IsTruncated) {
				break
			}
			nextKey := aws.ToString(output.NextKeyMarker)
			nextVersion := aws.ToString(output.NextVersionIdMarker)
			if !boundedExact(nextKey, 1024) || !validImmutableProviderVersion(nextVersion) ||
				(nextKey == keyMarker && nextVersion == versionMarker) {
				return ErrRecoveryProvider
			}
			keyMarker, versionMarker = nextKey, nextVersion
		}
	}
	return nil
}

func (adapter *S3RecoveryAdapter) compatibleRecoveryTargetVersion(
	ctx context.Context,
	scope Scope,
	prefix string,
	version types.ObjectVersion,
) bool {
	key := aws.ToString(version.Key)
	versionID := aws.ToString(version.VersionId)
	if !aws.ToBool(version.IsLatest) || !validImmutableProviderVersion(versionID) ||
		!canonicalRecoveryTargetKey(adapter.config, prefix, key) {
		return false
	}
	output, err := adapter.recoveryClient.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(adapter.config.Bucket), Key: aws.String(key),
		VersionId: aws.String(versionID), ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || output == nil ||
		output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		!kmsKeyAuthorityMatches(adapter.config, aws.ToString(output.SSEKMSKeyId)) {
		return false
	}
	if prefix == adapter.config.RawPrefix+"/" {
		return output.Metadata["tenant-id"] == scope.TenantID &&
			output.Metadata["store-id"] == scope.StoreID &&
			output.Metadata["outlet-id"] == scope.OutletID
	}
	return validProcessedVariantContentType(aws.ToString(output.ContentType)) &&
		output.ContentLength != nil && *output.ContentLength > 0 &&
		validLowercaseSHA256(output.Metadata["content-sha256"])
}

func canonicalRecoveryTargetKey(config S3StorageConfig, prefix string, key string) bool {
	var expected string
	switch prefix {
	case config.RawPrefix + "/":
		expected = config.RawPrefix + "/recovery/"
	case config.VariantPrefix + "/":
		expected = config.VariantPrefix + "/staging/"
	default:
		return false
	}
	return strings.HasPrefix(key, expected) && validLowercaseSHA256(strings.TrimPrefix(key, expected))
}

func (adapter *S3RecoveryAdapter) RestorePending(
	ctx context.Context,
	referenceContext storageReferenceContext,
	input PendingRestoreInput,
) ([]byte, error) {
	if referenceContext.Phase != storageReferencePending ||
		input.DeclaredContentType != input.Object.ContentType {
		return nil, ErrRecoveryProvider
	}
	return adapter.restoreRaw(ctx, referenceContext, input.Object)
}

func (adapter *S3RecoveryAdapter) RestoreAbsentPending(
	ctx context.Context,
	referenceContext storageReferenceContext,
) ([]byte, error) {
	if adapter == nil || adapter.recoveryClient == nil || adapter.keyring == nil ||
		ctx == nil || referenceContext.Phase != storageReferencePending ||
		validateStorageReferenceContext(referenceContext) != nil {
		return nil, ErrRecoveryProvider
	}
	objectKey, err := recoveryAbsentPendingObjectKey(adapter.config.RawPrefix, referenceContext)
	if err != nil {
		return nil, ErrRecoveryProvider
	}
	reference := storageReference{
		Provider: "s3", Bucket: adapter.config.Bucket, ObjectKey: objectKey,
	}
	sealed, err := adapter.keyring.seal(referenceContext, reference)
	if err != nil {
		return nil, ErrRecoveryProvider
	}
	observation, err := adapter.ObservePending(
		ctx,
		referenceContext,
		sealed,
		MaxBytesForKind(referenceContext.Kind),
	)
	if err != nil || observation.Present {
		return nil, ErrRecoveryProvider
	}
	return sealed, nil
}

func (adapter *S3RecoveryAdapter) RestoreFinalized(
	ctx context.Context,
	referenceContext storageReferenceContext,
	input RecoveryObjectInput,
) ([]byte, error) {
	if referenceContext.Phase != storageReferenceFinalized {
		return nil, ErrRecoveryProvider
	}
	return adapter.restoreRaw(ctx, referenceContext, input)
}

func (adapter *S3RecoveryAdapter) restoreRaw(
	ctx context.Context,
	referenceContext storageReferenceContext,
	input RecoveryObjectInput,
) ([]byte, error) {
	if adapter == nil || adapter.recoveryClient == nil || adapter.keyring == nil ||
		validateStorageReferenceContext(referenceContext) != nil ||
		!input.Present || input.Body == nil ||
		input.SizeBytes < 1 || input.SizeBytes > MaxBytesForKind(referenceContext.Kind) ||
		!validLowercaseSHA256(input.SHA256) ||
		!validRecoveryContentType(referenceContext.Kind, "", input.ContentType) {
		return nil, ErrRecoveryProvider
	}
	objectKey, err := recoveryRawObjectKey(adapter.config.RawPrefix, referenceContext, input.SHA256)
	if err != nil {
		return nil, ErrRecoveryProvider
	}
	pendingContext := referenceContext
	pendingContext.Phase = storageReferencePending
	pendingReference := storageReference{
		Provider: "s3", Bucket: adapter.config.Bucket, ObjectKey: objectKey,
	}
	pendingEnvelope, err := adapter.keyring.seal(pendingContext, pendingReference)
	if err != nil {
		return nil, ErrRecoveryProvider
	}

	observation, observeErr := adapter.ObservePending(
		ctx, pendingContext, pendingEnvelope, MaxBytesForKind(referenceContext.Kind),
	)
	createdVersion := ""
	if observeErr != nil {
		return nil, ErrRecoveryProvider
	}
	if !observation.Present {
		digest, _ := hex.DecodeString(input.SHA256)
		output, putErr := adapter.recoveryClient.PutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(adapter.config.Bucket), Key: aws.String(objectKey),
			Body: input.Body, ACL: types.ObjectCannedACLPrivate,
			ContentType: aws.String(input.ContentType), ContentLength: aws.Int64(input.SizeBytes),
			ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(digest)),
			ServerSideEncryption: types.ServerSideEncryptionAwsKms,
			SSEKMSKeyId:          aws.String(adapter.config.KMSKeyID),
			Metadata:             recoveryRawObjectMetadata(referenceContext),
		})
		if output != nil && validImmutableProviderVersion(aws.ToString(output.VersionId)) {
			createdVersion = aws.ToString(output.VersionId)
		}
		if putErr != nil || output == nil || createdVersion == "" ||
			output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
			!kmsKeyAuthorityMatches(adapter.config, aws.ToString(output.SSEKMSKeyId)) {
			adapter.cleanupCreatedVersion(ctx, pendingReference, createdVersion)
			return nil, ErrRecoveryProvider
		}
		observation, observeErr = adapter.observePendingVersion(
			ctx, pendingContext, pendingEnvelope, createdVersion, MaxBytesForKind(referenceContext.Kind),
		)
	}
	if observeErr != nil || !observation.Present ||
		(createdVersion != "" && observation.VersionID != createdVersion) ||
		observation.ContentType != input.ContentType ||
		observation.SizeBytes != input.SizeBytes ||
		observation.SHA256 != input.SHA256 {
		adapter.cleanupCreatedVersion(ctx, pendingReference, createdVersion)
		return nil, ErrRecoveryProvider
	}
	reader, err := adapter.OpenPendingExact(
		ctx, pendingContext, pendingEnvelope, observation.VersionID, MaxBytesForKind(referenceContext.Kind),
	)
	if err != nil || !recoveryBodyMatches(reader, input.SizeBytes, input.SHA256) {
		adapter.cleanupCreatedVersion(ctx, pendingReference, createdVersion)
		return nil, ErrRecoveryProvider
	}
	sealed := pendingEnvelope
	if referenceContext.Phase == storageReferenceFinalized {
		sealed, err = adapter.keyring.seal(referenceContext, storageReference{
			Provider: "s3", Bucket: adapter.config.Bucket,
			ObjectKey: objectKey, VersionID: observation.VersionID,
		})
		if err != nil {
			adapter.cleanupCreatedVersion(ctx, pendingReference, createdVersion)
			return nil, ErrRecoveryProvider
		}
	}
	adapter.rememberRestored(sealed, storageReference{
		Provider: "s3", Bucket: adapter.config.Bucket,
		ObjectKey: objectKey, VersionID: observation.VersionID,
	}, createdVersion != "")
	return sealed, nil
}

func (adapter *S3RecoveryAdapter) RestoreProcessedVariant(
	ctx context.Context,
	referenceContext variantStorageReferenceContext,
	input RecoveryObjectInput,
) ([]byte, error) {
	if adapter == nil || input.Body == nil || !input.Present ||
		input.SHA256 != referenceContext.SHA256 {
		return nil, ErrRecoveryProvider
	}
	result, err := adapter.PutProcessedVariant(ctx, storageReferenceContext{
		Scope: referenceContext.Scope, UploadID: referenceContext.UploadID,
		Kind: KindProductImage, Phase: storageReferenceFinalized,
	}, processedVariantWrite{
		Name: referenceContext.VariantName, Body: input.Body, SizeBytes: input.SizeBytes,
		SHA256: input.SHA256, ContentType: input.ContentType,
	})
	if err != nil || len(result.StorageReferenceEnvelope) == 0 {
		return nil, ErrRecoveryProvider
	}
	observedContext := referenceContext
	observedContext.PublicRef = result.PublicReference
	observedContext.OpaqueRef = result.OpaqueReference
	reference, err := adapter.keyring.openVariant(observedContext, result.StorageReferenceEnvelope)
	if err != nil {
		return nil, ErrRecoveryProvider
	}
	if result.PublicReference != referenceContext.PublicRef ||
		result.OpaqueReference != referenceContext.OpaqueRef {
		if result.Created {
			adapter.cleanupCreatedVersion(ctx, reference, reference.VersionID)
		}
		return nil, ErrRecoveryProvider
	}
	opened, err := adapter.OpenProcessedVariant(
		ctx, referenceContext, result.StorageReferenceEnvelope, MaxProductImageBytes,
	)
	if err != nil || opened.ContentType != input.ContentType ||
		opened.ContentLength != input.SizeBytes || opened.SHA256 != input.SHA256 ||
		!recoveryBodyMatches(opened.Body, input.SizeBytes, input.SHA256) {
		if result.Created {
			adapter.cleanupCreatedVersion(ctx, reference, reference.VersionID)
		}
		return nil, ErrRecoveryProvider
	}
	adapter.rememberRestored(result.StorageReferenceEnvelope, reference, result.Created)
	return result.StorageReferenceEnvelope, nil
}

func (adapter *S3RecoveryAdapter) ObservePending(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
	maximumBytes int64,
) (recoveryPendingObservation, error) {
	return adapter.observePendingVersion(ctx, referenceContext, sealedReference, "", maximumBytes)
}

func (adapter *S3RecoveryAdapter) observePendingVersion(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
	versionID string,
	maximumBytes int64,
) (recoveryPendingObservation, error) {
	if adapter == nil || adapter.recoveryClient == nil || adapter.keyring == nil ||
		referenceContext.Phase != storageReferencePending ||
		(versionID != "" && !validImmutableProviderVersion(versionID)) ||
		maximumBytes < 1 || maximumBytes > MaxBytesForKind(referenceContext.Kind) {
		return recoveryPendingObservation{}, ErrRecoveryProvider
	}
	reference, err := adapter.keyring.open(referenceContext, sealedReference)
	if err != nil || reference.Bucket != adapter.config.Bucket ||
		!strings.HasPrefix(reference.ObjectKey, adapter.config.RawPrefix+"/") {
		return recoveryPendingObservation{}, ErrRecoveryProvider
	}
	input := &s3.HeadObjectInput{
		Bucket: aws.String(reference.Bucket), Key: aws.String(reference.ObjectKey),
		ChecksumMode: types.ChecksumModeEnabled,
	}
	if versionID != "" {
		input.VersionId = aws.String(versionID)
	}
	output, err := adapter.recoveryClient.HeadObject(ctx, input)
	if isS3NotFound(err) {
		return recoveryPendingObservation{}, nil
	}
	if err != nil || output == nil || output.ContentLength == nil ||
		*output.ContentLength < 1 || *output.ContentLength > maximumBytes ||
		!validImmutableProviderVersion(aws.ToString(output.VersionId)) ||
		(versionID != "" && aws.ToString(output.VersionId) != versionID) ||
		output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		!kmsKeyAuthorityMatches(adapter.config, aws.ToString(output.SSEKMSKeyId)) ||
		!validRecoveryContentType(referenceContext.Kind, "", aws.ToString(output.ContentType)) ||
		!inspectionMetadataMatches(output.Metadata, referenceContext) {
		return recoveryPendingObservation{}, ErrRecoveryProvider
	}
	digest, err := base64.StdEncoding.DecodeString(aws.ToString(output.ChecksumSHA256))
	if err != nil || len(digest) != sha256.Size {
		return recoveryPendingObservation{}, ErrRecoveryProvider
	}
	return recoveryPendingObservation{
		Present: true, VersionID: aws.ToString(output.VersionId),
		ContentType: aws.ToString(output.ContentType), SizeBytes: *output.ContentLength,
		SHA256: hex.EncodeToString(digest),
	}, nil
}

func (adapter *S3RecoveryAdapter) OpenPendingExact(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
	versionID string,
	maximumBytes int64,
) (io.ReadCloser, error) {
	if adapter == nil || adapter.recoveryClient == nil || adapter.keyring == nil ||
		referenceContext.Phase != storageReferencePending ||
		!validImmutableProviderVersion(versionID) ||
		maximumBytes < 1 || maximumBytes > MaxBytesForKind(referenceContext.Kind) {
		return nil, ErrRecoveryProvider
	}
	reference, err := adapter.keyring.open(referenceContext, sealedReference)
	if err != nil || reference.Bucket != adapter.config.Bucket ||
		!strings.HasPrefix(reference.ObjectKey, adapter.config.RawPrefix+"/") {
		return nil, ErrRecoveryProvider
	}
	output, err := adapter.recoveryClient.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(reference.Bucket), Key: aws.String(reference.ObjectKey),
		VersionId: aws.String(versionID), ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || !recoveryRawGetMatches(adapter.config, referenceContext, output, versionID, maximumBytes) {
		if output != nil && output.Body != nil {
			_ = output.Body.Close()
		}
		return nil, ErrRecoveryProvider
	}
	return &boundedReadCloser{
		Reader: io.LimitReader(output.Body, maximumBytes+1), closer: output.Body,
	}, nil
}

func recoveryRawGetMatches(
	config S3StorageConfig,
	referenceContext storageReferenceContext,
	output *s3.GetObjectOutput,
	versionID string,
	maximumBytes int64,
) bool {
	if output == nil || output.Body == nil || output.ContentLength == nil ||
		*output.ContentLength < 1 || *output.ContentLength > maximumBytes {
		return false
	}
	return aws.ToString(output.VersionId) == versionID &&
		output.ServerSideEncryption == types.ServerSideEncryptionAwsKms &&
		kmsKeyAuthorityMatches(config, aws.ToString(output.SSEKMSKeyId)) &&
		validRecoveryContentType(referenceContext.Kind, "", aws.ToString(output.ContentType)) &&
		validProviderChecksum(aws.ToString(output.ChecksumSHA256)) &&
		inspectionMetadataMatches(output.Metadata, referenceContext)
}

func (adapter *S3RecoveryAdapter) DiscardRestored(ctx context.Context, sealed []byte) error {
	if adapter == nil || len(sealed) == 0 {
		return ErrRecoveryCleanup
	}
	key := string(sealed)
	adapter.cleanupMu.Lock()
	handle, ok := adapter.cleanup[key]
	if ok && !handle.created {
		delete(adapter.cleanup, key)
	}
	adapter.cleanupMu.Unlock()
	if !ok || !handle.created ||
		adapter.deleteReferenceVersion(ctx, handle.reference, handle.reference.VersionID) != nil {
		return ErrRecoveryCleanup
	}
	adapter.cleanupMu.Lock()
	delete(adapter.cleanup, key)
	adapter.cleanupMu.Unlock()
	return nil
}

func (adapter *S3RecoveryAdapter) rememberRestored(
	sealed []byte,
	reference storageReference,
	created bool,
) {
	adapter.cleanupMu.Lock()
	adapter.cleanup[string(sealed)] = restoredVersionHandle{reference: reference, created: created}
	adapter.cleanupMu.Unlock()
}

func (adapter *S3RecoveryAdapter) cleanupCreatedVersion(
	ctx context.Context,
	reference storageReference,
	versionID string,
) {
	if validImmutableProviderVersion(versionID) {
		_ = adapter.deleteReferenceVersion(ctx, reference, versionID)
	}
}

func recoveryRawObjectKey(
	prefix string,
	referenceContext storageReferenceContext,
	contentSHA256 string,
) (string, error) {
	if !canonicalObjectPrefix(prefix) ||
		validateStorageReferenceContext(referenceContext) != nil ||
		!validLowercaseSHA256(contentSHA256) {
		return "", ErrRecoveryProvider
	}
	digest := sha256.New()
	for _, field := range []string{
		"zapna.upload.recovery-raw-object.v1",
		referenceContext.Scope.TenantID,
		referenceContext.Scope.StoreID,
		referenceContext.Scope.OutletID,
		referenceContext.UploadID,
		string(referenceContext.Kind),
		string(referenceContext.Phase),
		contentSHA256,
	} {
		if err := writeUint32Bytes(digest, []byte(field)); err != nil {
			return "", ErrRecoveryProvider
		}
	}
	return prefix + "/recovery/" + hex.EncodeToString(digest.Sum(nil)), nil
}

func recoveryAbsentPendingObjectKey(
	prefix string,
	referenceContext storageReferenceContext,
) (string, error) {
	if !canonicalObjectPrefix(prefix) ||
		referenceContext.Phase != storageReferencePending ||
		validateStorageReferenceContext(referenceContext) != nil {
		return "", ErrRecoveryProvider
	}
	digest := sha256.New()
	for _, field := range []string{
		"zapna.upload.recovery-absent-pending.v1",
		referenceContext.Scope.TenantID,
		referenceContext.Scope.StoreID,
		referenceContext.Scope.OutletID,
		referenceContext.UploadID,
		string(referenceContext.Kind),
	} {
		if err := writeUint32Bytes(digest, []byte(field)); err != nil {
			return "", ErrRecoveryProvider
		}
	}
	return prefix + "/recovery/" + hex.EncodeToString(digest.Sum(nil)), nil
}

func recoveryRawObjectMetadata(referenceContext storageReferenceContext) map[string]string {
	return map[string]string{
		"tenant-id": referenceContext.Scope.TenantID,
		"store-id":  referenceContext.Scope.StoreID,
		"outlet-id": referenceContext.Scope.OutletID,
		"upload-id": referenceContext.UploadID,
		"kind":      string(referenceContext.Kind),
	}
}

func recoveryBodyMatches(reader io.ReadCloser, expectedSize int64, expectedSHA256 string) bool {
	if reader == nil {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(reader, expectedSize+1))
	closeErr := reader.Close()
	if err != nil || closeErr != nil || int64(len(body)) != expectedSize {
		return false
	}
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:]) == expectedSHA256
}
