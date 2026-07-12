package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/uploads"
)

type productionUploadRuntime struct {
	creator          *uploads.UploadService
	finalizer        *uploads.UploadFinalizer
	access           *uploads.UploadAccessService
	securityResolver httpserver.RouteSecurityResolver
}

type uploadDecryptKeyJSON struct {
	ID        string `json:"id"`
	KeyBase64 string `json:"key_base64"`
}

func newProductionUploadRuntime(config runtimeConfig, sessionService authstepup.SessionAPI) productionUploadRuntime {
	if !uploadRuntimeConfigured(config) || strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return productionUploadRuntime{}
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-029 upload database unavailable")
		return productionUploadRuntime{}
	}
	keyring, err := uploadStorageReferenceKeyring(config)
	if err != nil {
		log.Printf("V2-029 upload storage reference configuration unavailable")
		pool.Close()
		return productionUploadRuntime{}
	}
	storage, err := uploads.NewS3Storage(context.Background(), uploads.S3StorageConfig{
		Region:        config.UploadS3Region,
		Bucket:        config.UploadS3Bucket,
		KMSKeyID:      config.UploadS3KMSKeyID,
		RawPrefix:     config.UploadS3RawPrefix,
		VariantPrefix: config.UploadS3VariantPrefix,
		TransferTTL:   10 * time.Minute,
		Environment:   config.Environment,
		Endpoint:      config.UploadS3Endpoint,
		UsePathStyle:  config.UploadS3UsePathStyle,
		PublicBaseURL: config.UploadPublicBaseURL,
	}, keyring)
	if err != nil {
		log.Printf("V2-029 upload provider configuration unavailable")
		pool.Close()
		return productionUploadRuntime{}
	}
	store := uploads.NewPostgresUploadStore(pool)
	access := uploads.NewUploadAccessService(store, time.Now)
	supportResolver := uploads.NewExactUploadSupportResolver(pool)
	runtime := productionUploadRuntime{
		creator: uploads.NewUploadService(uploads.UploadServiceConfig{
			Transactions: store,
			Storage:      storage,
		}),
		finalizer: uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
			Store:           store,
			Storage:         storage,
			ExecutorActorID: config.UploadFinalizerActorID,
		}),
		access: access,
	}
	runtime.securityResolver = productionUploadRouteSecurityResolver(sessionService, access, supportResolver)
	return runtime
}

func uploadRuntimeConfigured(config runtimeConfig) bool {
	for _, value := range []string{
		config.UploadS3Region,
		config.UploadS3Bucket,
		config.UploadS3KMSKeyID,
		config.UploadS3RawPrefix,
		config.UploadS3VariantPrefix,
		config.UploadStorageRefPrimaryID,
		config.UploadStorageRefPrimaryKeyBase64,
		config.UploadFinalizerActorID,
	} {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	_, err := uuid.Parse(config.UploadFinalizerActorID)
	return err == nil
}

func uploadStorageReferenceKeyring(config runtimeConfig) (*uploads.StorageReferenceKeyring, error) {
	primaryMaterial, err := decodeUploadStorageKey(config.UploadStorageRefPrimaryKeyBase64)
	if err != nil {
		return nil, err
	}
	decryptJSON := []uploadDecryptKeyJSON{}
	if value := strings.TrimSpace(config.UploadStorageRefDecryptKeysJSON); value != "" {
		decoder := json.NewDecoder(strings.NewReader(value))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&decryptJSON); err != nil {
			return nil, err
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			return nil, errors.New("upload decrypt key configuration has trailing data")
		}
	}
	decryptOnly := make([]uploads.StorageReferenceKeyConfig, len(decryptJSON))
	for index, item := range decryptJSON {
		material, err := decodeUploadStorageKey(item.KeyBase64)
		if err != nil {
			return nil, err
		}
		decryptOnly[index] = uploads.StorageReferenceKeyConfig{ID: strings.TrimSpace(item.ID), Material: material}
	}
	return uploads.NewStorageReferenceKeyring(
		uploads.StorageReferenceKeyConfig{ID: config.UploadStorageRefPrimaryID, Material: primaryMaterial},
		decryptOnly...,
	)
}

func decodeUploadStorageKey(value string) ([]byte, error) {
	material, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || len(material) != 32 || base64.StdEncoding.EncodeToString(material) != strings.TrimSpace(value) {
		return nil, errors.New("upload storage key is invalid")
	}
	return material, nil
}

func productionUploadRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
	access uploadMetadataReader,
	supportResolver authz.ExactUploadSupportAuthorityResolver,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil || access == nil || supportResolver == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		requestID := catalogReadRequestID(r)
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          requestID,
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      catalogReadClientSurface(r),
			Operation:          "upload_route",
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		authContext := response.Context
		actor := authz.Actor{
			ID:           strings.TrimSpace(authContext.ActorID),
			Type:         string(authContext.ActorType),
			TenantID:     strings.TrimSpace(authContext.TenantID),
			Capabilities: append([]string(nil), authContext.Capabilities.Capabilities...),
		}
		if actor.Type == "tenant_member" {
			actor.MembershipTenantIDs = []string{actor.TenantID}
		}
		uploadID := strings.TrimSpace(chiURLParam(r, "upload_id"))
		caseID := strings.TrimSpace(r.Header.Get("X-Zapna-Support-Case-ID"))
		if actor.Type == "platform_member" && record.OperationID == "getUploadMetadata" {
			return resolveSupportUploadSecurity(r, record, requestID, uploadID, caseID, actor, access, supportResolver)
		}
		return resolveTenantUploadSecurity(r, record, requestID, uploadID, caseID, actor, access)
	}
}

type uploadMetadataReader interface {
	AuthorizationProjection(context.Context, uploads.UploadRequestContext, string) (uploads.UploadAuthorizationProjection, error)
}

func resolveTenantUploadSecurity(
	r *http.Request,
	record api.RouteRecord,
	requestID string,
	uploadID string,
	caseID string,
	actor authz.Actor,
	access uploadMetadataReader,
) (httpserver.RouteSecurityContext, error) {
	scope := uploads.Scope{
		TenantID: actor.TenantID,
		StoreID:  strings.TrimSpace(r.Header.Get("X-Zapna-Store-ID")),
		OutletID: strings.TrimSpace(r.Header.Get("X-Zapna-Outlet-ID")),
	}
	object := authz.Object{
		ID: uploadID, Type: "upload", TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
		SupportCaseID: caseID,
	}
	if actor.Type != "tenant_member" || !scope.Complete() || caseID != "" {
		return uploadSecurityContext(actor, object), nil
	}
	if record.OperationID == "createStockSheetUpload" || record.OperationID == "createProductImageUpload" {
		object.ID = record.OperationID
		object.Exists = true
		return uploadSecurityContext(actor, object), nil
	}
	projection, err := access.AuthorizationProjection(r.Context(), uploads.UploadRequestContext{
		Scope: scope, ActorType: actor.Type, ActorID: actor.ID, RequestID: requestID,
	}, uploadID)
	if err == nil {
		object.Exists = true
		object.OwnerActorID = projection.UploadedByActorID
		object.SoftDeleted = projection.State == uploads.StateDeleted
	}
	return uploadSecurityContext(actor, object), nil
}

func resolveSupportUploadSecurity(
	r *http.Request,
	_ api.RouteRecord,
	requestID string,
	uploadID string,
	caseID string,
	actor authz.Actor,
	access uploadMetadataReader,
	supportResolver authz.ExactUploadSupportAuthorityResolver,
) (httpserver.RouteSecurityContext, error) {
	object := authz.Object{ID: uploadID, Type: "upload", SupportCaseID: caseID}
	if !canonicalUploadAuthorityUUID(actor.ID) || !canonicalUploadAuthorityUUID(caseID) || !canonicalUploadAuthorityUUID(uploadID) {
		return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
	}
	ctx := uploads.WithSupportResolutionRequestID(r.Context(), requestID)
	cachedResolver := &cachedUploadSupportResolver{delegate: supportResolver}
	grant, err := authz.ResolveExactUploadSupportGrant(ctx, cachedResolver, actor.ID, caseID, uploadID)
	if err != nil {
		return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
	}
	scope := cachedResolver.scope
	projection, err := access.AuthorizationProjection(r.Context(), uploads.UploadRequestContext{
		Scope: scope, ActorType: actor.Type, ActorID: actor.ID, RequestID: requestID,
	}, uploadID)
	if err != nil {
		return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
	}
	object.TenantID = scope.TenantID
	object.StoreID = scope.StoreID
	object.OutletID = scope.OutletID
	object.OwnerActorID = projection.UploadedByActorID
	object.Exists = true
	object.ExactUploadSupportGrant = grant
	return uploadSecurityContext(actor, object), nil
}

func canonicalUploadAuthorityUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}

type cachedUploadSupportResolver struct {
	delegate authz.ExactUploadSupportAuthorityResolver
	scope    uploads.Scope
	err      error
	resolved bool
}

func (resolver *cachedUploadSupportResolver) ResolveExactUploadSupportAuthority(ctx context.Context, actorID string, caseID string, uploadID string) (uploads.Scope, error) {
	if resolver.resolved {
		return resolver.scope, resolver.err
	}
	resolver.resolved = true
	resolver.scope, resolver.err = resolver.delegate.ResolveExactUploadSupportAuthority(ctx, actorID, caseID, uploadID)
	return resolver.scope, resolver.err
}

func uploadSecurityContext(actor authz.Actor, object authz.Object) httpserver.RouteSecurityContext {
	return httpserver.RouteSecurityContext{
		Actor: actor,
		TenantInput: authz.TenantResolutionInput{
			AuthenticatedTenantID: actor.TenantID,
			ObjectTenantID:        object.TenantID,
			PlatformCaseTenantID:  object.TenantID,
		},
		Object: object,
	}
}

func chiURLParam(r *http.Request, name string) string {
	if r == nil {
		return ""
	}
	return chi.URLParam(r, name)
}
