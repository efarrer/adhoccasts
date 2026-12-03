package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"tailscale.com/ipn"
	"tailscale.com/tsnet"

	"github.com/efarrer/adhoccasts/filesystem"
	"github.com/efarrer/adhoccasts/server"
)

func main() {
	dir := flag.String("dir", "./", "The directory where the adhoc podcasts are stored")
	hostname := flag.String("hostname", "adhoccasts", "The Tailscale hostname. Podcasts are published at https://<hostname>.<tailnet>.ts.net/")
	stateDir := flag.String("state", defaultStateDir(), "The directory where the Tailscale node state is stored")
	loginAddr := flag.String("login-addr", ":8099", "Local (non-Tailscale) address of the login page that is served until the node is authorized. Empty disables it")
	local := flag.String("local", "", "Serve plain HTTP on this address (e.g. :8080) without Tailscale. Intended for development")
	urlStr := flag.String("url", "", "The base url for the podcasts in -local mode (default http://localhost<local>/)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	if *local != "" {
		err = runLocal(ctx, *local, *urlStr, *dir)
	} else {
		err = runFunnel(ctx, *hostname, *stateDir, *loginAddr, *dir)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func defaultStateDir() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "adhoccasts")
	}
	return "adhoccasts-state"
}

// runLocal serves the podcasts over plain HTTP without Tailscale.
func runLocal(ctx context.Context, addr, rootURL, dir string) error {
	if rootURL == "" {
		host := addr
		if strings.HasPrefix(host, ":") {
			host = "localhost" + host
		}
		rootURL = "http://" + host + "/"
	}
	mux, err := server.NewServeMux(rootURL, dir, filesystem.Default())
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: addr, Handler: mux.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go shutdownOnDone(ctx, srv)

	log.Printf("Publishing directories under %s as podcasts on %s. Listening on %s", dir, rootURL, addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// runFunnel joins the tailnet with an embedded Tailscale node and publishes the
// podcasts to the internet with Tailscale Funnel.
func runFunnel(ctx context.Context, hostname, stateDir, loginAddr, dir string) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}

	// The auth key, if any, is read from the TS_AUTHKEY environment variable.
	// It's only needed the first time; afterwards the node identity lives in stateDir.
	ts := &tsnet.Server{Hostname: hostname, Dir: stateDir}
	defer ts.Close()
	if err := ts.Start(); err != nil {
		return fmt.Errorf("start tailscale: %w", err)
	}

	stopLogin := func() {}
	if loginAddr != "" {
		stopLogin = startLoginPage(ts, loginAddr)
	}

	log.Printf("Connecting to the tailnet as %q (state in %s)", hostname, stateDir)
	if _, err := ts.Up(ctx); err != nil {
		stopLogin()
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("connect to tailnet: %w", err)
	}
	stopLogin()

	domains := ts.CertDomains()
	if len(domains) == 0 {
		return errors.New("the tailnet has no HTTPS certificate domain; enable HTTPS certificates in the Tailscale admin console (DNS page)")
	}
	rootURL := "https://" + domains[0] + "/"

	mux, err := server.NewServeMux(rootURL, dir, filesystem.Default())
	if err != nil {
		return err
	}

	// This program owns the node, so drop any serve config left behind by a
	// previous setup (e.g. the old tailscale container's proxy to :80), which
	// would otherwise intercept :443 before our listener.
	lc, err := ts.LocalClient()
	if err != nil {
		return err
	}
	if err := lc.SetServeConfig(ctx, &ipn.ServeConfig{}); err != nil {
		return fmt.Errorf("reset serve config: %w", err)
	}

	ln, err := ts.ListenFunnel("tcp", ":443")
	if err != nil {
		return fmt.Errorf("enable funnel (does the tailnet policy grant the \"funnel\" nodeAttr to this node?): %w", err)
	}

	srv := &http.Server{Handler: mux.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go shutdownOnDone(ctx, srv)

	log.Printf("Publishing directories under %s as podcasts on %s", dir, rootURL)
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func shutdownOnDone(ctx context.Context, srv *http.Server) {
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
