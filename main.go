// Shadow Twin: a practice trading server with virtual money and simulated prices.
package main

import (
 "context"
 "errors"
 "flag"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"
)

func main() {
 defaultAddr := "127.0.0.1:8080"
 if port := os.Getenv("PORT"); port != "" { defaultAddr = "0.0.0.0:" + port }
 addr := flag.String("addr", defaultAddr, "listen address")
 data := flag.String("data", "state.json", "data file")
 cert := flag.String("cert", "", "TLS certificate file")
 key := flag.String("key", "", "TLS key file")
 flag.Parse()
 tls := *cert != "" && *key != ""
 proxyTLS := os.Getenv("TRUST_PROXY_TLS") == "true"
 secureCookies := tls || proxyTLS
 host, _, err := net.SplitHostPort(*addr)
 if err != nil { log.Fatal(err) }
 if ip := net.ParseIP(host); !secureCookies && host != "localhost" && (ip == nil || !ip.IsLoopback()) {
  log.Fatal("refusing to serve passwords without TLS beyond this computer; set -cert and -key")
 }
 st, err := loadState(*data)
 if err != nil { log.Fatalf("cannot load %s: %v", *data, err) }
 app := NewServer(st, *data, secureCookies)
 srv := &http.Server{Addr:*addr, Handler:app.Handler(), ReadHeaderTimeout:5*time.Second, ReadTimeout:10*time.Second, WriteTimeout:15*time.Second, IdleTimeout:time.Minute, MaxHeaderBytes:8192}
 ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
 defer stop()
 go func() {
  t:=time.NewTicker(500*time.Millisecond); defer t.Stop()
  for { select {
  case <-t.C: app.Tick()
  case <-ctx.Done():
   c,cancel:=context.WithTimeout(context.Background(),5*time.Second); defer cancel(); srv.Shutdown(c); return
  } }
 }()
 log.Printf("Shadow Twin Pro practice server on %s (direct TLS: %v, trusted proxy TLS: %v)",*addr,tls,proxyTLS)
 if tls { err=srv.ListenAndServeTLS(*cert,*key) } else { err=srv.ListenAndServe() }
 if !errors.Is(err,http.ErrServerClosed) { log.Fatal(err) }
 app.mu.Lock(); app.save(); app.mu.Unlock()
}
