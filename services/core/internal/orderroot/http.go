package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
)

const maxOrderRequestBodyBytes = 16 << 10

type AdmissionAPI interface {
	Admit(context.Context, AdmissionAuthorization, AdmissionCommand) (AdmissionResult, error)
}

type AdmissionScopeResolver func(*http.Request, string) (AdmissionAuthorization, error)

type CartAPI interface {
	Read(context.Context, CartAuthorization, string) (CartSnapshot, error)
	Replace(context.Context, CartAuthorization, CartReplaceCommand) (CartSnapshot, error)
}

type CartScopeResolver func(*http.Request, string) (CartAuthorization, error)

type CheckoutAPI interface {
	ListWindows(context.Context, CheckoutAuthorization, CheckoutWindowsQuery) (CheckoutWindowsResult, error)
	Preview(context.Context, CheckoutAuthorization, CheckoutPreviewCommand) (CheckoutQuoteResult, error)
}

type CheckoutScopeResolver func(*http.Request, string) (CheckoutAuthorization, error)

type FulfilmentAPI interface {
	Apply(context.Context, FulfilmentAuthorization, FulfilmentCommand) (FulfilmentResult, error)
}

type FulfilmentScopeResolver func(*http.Request, string) (FulfilmentAuthorization, error)

type OrderReadAPI interface {
	List(context.Context, OrderReadAuthorization, string) ([]OrderProjection, error)
}

type OrderReadScopeResolver func(*http.Request, string) (OrderReadAuthorization, error)

type HTTPConfig struct {
	Admission               AdmissionAPI
	ScopeResolver           AdmissionScopeResolver
	Cart                    CartAPI
	CartScopeResolver       CartScopeResolver
	Checkout                CheckoutAPI
	CheckoutScopeResolver   CheckoutScopeResolver
	Fulfilment              FulfilmentAPI
	FulfilmentScopeResolver FulfilmentScopeResolver
	OrderRead               OrderReadAPI
	OrderReadScopeResolver  OrderReadScopeResolver
	Now                     func() time.Time
}

type HTTPHandler struct {
	config HTTPConfig
}

type admissionHTTPRequest struct {
	QuoteID string `json:"quote_id"`
}

type admissionHTTPEnvelope struct {
	Data AdmissionResult  `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type cartReplaceHTTPRequest struct {
	ExpectedVersion int64             `json:"expected_version"`
	Lines           []CartLineRequest `json:"lines"`
}

type cartHTTPEnvelope struct {
	Data CartSnapshot     `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type checkoutWindowsHTTPEnvelope struct {
	Data CheckoutWindowsResult `json:"data"`
	Meta api.ResponseMeta      `json:"meta"`
}

type checkoutPreviewHTTPRequest struct {
	AddressID         string `json:"address_id"`
	AddressVersion    int64  `json:"address_version"`
	WindowSlotID      string `json:"window_slot_id"`
	WindowSlotVersion int64  `json:"window_slot_version"`
	PaymentMethod     string `json:"payment_method"`
}

type checkoutPreviewHTTPEnvelope struct {
	Data CheckoutQuoteResult `json:"data"`
	Meta api.ResponseMeta    `json:"meta"`
}

type fulfilmentHTTPRequest struct {
	Action        LifecycleActionKind `json:"action"`
	OrderLineID   string              `json:"order_line_id,omitempty"`
	CODPaise      int64               `json:"cod_paise,omitempty"`
	FailureReason string              `json:"failure_reason,omitempty"`
}

type fulfilmentHTTPEnvelope struct {
	Data FulfilmentResult `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type orderListHTTPEnvelope struct {
	Data []OrderProjection `json:"data"`
	Meta api.ResponseMeta  `json:"meta"`
}

func NewHTTPHandler(config HTTPConfig) *HTTPHandler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &HTTPHandler{config: config}
}

func (handler *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if handler == nil {
		writeOrderProblem(w, r, "object.not_found")
		return
	}
	if capability, ok := orderReadRoute(r.Method, r.URL.Path); ok {
		handler.serveOrderList(w, r, capability)
		return
	}
	if orderID, surface, ok := fulfilmentMutationRoute(r.Method, r.URL.Path); ok {
		handler.serveFulfilmentMutation(w, r, orderID, surface)
		return
	}
	if r.URL.Path == checkoutWindowsPath && r.Method == http.MethodGet {
		handler.serveCheckoutWindows(w, r)
		return
	}
	if r.URL.Path == checkoutPreviewPath && r.Method == http.MethodPost {
		handler.serveCheckoutPreview(w, r)
		return
	}
	switch {
	case r.URL.Path == cartReplacePath && r.Method == http.MethodGet:
		handler.serveCartRead(w, r)
		return
	case r.URL.Path == cartReplacePath && r.Method == http.MethodPut:
		handler.serveCartReplace(w, r)
		return
	case r.URL.Path == orderAdmissionPath && r.Method == http.MethodPost:
		// Continue into the high-risk atomic admission handler.
	default:
		writeOrderProblem(w, r, "object.not_found")
		return
	}
	if handler.config.Admission == nil || handler.config.ScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}

	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.ScopeResolver(r, orderAdmissionCapability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = orderAdmissionCapability

	var body admissionHTTPRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOrderRequestBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeOrderProblem(w, r, orderDecodeProblemCode(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeOrderProblem(w, r, "request.invalid_json")
		return
	}

	result, err := handler.config.Admission.Admit(r.Context(), authorization, AdmissionCommand{
		QuoteID:        strings.TrimSpace(body.QuoteID),
		IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		RequestID:      requestID,
	})
	if err != nil {
		writeOrderProblem(w, r, admissionProblemCode(err))
		return
	}
	if result.Replayed {
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	response := admissionHTTPEnvelope{
		Data: result,
		Meta: api.ResponseMeta{
			RequestID:     requestID,
			ServedAt:      handler.config.Now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	}
	writeOrderJSON(w, requestID, http.StatusCreated, response)
}

func (handler *HTTPHandler) serveCheckoutWindows(w http.ResponseWriter, r *http.Request) {
	if handler.config.Checkout == nil || handler.config.CheckoutScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.CheckoutScopeResolver(r, checkoutPreviewCapability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = checkoutPreviewCapability
	addressVersion, err := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("address_version")), 10, 64)
	if err != nil || addressVersion <= 0 {
		writeOrderProblem(w, r, "request.validation_failed")
		return
	}
	result, err := handler.config.Checkout.ListWindows(r.Context(), authorization, CheckoutWindowsQuery{
		AddressID:      strings.TrimSpace(r.URL.Query().Get("address_id")),
		AddressVersion: addressVersion,
		RequestID:      requestID,
	})
	if err != nil {
		writeOrderProblem(w, r, checkoutProblemCode(err))
		return
	}
	writeOrderJSON(w, requestID, http.StatusOK, checkoutWindowsHTTPEnvelope{
		Data: result,
		Meta: orderResponseMeta(requestID, handler.config.Now()),
	})
}

func (handler *HTTPHandler) serveCheckoutPreview(w http.ResponseWriter, r *http.Request) {
	if handler.config.Checkout == nil || handler.config.CheckoutScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.CheckoutScopeResolver(r, checkoutPreviewCapability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = checkoutPreviewCapability

	var body checkoutPreviewHTTPRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOrderRequestBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeOrderProblem(w, r, orderDecodeProblemCode(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeOrderProblem(w, r, "request.invalid_json")
		return
	}
	result, err := handler.config.Checkout.Preview(
		r.Context(),
		authorization,
		CheckoutPreviewCommand{
			AddressID:         strings.TrimSpace(body.AddressID),
			AddressVersion:    body.AddressVersion,
			WindowSlotID:      strings.TrimSpace(body.WindowSlotID),
			WindowSlotVersion: body.WindowSlotVersion,
			PaymentMethod:     strings.TrimSpace(body.PaymentMethod),
			IdempotencyKey:    strings.TrimSpace(r.Header.Get("Idempotency-Key")),
			RequestID:         requestID,
		},
	)
	if err != nil {
		writeOrderProblem(w, r, checkoutProblemCode(err))
		return
	}
	if result.Replayed {
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	writeOrderJSON(w, requestID, http.StatusCreated, checkoutPreviewHTTPEnvelope{
		Data: result,
		Meta: orderResponseMeta(requestID, handler.config.Now()),
	})
}

func (handler *HTTPHandler) serveOrderList(
	w http.ResponseWriter,
	r *http.Request,
	capability string,
) {
	if handler.config.OrderRead == nil || handler.config.OrderReadScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.OrderReadScopeResolver(r, capability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = capability
	results, err := handler.config.OrderRead.List(r.Context(), authorization, requestID)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderReadUnauthorized):
			writeOrderProblem(w, r, "auth.capability_denied")
		case errors.Is(err, ErrOrderReadInvalid):
			writeOrderProblem(w, r, "request.validation_failed")
		default:
			writeOrderProblem(w, r, "system.dependency_unready")
		}
		return
	}
	writeOrderJSON(w, requestID, http.StatusOK, orderListHTTPEnvelope{
		Data: results,
		Meta: orderResponseMeta(requestID, handler.config.Now()),
	})
}

func (handler *HTTPHandler) serveFulfilmentMutation(
	w http.ResponseWriter,
	r *http.Request,
	orderID string,
	surface string,
) {
	if handler.config.Fulfilment == nil || handler.config.FulfilmentScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}
	var body fulfilmentHTTPRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOrderRequestBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeOrderProblem(w, r, orderDecodeProblemCode(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeOrderProblem(w, r, "request.invalid_json")
		return
	}
	if commandActorSurface(body.Action) != surface {
		writeOrderProblem(w, r, "request.validation_failed")
		return
	}
	capability, ok := fulfilmentCapabilities[body.Action]
	if !ok {
		writeOrderProblem(w, r, "request.validation_failed")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.FulfilmentScopeResolver(r, capability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = capability
	result, err := handler.config.Fulfilment.Apply(
		r.Context(),
		authorization,
		FulfilmentCommand{
			OrderID: orderID, Action: body.Action,
			OrderLineID:    strings.TrimSpace(body.OrderLineID),
			CODPaise:       body.CODPaise,
			FailureReason:  strings.TrimSpace(body.FailureReason),
			IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
			RequestID:      requestID,
		},
	)
	if err != nil {
		writeOrderProblem(w, r, fulfilmentProblemCode(err))
		return
	}
	if result.Replayed {
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	writeOrderJSON(w, requestID, http.StatusOK, fulfilmentHTTPEnvelope{
		Data: result,
		Meta: orderResponseMeta(requestID, handler.config.Now()),
	})
}

func orderReadRoute(method string, path string) (string, bool) {
	if method != http.MethodGet {
		return "", false
	}
	switch path {
	case "/v1/customer/orders":
		return "customer.order.read", true
	case "/v1/operator/orders":
		return "operator.order.read", true
	case "/v1/picker/tasks":
		return "picker.task.read", true
	case "/v1/rider/delivery-tasks":
		return "rider.delivery.read", true
	default:
		return "", false
	}
}

func fulfilmentMutationRoute(
	method string,
	path string,
) (orderID string, surface string, ok bool) {
	if method != http.MethodPost {
		return "", "", false
	}
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) != 5 || segments[0] != "v1" ||
		segments[2] != "orders" || segments[4] != "actions" {
		return "", "", false
	}
	if segments[1] != "picker" && segments[1] != "rider" {
		return "", "", false
	}
	return segments[3], segments[1], true
}

func (handler *HTTPHandler) serveCartRead(w http.ResponseWriter, r *http.Request) {
	if handler.config.Cart == nil || handler.config.CartScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.CartScopeResolver(r, cartReadCapability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = cartReadCapability
	snapshot, err := handler.config.Cart.Read(r.Context(), authorization, requestID)
	if err != nil {
		writeOrderProblem(w, r, cartProblemCode(err))
		return
	}
	writeOrderJSON(w, requestID, http.StatusOK, cartHTTPEnvelope{
		Data: snapshot,
		Meta: orderResponseMeta(requestID, handler.config.Now()),
	})
}

func (handler *HTTPHandler) serveCartReplace(w http.ResponseWriter, r *http.Request) {
	if handler.config.Cart == nil || handler.config.CartScopeResolver == nil {
		writeOrderProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.config.CartScopeResolver(r, cartReplaceCapability)
	if err != nil {
		writeOrderProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = cartReplaceCapability
	var body cartReplaceHTTPRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOrderRequestBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeOrderProblem(w, r, orderDecodeProblemCode(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeOrderProblem(w, r, "request.invalid_json")
		return
	}
	snapshot, err := handler.config.Cart.Replace(r.Context(), authorization, CartReplaceCommand{
		ExpectedVersion: body.ExpectedVersion,
		Lines:           body.Lines,
		IdempotencyKey:  strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		RequestID:       requestID,
	})
	if err != nil {
		writeOrderProblem(w, r, cartProblemCode(err))
		return
	}
	if snapshot.Replayed {
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	writeOrderJSON(w, requestID, http.StatusOK, cartHTTPEnvelope{
		Data: snapshot,
		Meta: orderResponseMeta(requestID, handler.config.Now()),
	})
}

func orderResponseMeta(requestID string, now time.Time) api.ResponseMeta {
	return api.ResponseMeta{
		RequestID: requestID, ServedAt: now.UTC().Format(time.RFC3339Nano),
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	}
}

func cartProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrCartInvalidRequest):
		return "request.validation_failed"
	case errors.Is(err, ErrCartUnauthorized):
		return "auth.capability_denied"
	case errors.Is(err, ErrAdmissionKeyReuse):
		return "idempotency.key_reuse"
	case errors.Is(err, ErrAdmissionInProgress):
		return "idempotency.in_progress"
	case errors.Is(err, ErrCartVersionConflict):
		return "cart.version_conflict"
	case errors.Is(err, ErrCartCatalogChanged):
		return "cart.catalog_changed"
	case errors.Is(err, ErrCartStockChanged):
		return "cart.stock_changed"
	default:
		return "system.dependency_unready"
	}
}

func checkoutProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrCheckoutInvalidRequest):
		return "request.validation_failed"
	case errors.Is(err, ErrCheckoutUnauthorized):
		return "auth.capability_denied"
	case errors.Is(err, ErrAdmissionKeyReuse):
		return "idempotency.key_reuse"
	case errors.Is(err, ErrAdmissionInProgress):
		return "idempotency.in_progress"
	case errors.Is(err, ErrCheckoutAddressStale),
		errors.Is(err, ErrCheckoutUnserviceable),
		errors.Is(err, ErrCheckoutWindowUnavailable):
		return "order.window_unavailable"
	case errors.Is(err, ErrCheckoutCartChanged):
		return "cart.version_conflict"
	case errors.Is(err, ErrCheckoutCatalogChanged):
		return "cart.catalog_changed"
	case errors.Is(err, ErrCheckoutInsufficientStock):
		return "cart.stock_changed"
	case errors.Is(err, ErrCheckoutCartEmpty),
		errors.Is(err, ErrCheckoutMinimumNotMet):
		return "request.validation_failed"
	default:
		return "system.dependency_unready"
	}
}

func orderDecodeProblemCode(err error) string {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		return "request.body_too_large"
	}
	return "request.invalid_json"
}

func admissionProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrAdmissionInvalidRequest):
		return "request.validation_failed"
	case errors.Is(err, ErrAdmissionUnauthorized):
		return "auth.capability_denied"
	case errors.Is(err, ErrAdmissionKeyReuse):
		return "idempotency.key_reuse"
	case errors.Is(err, ErrAdmissionInProgress):
		return "idempotency.in_progress"
	case errors.Is(err, ErrAdmissionQuoteStale):
		return "order.quote_stale"
	case errors.Is(err, ErrAdmissionInsufficientStock):
		return "order.insufficient_stock"
	case errors.Is(err, ErrAdmissionWindowUnavailable):
		return "order.window_unavailable"
	case errors.Is(err, ErrAdmissionCartChanged):
		return "order.cart_changed"
	case errors.Is(err, ErrAdmissionCatalogChanged):
		return "order.catalog_changed"
	default:
		return "system.dependency_unready"
	}
}

func fulfilmentProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrFulfilmentInvalidRequest):
		return "request.validation_failed"
	case errors.Is(err, ErrFulfilmentUnauthorized),
		errors.Is(err, ErrLifecycleActorMismatch):
		return "auth.capability_denied"
	case errors.Is(err, ErrAdmissionKeyReuse):
		return "idempotency.key_reuse"
	case errors.Is(err, ErrAdmissionInProgress):
		return "idempotency.in_progress"
	case errors.Is(err, ErrFulfilmentNotFound),
		errors.Is(err, ErrLifecycleLineMissing):
		return "object.not_found"
	case errors.Is(err, ErrLifecycleCODMismatch):
		return "order.cod_mismatch"
	case errors.Is(err, ErrLifecycleCODRequired):
		return "order.cod_required"
	case errors.Is(err, ErrLifecycleTransition):
		return "order.lifecycle_invalid_transition"
	default:
		return "system.dependency_unready"
	}
}

func writeOrderProblem(w http.ResponseWriter, r *http.Request, code string) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	var problem api.Problem
	if code == "request.validation_failed" {
		problem = api.NewValidationProblem(requestID, api.ValidationDiagnostic{})
	} else {
		problem = api.NewProblem(code, requestID, nil, nil)
	}
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeOrderJSON(w http.ResponseWriter, requestID string, status int, body any) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
