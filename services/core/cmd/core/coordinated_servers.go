package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type serverExit struct {
	name string
	err  error
}

// serveCoordinated binds both listeners before starting shared workers, then
// drains both servers before stopping workers and closing shared dependencies.
func serveCoordinated(
	ctx context.Context,
	publicServer *http.Server,
	internalServer *http.Server,
	internalTLS *tls.Config,
	shutdownTimeout time.Duration,
	listen func(network, address string) (net.Listener, error),
	startShared func(context.Context) (func(), error),
	closeShared func(),
) error {
	if closeShared == nil {
		closeShared = func() {}
	}
	defer closeShared()
	if ctx == nil || publicServer == nil || internalServer == nil || internalTLS == nil ||
		shutdownTimeout <= 0 || listen == nil || startShared == nil {
		return errors.New("coordinated server configuration is invalid")
	}

	publicListener, err := listen("tcp", publicServer.Addr)
	if err != nil {
		return fmt.Errorf("listen public %s: %w", publicServer.Addr, err)
	}
	internalListener, err := listen("tcp", internalServer.Addr)
	if err != nil {
		_ = publicListener.Close()
		return fmt.Errorf("listen internal %s: %w", internalServer.Addr, err)
	}

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	stopShared, err := startShared(workerCtx)
	if err != nil {
		cancelWorkers()
		_ = internalListener.Close()
		_ = publicListener.Close()
		return fmt.Errorf("start shared runtime: %w", err)
	}
	if stopShared == nil {
		stopShared = func() {}
	}

	exits := make(chan serverExit, 2)
	go func() { exits <- serverExit{name: "public", err: publicServer.Serve(publicListener)} }()
	go func() {
		exits <- serverExit{name: "internal", err: internalServer.Serve(tls.NewListener(internalListener, internalTLS))}
	}()

	var trigger serverExit
	contextShutdown := false
	select {
	case <-ctx.Done():
		contextShutdown = true
	case trigger = <-exits:
	}
	cancelWorkers()

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	var shutdownWG sync.WaitGroup
	shutdownErrors := make(chan error, 2)
	for _, server := range []*http.Server{publicServer, internalServer} {
		shutdownWG.Add(1)
		go func(server *http.Server) {
			defer shutdownWG.Done()
			if err := server.Shutdown(shutdownCtx); err != nil {
				_ = server.Close()
				shutdownErrors <- err
			}
		}(server)
	}
	shutdownWG.Wait()
	cancelShutdown()
	close(shutdownErrors)

	serveErrors := []serverExit{}
	if !contextShutdown {
		serveErrors = append(serveErrors, trigger)
	}
	for len(serveErrors) < 2 {
		serveErrors = append(serveErrors, <-exits)
	}
	stopShared()

	for shutdownErr := range shutdownErrors {
		if shutdownErr != nil {
			return fmt.Errorf("coordinated shutdown: %w", shutdownErr)
		}
	}
	if contextShutdown {
		return nil
	}
	for _, exit := range serveErrors {
		if exit.err != nil && !errors.Is(exit.err, http.ErrServerClosed) {
			return fmt.Errorf("%s server: %w", exit.name, exit.err)
		}
	}
	return nil
}
