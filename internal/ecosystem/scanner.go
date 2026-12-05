package ecosystem

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
)

var repoPart=regexp.MustCompile("^[A-Za-z0-9_.-]+$")
var revisionPattern=regexp.MustCompile("^[a-f0-9]{40}$")

type Snapshot struct {
 Repository string `json:"repository"`
 Revision string `json:"revision"`
 ScannedAt time.Time `json:"scanned_at"`
 ManifestFound bool `json:"manifest_found"`
 Analysis ManifestAnalysis `json:"analysis"`
}

// Scan resolves the default branch to an immutable commit before retrieving
// a manifest. Dependency evidence is never promoted to verified capability.
func (c Client) Scan(ctx context.Context, repo Repository)(Snapshot,error){
 return c.scan(ctx,repo,nil)
}

// ScanCached reuses an existing snapshot only after resolving the live revision.
func (c Client) ScanCached(ctx context.Context,repo Repository,store Store)(Snapshot,error){
 return c.scan(ctx,repo,&store)
}

func (c Client) scan(ctx context.Context, repo Repository,store *Store)(Snapshot,error){
 parts:=strings.Split(repo.FullName,"/")
 if len(parts)!=2||!repoPart.MatchString(parts[0])||!repoPart.MatchString(parts[1])||parts[0]=="."||parts[0]==".."||parts[1]=="."||parts[1]==".."||repo.DefaultBranch=="" {return Snapshot{},errors.New("invalid repository identity")}
 base:="/repos/"+url.PathEscape(parts[0])+"/"+url.PathEscape(parts[1])
 var commit struct{SHA string `json:"sha"`}
 _,err:=c.readJSON(ctx,base+"/commits/"+url.PathEscape(repo.DefaultBranch),&commit)
 if err!=nil{return Snapshot{},err}
 if !revisionPattern.MatchString(commit.SHA){return Snapshot{},errors.New("invalid commit revision")}
 if store!=nil {
  cached,err:=store.Load(repo.FullName,commit.SHA)
  if err==nil{return cached,nil}
 }
 result:=Snapshot{Repository:repo.FullName,Revision:commit.SHA,ScannedAt:time.Now().UTC(),Analysis:ManifestAnalysis{Stack:[]string{},Evidence:[]Evidence{}}}
 var manifest struct{Content string `json:"content"`;Encoding string `json:"encoding"`;Type string `json:"type"`}
 status,err:=c.readJSON(ctx,base+"/contents/package.json?ref="+url.QueryEscape(commit.SHA),&manifest)
 if status==http.StatusNotFound{
  // GitHub may also return 404 for insufficient permissions; do not cache it.
  return result,nil
 }
 if err!=nil{return Snapshot{},err}
 if manifest.Type!="file"||manifest.Encoding!="base64"{return Snapshot{},errors.New("unsupported manifest encoding")}
 data,err:=base64.StdEncoding.DecodeString(manifest.Content)
 if err!=nil{return Snapshot{},errors.New("invalid manifest encoding")}
 result.Analysis,err=AnalyzePackageJSON(data)
 if err!=nil{return Snapshot{},err}
 result.ManifestFound=true
 if store!=nil {if err:=store.Save(result);err!=nil{return Snapshot{},errors.New("snapshot persistence failed")}}
 return result,nil
}

func(c Client)readJSON(ctx context.Context,path string,out any)(int,error){
 if strings.TrimSpace(c.Token)=="" {return 0,errors.New("GitHub credential not configured")}
 client:=http.Client{Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 if c.HTTP!=nil {client.Transport=c.HTTP.Transport;client.Timeout=c.HTTP.Timeout}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,"https://api.github.com"+path,nil)
 if err!=nil{return 0,errors.New("invalid GitHub request")}
 req.Header.Set("Authorization","Bearer "+c.Token)
 req.Header.Set("Accept","application/vnd.github+json")
 req.Header.Set("X-GitHub-Api-Version","2022-11-28")
 resp,err:=client.Do(req)
 if err!=nil{return 0,fmt.Errorf("GitHub request failed: %w",ctxErr(ctx))}
 defer resp.Body.Close()
 if resp.StatusCode!=200{return resp.StatusCode,fmt.Errorf("GitHub returned HTTP %d",resp.StatusCode)}
 const limit=2<<20
 body,err:=io.ReadAll(io.LimitReader(resp.Body,limit+1))
 if err!=nil||len(body)>limit||json.Unmarshal(body,out)!=nil{return resp.StatusCode,errors.New("invalid or oversized GitHub response")}
 return resp.StatusCode,nil
}
