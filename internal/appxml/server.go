package appxml

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// Server hosts the local web interface and API endpoints for AppXml.
type Server struct {
	version   string
	startedAt string
	httpSrv   *http.Server
	stopFn    context.CancelFunc
	lastPing  atomic.Int64
}

// Run starts the HTTP server on listenAddr (or a random high port 50000-65535 when "auto"), opens the browser, and blocks until shutdown.
func Run(ctx context.Context, listenAddr, version string) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	ln, err := listenPort(runCtx, listenAddr)
	if err != nil {
		return err
	}

	actualAddr := ln.Addr().String()
	srv := &Server{version: version, startedAt: time.Now().Format("02.01.2006 15:04:05"), stopFn: cancel}
	srv.lastPing.Store(time.Now().Add(15 * time.Second).UnixMilli())

	mux := http.NewServeMux()
	mux.Handle("/", webFileServer())
	mux.HandleFunc("GET /api/status", srv.handleStatus(actualAddr))
	mux.HandleFunc("POST /api/ping", srv.handlePing)
	mux.HandleFunc("POST /api/shutdown", srv.handleShutdown)
	srv.registerXMLRoutes(mux)
	srv.registerSteamRoutes(mux)
	srv.registerForumRoutes(mux)
	srv.registerSearchRoutes(mux)
	srv.registerForumBrowseRoutes(mux)
	srv.registerPosterRoutes(mux)
	srv.registerImgCacheRoutes(mux)
	srv.registerForumDiffRoutes(mux)

	srv.httpSrv = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	root := resolveProjectRoot()
	claimSingleInstanceCrown(runCtx, root, actualAddr)
	defer releaseSingleInstanceCrown(root)

	url := "http://" + actualAddr
	fmt.Printf("=== GoReadsXML | AppXml %s | %s ===\n", version, url)
	OpenBrowser(runCtx, url)
	go srv.watchHeartbeat(runCtx)
	StartBackgroundIndexWarmup(runCtx, root)

	errCh := make(chan error, 1)
	go func() {
		if serveErr := srv.httpSrv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr := <-errCh:
		return serveErr
	case <-runCtx.Done():
		shutCtx, shutCancel := context.WithTimeout(context.WithoutCancel(runCtx), 2*time.Second)
		defer shutCancel()
		return srv.httpSrv.Shutdown(shutCtx)
	}
}

func listenPort(ctx context.Context, listenAddr string) (net.Listener, error) {
	var lc net.ListenConfig
	if addr := strings.TrimSpace(listenAddr); addr != "" && addr != "auto" {
		return lc.Listen(ctx, "tcp", addr)
	}
	for range 30 {
		if n, err := rand.Int(rand.Reader, big.NewInt(15536)); err == nil {
			if ln, lErr := lc.Listen(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", 50000+int(n.Int64()))); lErr == nil {
				return ln, nil
			}
		}
	}
	return lc.Listen(ctx, "tcp", "127.0.0.1:0")
}

func isAnyBackgroundJobRunning() bool {
	if idxState.mu.TryRLock() {
		r := idxState.running && idxState.mode != "background"
		idxState.mu.RUnlock()
		if r {
			return true
		}
	}
	if infoState.mu.TryRLock() {
		r := infoState.running
		infoState.mu.RUnlock()
		if r {
			return true
		}
	}
	if steamSyncState.mu.TryRLock() {
		r := steamSyncState.running
		steamSyncState.mu.RUnlock()
		if r {
			return true
		}
	}
	return false
}

func (s *Server) watchHeartbeat(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if isAnyBackgroundJobRunning() {
				s.lastPing.Store(time.Now().UnixMilli())
				continue
			}
			if time.Now().UnixMilli()-s.lastPing.Load() > 180000 {
				s.stopFn()
				return
			}
		}
	}
}

func (s *Server) handlePing(w http.ResponseWriter, _ *http.Request) {
	s.lastPing.Store(time.Now().UnixMilli())
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStatus(addr string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		s.lastPing.Store(time.Now().UnixMilli())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"version": s.version, "addr": addr, "started_at": s.startedAt})
	}
}

func (s *Server) handleShutdown(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	go s.stopFn()
	time.AfterFunc(400*time.Millisecond, func() {
		releaseSingleInstanceCrown(resolveProjectRoot())
		os.Exit(0)
	})
}
