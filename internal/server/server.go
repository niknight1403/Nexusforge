package server

import (
 "bytes"
 "context"
 "crypto/subtle"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net"
 "net/url"
 "os"
 "strings"
 "time"
)

type Provider struct { Name string `json:"name"`; Model string `json:"model"`; Endpoint string `json:"-"`; Key string `json:"-"` }
type Message struct { Role string `json:"role"`; Content string `json:"content"` }
type ChatRequest struct { Messages []Message `json:"messages"` }
type ChatResponse struct { Provider string `json:"provider"`; Model string `json:"model"`; Content string `json:"content"` }
type Router struct { Providers []Provider; Client *http.Client }
type API struct { Router Router; Token string }
var errUnavailable = errors.New("all configured routes unavailable")

func configured() []Provider {
 if base := os.Getenv("FREE_ROUTE_HUNTER_API_BASE"); base != "" {
  parsed, err := url.Parse(base)
  key := os.Getenv("MASTER_ROUTER_KEY")
  if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || strings.TrimRight(parsed.Path, "/") != "/v1" || key == "" || !(parsed.Scheme == "https" || (parsed.Scheme == "http" && isLoopback(parsed.Hostname()))) { return nil }
  return []Provider{{Name:"Free Route Hunter", Model:"free", Endpoint:strings.TrimRight(base,"/")+"/chat/completions", Key:key}}
 }
 options := []struct{name, model, endpoint, key string}{
  {"Groq", env("GROQ_MODEL", "llama-3.3-70b-versatile"), "https://api.groq.com/openai/v1/chat/completions", os.Getenv("GROQ_API_KEY")},
  {"OpenRouter", env("OPENROUTER_MODEL", "meta-llama/llama-3.3-70b-instruct:free"), "https://openrouter.ai/api/v1/chat/completions", os.Getenv("OPENROUTER_API_KEY")},
  {"Gemini", env("GEMINI_MODEL", "gemini-2.0-flash"), "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", os.Getenv("GEMINI_API_KEY")},
 }
 out := make([]Provider, 0, len(options))
 for _, v := range options { if v.key != "" { out = append(out, Provider{Name:v.name, Model:v.model, Endpoint:v.endpoint, Key:v.key}) } }
 if endpoint := os.Getenv("OLLAMA_BASE_URL"); endpoint != "" {
  parsed, err := url.Parse(endpoint)
  if err == nil && parsed.Hostname() != "" && parsed.User == nil && parsed.RawQuery == "" && parsed.Fragment == "" && (parsed.Scheme == "https" || (parsed.Scheme == "http" && isLoopback(parsed.Hostname()))) {
   out = append(out, Provider{Name:"Ollama", Model:env("OLLAMA_MODEL","llama3.2"), Endpoint:strings.TrimRight(endpoint,"/")+"/v1/chat/completions"})
  }
 }
 return out
}
func isLoopback(host string) bool { return strings.EqualFold(host,"localhost") || (net.ParseIP(host)!=nil && net.ParseIP(host).IsLoopback()) }
func env(k, fallback string) string { if v := os.Getenv(k); v != "" { return v }; return fallback }
func newHTTPClient() *http.Client { return &http.Client{Timeout:25*time.Second, CheckRedirect:func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }} }
func New() *API { return &API{Router:Router{Providers:configured(), Client:newHTTPClient()}, Token:os.Getenv("NEXUSFORGE_ACCESS_TOKEN")} }

func (a *API) Handler() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request){ reply(w, 200, map[string]any{"status":"ok"}) })
 mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){ if r.URL.Path != "/" { http.NotFound(w,r);return }; w.Header().Set("Content-Type","text/html; charset=utf-8"); w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'"); io.WriteString(w, indexHTML) })
 mux.HandleFunc("GET /api/providers", a.protected(func(w http.ResponseWriter, r *http.Request){ reply(w, 200, map[string]any{"providers":a.Router.Names()}) }))
 mux.HandleFunc("POST /api/chat", a.protected(a.chat))
 return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
  w.Header().Set("X-Content-Type-Options", "nosniff")
  w.Header().Set("Referrer-Policy","no-referrer")
  mux.ServeHTTP(w,r)
 })
}
func (a *API) protected(next http.HandlerFunc) http.HandlerFunc {
 return func(w http.ResponseWriter, r *http.Request) {
  if a.Token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-NexusForge-Token")), []byte(a.Token)) != 1 { reply(w,401,map[string]string{"error":"invalid access token"});return }
  next(w,r)
 }
}
func (a *API) chat(w http.ResponseWriter, r *http.Request) {
 r.Body = http.MaxBytesReader(w,r.Body,64<<10)
 defer r.Body.Close()
 var req ChatRequest
 decoder:=json.NewDecoder(r.Body)
 decoder.DisallowUnknownFields()
 if err:=decoder.Decode(&req);err!=nil || len(req.Messages)==0 || len(req.Messages)>30 { reply(w,400,map[string]string{"error":"invalid chat request"});return }
 if err:=decoder.Decode(&struct{}{});err!=io.EOF { reply(w,400,map[string]string{"error":"invalid chat request"});return }
 for _,m:=range req.Messages { if (m.Role!="user"&&m.Role!="assistant"&&m.Role!="system") || strings.TrimSpace(m.Content)=="" || len(m.Content)>16000 { reply(w,400,map[string]string{"error":"invalid message"});return } }
 ctx,cancel:=context.WithTimeout(r.Context(),55*time.Second);defer cancel()
 result,err:=a.Router.Chat(ctx,req.Messages)
 if err!=nil { reply(w,503,map[string]string{"error":"no configured provider returned a response"});return }
 reply(w,200,result)
}
func (r Router) Names() []map[string]string {
 result:=make([]map[string]string,0,len(r.Providers))
 for _,p:=range r.Providers { result=append(result,map[string]string{"name":p.Name,"model":p.Model}) }
 return result
}
func (r Router) Chat(ctx context.Context, messages []Message) (ChatResponse,error) {
 client:=r.Client; if client==nil {client=newHTTPClient()}
 for _,p:=range r.Providers {
  reqbody,_:=json.Marshal(map[string]any{"model":p.Model,"messages":messages,"max_tokens":1024})
  req,err:=http.NewRequestWithContext(ctx,http.MethodPost,p.Endpoint,bytes.NewReader(reqbody));if err!=nil {continue}
  if p.Key != "" { req.Header.Set("Authorization","Bearer "+p.Key) }
  if p.Name == "Free Route Hunter" { req.Header.Set("X-Route-Hunter-Free-Only","1") }
  req.Header.Set("Content-Type","application/json")
  resp,err:=client.Do(req);if err!=nil {continue}
  limited:=io.LimitReader(resp.Body,1<<20); data,readErr:=io.ReadAll(limited);resp.Body.Close()
  if readErr!=nil || resp.StatusCode!=200 {continue}
  var parsed struct { Choices []struct { Message struct { Content string `json:"content"` } `json:"message"` } `json:"choices"` }
  if json.Unmarshal(data,&parsed)!=nil || len(parsed.Choices)==0 || parsed.Choices[0].Message.Content=="" {continue}
  return ChatResponse{Provider:p.Name,Model:p.Model,Content:parsed.Choices[0].Message.Content},nil
 }
 return ChatResponse{},fmt.Errorf("%w (%d configured)",errUnavailable,len(r.Providers))
}
func reply(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func Listen(addr string) error {
 a:=New()
 host, _, err := net.SplitHostPort(addr)
 if err != nil { return fmt.Errorf("invalid bind address: %w",err) }
 if a.Token == "" && !isLoopback(host) { return errors.New("NEXUSFORGE_ACCESS_TOKEN is mandatory for non-loopback binding") }
 srv:=&http.Server{Addr:addr,Handler:a.Handler(),ReadHeaderTimeout:10*time.Second,ReadTimeout:15*time.Second,WriteTimeout:65*time.Second,IdleTimeout:60*time.Second,MaxHeaderBytes:16<<10}
 return srv.ListenAndServe()
}
