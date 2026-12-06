package portfolio

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "regexp"
 "time"
)

type Repository struct {
 Name string `json:"name"`
 FullName string `json:"full_name"`
 DefaultBranch string `json:"default_branch"`
 Archived bool `json:"archived"`
 Private bool `json:"private"`
}

var ownerPattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9-]{0,38}$")

// Inventory enumerates repositories visible to the supplied token for the owner.
func Inventory(ctx context.Context, owner, token string) ([]Repository,error) {
 client := &http.Client{Timeout: 20*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
 return inventory(ctx,client,"https://api.github.com",owner,token)
}

func inventory(ctx context.Context, client *http.Client, base, owner, token string) ([]Repository,error) {
 if !ownerPattern.MatchString(owner) || token=="" { return nil,fmt.Errorf("invalid inventory credentials or owner") }
 ctx,cancel:=context.WithTimeout(ctx,2*time.Minute)
 defer cancel()
 var result []Repository
 seen:=map[string]bool{}
 for page:=1;page<=100;page++ {
  endpoint:=fmt.Sprintf("%s/user/repos?per_page=100&page=%d&affiliation=owner,collaborator,organization_member&sort=full_name&direction=asc",base,page)
  req,err:=http.NewRequestWithContext(ctx,http.MethodGet,endpoint,nil)
  if err!=nil{return nil,fmt.Errorf("inventory request invalid")}
  req.Header.Set("Authorization","Bearer "+token)
  req.Header.Set("Accept","application/vnd.github+json")
  req.Header.Set("X-GitHub-Api-Version","2022-11-28")
  resp,err:=client.Do(req)
  if err!=nil{return nil,fmt.Errorf("inventory transport failed")}
  data,readErr:=io.ReadAll(io.LimitReader(resp.Body,8<<20+1))
  resp.Body.Close()
  if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("inventory HTTP %d",resp.StatusCode)}
  if readErr!=nil||len(data)>8<<20{return nil,fmt.Errorf("inventory response invalid")}
  var batch []Repository
  if json.Unmarshal(data,&batch)!=nil||batch==nil||len(batch)>100{return nil,fmt.Errorf("inventory JSON invalid")}
  for _,repo:=range batch {
   if repo.FullName!=owner+"/"+repo.Name { continue }
   if repo.Name==""||seen[repo.FullName]{return nil,fmt.Errorf("inventory duplicate or invalid repository")}
   seen[repo.FullName]=true
   result=append(result,repo)
  }
  if len(batch)<100{return result,nil}
 }
 return nil,fmt.Errorf("inventory pagination limit exceeded")
}

