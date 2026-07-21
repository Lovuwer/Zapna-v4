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
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/idempotency"
)

const pickerAccessDatabaseURLEnv = "ZAPNA_PICKER_ACCESS_PROVISION_DATABASE_URL"

type environmentLookup func(string) string

type pickerAccessActions struct {
	bind   func(context.Context, authstepup.PickerOutletMembershipBindRequest) (authstepup.PickerOutletMembershipResult, error)
	revoke func(context.Context, authstepup.PickerOutletMembershipRevokeRequest) (authstepup.PickerOutletMembershipResult, error)
}

type pickerAccessStoreFactory func(context.Context, string) (pickerAccessActions, func(), error)

func main() {
	os.Exit(runCLI(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr, newProductionPickerAccessStore))
}

func runCLI(ctx context.Context, args []string, lookup environmentLookup, stdout, stderr io.Writer, factory pickerAccessStoreFactory) int {
	correlationID := "unavailable"
	fail := func(problem string) int {
		if problem == "" {
			_, _ = fmt.Fprintf(stderr, "failure correlation_id=%s\n", correlationID)
		} else {
			_, _ = fmt.Fprintf(stderr, "failure correlation_id=%s problem=%s\n", correlationID, problem)
		}
		return 1
	}
	if len(args) == 0 || lookup == nil || factory == nil || stdout == nil || stderr == nil {
		return fail("")
	}
	operation := args[0]
	if operation != "bind" && operation != "revoke" {
		return fail("")
	}
	flags := flag.NewFlagSet("picker-access-provision "+operation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	targetActorID := flags.String("target-actor-id", "", "opaque target actor identifier")
	tenantID := flags.String("tenant-id", "", "opaque tenant identifier")
	storeID := flags.String("store-id", "", "opaque store identifier")
	outletID := flags.String("outlet-id", "", "opaque outlet identifier")
	idempotencyKey := flags.String("idempotency-key", "", "operation idempotency key")
	requestID := flags.String("request-id", "", "opaque correlation identifier")
	var expectedVersion *string
	if operation == "revoke" {
		expectedVersion = flags.String("expected-version", "", "positive membership version")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return fail("")
	}
	identifiers := []*string{targetActorID, tenantID, storeID, outletID, requestID}
	for _, identifier := range identifiers {
		*identifier = strings.ToLower(strings.TrimSpace(*identifier))
		parsed, err := uuid.Parse(*identifier)
		if err != nil || parsed.String() != *identifier {
			return fail("")
		}
	}
	correlationID = *requestID
	if err := idempotency.ValidateKey(*idempotencyKey); err != nil {
		return fail("")
	}
	var version int64
	if operation == "revoke" {
		parsed, err := strconv.ParseInt(strings.TrimSpace(*expectedVersion), 10, 64)
		if err != nil || parsed < 1 {
			return fail("")
		}
		version = parsed
	}
	databaseURL := strings.TrimSpace(lookup(pickerAccessDatabaseURLEnv))
	if databaseURL == "" {
		return fail("")
	}
	actions, closeStore, err := factory(ctx, databaseURL)
	if err != nil || closeStore == nil {
		return fail("")
	}
	defer closeStore()

	var result authstepup.PickerOutletMembershipResult
	if operation == "bind" {
		if actions.bind == nil {
			return fail("")
		}
		result, err = actions.bind(ctx, authstepup.PickerOutletMembershipBindRequest{
			RequesterActorID: authstepup.PickerOutletMembershipRequesterID,
			TargetActorID:    *targetActorID, TenantID: *tenantID, StoreID: *storeID, OutletID: *outletID,
			IdempotencyKey: *idempotencyKey, RequestID: *requestID,
		})
	} else {
		if actions.revoke == nil {
			return fail("")
		}
		result, err = actions.revoke(ctx, authstepup.PickerOutletMembershipRevokeRequest{
			RequesterActorID: authstepup.PickerOutletMembershipRequesterID,
			TargetActorID:    *targetActorID, TenantID: *tenantID, StoreID: *storeID, OutletID: *outletID,
			IdempotencyKey: *idempotencyKey, RequestID: *requestID, ExpectedVersion: version,
		})
	}
	if err != nil {
		var problem *authstepup.PickerOutletMembershipProblem
		if errors.As(err, &problem) {
			if problem.Code == authstepup.PickerOutletMembershipProblemVersionConflict && problem.Current != nil {
				_, _ = fmt.Fprintf(stderr, "failure correlation_id=%s problem=%s current_version=%d\n", correlationID, problem.Code, problem.Current.Version)
				return 1
			}
			return fail(problem.Code)
		}
		return fail("operation.failed")
	}
	_, _ = fmt.Fprintf(stdout, "success correlation_id=%s status=%s version=%d\n", correlationID, result.Status, result.Version)
	return 0
}

func newProductionPickerAccessStore(ctx context.Context, databaseURL string) (pickerAccessActions, func(), error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return pickerAccessActions{}, nil, errors.New("picker access provisioning database unavailable")
	}
	store := authstepup.NewPostgresPickerOutletMembershipStore(pool)
	return pickerAccessActions{bind: store.Bind, revoke: store.Revoke}, pool.Close, nil
}
