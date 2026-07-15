package storagebootstrap

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/zapna/core/internal/safefile"
	"github.com/zapna/core/internal/transporttls"
)

const (
	releaseCandidateBucket = "zapna-private-uploads"
	releaseCandidateKMSKey = "zapna-v2-029-upload"
)

type Config struct {
	Endpoint string
	CAFile   string
	Bucket   string
	KMSKeyID string
}

type provisionFailure struct {
	code  string
	cause error
}

func (failure *provisionFailure) Error() string { return failure.code }
func (failure *provisionFailure) Unwrap() error { return failure.cause }

// FailureCode returns a bounded operator-facing classification without provider details.
func FailureCode(err error) string {
	var failure *provisionFailure
	if errors.As(err, &failure) {
		return failure.code
	}
	return "setup"
}

type S3API interface {
	HeadBucket(context.Context, *s3.HeadBucketInput, ...func(*s3.Options)) (*s3.HeadBucketOutput, error)
	CreateBucket(context.Context, *s3.CreateBucketInput, ...func(*s3.Options)) (*s3.CreateBucketOutput, error)
	DeleteBucketPolicy(context.Context, *s3.DeleteBucketPolicyInput, ...func(*s3.Options)) (*s3.DeleteBucketPolicyOutput, error)
	PutBucketAcl(context.Context, *s3.PutBucketAclInput, ...func(*s3.Options)) (*s3.PutBucketAclOutput, error)
	PutBucketVersioning(context.Context, *s3.PutBucketVersioningInput, ...func(*s3.Options)) (*s3.PutBucketVersioningOutput, error)
	PutBucketLifecycleConfiguration(context.Context, *s3.PutBucketLifecycleConfigurationInput, ...func(*s3.Options)) (*s3.PutBucketLifecycleConfigurationOutput, error)
	GetBucketAcl(context.Context, *s3.GetBucketAclInput, ...func(*s3.Options)) (*s3.GetBucketAclOutput, error)
	GetBucketVersioning(context.Context, *s3.GetBucketVersioningInput, ...func(*s3.Options)) (*s3.GetBucketVersioningOutput, error)
	GetBucketLifecycleConfiguration(context.Context, *s3.GetBucketLifecycleConfigurationInput, ...func(*s3.Options)) (*s3.GetBucketLifecycleConfigurationOutput, error)
}

func NewClient(ctx context.Context, config Config) (*s3.Client, error) {
	httpClient, err := transporttls.NewClient(config.CAFile)
	if err != nil {
		return nil, errors.New("storage bootstrap TLS client is invalid")
	}
	httpClient.Timeout = 30 * time.Second
	awsConfiguration, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(aws.AnonymousCredentials{}),
		awsconfig.WithHTTPClient(httpClient),
	)
	if err != nil {
		return nil, errors.New("storage bootstrap S3 client is invalid")
	}
	return s3.NewFromConfig(awsConfiguration, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(config.Endpoint)
		options.UsePathStyle = true
	}), nil
}

func LoadConfig(endpoint, caFile, providerEnvironmentFile string) (Config, error) {
	parsedEndpoint, err := url.Parse(endpoint)
	if err != nil || parsedEndpoint.Scheme != "https" || parsedEndpoint.Host != "seaweed:8333" || parsedEndpoint.Path != "" || parsedEndpoint.RawQuery != "" || parsedEndpoint.Fragment != "" || parsedEndpoint.User != nil {
		return Config{}, errors.New("storage bootstrap endpoint must be the private TLS alias")
	}
	if !filepath.IsAbs(caFile) || !filepath.IsAbs(providerEnvironmentFile) {
		return Config{}, errors.New("storage bootstrap files must use absolute paths")
	}
	values, err := readProviderEnvironment(providerEnvironmentFile)
	if err != nil {
		return Config{}, err
	}
	if values["ZAPNA_TEST_S3_BUCKET"] != releaseCandidateBucket || values["ZAPNA_TEST_S3_KMS_KEY_ID"] != releaseCandidateKMSKey {
		return Config{}, errors.New("provider environment does not match the release-candidate authority")
	}
	return Config{Endpoint: endpoint, CAFile: caFile, Bucket: releaseCandidateBucket, KMSKeyID: releaseCandidateKMSKey}, nil
}

func Provision(ctx context.Context, client S3API, config Config) error {
	if config.Bucket != releaseCandidateBucket {
		return provisionError("bucket_contract", errors.New("storage bootstrap bucket is invalid"))
	}
	bucket := aws.String(config.Bucket)
	if _, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: bucket}); err != nil {
		if !apiErrorCodeIs(err, "NotFound", "NoSuchBucket", "404") {
			return provisionError("head_bucket", err)
		}
		if _, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: bucket}); err != nil {
			return provisionError("create_bucket", err)
		}
	}
	if _, err := client.DeleteBucketPolicy(ctx, &s3.DeleteBucketPolicyInput{Bucket: bucket}); err != nil && !apiErrorCodeIs(err, "NoSuchBucketPolicy", "NoSuchPolicy") {
		return provisionError("delete_bucket_policy", err)
	}
	if _, err := client.PutBucketAcl(ctx, &s3.PutBucketAclInput{Bucket: bucket, ACL: types.BucketCannedACLPrivate}); err != nil && !apiErrorCodeIs(err, "InvalidRequest", "NotImplemented", "NotImplementedException", "MethodNotAllowed") {
		return provisionError("put_bucket_acl", err)
	}
	if _, err := client.PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{
		Bucket:                  bucket,
		VersioningConfiguration: &types.VersioningConfiguration{Status: types.BucketVersioningStatusEnabled},
	}); err != nil {
		return provisionError("put_bucket_versioning", err)
	}
	desiredLifecycle := lifecycleConfiguration()
	if _, err := client.PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{Bucket: bucket, LifecycleConfiguration: desiredLifecycle}); err != nil {
		return provisionError("put_bucket_lifecycle", err)
	}
	if err := verifyPrivateACL(ctx, client, bucket); err != nil {
		return provisionError("verify_bucket_acl", err)
	}
	versioning, err := client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: bucket})
	if err != nil || versioning.Status != types.BucketVersioningStatusEnabled {
		return provisionError("verify_bucket_versioning", errors.New("bucket versioning verification failed"))
	}
	lifecycle, err := client.GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{Bucket: bucket})
	if err != nil || !lifecycleMatches(lifecycle.Rules, desiredLifecycle.Rules) {
		return provisionError("verify_bucket_lifecycle", errors.New("bucket lifecycle verification failed"))
	}
	return nil
}

func provisionError(code string, cause error) error {
	return &provisionFailure{code: code, cause: cause}
}

func lifecycleConfiguration() *types.BucketLifecycleConfiguration {
	rules := make([]types.LifecycleRule, 0, 2)
	for _, prefix := range []string{"raw/", "variants/"} {
		rules = append(rules, types.LifecycleRule{
			ID:                             aws.String("abort-incomplete-" + strings.TrimSuffix(prefix, "/")),
			Status:                         types.ExpirationStatusEnabled,
			Filter:                         &types.LifecycleRuleFilter{Prefix: aws.String(prefix)},
			AbortIncompleteMultipartUpload: &types.AbortIncompleteMultipartUpload{DaysAfterInitiation: aws.Int32(1)},
			NoncurrentVersionExpiration:    &types.NoncurrentVersionExpiration{NoncurrentDays: aws.Int32(30)},
		})
	}
	return &types.BucketLifecycleConfiguration{Rules: rules}
}

func verifyPrivateACL(ctx context.Context, client S3API, bucket *string) error {
	acl, err := client.GetBucketAcl(ctx, &s3.GetBucketAclInput{Bucket: bucket})
	if err != nil {
		return fmt.Errorf("verify private bucket ACL: %w", err)
	}
	if acl.Owner == nil || len(acl.Grants) != 1 {
		return errors.New("bucket ACL owner verification failed")
	}
	ownerID := ""
	if acl.Owner.ID != nil {
		ownerID = *acl.Owner.ID
	}
	for _, grant := range acl.Grants {
		granteeID := ""
		if grant.Grantee != nil && grant.Grantee.ID != nil {
			granteeID = *grant.Grantee.ID
		}
		if grant.Grantee == nil || grant.Grantee.Type != types.TypeCanonicalUser || granteeID != ownerID || grant.Grantee.URI != nil || grant.Grantee.EmailAddress != nil || grant.Permission != types.PermissionFullControl {
			return errors.New("bucket ACL grants access outside the owner")
		}
	}
	return nil
}

func lifecycleMatches(actual, expected []types.LifecycleRule) bool {
	if len(actual) != len(expected) {
		return false
	}
	actualByID := make(map[string]types.LifecycleRule, len(actual))
	for _, rule := range actual {
		if rule.ID == nil {
			return false
		}
		actualByID[*rule.ID] = rule
	}
	for _, want := range expected {
		if want.ID == nil {
			return false
		}
		got, found := actualByID[*want.ID]
		if !found {
			return false
		}
		if want.ID == nil || got.ID == nil || *want.ID != *got.ID || got.Status != types.ExpirationStatusEnabled || got.Filter == nil || got.Filter.Prefix == nil || want.Filter == nil || want.Filter.Prefix == nil || *got.Filter.Prefix != *want.Filter.Prefix {
			return false
		}
		if got.AbortIncompleteMultipartUpload == nil || got.AbortIncompleteMultipartUpload.DaysAfterInitiation == nil || *got.AbortIncompleteMultipartUpload.DaysAfterInitiation != 1 {
			return false
		}
		if got.NoncurrentVersionExpiration == nil || got.NoncurrentVersionExpiration.NoncurrentDays == nil || *got.NoncurrentVersionExpiration.NoncurrentDays != 30 {
			return false
		}
	}
	return true
}

func apiErrorCodeIs(err error, codes ...string) bool {
	var apiError smithy.APIError
	if !errors.As(err, &apiError) {
		return false
	}
	for _, code := range codes {
		if apiError.ErrorCode() == code {
			return true
		}
	}
	return false
}

func readProviderEnvironment(path string) (map[string]string, error) {
	file, err := safefile.OpenWithinParent(path)
	if err != nil {
		return nil, errors.New("provider environment is unavailable")
	}
	defer file.Close()
	values := make(map[string]string, 2)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		name, value, found := strings.Cut(scanner.Text(), "=")
		if !found || value == "" || (name != "ZAPNA_TEST_S3_BUCKET" && name != "ZAPNA_TEST_S3_KMS_KEY_ID") {
			return nil, errors.New("provider environment is invalid")
		}
		if _, duplicate := values[name]; duplicate {
			return nil, errors.New("provider environment is invalid")
		}
		values[name] = value
	}
	if err := scanner.Err(); err != nil || len(values) != 2 {
		return nil, errors.New("provider environment is invalid")
	}
	return values, nil
}
