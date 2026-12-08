package server

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "log"
 "net/http"
 "os"
 "strings"
 "time"

 "github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func (a *API) discoverRepositories(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if a.Token=="" {reply(w,http.StatusServiceUnavailable,map[string]string{"error":"NexusForge access token required for repository inventory"});return}
 token:=strings.TrimSpace(os.Getenv("NEXUSFORGE_GITHUB_TOKEN"))
 if token=="" {reply(w,http.StatusServiceUnavailable,map[string]string{"error":"GitHub credential not configured","code":"github_token_missing"});return}
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second)
 defer cancel()
 inv,err:=(ecosystem.Client{Token:token,HTTP:a.githubHTTP}).Discover(ctx)
 if err!=nil {replyGitHubInventoryError(w,err);return}
 reply(w,http.StatusOK,inv)
}

// Only fixed codes leave this layer. In particular an upstream 401 must not
// become a local 401, which the app interprets as loss of its own access.
func replyGitHubInventoryError(w http.ResponseWriter, err error) {
 status,code:=http.StatusBadGateway,"github_inventory_unavailable"
 var upstream *ecosystem.GitHubReadError
 switch {
 case errors.As(err,&upstream):
  switch {
  case upstream.RateLimited:
   status,code=http.StatusTooManyRequests,"github_rate_limited"
   if upstream.RetryAfter!="" {w.Header().Set("Retry-After",upstream.RetryAfter)}
  case upstream.Status==http.StatusUnauthorized: code="github_token_rejected"
  case upstream.Status==http.StatusForbidden: code="github_access_forbidden"
  }
 case errors.Is(err,context.DeadlineExceeded): status,code=http.StatusGatewayTimeout,"github_timeout"
 }
 log.Printf("GitHub repository sync: %s",code)
 reply(w,status,map[string]string{"error":"GitHub inventory unavailable","code":code})
}

func (a *API) scanRepository(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if a.Token=="" {reply(w,503,map[string]string{"error":"NexusForge access token required"});return}
 token:=os.Getenv("NEXUSFORGE_GITHUB_TOKEN")
 if token=="" {reply(w,503,map[string]string{"error":"GitHub credential not configured"});return}
 name:=strings.TrimSpace(r.URL.Query().Get("repository"))
 if name==""||len(name)>200||strings.Count(name,"/")!=1 {reply(w,400,map[string]string{"error":"owner/repository required"});return}
 format:=r.URL.Query().Get("format")
 if format!=""&&format!="graph" {reply(w,400,map[string]string{"error":"unsupported scan format"});return}
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second)
 defer cancel()
 client:=ecosystem.Client{Token:token,HTTP:a.githubHTTP}
 inv,err:=client.Discover(ctx)
 if err!=nil {
  if format=="graph"{replyGitHubGraphError(w,err);return}
  reply(w,502,map[string]string{"error":"GitHub inventory unavailable"});return
 }
 for _,repo:=range inv.Repositories {
  if !strings.EqualFold(repo.FullName,name){continue}
  if format=="graph"{
   graph,err:=client.ReadGitHubGraph(ctx,repo,os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR"))
   if err!=nil{replyGitHubGraphError(w,err);return}
   reply(w,200,graph);return
  }
  var snapshot ecosystem.Snapshot
  if dir:=os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR");dir!="" {
   snapshot,err=client.ScanCached(ctx,repo,ecosystem.Store{Dir:dir})
  }else{snapshot,err=client.Scan(ctx,repo)}
  if err!=nil {reply(w,502,map[string]string{"error":"repository analysis unavailable"});return}
  reply(w,200,snapshot);return
 }
 reply(w,404,map[string]string{"error":"repository not in accessible inventory"})
}

func replyGitHubGraphError(w http.ResponseWriter,err error){
 if errors.Is(err,ecosystem.ErrInvalidGraphManifest){
  reply(w,http.StatusUnprocessableEntity,map[string]string{"status":"invalid-manifest","error":"invalid or oversized root package.json"});return
 }
 var upstream *ecosystem.GitHubReadError
 if errors.As(err,&upstream)&&upstream.RateLimited{
  if upstream.RetryAfter!=""{w.Header().Set("Retry-After",upstream.RetryAfter)}
  reply(w,http.StatusTooManyRequests,map[string]string{"status":"unavailable","error":"GitHub rate limit"});return
 }
 if errors.Is(err,context.DeadlineExceeded){
  reply(w,http.StatusGatewayTimeout,map[string]string{"status":"unavailable","error":"GitHub scan timed out"});return
 }
 reply(w,http.StatusBadGateway,map[string]string{"status":"unavailable","error":"repository graph unavailable"})
}

func (a *API) integrationCandidates(w http.ResponseWriter,r *http.Request){a.candidateRequest(w,r,false)}
func (a *API) acceptRoadmap(w http.ResponseWriter,r *http.Request){a.candidateRequest(w,r,true)}
func (a *API) candidateRequest(w http.ResponseWriter,r *http.Request,accept bool){
 w.Header().Set("Cache-Control","no-store")
 if a.Token=="" {reply(w,503,map[string]string{"error":"NexusForge access token required"});return}
 token:=os.Getenv("NEXUSFORGE_GITHUB_TOKEN")
 if token=="" {reply(w,503,map[string]string{"error":"GitHub credential not configured"});return}
 expectedRevision:=""
 source:=strings.TrimSpace(r.URL.Query().Get("source"))
 target:=strings.TrimSpace(r.URL.Query().Get("target"))
 need:=strings.TrimSpace(r.URL.Query().Get("need"))
 if accept {
  if os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR")=="" {reply(w,503,map[string]string{"error":"roadmap storage not configured"});return}
  r.Body=http.MaxBytesReader(w,r.Body,8192);defer r.Body.Close()
  var req struct { Source string `json:"source"`; Target string `json:"target"`; Need string `json:"need"`; Revision string `json:"revision"` }
  dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields()
  if dec.Decode(&req)!=nil||dec.Decode(new(any))!=io.EOF||len(req.Revision)!=40 {reply(w,400,map[string]string{"error":"invalid roadmap request"});return}
  source,target,need=strings.TrimSpace(req.Source),strings.TrimSpace(req.Target),strings.TrimSpace(req.Need)
  expectedRevision=req.Revision
 }
 if source==""||target==""||strings.EqualFold(source,target)||len(source)>200||len(target)>200||len(need)>100||need=="" {reply(w,400,map[string]string{"error":"distinct source, target and explicit need required"});return}
 if accept {
  stored,err:=(ecosystem.Roadmap{Dir:os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR")}).Resume(source,target,need,expectedRevision)
  switch {
  case err==nil: reply(w,200,stored);return
  case errors.Is(err,ecosystem.ErrInvalidRoadmapKey): reply(w,400,map[string]string{"error":"invalid roadmap request"});return
  case !os.IsNotExist(err): replyRoadmapAcceptError(w,err);return
  }
 }
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second)
 defer cancel()
 client:=ecosystem.Client{Token:token,HTTP:a.githubHTTP}
 inv,err:=client.Discover(ctx)
 if err!=nil {reply(w,502,map[string]string{"error":"GitHub inventory unavailable"});return}
 var src,tgt *ecosystem.Repository
 for i:=range inv.Repositories {
  item:=&inv.Repositories[i]
  if strings.EqualFold(item.FullName,source){src=item}
  if strings.EqualFold(item.FullName,target){tgt=item}
 }
 if src==nil||tgt==nil {reply(w,404,map[string]string{"error":"source or target not in accessible inventory"});return}
 var snapshot ecosystem.Snapshot
 if dir:=os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR");dir!="" {
  snapshot,err=client.ScanCached(ctx,*src,ecosystem.Store{Dir:dir})
 }else{snapshot,err=client.Scan(ctx,*src)}
 if err!=nil {reply(w,502,map[string]string{"error":"source analysis unavailable"});return}
 candidates:=ecosystem.Candidates(snapshot,tgt.FullName,[]string{need})
 if accept {
  if snapshot.Revision!=expectedRevision||len(candidates)!=1 {reply(w,409,map[string]string{"error":"candidate changed or unavailable; analyze again"});return}
  task,err:=(ecosystem.Roadmap{Dir:os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR")}).Accept(candidates[0])
  if err!=nil {replyRoadmapAcceptError(w,err);return}
  reply(w,200,task);return
 }
 reply(w,200,map[string]any{"candidates":candidates,"manifest_found":snapshot.ManifestFound,"revision":snapshot.Revision})
}

func (a *API) listRoadmap(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if a.Token=="" {reply(w,503,map[string]string{"error":"NexusForge access token required"});return}
 tasks,err:=(ecosystem.Roadmap{Dir:os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR")}).List()
 if err!=nil {reply(w,503,map[string]string{"error":"roadmap storage unavailable"});return}
 reply(w,200,map[string]any{"tasks":tasks})
}

func replyRoadmapAcceptError(w http.ResponseWriter,err error) {
 if errors.Is(err,ecosystem.ErrRoadmapCapacity) {
  reply(w,http.StatusConflict,map[string]string{"error":"roadmap capacity reached","code":"roadmap_capacity"})
  return
 }
 reply(w,http.StatusServiceUnavailable,map[string]string{"error":"roadmap persistence unavailable"})
}
