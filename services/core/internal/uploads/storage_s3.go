package uploads

import (
	"context"
	"crypto/rand"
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
)

const uploadTransferTTL = 10 * time.Minute

var errS3StorageConfiguration = errors.New("S3 upload storage configuration is invalid")
var errS3StorageOperation = errors.New("S3 upload storage operation failed")

type S3StorageConfig struct {
	Region        string
	Bucket        string
	KMSKeyID      string
	RawPrefix     string
	VariantPrefix string
	TransferTTL   time.Duration
	Environment   string
	Endpoint      string
	UsePathStyle  bool
}

type s3PostPresigner interface {
	PresignPostObject(ctx context.Context, input *s3.PutObjectInput, optionFunctions ...func(*s3.PresignPostOptions)) (*s3.PresignedPostRequest, error)
}

type s3ObjectClient interface {
	HeadObject(ctx context.Context, input *s3.HeadObjectInput, optionFunctions ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(ctx context.Context, input *s3.GetObjectInput, optionFunctions ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	DeleteObject(ctx context.Context, input *s3.DeleteObjectInput, optionFunctions ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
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
	awsConfig, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(storageConfig.Region))
	if err != nil {
		return nil, fmt.Errorf("%w: load default credentials", errS3StorageConfiguration)
	}
	client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.UsePathStyle = storageConfig.UsePathStyle
		if storageConfig.Endpoint != "" {
			options.BaseEndpoint = aws.String(storageConfig.Endpoint)
		}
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
		output.VersionId == nil || !exactNonEmpty(*output.VersionId) ||
		output.ContentLength == nil || *output.ContentLength < 0 ||
		output.ServerSideEncryption != types.ServerSideEncryptionAwsKms ||
		aws.ToString(output.SSEKMSKeyId) != storage.config.KMSKeyID ||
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
		!exactNonEmpty(versionID) {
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
	_, err = storage.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket:    aws.String(reference.Bucket),
		Key:       aws.String(reference.ObjectKey),
		VersionId: aws.String(reference.VersionID),
	})
	if err != nil {
		return fmt.Errorf("%w: delete object version", errS3StorageOperation)
	}
	return nil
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

func validateS3StorageConfig(config S3StorageConfig) error {
	for _, value := range []string{
		config.Region,
		config.Bucket,
		config.KMSKeyID,
		config.RawPrefix,
		config.VariantPrefix,
		config.Environment,
	} {
		if !exactNonEmpty(value) {
			return errS3StorageConfiguration
		}
	}
	if !canonicalObjectPrefix(config.RawPrefix) ||
		!canonicalObjectPrefix(config.VariantPrefix) ||
		config.RawPrefix == config.VariantPrefix ||
		config.TransferTTL != uploadTransferTTL {
		return errS3StorageConfiguration
	}
	production := strings.EqualFold(config.Environment, "production")
	if production && (config.Endpoint != "" || config.UsePathStyle) {
		return errS3StorageConfiguration
	}
	if config.Endpoint != "" {
		endpoint, err := url.Parse(config.Endpoint)
		if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Host == "" || endpoint.RawQuery != "" || endpoint.Fragment != "" {
			return errS3StorageConfiguration
		}
	}
	if config.UsePathStyle && config.Endpoint == "" {
		return errS3StorageConfiguration
	}
	return nil
}

func canonicalObjectPrefix(prefix string) bool {
	return prefix != "" &&
		prefix == strings.Trim(prefix, "/") &&
		!strings.Contains(prefix, "//") &&
		!strings.Contains(prefix, "..") &&
		!strings.ContainsAny(prefix, "\\?#")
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
		)
	})
	if err != nil || result == nil || result.URL == "" || len(result.Values) == 0 {
		return signedTransferTarget{}, fmt.Errorf("%w: sign post target", errS3StorageOperation)
	}
	fields := make(map[string]string, len(result.Values))
	for key, value := range result.Values {
		fields[key] = value
	}
	return signedTransferTarget{
		URL:       result.URL,
		Fields:    fields,
		ExpiresAt: storage.now().UTC().Add(storage.config.TransferTTL),
	}, nil
}
