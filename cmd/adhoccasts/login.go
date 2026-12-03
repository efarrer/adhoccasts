package main

import (
	"html/template"
	"log"
	"net"
	"net/http"
	"time"

	"tailscale.com/client/local"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tsnet"
)

var loginTmpl = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
{{if not .Running}}<meta http-equiv="refresh" content="3">{{end}}
<title>Ad-hoc Casts setup</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 36rem; margin: 3rem auto; padding: 0 1rem; line-height: 1.5; }
  a.button { display: inline-block; padding: .6rem 1.2rem; background: #1f6feb; color: #fff; border-radius: .4rem; text-decoration: none; }
  code { background: #eee; padding: 0 .25rem; border-radius: .2rem; }
</style>
</head>
<body>
<h1>Ad-hoc Casts setup</h1>
{{if .Running}}
  <p>This node is connected to your tailnet. Podcasts are being published, so this page is about to shut down.</p>
{{else if .AuthURL}}
  <p>This server needs to be added to your tailnet before it can publish podcasts with Tailscale Funnel.</p>
  <p><a class="button" href="{{.AuthURL}}" target="_blank" rel="noopener">Authorize this device</a></p>
  <p>Alternatively, restart the server with the <code>TS_AUTHKEY</code> environment variable set.</p>
{{else}}
  <p>Starting Tailscale (state: <code>{{.State}}</code>)&hellip;</p>
{{end}}
{{if .Err}}<p>Error: <code>{{.Err}}</code></p>{{end}}
</body>
</html>
`))

// startLoginPage serves a page on addr (outside of the tailnet) that shows the
// Tailscale login URL while the node is waiting to be authorized. The returned
// function stops the page.
func startLoginPage(ts *tsnet.Server, addr string) (stop func()) {
	lc, err := ts.LocalClient()
	if err != nil {
		log.Printf("Login page disabled: %v", err)
		return func() {}
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("Login page disabled: %v", err)
		return func() {}
	}

	srv := &http.Server{Handler: loginHandler(lc), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	log.Printf("If this node needs to be authorized, visit http://<this machine>%s/ or follow the login URL logged below", addr)
	return func() { _ = srv.Close() }
}

func loginHandler(lc *local.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := struct {
			Running bool
			AuthURL string
			State   string
			Err     error
		}{}
		var st *ipnstate.Status
		st, data.Err = lc.StatusWithoutPeers(r.Context())
		if st != nil {
			data.State = st.BackendState
			data.Running = st.BackendState == "Running"
			data.AuthURL = st.AuthURL
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := loginTmpl.Execute(w, data); err != nil {
			log.Printf("Rendering login page: %v", err)
		}
	})
}
