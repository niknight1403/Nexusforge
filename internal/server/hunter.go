package server

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "os"
 "regexp"
 "strings"
 "time"
)

const hunterName = "Free Route Hunter"
var hunterToken = regexp.MustCompile("^[A-Za-z0-9._~+/-]+=*$")
var hunterID = regexp.MustCompile("^[A-Za-z0-9._-]{1,128}$")
var hunterRevision = regexp.MustCompile("^[a-f0-9]{64}$")
var zeroPrice = regexp.MustCompile(`^-?0(\.0+)?([eE][+-]?[0-9]+)?package server

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "os"
 "regexp"
 "strings"
 "time"
)

const hunterName = "Free Route Hunter"
var hunterToken = regexp.MustCompile("^[A-Za-z0-9._~+/-]+=*$")
var hunterID = regexp.MustCompile("^[A-Za-z0-9._-]{1,128}$")
)

// A partial central configuration is exclusive and fails closed.
func centralProvider() (Provider, bool) {
 raw, key := os.Getenv("FREE_ROUTE_HUNTER_BASE_URL"), os.Getenv("FREE_ROUTE_HUNTER_API_KEY")
 if raw == "" && key == "" { return Provider{}, false }
 u, err := url.Parse(raw)
 if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
    (u.Scheme != "https" && !(u.Scheme == "http" && isLoopback(u.Hostname()))) ||
    (u.Path != "" && u.Path != "/" && u.Path != "/v1" && u.Path != "/v1/") || u.RawPath != "" ||
    len(key) > 512 || !hunterToken.MatchString(key) { return Provider{}, true }
 return Provider{Name:hunterName, Model:"free", Endpoint:u.Scheme+"://"+u.Host+"/v1/chat/completions", Key:key}, true
}

func noRedirectClient(client *http.Client) *http.Client {
 if client == nil { client = &http.Client{Timeout:25*time.Second} }
 copy := *client
 copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
 return &copy
}

type CapabilityStatus struct {
 Status string `json:"status"`
 Revision string `json:"revision,omitempty"`
 RouteCount int `json:"routeCount"`
 LiveVerified bool `json:"liveVerified"`
}

func (r Router) Capabilities(ctx context.Context) CapabilityStatus {
 unavailable := CapabilityStatus{Status:"unavailable"}
 if len(r.Providers)!=1 || r.Providers[0].Name!=hunterName { return CapabilityStatus{Status:"not_configured"} }
 p:=r.Providers[0]
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,strings.TrimSuffix(p.Endpoint,"/chat/completions")+"/capabilities",nil)
 if err!=nil { return unavailable }
 req.Header.Set("Authorization","Bearer "+p.Key)
 req.Header.Set("X-Route-Hunter-Free-Only","1")
 resp,err:=noRedirectClient(r.Client).Do(req);if err!=nil { return unavailable }
 defer resp.Body.Close()
 if resp.StatusCode!=200 { return unavailable }
 body,err:=io.ReadAll(io.LimitReader(resp.Body,(1<<20)+1));if err!=nil || len(body)>1<<20 { return unavailable }
 var data struct {
  Schema int `json:"schema_version"`
  Policy string `json:"policy"`
  Revision string `json:"revision"`
  LiveVerified *bool `json:"live_verified"`
  Routes []struct { ID string `json:"id"`; Kind string `json:"kind"`; Cost *json.Number `json:"cost"`; Free bool `json:"free_only"`; Execution string `json:"execution"` } `json:"routes"`
 }
 if json.Unmarshal(body,&data)!=nil || data.Schema!=1 || data.Policy!="STRICT_FREE_ONLY" || !hunterRevision.MatchString(data.Revision) ||
    data.LiveVerified==nil || *data.LiveVerified || data.Routes==nil || len(data.Routes)>2000 { return unavailable }
 ids:=map[string]bool{}
 for _,row:=range data.Routes {
  if !hunterID.MatchString(row.ID)||ids[row.ID]||row.Cost==nil||!zeroPrice.MatchString(string(*row.Cost))||!row.Free||row.Execution!="cli_only" {return unavailable}
  switch row.Kind {case "llm","api","mcp","plugin","plugins":default:return unavailable}
  ids[row.ID]=true
 }
 return CapabilityStatus{Status:"ready",Revision:data.Revision,RouteCount:len(ids)}
}
