package main

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCoordinatedServersCleanPartialBindWithoutStartingSharedWorkers(t *testing.T) {
	var first *trackingListener
	listenCalls := 0
	listen := func(network, address string) (net.Listener, error) {
		listenCalls++
		if listenCalls == 2 {
			return nil, errors.New("internal bind failed")
		}
		listener, err := net.Listen(network, "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		first = &trackingListener{Listener: listener}
		return first, nil
	}
	var starts, closes atomic.Int32
	err := serveCoordinated(
		context.Background(), newHTTPServer("127.0.0.1:0", http.NewServeMux()), newHTTPServer("127.0.0.1:0", http.NewServeMux()),
		&tls.Config{MinVersion: tls.VersionTLS13}, 100*time.Millisecond, listen,
		func(context.Context) (func(), error) { starts.Add(1); return func() {}, nil },
		func() { closes.Add(1) },
	)
	if err == nil || first == nil || !first.closed.Load() || starts.Load() != 0 || closes.Load() != 1 {
		t.Fatalf("partial bind cleanup = err:%v listener:%v closed:%v starts:%d closes:%d", err, first != nil, first != nil && first.closed.Load(), starts.Load(), closes.Load())
	}
}

func TestCoordinatedServersStartAndStopSharedWorkersOnceOnSignalShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	listeners := []*trackingListener{}
	listen := func(network, address string) (net.Listener, error) {
		listener, err := net.Listen(network, "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		tracked := &trackingListener{Listener: listener}
		mu.Lock()
		listeners = append(listeners, tracked)
		mu.Unlock()
		return tracked, nil
	}
	var starts, stops, closes atomic.Int32
	started := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		errCh <- serveCoordinated(
			ctx, newHTTPServer("127.0.0.1:0", http.NewServeMux()), newHTTPServer("127.0.0.1:0", http.NewServeMux()),
			&tls.Config{MinVersion: tls.VersionTLS13}, time.Second, listen,
			func(context.Context) (func(), error) {
				starts.Add(1)
				close(started)
				return func() { stops.Add(1) }, nil
			},
			func() {
				mu.Lock()
				defer mu.Unlock()
				for _, listener := range listeners {
					if !listener.closed.Load() {
						t.Errorf("shared dependency closed before both listeners drained")
					}
				}
				closes.Add(1)
			},
		)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("coordinated servers did not start")
	}
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("coordinated shutdown: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("coordinated servers did not stop after signal cancellation")
	}
	if starts.Load() != 1 || stops.Load() != 1 || closes.Load() != 1 {
		t.Fatalf("shared lifecycle counts = starts:%d stops:%d closes:%d", starts.Load(), stops.Load(), closes.Load())
	}
}

type trackingListener struct {
	net.Listener
	closed atomic.Bool
}

func (listener *trackingListener) Close() error {
	listener.closed.Store(true)
	return listener.Listener.Close()
}
