package portfolio

import (
 "context"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
)

// GitHubAudit reads repository root metadata without downloading file contents.
func GitHubAudit(token string) AuditFunc {
 client:=&http.Client{Timeout:20*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 return func(ctx context.Context,r Repository)([]string,error){
  parts:=strings.Split(r.FullName,"/")
  if len(parts)!=2||!ownerPattern.MatchString(parts[0])||parts[1]==""||parts[1]=="."||parts[1]==".."||token==""||r.DefaultBranch=="" {return nil,fmt.Errorf("invalid audit input")}
  endpoint:="https://api.github.com/repos/"+url.PathEscape(parts[0])+"/"+url.PathEscape(parts[1])+"/contents?ref="+url.QueryEscape(r.DefaultBranch)
  req,err:=http.NewRequestWithContext(ctx,http.MethodGet,endpoint,nil)
  if err!=nil{return nil,fmt.Errorf("invalid audit request")}
  req.Header.Set("Authorization","Bearer "+token)
  req.Header.Set("Accept","application/vnd.github+json")
  req.Header.Set("X-GitHub-Api-Version","2022-11-28")
  resp,err:=client.Do(req)
  if err!=nil{return nil,fmt.Errorf("audit transport failed")}
  defer resp.Body.Close()
  if resp.StatusCode!=200{return nil,fmt.Errorf("audit HTTP %d",resp.StatusCode)}
  data,err:=io.ReadAll(io.LimitReader(resp.Body,(4<<20)+1))
  if err!=nil||len(data)>4<<20{return nil,fmt.Errorf("audit response invalid")}
  return rootFacts(data)
 }
}
