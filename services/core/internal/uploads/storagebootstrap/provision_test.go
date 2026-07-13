package storagebootstrap

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

func TestLoadConfigRequiresPrivateTLSAndExactProviderKeys(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	providerFile := filepath.Join(directory, "provider.env")
	if err := os.WriteFile(providerFile, []byte("ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	config, err := LoadConfig("https://seaweed:8333", filepath.Join(directory, "ca.pem"), providerFile)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if config.Endpoint != "https://seaweed:8333" || config.Bucket != "zapna-private-uploads" {
		t.Fatalf("unexpected config: %#v", config)
	}

	for name, endpoint := range map[string]string{
		"plaintext":  "http://seaweed:8333",
		"wrong host": "https://seaweed-bootstrap:8333",
		"query":      "https://seaweed:8333?unsafe=true",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadConfig(endpoint, filepath.Join(directory, "ca.pem"), providerFile); err == nil {
				t.Fatalf("LoadConfig(%q) unexpectedly succeeded", endpoint)
			}
		})
	}

	if err := os.WriteFile(providerFile, []byte("ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nUNEXPECTED=value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig("https://seaweed:8333", filepath.Join(directory, "ca.pem"), providerFile); err == nil {
		t.Fatal("LoadConfig() accepted an unknown provider key")
	}
}

func TestNewClientReusesVerifiedTLSClientWithBoundedTimeout(t *testing.T) {
	t.Parallel()
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(server.Close)
	caFile := filepath.Join(t.TempDir(), "ca.pem")
	certificate := server.Certificate()
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(context.Background(), Config{Endpoint: "https://seaweed:8333", CAFile: caFile})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	options := client.Options()
	if options.BaseEndpoint == nil || *options.BaseEndpoint != "https://seaweed:8333" || !options.UsePathStyle {
		t.Fatalf("unexpected S3 options: %#v", options)
	}
	httpClient, ok := options.HTTPClient.(*http.Client)
	if !ok || httpClient.Timeout != 30*time.Second {
		t.Fatalf("HTTP client = %#v", options.HTTPClient)
	}
}

func TestProvisionCreatesMissingPrivateVersionedBucketAndLifecycle(t *testing.T) {
	t.Parallel()
	client := &recordingClient{headError: &smithy.GenericAPIError{Code: "NotFound", Message: "missing"}, policyError: &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"}}
	config := Config{Bucket: "zapna-private-uploads"}
	if err := Provision(context.Background(), client, config); err != nil {
		t.Fatalf("Provision() error = %v", err)
	}
	wantCalls := []string{"HeadBucket", "CreateBucket", "DeleteBucketPolicy", "PutBucketAcl", "PutBucketVersioning", "PutBucketLifecycleConfiguration", "GetBucketAcl", "GetBucketVersioning", "GetBucketLifecycleConfiguration"}
	if !reflect.DeepEqual(client.calls, wantCalls) {
		t.Fatalf("calls = %#v, want %#v", client.calls, wantCalls)
	}
	if client.putACL.ACL != types.BucketCannedACLPrivate {
		t.Fatalf("ACL = %q", client.putACL.ACL)
	}
	if client.putVersion.VersioningConfiguration.Status != types.BucketVersioningStatusEnabled {
		t.Fatalf("versioning status = %q", client.putVersion.VersioningConfiguration.Status)
	}
	assertLifecycle(t, client.putLifecycle.LifecycleConfiguration)
}

func TestProvisionIsIdempotentAndFailsClosedOnPublicACL(t *testing.T) {
	t.Parallel()
	client := &recordingClient{
		policyError: &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
		acl:         &s3.GetBucketAclOutput{Grants: []types.Grant{{Grantee: &types.Grantee{URI: new("http://acs.amazonaws.com/groups/global/AllUsers")}}}},
	}
	if err := Provision(context.Background(), client, Config{Bucket: "zapna-private-uploads"}); err == nil {
		t.Fatal("Provision() accepted a public ACL after applying private state")
	}
	for _, call := range client.calls {
		if call == "CreateBucket" {
			t.Fatal("Provision() recreated an existing bucket")
		}
	}
}

func TestProvisionAllowsUnsupportedACLMutationOnlyAfterPrivateACLVerification(t *testing.T) {
	t.Parallel()
	unsupported := &smithy.GenericAPIError{Code: "InvalidRequest", Message: "provider does not mutate canned ACLs"}
	privateClient := &recordingClient{
		policyError: &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
		aclError:    unsupported,
	}
	if err := Provision(context.Background(), privateClient, Config{Bucket: "zapna-private-uploads"}); err != nil {
		t.Fatalf("Provision() rejected a verified-private provider ACL: %v", err)
	}

	publicClient := &recordingClient{
		policyError: &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
		aclError:    unsupported,
		acl:         &s3.GetBucketAclOutput{Grants: []types.Grant{{Grantee: &types.Grantee{URI: new("http://acs.amazonaws.com/groups/global/AllUsers")}}}},
	}
	if err := Provision(context.Background(), publicClient, Config{Bucket: "zapna-private-uploads"}); err == nil {
		t.Fatal("Provision() accepted a public ACL when mutation was unsupported")
	}
}

func TestProvisionAcceptsLifecycleVerificationInProviderOrder(t *testing.T) {
	t.Parallel()
	client := &recordingClient{
		policyError:      &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
		reverseLifecycle: true,
	}
	if err := Provision(context.Background(), client, Config{Bucket: "zapna-private-uploads"}); err != nil {
		t.Fatalf("Provision() error = %v", err)
	}
}

func TestProvisionFailureCodeIsBoundedAndStable(t *testing.T) {
	t.Parallel()
	client := &recordingClient{
		policyError:  &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
		versionError: &smithy.GenericAPIError{Code: "provider-detail-must-not-escape", Message: "sensitive provider detail"},
	}
	err := Provision(context.Background(), client, Config{Bucket: "zapna-private-uploads"})
	if err == nil {
		t.Fatal("Provision() unexpectedly succeeded")
	}
	if code := FailureCode(err); code != "put_bucket_versioning" {
		t.Fatalf("FailureCode() = %q", code)
	}
	if strings.Contains(FailureCode(err), "provider") || strings.Contains(FailureCode(err), "sensitive") {
		t.Fatalf("FailureCode() exposed provider detail: %q", FailureCode(err))
	}
}

func TestProvisionRejectsThirdPartyCanonicalAndEmailACLGrants(t *testing.T) {
	t.Parallel()
	for name, grantee := range map[string]types.Grantee{
		"canonical user": {Type: types.TypeCanonicalUser, ID: new("third-party-owner")},
		"email grantee":  {Type: types.TypeAmazonCustomerByEmail, EmailAddress: new("third-party@example.test")},
	} {
		t.Run(name, func(t *testing.T) {
			client := &recordingClient{
				policyError: &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
				acl: &s3.GetBucketAclOutput{
					Owner: &types.Owner{ID: new("zapna-owner")},
					Grants: []types.Grant{
						{Grantee: &types.Grantee{Type: types.TypeCanonicalUser, ID: new("zapna-owner")}, Permission: types.PermissionFullControl},
						{Grantee: &grantee, Permission: types.PermissionRead},
					},
				},
			}
			if err := Provision(context.Background(), client, Config{Bucket: "zapna-private-uploads"}); err == nil {
				t.Fatal("Provision() accepted a third-party ACL grant")
			}
		})
	}
}

func TestProvisionAcceptsSeaweedOwnerOnlyACLWithoutCanonicalIDs(t *testing.T) {
	t.Parallel()
	client := &recordingClient{
		policyError: &smithy.GenericAPIError{Code: "NoSuchBucketPolicy", Message: "private"},
		aclError:    &smithy.GenericAPIError{Code: "InvalidRequest", Message: "ACL mutation unsupported"},
		acl: &s3.GetBucketAclOutput{
			Owner:  &types.Owner{ID: new("")},
			Grants: []types.Grant{{Grantee: &types.Grantee{Type: types.TypeCanonicalUser}, Permission: types.PermissionFullControl}},
		},
	}
	if err := Provision(context.Background(), client, Config{Bucket: "zapna-private-uploads"}); err != nil {
		t.Fatalf("Provision() rejected Seaweed owner-only ACL: %v", err)
	}

	client.acl.Grants[0].Grantee.ID = new("unexpected-third-party")
	if err := Provision(context.Background(), client, Config{Bucket: "zapna-private-uploads"}); err == nil {
		t.Fatal("Provision() accepted a grantee ID that does not match the empty owner ID")
	}
}

type recordingClient struct {
	calls            []string
	headError        error
	policyError      error
	aclError         error
	putACL           *s3.PutBucketAclInput
	putVersion       *s3.PutBucketVersioningInput
	versionError     error
	putLifecycle     *s3.PutBucketLifecycleConfigurationInput
	acl              *s3.GetBucketAclOutput
	reverseLifecycle bool
}

func (client *recordingClient) HeadBucket(context.Context, *s3.HeadBucketInput, ...func(*s3.Options)) (*s3.HeadBucketOutput, error) {
	client.calls = append(client.calls, "HeadBucket")
	return &s3.HeadBucketOutput{}, client.headError
}
func (client *recordingClient) CreateBucket(context.Context, *s3.CreateBucketInput, ...func(*s3.Options)) (*s3.CreateBucketOutput, error) {
	client.calls = append(client.calls, "CreateBucket")
	return &s3.CreateBucketOutput{}, nil
}
func (client *recordingClient) DeleteBucketPolicy(context.Context, *s3.DeleteBucketPolicyInput, ...func(*s3.Options)) (*s3.DeleteBucketPolicyOutput, error) {
	client.calls = append(client.calls, "DeleteBucketPolicy")
	return &s3.DeleteBucketPolicyOutput{}, client.policyError
}
func (client *recordingClient) PutBucketAcl(_ context.Context, input *s3.PutBucketAclInput, _ ...func(*s3.Options)) (*s3.PutBucketAclOutput, error) {
	client.calls = append(client.calls, "PutBucketAcl")
	client.putACL = input
	return &s3.PutBucketAclOutput{}, client.aclError
}
func (client *recordingClient) PutBucketVersioning(_ context.Context, input *s3.PutBucketVersioningInput, _ ...func(*s3.Options)) (*s3.PutBucketVersioningOutput, error) {
	client.calls = append(client.calls, "PutBucketVersioning")
	client.putVersion = input
	return &s3.PutBucketVersioningOutput{}, client.versionError
}
func (client *recordingClient) PutBucketLifecycleConfiguration(_ context.Context, input *s3.PutBucketLifecycleConfigurationInput, _ ...func(*s3.Options)) (*s3.PutBucketLifecycleConfigurationOutput, error) {
	client.calls = append(client.calls, "PutBucketLifecycleConfiguration")
	client.putLifecycle = input
	return &s3.PutBucketLifecycleConfigurationOutput{}, nil
}
func (client *recordingClient) GetBucketAcl(context.Context, *s3.GetBucketAclInput, ...func(*s3.Options)) (*s3.GetBucketAclOutput, error) {
	client.calls = append(client.calls, "GetBucketAcl")
	if client.acl != nil {
		return client.acl, nil
	}
	return &s3.GetBucketAclOutput{
		Owner:  &types.Owner{ID: new("zapna-owner")},
		Grants: []types.Grant{{Grantee: &types.Grantee{Type: types.TypeCanonicalUser, ID: new("zapna-owner")}, Permission: types.PermissionFullControl}},
	}, nil
}
func (client *recordingClient) GetBucketVersioning(context.Context, *s3.GetBucketVersioningInput, ...func(*s3.Options)) (*s3.GetBucketVersioningOutput, error) {
	client.calls = append(client.calls, "GetBucketVersioning")
	return &s3.GetBucketVersioningOutput{Status: types.BucketVersioningStatusEnabled}, nil
}
func (client *recordingClient) GetBucketLifecycleConfiguration(context.Context, *s3.GetBucketLifecycleConfigurationInput, ...func(*s3.Options)) (*s3.GetBucketLifecycleConfigurationOutput, error) {
	client.calls = append(client.calls, "GetBucketLifecycleConfiguration")
	rules := append([]types.LifecycleRule(nil), client.putLifecycle.LifecycleConfiguration.Rules...)
	if client.reverseLifecycle {
		rules[0], rules[1] = rules[1], rules[0]
	}
	return &s3.GetBucketLifecycleConfigurationOutput{Rules: rules}, nil
}

func assertLifecycle(t *testing.T, lifecycle *types.BucketLifecycleConfiguration) {
	t.Helper()
	if lifecycle == nil || len(lifecycle.Rules) != 2 {
		t.Fatalf("lifecycle = %#v", lifecycle)
	}
	for index, prefix := range []string{"raw/", "variants/"} {
		rule := lifecycle.Rules[index]
		if rule.ID == nil || *rule.ID != "abort-incomplete-"+prefix[:len(prefix)-1] || rule.Status != types.ExpirationStatusEnabled {
			t.Fatalf("rule %d = %#v", index, rule)
		}
		if rule.Filter == nil || rule.Filter.Prefix == nil || *rule.Filter.Prefix != prefix {
			t.Fatalf("rule %d filter = %#v", index, rule.Filter)
		}
		if rule.AbortIncompleteMultipartUpload == nil || rule.AbortIncompleteMultipartUpload.DaysAfterInitiation == nil || *rule.AbortIncompleteMultipartUpload.DaysAfterInitiation != 1 {
			t.Fatalf("rule %d abort = %#v", index, rule.AbortIncompleteMultipartUpload)
		}
		if rule.NoncurrentVersionExpiration == nil || rule.NoncurrentVersionExpiration.NoncurrentDays == nil || *rule.NoncurrentVersionExpiration.NoncurrentDays != 30 {
			t.Fatalf("rule %d noncurrent expiration = %#v", index, rule.NoncurrentVersionExpiration)
		}
	}
}

var _ S3API = (*recordingClient)(nil)
