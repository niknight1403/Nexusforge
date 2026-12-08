// Package ecosystem discovers GitHub repositories without exposing credentials.
package ecosystem

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "sort"
 "strings"
 "time"
)

type Repository struct {
 ID int64 `json:"id"`
 Name string `json:"name"`
 FullName string `json:"full_name"`
 DefaultBranch string `json:"default_branch"`
 HTMLURL string `json:"html_url"`
 Private bool `json:"private"`
 Archived bool `json:"archived"`
 Fork bool `json:"fork"`
 UpdatedAt time.Time `json:"updated_at"`
 Language string `json:"language"`
}

type Inventory struct {
 Repositories []Repository `json:"repositories"`
 RetrievedAt time.Time `json:"retrieved_at"`
}

type Client struct {
 Token string
 HTTP *http.Client
}

const maxPages = 100

// Discover lists repositories visible to the authenticated credential. It
// returns an error rather than silently presenting a truncated inventory.
func (c Client) Discover(ctx context.Context) (Inventory, error) {
 token:=strings.TrimSpace(c.Token)
 if token=="" { return Inventory{}, errors.New("GitHub credential not configured") }
 client:=http.Client{Timeout:15*time.Second}
 if c.HTTP!=nil {client.Transport=c.HTTP.Transport; client.Timeout=c.HTTP.Timeout}
 client.CheckRedirect=func(*http.Request, []*http.Request) error {return http.ErrUseLastResponse}
 nameByID:=map[int64]string{}
 idByName:=map[string]int64{}
 repos:=make([]Repository,0)
 for page:=1;page<=maxPages;page++ {
  q:=url.Values{"per_page":{"100"},"page":{fmt.Sprint(page)},"affiliation":{"owner,collaborator,organization_member"},"sort":{"full_name"},"direction":{"asc"}}
  req,err:=http.NewRequestWithContext(ctx,http.MethodGet,"https://api.github.com/user/repos?"+q.Encode(),nil)
  if err!=nil{return Inventory{},err}
  req.Header.Set("Authorization","Bearer "+token)
  req.Header.Set("Accept","application/vnd.github+json")
  req.Header.Set("X-GitHub-Api-Version","2022-11-28")
  resp,err:=client.Do(req)
  if err!=nil{return Inventory{},fmt.Errorf("GitHub request failed: %w",ctxErr(ctx))}
  var batch []Repository
  if resp.StatusCode!=http.StatusOK {resp.Body.Close();return Inventory{},graphHTTPError(resp.StatusCode,resp.Header)}
  const maxBytes=8<<20
  body,err:=io.ReadAll(io.LimitReader(resp.Body,maxBytes+1))
  resp.Body.Close()
  if err!=nil||len(body)>maxBytes||json.Unmarshal(body,&batch)!=nil||batch==nil{return Inventory{},errors.New("invalid or oversized GitHub response")}
  for _,r:=range batch {
   if r.ID<=0||r.FullName=="" {return Inventory{},errors.New("invalid repository identity")}
   folded:=strings.ToLower(r.FullName)
   oldName,idSeen:=nameByID[r.ID]
   oldID,nameSeen:=idByName[folded]
   if (idSeen&&oldName!=folded)||(nameSeen&&oldID!=r.ID) {
    return Inventory{},errors.New("ambiguous repository identity in GitHub inventory")
   }
   if !idSeen {
    nameByID[r.ID]=folded
    idByName[folded]=r.ID
    repos=append(repos,r)
   }
  }
  if len(batch)<100 {
   sort.Slice(repos,func(i,j int)bool{return repos[i].FullName<repos[j].FullName})
   return Inventory{Repositories:repos,RetrievedAt:time.Now().UTC()},nil
  }
 }
 return Inventory{},errors.New("repository pagination limit reached")
}

func ctxErr(ctx context.Context) error {
 if err:=ctx.Err();err!=nil{return err}
 return errors.New("transport unavailable")
}
