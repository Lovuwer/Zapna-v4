package integrationdb

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNewStagedMigrationFixtureRequiresAllDependencies(t *testing.T) {
	apply := func(context.Context) error { return nil }
	cleanup := func(context.Context) error { return nil }
	tests := []struct {
		name    string
		runtime *pgxpool.Pool
		apply   func(context.Context) error
		cleanup func(context.Context) error
	}{
		{name: "runtime", apply: apply, cleanup: cleanup},
		{name: "apply", runtime: &pgxpool.Pool{}, cleanup: cleanup},
		{name: "cleanup", runtime: &pgxpool.Pool{}, apply: apply},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			fixture, cleanupFixture, err := newStagedMigrationFixture(
				testCase.runtime,
				testCase.apply,
				testCase.cleanup,
			)
			if err == nil || fixture.Runtime != nil || fixture.ApplyRepositoryHead != nil || cleanupFixture != nil {
				t.Fatal("missing staged migration dependency was accepted")
			}
		})
	}
}

func TestStagedMigrationFixtureAppliesRepositoryHeadOnlyOnceConcurrently(t *testing.T) {
	var applyCalls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	fixture, _, err := newStagedMigrationFixture(
		&pgxpool.Pool{},
		func(context.Context) error {
			if applyCalls.Add(1) == 1 {
				close(started)
			}
			<-release
			return nil
		},
		func(context.Context) error { return nil },
	)
	if err != nil {
		t.Fatal(err)
	}

	const callers = 16
	results := make(chan error, callers)
	var ready sync.WaitGroup
	ready.Add(callers)
	begin := make(chan struct{})
	for range callers {
		go func() {
			ready.Done()
			<-begin
			results <- fixture.ApplyRepositoryHead(context.Background())
		}()
	}
	ready.Wait()
	close(begin)
	<-started
	close(release)

	var applied, rejected int
	for range callers {
		switch err := <-results; {
		case err == nil:
			applied++
		case errors.Is(err, ErrStagedMigrationAlreadyApplied):
			rejected++
		default:
			t.Fatalf("unexpected staged migration result: %v", err)
		}
	}
	if applyCalls.Load() != 1 || applied != 1 || rejected != callers-1 {
		t.Fatalf(
			"staged apply calls=%d applied=%d rejected=%d",
			applyCalls.Load(),
			applied,
			rejected,
		)
	}
}

func TestStagedMigrationFixtureSerializesApplyAndCleanup(t *testing.T) {
	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	cleanupCalled := make(chan struct{})
	fixture, cleanup, err := newStagedMigrationFixture(
		&pgxpool.Pool{},
		func(context.Context) error {
			close(applyStarted)
			<-releaseApply
			return nil
		},
		func(context.Context) error {
			close(cleanupCalled)
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	applyResult := make(chan error, 1)
	go func() {
		applyResult <- fixture.ApplyRepositoryHead(context.Background())
	}()
	<-applyStarted
	cleanupResult := make(chan error, 1)
	cleanupRequested := make(chan struct{})
	go func() {
		close(cleanupRequested)
		cleanupResult <- cleanup(context.Background())
	}()
	<-cleanupRequested
	select {
	case <-cleanupCalled:
		t.Fatal("cleanup raced an in-flight staged migration")
	default:
	}
	close(releaseApply)
	if err := <-applyResult; err != nil {
		t.Fatal(err)
	}
	if err := <-cleanupResult; err != nil {
		t.Fatal(err)
	}
	if err := fixture.ApplyRepositoryHead(context.Background()); !errors.Is(err, ErrStagedMigrationFixtureClosed) {
		t.Fatalf("apply after cleanup = %v", err)
	}
}

func TestStagedMigrationFixtureFailedApplyRemainsSingleUse(t *testing.T) {
	applyFailure := errors.New("apply failure")
	var applyCalls atomic.Int32
	fixture, cleanup, err := newStagedMigrationFixture(
		&pgxpool.Pool{},
		func(context.Context) error {
			applyCalls.Add(1)
			return applyFailure
		},
		func(context.Context) error { return nil },
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := fixture.ApplyRepositoryHead(context.Background()); !errors.Is(err, applyFailure) {
		t.Fatalf("first staged apply = %v", err)
	}
	if err := fixture.ApplyRepositoryHead(context.Background()); !errors.Is(err, ErrStagedMigrationAlreadyApplied) {
		t.Fatalf("second staged apply = %v", err)
	}
	if applyCalls.Load() != 1 {
		t.Fatalf("failed apply calls = %d, want 1", applyCalls.Load())
	}
	if err := cleanup(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestStagedMigrationFixtureCleanupIsConcurrentAndIdempotent(t *testing.T) {
	cleanupFailure := errors.New("cleanup failure")
	var cleanupCalls atomic.Int32
	fixture, cleanup, err := newStagedMigrationFixture(
		&pgxpool.Pool{},
		func(context.Context) error { return nil },
		func(context.Context) error {
			cleanupCalls.Add(1)
			return cleanupFailure
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	const callers = 8
	results := make(chan error, callers)
	for range callers {
		go func() {
			results <- cleanup(context.Background())
		}()
	}
	for range callers {
		if err := <-results; !errors.Is(err, cleanupFailure) {
			t.Fatalf("cleanup result = %v", err)
		}
	}
	if cleanupCalls.Load() != 1 {
		t.Fatalf("cleanup calls = %d, want 1", cleanupCalls.Load())
	}
	if err := fixture.ApplyRepositoryHead(context.Background()); !errors.Is(err, ErrStagedMigrationFixtureClosed) {
		t.Fatalf("apply after failed cleanup = %v", err)
	}
}
