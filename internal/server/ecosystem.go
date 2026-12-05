package server

import (
 "context"
 "net/http"
 "os"
 "strings"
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

func (a *API) scanRepository(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if a.Token=="" {reply(w,503,map[string]string{"error":"NexusForge access token required"});return}
 token:=os.Getenv("NEXUSFORGE_GITHUB_TOKEN")
 if token=="" {reply(w,503,map[string]string{"error":"GitHub credential not configured"});return}
 name:=strings.TrimSpace(r.URL.Query().Get("repository"))
 if name==""||len(name)>200||strings.Count(name,"/")!=1 {reply(w,400,map[string]string{"error":"owner/repository required"});return}
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second)
 defer cancel()
 client:=ecosystem.Client{Token:token}
 inv,err:=client.Discover(ctx)
 if err!=nil {reply(w,502,map[string]string{"error":"GitHub inventory unavailable"});return}
 for _,repo:=range inv.Repositories {
  if !strings.EqualFold(repo.FullName,name){continue}
  var snapshot ecosystem.Snapshot
  if dir:=os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR");dir!="" {
   snapshot,err=client.ScanCached(ctx,repo,ecosystem.Store{Dir:dir})
  }else{snapshot,err=client.Scan(ctx,repo)}
  if err!=nil {reply(w,502,map[string]string{"error":"repository analysis unavailable"});return}
  reply(w,200,snapshot);return
 }
 reply(w,404,map[string]string{"error":"repository not in accessible inventory"})
}
