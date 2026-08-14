package uploads

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/zapna/core/internal/transporttls"
)

var errS3StorageOperation = errors.New("S3 upload storage operation failed")

const maxProcessedVariantETagBytes = 1024

type s3PostPresigner interface {
	PresignPostObject(ctx context.Context, input *s3.PutObjectInput, optionFunctions ...func(*s3.PresignPostOptions)) (*s3.PresignedPostRequest, error)
}

type s3ObjectClient interface {
	HeadObject(ctx context.Context, input *s3.HeadObjectInput, optionFunctions ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(ctx context.Context, input *s3.GetObjectInput, optionFunctions ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	DeleteObject(ctx context.Context, input *s3.DeleteObjectInput, optionFunctions ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
	PutObject(ctx context.Context, input *s3.PutObjectInput, optionFunctions ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

type s3Storage struct {
	config    S3StorageConfig
	client    s3ObjectClient
	presigner s3PostPresigner
	keyring   *storageReferenceKeyring
	random    io.Reader
	now       func() time.Time
}

func NewS3Storage(ctx context.Context, storageConfig S3StorageConfig, keyring *StorageReferenceKeyring) (UploadStorage, error) {
	if err := validateS3StorageConfig(storageConfig); err != nil {
		return nil, err
	}
	httpClient, err := transporttls.NewClient(storageConfig.TLSCAFile)
	if err != nil {
		return nil, fmt.Errorf("%w: TLS client", errS3StorageConfiguration)
	}
	awsConfig, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(storageConfig.Region),
		awsconfig.WithHTTPClient(httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: load default credentials", errS3StorageConfiguration)
	}
	client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		applyS3StorageClientOptions(storageConfig, options)
	})
	return newS3Storage(
		storageConfig,
		client,
		s3.NewPresignClient(client),
		keyring,
		rand.Reader,
		time.Now,
	)
}

func applyS3StorageClientOptions(config S3StorageConfig, options *s3.Options) {
	if options == nil {
		return
	}
	options.UsePathStyle = config.AddressingStyle == S3AddressingPath
	if config.Endpoint != "" {
		options.BaseEndpoint = aws.String(config.Endpoint)
	}
}

func newS3Storage(
	config S3StorageConfig,
	client s3ObjectClient,
	presigner s3PostPresigner,
	keyring *storageReferenceKeyring,
	random io.Reader,
	now func() time.Time,
) (*s3Storage, error) {
	if err := validateS3StorageConfig(config); err != nil {
		return nil, err
	}
	if presigner == nil || keyring == nil || random == nil || now == nil {
		return nil, errS3StorageConfiguration
	}
	return &s3Storage{
		config:    config,
		client:    client,
		presigner: presigner,
		keyring:   keyring,
		random:    random,
		now:       now,
	}, nil
}

func (storage *s3Storage) InspectPending(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
) (uploadObjectInspection, error) {
	if storage == nil || storage.client == nil || storage.keyring == nil {
		return uploadObjectInspection{}, errS3StorageConfiguration
	}
	if referenceContext.Phase != storageReferencePending {
		return uploadObjectInspection{}, errStorageReferenceInvalid
	}
	reference, err := storage.keyring.open(referenceContext, sealedReference)
	if err != nil {
		return uploadObjectInspection{}, err
	}
	output, err := storage.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket:       aws.String(reference.Bucket),
		Key:          aws.String(reference.ObjectKey),
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || output == nil ||
		output.VersionId == nil || !validImmutableProviderVersion(*output.VersionId) ||
		output.ContentLength == nil || *output.ContentLength < 0 ||
		output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		!kmsKeyAuthorityMatches(storage.config, aws.ToString(output.SSEKMSKeyId)) ||
		!validProviderChecksum(aws.ToString(output.ChecksumSHA256)) ||
		!inspectionMetadataMatches(output.Metadata, referenceContext) {
		return uploadObjectInspection{}, fmt.Errorf("%w: inspect object", errS3StorageOperation)
	}
	metadata := make(map[string]string, len(output.Metadata))
	for key, value := range output.Metadata {
		metadata[key] = value
	}
	return uploadObjectInspection{
		VersionID:            *output.VersionId,
		ContentLength:        *output.ContentLength,
		DeclaredContentType:  aws.ToString(output.ContentType),
		DeclaredChecksum:     aws.ToString(output.ChecksumSHA256),
		ServerSideEncryption: string(output.ServerSideEncryption),
		KMSKeyID:             aws.ToString(output.SSEKMSKeyId),
		DeclaredMetadata:     metadata,
	}, nil
}

func kmsKeyAuthorityMatches(config S3StorageConfig, observed string) bool {
	return exactNonEmpty(config.KMSKeyID) && exactNonEmpty(observed) && observed == config.KMSKeyID
}

func validProviderChecksum(value string) bool {
	digest, err := base64.StdEncoding.DecodeString(value)
	return err == nil && len(digest) == 32 && base64.StdEncoding.EncodeToString(digest) == value
}

func inspectionMetadataMatches(metadata map[string]string, referenceContext storageReferenceContext) bool {
	if len(metadata) != 5 {
		return false
	}
	expected := map[string]string{
		"tenant-id": referenceContext.Scope.TenantID,
		"store-id":  referenceContext.Scope.StoreID,
		"outlet-id": referenceContext.Scope.OutletID,
		"upload-id": referenceContext.UploadID,
		"kind":      string(referenceContext.Kind),
	}
	for key, value := range expected {
		if metadata[key] != value {
			return false
		}
	}
	return true
}

func (storage *s3Storage) SealFinalizedReference(
	pendingContext storageReferenceContext,
	finalizedContext storageReferenceContext,
	sealedPending []byte,
	versionID string,
) ([]byte, error) {
	if storage == nil || storage.keyring == nil ||
		pendingContext.Phase != storageReferencePending ||
		finalizedContext.Phase != storageReferenceFinalized ||
		!pendingContext.Scope.Matches(finalizedContext.Scope) ||
		pendingContext.UploadID != finalizedContext.UploadID ||
		pendingContext.Kind != finalizedContext.Kind ||
		!validImmutableProviderVersion(versionID) {
		return nil, errStorageReferenceInvalid
	}
	reference, err := storage.keyring.open(pendingContext, sealedPending)
	if err != nil {
		return nil, err
	}
	reference.VersionID = versionID
	return storage.keyring.seal(finalizedContext, reference)
}

func (storage *s3Storage) OpenFinalized(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
	maximumBytes int64,
) (io.ReadCloser, error) {
	if storage == nil || storage.client == nil || storage.keyring == nil {
		return nil, errS3StorageConfiguration
	}
	if referenceContext.Phase != storageReferenceFinalized || maximumBytes <= 0 {
		return nil, errStorageReferenceInvalid
	}
	reference, err := storage.keyring.open(referenceContext, sealedReference)
	if err != nil {
		return nil, err
	}
	output, err := storage.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket:       aws.String(reference.Bucket),
		Key:          aws.String(reference.ObjectKey),
		VersionId:    aws.String(reference.VersionID),
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || output == nil || output.Body == nil {
		return nil, fmt.Errorf("%w: open object version", errS3StorageOperation)
	}
	if output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		!kmsKeyAuthorityMatches(storage.config, aws.ToString(output.SSEKMSKeyId)) {
		_ = output.Body.Close()
		return nil, fmt.Errorf("%w: open object version", errS3StorageOperation)
	}
	return &boundedReadCloser{
		Reader: io.LimitReader(output.Body, maximumBytes+1),
		closer: output.Body,
	}, nil
}

func (storage *s3Storage) DeleteFinalized(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
) error {
	if storage == nil || storage.client == nil || storage.keyring == nil {
		return errS3StorageConfiguration
	}
	if referenceContext.Phase != storageReferenceFinalized {
		return errStorageReferenceInvalid
	}
	reference, err := storage.keyring.open(referenceContext, sealedReference)
	if err != nil {
		return err
	}
	return storage.deleteReferenceVersion(ctx, reference, reference.VersionID)
}

func (storage *s3Storage) AbandonPending(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
	versionID string,
) error {
	if storage == nil || storage.client == nil || storage.keyring == nil {
		return errS3StorageConfiguration
	}
	if referenceContext.Phase != storageReferencePending || !validImmutableProviderVersion(versionID) {
		return errStorageReferenceInvalid
	}
	reference, err := storage.keyring.open(referenceContext, sealedReference)
	if err != nil {
		return err
	}
	if reference.VersionID != "" {
		return errStorageReferenceInvalid
	}
	return storage.deleteReferenceVersion(ctx, reference, versionID)
}

func (storage *s3Storage) deleteReferenceVersion(ctx context.Context, reference storageReference, versionID string) error {
	if strings.TrimSpace(reference.Bucket) == "" || strings.TrimSpace(reference.ObjectKey) == "" ||
		!validImmutableProviderVersion(versionID) {
		return errStorageReferenceInvalid
	}
	_, err := storage.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket:    aws.String(reference.Bucket),
		Key:       aws.String(reference.ObjectKey),
		VersionId: aws.String(versionID),
	})
	if err != nil {
		return fmt.Errorf("%w: delete object version", errS3StorageOperation)
	}
	return nil
}

func (storage *s3Storage) PutProcessedVariant(
	ctx context.Context,
	referenceContext storageReferenceContext,
	variant processedVariantWrite,
) (processedVariantWriteResult, error) {
	if storage == nil || storage.client == nil ||
		validateStorageReferenceContext(referenceContext) != nil ||
		referenceContext.Phase != storageReferenceFinalized || referenceContext.Kind != KindProductImage ||
		variant.Body == nil || variant.SizeBytes <= 0 || variant.SizeBytes > MaxProductImageBytes ||
		(variant.ContentType != MIMEImageJPEG && variant.ContentType != MIMEImagePNG) ||
		!validLowercaseSHA256(variant.SHA256) {
		return processedVariantWriteResult{}, errStorageReferenceInvalid
	}
	if _, ok := imageVariantSpec(variant.Name); !ok {
		return processedVariantWriteResult{}, errStorageReferenceInvalid
	}
	digest, err := hex.DecodeString(variant.SHA256)
	if err != nil {
		return processedVariantWriteResult{}, errStorageReferenceInvalid
	}
	objectKey, err := processedVariantObjectKey(storage.config.VariantPrefix, referenceContext, variant)
	if err != nil {
		return processedVariantWriteResult{}, err
	}
	publicReference := "/" + objectKey
	if storage.config.PublicBaseURL != "" {
		publicReference = strings.TrimRight(storage.config.PublicBaseURL, "/") + "/" + objectKey
	}
	existing, err := storage.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(storage.config.Bucket), Key: aws.String(objectKey),
	})
	if err == nil {
		if existing == nil ||
			existing.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
			!kmsKeyAuthorityMatches(storage.config, aws.ToString(existing.SSEKMSKeyId)) ||
			existing.ContentLength == nil || *existing.ContentLength != variant.SizeBytes ||
			existing.ContentType == nil || *existing.ContentType != variant.ContentType ||
			existing.Metadata["content-sha256"] != variant.SHA256 ||
			existing.Metadata["kind"] != string(referenceContext.Kind) ||
			existing.Metadata["variant"] != string(variant.Name) ||
			existing.VersionId == nil || !validImmutableProviderVersion(*existing.VersionId) {
			return processedVariantWriteResult{}, fmt.Errorf("%w: processed variant identity mismatch", errS3StorageOperation)
		}
		result, err := storage.headAndSealProcessedVariantAuthority(ctx, variantStorageReferenceContext{
			Scope: referenceContext.Scope, UploadID: referenceContext.UploadID, VariantName: variant.Name,
			SHA256: variant.SHA256, PublicRef: publicReference, OpaqueRef: processedVariantOpaqueReference(objectKey),
		}, objectKey, variant.ContentType, variant.SizeBytes, aws.ToString(existing.VersionId))
		if err != nil {
			return processedVariantWriteResult{}, err
		}
		result.Created = false
		return result, nil
	}
	if !isS3NotFound(err) {
		return processedVariantWriteResult{}, fmt.Errorf("%w: inspect processed variant", errS3StorageOperation)
	}
	output, err := storage.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:               aws.String(storage.config.Bucket),
		Key:                  aws.String(objectKey),
		Body:                 variant.Body,
		ContentType:          aws.String(variant.ContentType),
		ContentLength:        aws.Int64(variant.SizeBytes),
		ChecksumSHA256:       aws.String(base64.StdEncoding.EncodeToString(digest)),
		ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId:          aws.String(storage.config.KMSKeyID),
		Metadata: map[string]string{
			"kind":           string(referenceContext.Kind),
			"variant":        string(variant.Name),
			"content-sha256": variant.SHA256,
		},
	})
	if err != nil {
		return processedVariantWriteResult{}, fmt.Errorf("%w: put processed variant", errS3StorageOperation)
	}
	if output == nil || output.VersionId == nil || !validImmutableProviderVersion(*output.VersionId) ||
		output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		!kmsKeyAuthorityMatches(storage.config, aws.ToString(output.SSEKMSKeyId)) {
		deleteInput := &s3.DeleteObjectInput{
			Bucket: aws.String(storage.config.Bucket), Key: aws.String(objectKey),
		}
		if output != nil && output.VersionId != nil && *output.VersionId != "" {
			deleteInput.VersionId = aws.String(*output.VersionId)
		}
		cleanup := storage.cleanupRejectedProcessedVariant(ctx, deleteInput)
		return cleanup, fmt.Errorf("%w: processed variant confirmation unavailable", errS3StorageOperation)
	}
	result, authorityErr := storage.headAndSealProcessedVariantAuthority(ctx, variantStorageReferenceContext{
		Scope: referenceContext.Scope, UploadID: referenceContext.UploadID, VariantName: variant.Name,
		SHA256: variant.SHA256, PublicRef: publicReference, OpaqueRef: processedVariantOpaqueReference(objectKey),
	}, objectKey, variant.ContentType, variant.SizeBytes, aws.ToString(output.VersionId))
	if authorityErr != nil {
		cleanup := storage.cleanupRejectedProcessedVariant(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(storage.config.Bucket), Key: aws.String(objectKey), VersionId: output.VersionId,
		})
		return cleanup, authorityErr
	}
	result.Created = true
	return result, nil
}

func (storage *s3Storage) OpenProcessedVariant(
	ctx context.Context,
	referenceContext variantStorageReferenceContext,
	sealedReference []byte,
	maximumBytes int64,
) (processedVariantObject, error) {
	if storage == nil || storage.client == nil || storage.keyring == nil {
		return processedVariantObject{}, errS3StorageConfiguration
	}
	if validateVariantStorageReferenceContext(referenceContext) != nil ||
		maximumBytes <= 0 || maximumBytes > MaxProductImageBytes {
		return processedVariantObject{}, errStorageReferenceInvalid
	}
	reference, err := storage.keyring.openVariant(referenceContext, sealedReference)
	if err != nil {
		return processedVariantObject{}, err
	}
	output, err := storage.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket:       aws.String(reference.Bucket),
		Key:          aws.String(reference.ObjectKey),
		VersionId:    aws.String(reference.VersionID),
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil || output == nil || output.Body == nil {
		closeProcessedVariantProviderBody(output)
		return processedVariantObject{}, fmt.Errorf("%w: open processed variant", errS3StorageOperation)
	}
	if !processedVariantProviderAttributesMatch(storage.config, output, referenceContext, reference.VersionID, maximumBytes) {
		closeProcessedVariantProviderBody(output)
		return processedVariantObject{}, fmt.Errorf("%w: verify processed variant", errS3StorageOperation)
	}
	contentLength := aws.ToInt64(output.ContentLength)
	return processedVariantObject{
		ContentType:   aws.ToString(output.ContentType),
		ContentLength: contentLength,
		SHA256:        referenceContext.SHA256,
		ETag:          aws.ToString(output.ETag),
		Body: &boundedReadCloser{
			Reader: io.LimitReader(output.Body, contentLength+1),
			closer: output.Body,
		},
	}, nil
}

func processedVariantProviderAttributesMatch(
	config S3StorageConfig,
	output *s3.GetObjectOutput,
	referenceContext variantStorageReferenceContext,
	versionID string,
	maximumBytes int64,
) bool {
	if output == nil || output.ContentLength == nil {
		return false
	}
	observedVersion := aws.ToString(output.VersionId)
	return validImmutableProviderVersion(observedVersion) && observedVersion == versionID &&
		output.ServerSideEncryption == types.ServerSideEncryptionAwsKms &&
		kmsKeyAuthorityMatches(config, aws.ToString(output.SSEKMSKeyId)) &&
		validProcessedVariantContentType(aws.ToString(output.ContentType)) &&
		validProcessedVariantContentLength(*output.ContentLength, maximumBytes) &&
		processedVariantChecksumMatches(referenceContext.SHA256, aws.ToString(output.ChecksumSHA256)) &&
		processedVariantMetadataMatches(output.Metadata, referenceContext) &&
		validProcessedVariantStrongEntityTag(aws.ToString(output.ETag))
}

func validProcessedVariantStrongEntityTag(value string) bool {
	if len(value) < 3 || len(value) > maxProcessedVariantETagBytes ||
		value[0] != '"' || value[len(value)-1] != '"' {
		return false
	}
	for _, character := range []byte(value[1 : len(value)-1]) {
		if character < 0x21 || character > 0x7e || character == '"' {
			return false
		}
	}
	return true
}

func validProcessedVariantContentType(contentType string) bool {
	return contentType == MIMEImageJPEG || contentType == MIMEImagePNG
}

func validProcessedVariantContentLength(contentLength int64, maximumBytes int64) bool {
	return maximumBytes > 0 && maximumBytes <= MaxProductImageBytes &&
		contentLength > 0 && contentLength <= maximumBytes && contentLength <= MaxProductImageBytes
}

func processedVariantChecksumMatches(expectedSHA256 string, observed string) bool {
	digest, err := hex.DecodeString(expectedSHA256)
	return err == nil && len(digest) == sha256.Size &&
		observed == base64.StdEncoding.EncodeToString(digest)
}

func processedVariantMetadataMatches(metadata map[string]string, referenceContext variantStorageReferenceContext) bool {
	return len(metadata) == 3 &&
		metadata["content-sha256"] == referenceContext.SHA256 &&
		metadata["kind"] == string(KindProductImage) &&
		metadata["variant"] == string(referenceContext.VariantName)
}

func closeProcessedVariantProviderBody(output *s3.GetObjectOutput) {
	if output != nil && output.Body != nil {
		_ = output.Body.Close()
	}
}

func (storage *s3Storage) cleanupRejectedProcessedVariant(ctx context.Context, input *s3.DeleteObjectInput) processedVariantWriteResult {
	exactVersionDeleted := input != nil && input.VersionId != nil && validImmutableProviderVersion(aws.ToString(input.VersionId))
	if _, err := storage.client.DeleteObject(ctx, input); err != nil || !exactVersionDeleted {
		return processedVariantWriteResult{Created: true, retentionDisposition: processedVariantPossiblyRetained}
	}
	return processedVariantWriteResult{}
}

func (storage *s3Storage) ActivateProcessedVariant(
	ctx context.Context,
	referenceContext variantStorageReferenceContext,
) (processedVariantWriteResult, error) {
	if storage == nil || storage.client == nil || storage.keyring == nil ||
		validateVariantStorageReferenceContext(referenceContext) != nil {
		return processedVariantWriteResult{}, errStorageReferenceInvalid
	}
	objectKey, err := processedVariantObjectKey(storage.config.VariantPrefix, storageReferenceContext{
		Scope: referenceContext.Scope, UploadID: referenceContext.UploadID, Kind: KindProductImage, Phase: storageReferenceFinalized,
	}, processedVariantWrite{Name: referenceContext.VariantName, SHA256: referenceContext.SHA256})
	if err != nil {
		return processedVariantWriteResult{}, err
	}
	publicReference := "/" + objectKey
	if storage.config.PublicBaseURL != "" {
		publicReference = strings.TrimRight(storage.config.PublicBaseURL, "/") + "/" + objectKey
	}
	if referenceContext.PublicRef != publicReference || referenceContext.OpaqueRef != processedVariantOpaqueReference(objectKey) {
		return processedVariantWriteResult{}, errStorageReferenceInvalid
	}
	return storage.headAndSealProcessedVariantAuthority(ctx, referenceContext, objectKey, "", 0, "")
}

func (storage *s3Storage) headAndSealProcessedVariantAuthority(
	ctx context.Context,
	referenceContext variantStorageReferenceContext,
	objectKey string,
	expectedContentType string,
	expectedSize int64,
	versionID string,
) (processedVariantWriteResult, error) {
	if storage == nil || storage.client == nil || storage.keyring == nil ||
		validateVariantStorageReferenceContext(referenceContext) != nil ||
		!validProcessedVariantPublicReference(referenceContext.PublicRef, referenceContext.OpaqueRef) ||
		objectKey != storage.config.VariantPrefix+"/staging/"+referenceContext.OpaqueRef ||
		(versionID != "" && !validImmutableProviderVersion(versionID)) {
		return processedVariantWriteResult{}, errStorageReferenceInvalid
	}
	input := &s3.HeadObjectInput{
		Bucket: aws.String(storage.config.Bucket), Key: aws.String(objectKey), ChecksumMode: types.ChecksumModeEnabled,
	}
	if versionID != "" {
		input.VersionId = aws.String(versionID)
	}
	observed, err := storage.client.HeadObject(ctx, input)
	if err != nil {
		return processedVariantWriteResult{}, fmt.Errorf("%w: verify processed variant", errS3StorageOperation)
	}
	observedVersion := ""
	if observed != nil {
		observedVersion = aws.ToString(observed.VersionId)
	}
	validContentType := observed != nil && validProcessedVariantContentType(aws.ToString(observed.ContentType))
	validSize := observed != nil && observed.ContentLength != nil && validProcessedVariantContentLength(*observed.ContentLength, MaxProductImageBytes)
	if observed == nil || !validImmutableProviderVersion(observedVersion) ||
		(versionID != "" && observedVersion != versionID) ||
		observed.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		!kmsKeyAuthorityMatches(storage.config, aws.ToString(observed.SSEKMSKeyId)) ||
		!validContentType || !validSize ||
		(expectedContentType != "" && aws.ToString(observed.ContentType) != expectedContentType) ||
		(expectedSize > 0 && *observed.ContentLength != expectedSize) ||
		!processedVariantChecksumMatches(referenceContext.SHA256, aws.ToString(observed.ChecksumSHA256)) ||
		!processedVariantMetadataMatches(observed.Metadata, referenceContext) {
		return processedVariantWriteResult{}, fmt.Errorf("%w: processed variant authority mismatch", errS3StorageOperation)
	}
	sealed, err := storage.keyring.sealVariant(referenceContext, storageReference{
		Provider: "s3", Bucket: storage.config.Bucket, ObjectKey: objectKey, VersionID: observedVersion,
	})
	if err != nil {
		return processedVariantWriteResult{}, err
	}
	return processedVariantWriteResult{
		PublicReference: referenceContext.PublicRef, OpaqueReference: referenceContext.OpaqueRef,
		StorageReferenceEnvelope: sealed,
	}, nil
}

func processedVariantOpaqueReference(objectKey string) string {
	index := strings.LastIndexByte(objectKey, '/')
	if index < 0 || index == len(objectKey)-1 {
		return ""
	}
	return objectKey[index+1:]
}

func isS3NotFound(err error) bool {
	var apiError smithy.APIError
	if !errors.As(err, &apiError) {
		return false
	}
	switch apiError.ErrorCode() {
	case "NotFound", "NoSuchKey", "NoSuchObject":
		return true
	default:
		return false
	}
}

func processedVariantObjectKey(prefix string, referenceContext storageReferenceContext, variant processedVariantWrite) (string, error) {
	hash := sha256.New()
	for _, field := range []string{
		"zapna.upload.processed-variant.v1",
		referenceContext.Scope.TenantID,
		referenceContext.Scope.StoreID,
		referenceContext.Scope.OutletID,
		referenceContext.UploadID,
		string(variant.Name),
		variant.SHA256,
	} {
		if err := writeUint32Bytes(hash, []byte(field)); err != nil {
			return "", errStorageReferenceInvalid
		}
	}
	return prefix + "/staging/" + hex.EncodeToString(hash.Sum(nil)), nil
}

type boundedReadCloser struct {
	io.Reader
	closer io.Closer
}

func (reader *boundedReadCloser) Close() error {
	if reader == nil || reader.closer == nil {
		return nil
	}
	return reader.closer.Close()
}

func (storage *s3Storage) CreatePendingReference(_ context.Context, referenceContext storageReferenceContext) ([]byte, error) {
	if storage == nil || storage.random == nil || storage.keyring == nil {
		return nil, errS3StorageConfiguration
	}
	if referenceContext.Phase != storageReferencePending {
		return nil, errStorageReferenceInvalid
	}
	randomID := make([]byte, 32)
	if _, err := io.ReadFull(storage.random, randomID); err != nil {
		return nil, fmt.Errorf("%w: object identity", errS3StorageOperation)
	}
	reference := storageReference{
		Provider:  "s3",
		Bucket:    storage.config.Bucket,
		ObjectKey: storage.config.RawPrefix + "/" + hex.EncodeToString(randomID),
	}
	return storage.keyring.seal(referenceContext, reference)
}

func (storage *s3Storage) SignTransferTarget(
	ctx context.Context,
	referenceContext storageReferenceContext,
	sealedReference []byte,
	constraints uploadTransferConstraints,
) (signedTransferTarget, error) {
	if storage == nil || storage.presigner == nil || storage.keyring == nil || storage.now == nil {
		return signedTransferTarget{}, errS3StorageConfiguration
	}
	if referenceContext.Phase != storageReferencePending ||
		constraints.SizeBytes <= 0 ||
		!validLowercaseSHA256(constraints.SHA256) ||
		!containsExact(AllowedContentTypes(referenceContext.Kind), constraints.ContentType) {
		return signedTransferTarget{}, errStorageReferenceInvalid
	}
	reference, err := storage.keyring.open(referenceContext, sealedReference)
	if err != nil {
		return signedTransferTarget{}, err
	}
	checksumBytes, err := hex.DecodeString(constraints.SHA256)
	if err != nil {
		return signedTransferTarget{}, errStorageReferenceInvalid
	}
	checksum := base64.StdEncoding.EncodeToString(checksumBytes)
	input := &s3.PutObjectInput{
		Bucket:               aws.String(reference.Bucket),
		Key:                  aws.String(reference.ObjectKey),
		ACL:                  types.ObjectCannedACLPrivate,
		ContentType:          aws.String(constraints.ContentType),
		ContentLength:        aws.Int64(constraints.SizeBytes),
		ChecksumSHA256:       aws.String(checksum),
		ServerSideEncryption: types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId:          aws.String(storage.config.KMSKeyID),
		Metadata: map[string]string{
			"tenant-id": referenceContext.Scope.TenantID,
			"store-id":  referenceContext.Scope.StoreID,
			"outlet-id": referenceContext.Scope.OutletID,
			"upload-id": referenceContext.UploadID,
			"kind":      string(referenceContext.Kind),
		},
	}
	result, err := storage.presigner.PresignPostObject(ctx, input, func(options *s3.PresignPostOptions) {
		options.Expires = storage.config.TransferTTL
		options.Conditions = append(options.Conditions,
			[]any{"content-length-range", constraints.SizeBytes, constraints.SizeBytes},
			map[string]string{"acl": string(input.ACL)},
			map[string]string{"Content-Type": constraints.ContentType},
			map[string]string{"x-amz-checksum-sha256": checksum},
			map[string]string{"x-amz-server-side-encryption": string(types.ServerSideEncryptionAwsKms)},
			map[string]string{"x-amz-server-side-encryption-aws-kms-key-id": storage.config.KMSKeyID},
			map[string]string{"x-amz-meta-tenant-id": referenceContext.Scope.TenantID},
			map[string]string{"x-amz-meta-store-id": referenceContext.Scope.StoreID},
			map[string]string{"x-amz-meta-outlet-id": referenceContext.Scope.OutletID},
			map[string]string{"x-amz-meta-upload-id": referenceContext.UploadID},
			map[string]string{"x-amz-meta-kind": string(referenceContext.Kind)},
		)
	})
	if err != nil || result == nil || result.URL == "" || len(result.Values) == 0 {
		return signedTransferTarget{}, fmt.Errorf("%w: sign post target", errS3StorageOperation)
	}
	transferURL, err := publicS3TransferURL(result.URL, storage.config.Endpoint, storage.config.PublicBaseURL)
	if err != nil {
		return signedTransferTarget{}, fmt.Errorf("%w: public post target", errS3StorageOperation)
	}
	fields := make(map[string]string, len(result.Values))
	for key, value := range result.Values {
		fields[key] = value
	}
	for key, value := range map[string]string{
		"acl":                          string(input.ACL),
		"Content-Type":                 constraints.ContentType,
		"x-amz-checksum-sha256":        checksum,
		"x-amz-server-side-encryption": string(types.ServerSideEncryptionAwsKms),
		"x-amz-server-side-encryption-aws-kms-key-id": storage.config.KMSKeyID,
		"x-amz-meta-tenant-id":                        referenceContext.Scope.TenantID,
		"x-amz-meta-store-id":                         referenceContext.Scope.StoreID,
		"x-amz-meta-outlet-id":                        referenceContext.Scope.OutletID,
		"x-amz-meta-upload-id":                        referenceContext.UploadID,
		"x-amz-meta-kind":                             string(referenceContext.Kind),
	} {
		fields[key] = value
	}
	return signedTransferTarget{
		URL:       transferURL,
		Fields:    fields,
		ExpiresAt: storage.now().UTC().Add(storage.config.TransferTTL),
	}, nil
}

func publicS3TransferURL(signedURL, endpoint, publicBaseURL string) (string, error) {
	if publicBaseURL == "" {
		return signedURL, nil
	}
	signed, err := url.Parse(signedURL)
	if err != nil {
		return "", errS3StorageOperation
	}
	internal, err := url.Parse(endpoint)
	if err != nil {
		return "", errS3StorageOperation
	}
	public, err := url.Parse(publicBaseURL)
	if err != nil {
		return "", errS3StorageOperation
	}
	if signed.Scheme != internal.Scheme ||
		!strings.EqualFold(signed.Host, internal.Host) ||
		signed.User != nil ||
		signed.Fragment != "" ||
		signed.RawPath != "" ||
		internal.User != nil ||
		internal.RawQuery != "" ||
		internal.Fragment != "" ||
		internal.RawPath != "" ||
		public.User != nil ||
		public.RawQuery != "" ||
		public.Fragment != "" ||
		public.RawPath != "" {
		return "", errS3StorageOperation
	}
	internalPath := strings.TrimSuffix(internal.Path, "/")
	if internalPath != "" && signed.Path != internalPath && !strings.HasPrefix(signed.Path, internalPath+"/") {
		return "", errS3StorageOperation
	}
	relativePath := strings.TrimPrefix(signed.Path, internalPath)
	if relativePath == "" {
		relativePath = "/"
	}
	if !strings.HasPrefix(relativePath, "/") {
		return "", errS3StorageOperation
	}
	public.Path = strings.TrimSuffix(public.Path, "/") + relativePath
	public.RawQuery = signed.RawQuery
	return public.String(), nil
}
