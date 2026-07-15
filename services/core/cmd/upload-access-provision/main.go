package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
)

const bindOperationIdentity = "CLI upload-access-provision bind"

type environmentLookup func(string) string

type uploadAccessStore interface {
	ValidateBind(context.Context, authstepup.V2029UploadSupportBindRequest) (authstepup.AuthorizationDecision, error)
	Bind(context.Context, authstepup.V2029UploadSupportBindRequest) (authstepup.V2029UploadSupportCaseBinding, authstepup.AuthorizationDecision, error)
	Revoke(context.Context, authstepup.V2029UploadSupportRevokeRequest) (authstepup.V2029UploadSupportCaseBinding, authstepup.AuthorizationDecision, error)
}

type uploadAccessStoreFactory func(context.Context, environmentLookup) (uploadAccessStore, func(), error)

func main() {
	os.Exit(runCLI(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr, newProductionUploadAccessStore))
}

func runCLI(ctx context.Context, args []string, lookup environmentLookup, stdout io.Writer, stderr io.Writer, factory uploadAccessStoreFactory) int {
	correlationID := uuid.NewString()
	fail := func() int {
		_, _ = fmt.Fprintf(stderr, "failure correlation_id=%s\n", correlationID)
		return 1
	}
	if len(args) == 0 || lookup == nil || factory == nil {
		return fail()
	}
	actorID := strings.TrimSpace(lookup("ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID"))
	if actorID == "" {
		return fail()
	}

	operation := args[0]
	flags := flag.NewFlagSet("upload-access-provision "+operation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	caseID := flags.String("case-id", "", "opaque support case identifier")
	uploadID := flags.String("upload-id", "", "opaque upload identifier")
	bindRequestID := flags.String("bind-request-id", "", "opaque approved bind request identifier")
	dryRun := flags.Bool("dry-run", false, "validate without consuming approval")
	expectedVersion := flags.String("expected-binding-version", "", "positive binding version for revoke")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return fail()
	}
	if operation != "bind" && operation != "revoke" {
		return fail()
	}
	if strings.TrimSpace(*caseID) == "" || strings.TrimSpace(*uploadID) == "" {
		return fail()
	}
	if operation == "bind" && (strings.TrimSpace(*bindRequestID) == "" || strings.TrimSpace(*expectedVersion) != "") {
		return fail()
	}
	if operation == "revoke" && (*dryRun || strings.TrimSpace(*bindRequestID) != "" || strings.TrimSpace(*expectedVersion) == "") {
		return fail()
	}

	store, closeStore, err := factory(ctx, lookup)
	if err != nil || store == nil || closeStore == nil {
		return fail()
	}
	defer closeStore()

	requestContextID := uuid.NewString()
	var decision authstepup.AuthorizationDecision
	if operation == "bind" {
		request := authstepup.V2029UploadSupportBindRequest{
			ActorID: actorID, CaseID: strings.TrimSpace(*caseID), UploadID: strings.TrimSpace(*uploadID),
			TwoPersonRequestID: strings.TrimSpace(*bindRequestID), RequestContextID: requestContextID,
		}
		if *dryRun {
			decision, err = store.ValidateBind(ctx, request)
		} else {
			_, decision, err = store.Bind(ctx, request)
		}
	} else {
		version, parseErr := strconv.ParseInt(strings.TrimSpace(*expectedVersion), 10, 64)
		if parseErr != nil || version < 1 {
			return fail()
		}
		_, decision, err = store.Revoke(ctx, authstepup.V2029UploadSupportRevokeRequest{
			ActorID: actorID, CaseID: strings.TrimSpace(*caseID), UploadID: strings.TrimSpace(*uploadID),
			ExpectedBindingVersion: version, RequestContextID: requestContextID,
		})
	}
	if err != nil || !decision.Allowed {
		return fail()
	}
	_, _ = fmt.Fprintf(stdout, "success correlation_id=%s\n", correlationID)
	return 0
}

func newProductionUploadAccessStore(ctx context.Context, lookup environmentLookup) (uploadAccessStore, func(), error) {
	databaseURL := strings.TrimSpace(lookup("ZAPNA_CORE_ROUTE_REGISTRY_DATABASE_URL"))
	if databaseURL == "" {
		databaseURL = strings.TrimSpace(lookup("ZAPNA_DATABASE_URL"))
	}
	provider, err := authstepup.NewDerivedPepperProvider(lookup("ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"))
	if err != nil || databaseURL == "" {
		return nil, nil, errors.New("upload access provisioning configuration unavailable")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, errors.New("upload access provisioning database unavailable")
	}
	store := authstepup.NewPostgresV2029UploadSupportCaseStore(pool, provider, audit.NewPostgresWriter(pool))
	return store, pool.Close, nil
}
