package main

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/serviceauth"
	"github.com/zapna/core/internal/tenantscope"
)

type scopedServiceTokenRouteConfig struct {
	TokenSHA256              string
	ActorID                  string
	Scope                    tenantscope.Scope
	Capability               string
	ObjectType               string
	StaticObjectID           string
	ObjectIDPathParameter    string
	ExposeScopeOnObject      bool
	StoreAsProviderReference bool
	RequireExactScopeHeaders bool
}

// scopedServiceTokenRouteSecurityResolver is the shared fail-closed boundary
// for opaque service tokens bound to one capability and one tenant/store/outlet
// scope. A token configured for one route can never inherit the capability of
// another route record.
func scopedServiceTokenRouteSecurityResolver(config scopedServiceTokenRouteConfig) httpserver.RouteSecurityResolver {
	config.TokenSHA256 = strings.ToLower(strings.TrimSpace(config.TokenSHA256))
	config.ActorID = strings.TrimSpace(config.ActorID)
	config.Capability = strings.TrimSpace(config.Capability)
	config.ObjectType = strings.TrimSpace(config.ObjectType)
	config.StaticObjectID = strings.TrimSpace(config.StaticObjectID)
	config.ObjectIDPathParameter = strings.TrimSpace(config.ObjectIDPathParameter)
	identity, identityErr := serviceauth.NewScopedServiceIdentity(serviceauth.ScopedServiceIdentityConfig{
		ActorID: config.ActorID, Capability: config.Capability, TokenSHA256: config.TokenSHA256, Scope: config.Scope,
	})
	if identityErr != nil ||
		config.Capability == "" || config.ObjectType == "" || (config.StaticObjectID == "" && config.ObjectIDPathParameter == "") {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		if identity.AuthenticateBearer(r.Header.Get("Authorization"), record.Capability, config.Scope) != nil {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		if !serviceScopeHeadersAllowed(r, config.Scope, config.RequireExactScopeHeaders) {
			return httpserver.RouteSecurityContext{}, authz.ErrTenantContextAmbiguous
		}
		objectID := config.StaticObjectID
		if config.ObjectIDPathParameter != "" {
			objectID = strings.TrimSpace(chi.URLParam(r, config.ObjectIDPathParameter))
		}
		if objectID == "" {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		object := authz.Object{ID: objectID, Type: config.ObjectType, TenantID: config.Scope.TenantID, Exists: true}
		if config.ExposeScopeOnObject {
			object.StoreID = config.Scope.StoreID
			object.OutletID = config.Scope.OutletID
		}
		if config.StoreAsProviderReference {
			object.ProviderAccountRef = config.Scope.StoreID
		}
		actor := authz.Actor{
			ID: config.ActorID, Type: "service", TenantID: config.Scope.TenantID,
			Capabilities: []string{config.Capability}, MembershipTenantIDs: []string{config.Scope.TenantID},
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: config.Scope.TenantID,
				ObjectTenantID:        config.Scope.TenantID,
				WorkerSourceTenantID:  config.Scope.TenantID,
			},
			Object: object,
		}, nil
	}
}

func serviceScopeHeadersAllowed(r *http.Request, scope tenantscope.Scope, requireExact bool) bool {
	if r == nil || strings.TrimSpace(r.Header.Get("X-Zapna-Support-Case-ID")) != "" {
		return false
	}
	if requireExact {
		return requestHasExactServiceScope(r, scope)
	}
	return strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")) == "" &&
		strings.TrimSpace(r.Header.Get("X-Zapna-Store-ID")) == "" &&
		strings.TrimSpace(r.Header.Get("X-Zapna-Outlet-ID")) == ""
}

func requestHasExactServiceScope(r *http.Request, scope tenantscope.Scope) bool {
	if r == nil {
		return false
	}
	return strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")) == scope.TenantID &&
		strings.TrimSpace(r.Header.Get("X-Zapna-Store-ID")) == scope.StoreID &&
		strings.TrimSpace(r.Header.Get("X-Zapna-Outlet-ID")) == scope.OutletID
}

func validServiceTokenSHA256(value string) bool {
	return serviceauth.ValidTokenSHA256(value)
}

func serviceTokenMatchesSHA256(authorization string, expectedHex string) bool {
	return serviceauth.BearerTokenMatchesSHA256(authorization, expectedHex)
}
