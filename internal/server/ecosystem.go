package server

import (
 "context"
 "net/http"
 "os"
 "time"

 "github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func (a *API) discoverRepositories(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if a.Token=="" {reply(w,http.StatusServiceUnavailable,map[string]string{"error":"NexusForge access token required for repository inventory"});return}
 token:=os.Getenv("NEXUSFORGE_GITHUB_TOKEN")
 if token=="" {reply(w,http.StatusServiceUnavailable,map[string]string{"error":"GitHub credential not configured"});return}
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second)
 defer cancel()
 inv,err:=(ecosystem.Client{Token:token}).Discover(ctx)
 if err!=nil {reply(w,http.StatusBadGateway,map[string]string{"error":"GitHub inventory unavailable"});return}
 reply(w,http.StatusOK,inv)
}
