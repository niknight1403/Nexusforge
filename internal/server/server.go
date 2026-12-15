package server

import (
 "bytes"
 "context"
 "crypto/subtle"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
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
type API struct { Router Router; Token string; githubHTTP *http.Client; gateway *liteGateway }
var errUnavailable = errors.New("all configured routes unavailable")

func configured() []Provider {
 if central, selected := centralProvider(); selected { if central.Name == "" { return nil }; return []Provider{central} }
 options := []struct{name, model, endpoint, key string}{
  {"Groq", env("GROQ_MODEL", "llama-3.3-70b-versatile"), "https://api.groq.com/openai/v1/chat/completions", os.Getenv("GROQ_API_KEY")},
  {"OpenRouter", env("OPENROUTER_MODEL", "meta-llama/llama-3.3-70b-instruct:free"), "https://openrouter.ai/api/v1/chat/completions", os.Getenv("OPENROUTER_API_KEY")},
  {"Gemini", env("GEMINI_MODEL", "gemini-2.0-flash"), "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", os.Getenv("GEMINI_API_KEY")},
 }
 out := make([]Provider, 0, len(options))
 allowRemote := os.Getenv("NEXUSFORGE_ALLOW_REMOTE_LLM") == "true"
 if allowRemote {
  for _, v := range options { if v.key != "" { out = append(out, Provider{Name:v.name, Model:v.model, Endpoint:v.endpoint, Key:v.key}) } }
 }
 if endpoint := os.Getenv("OLLAMA_BASE_URL"); endpoint != "" {
  parsed, err := url.Parse(endpoint)
  if err == nil && parsed.Hostname() != "" && parsed.User == nil && parsed.RawQuery == "" && parsed.Fragment == "" && ((isLoopback(parsed.Hostname()) && (parsed.Scheme == "http" || parsed.Scheme == "https")) || (allowRemote && parsed.Scheme == "https")) {
   out = append(out, Provider{Name:"Ollama", Model:env("OLLAMA_MODEL","llama3.2"), Endpoint:strings.TrimRight(endpoint,"/")+"/v1/chat/completions"})
  }
 }
 return out
}
func isLoopback(host string) bool { return strings.EqualFold(host,"localhost") || (net.ParseIP(host)!=nil && net.ParseIP(host).IsLoopback()) }
func env(k, fallback string) string { if v := os.Getenv(k); v != "" { return v }; return fallback }
func New() *API {
 a:=&API{Token:os.Getenv("NEXUSFORGE_ACCESS_TOKEN")}
 // A Hunter selection is exclusive, including invalid or incomplete settings.
 if central, selected:=centralProvider();selected {
  if central.Name!="" { a.Router=Router{Providers:[]Provider{central},Client:&http.Client{Timeout:25*time.Second}} }
  return a
 }
 if raw:=os.Getenv("LITELLM_BASE_URL");raw!="" {
  a.gateway=configuredLiteGateway(raw,os.Getenv("LITELLM_MASTER_KEY"),env("LITELLM_MODEL_ALIAS","fast-free"),os.Getenv("NEXUSFORGE_ALLOW_REMOTE_LLM")=="true")
  if a.gateway!=nil {
   a.Router=Router{Providers:[]Provider{a.gateway.provider},Client:a.gateway.client}
  }
 }else{
  a.Router=Router{Providers:configured(),Client:&http.Client{Timeout:25*time.Second}}
 }
 return a
}

func (a *API) Handler() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request){ reply(w, 200, map[string]any{"status":"ok"}) })
 mux.HandleFunc("GET /api/ping", a.dotProtected(func(w http.ResponseWriter, r *http.Request){
  reply(w, http.StatusOK, map[string]string{"status":"pong"})
 }))
 mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){ if r.URL.Path != "/" { http.NotFound(w,r);return }; w.Header().Set("Content-Type","text/html; charset=utf-8"); w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'"); io.WriteString(w, renderedIndexHTML) })
 mux.HandleFunc("GET /api/providers", a.protected(func(w http.ResponseWriter, r *http.Request){
  reply(w,200,map[string]any{
   "providers":a.Router.Names(),
   "evidence":"configuration_only",
   "configured_route_count":len(a.Router.Providers),
  })
 }))
 mux.HandleFunc("GET /api/hunter/capabilities", a.protected(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  if a.Token=="" { reply(w,503,map[string]string{"error":"Hunter status requires a server access token"});return }
  reply(w,200,a.Router.Capabilities(r.Context()))
 }))
 mux.HandleFunc("POST /api/chat", a.protected(a.chat))
 mux.HandleFunc("POST /api/llm/chat/completions", a.gatewayChat)
 mux.HandleFunc("GET /api/ecosystem/repositories", a.protected(a.discoverRepositories))
 mux.HandleFunc("GET /api/ecosystem/scan", a.protected(a.scanRepository))
 mux.HandleFunc("GET /api/ecosystem/candidates", a.protected(a.integrationCandidates))
 mux.HandleFunc("GET /api/ecosystem/roadmap", a.protected(a.listRoadmap))
 mux.HandleFunc("GET /api/ecosystem/roadmap/{id}", a.protected(a.getRoadmapTask))
 mux.HandleFunc("POST /api/ecosystem/roadmap", a.protected(a.acceptRoadmap))
 mux.HandleFunc("GET /api/dot/portfolio", a.dotProtected(a.dotPortfolio))
 mux.HandleFunc("POST /api/dot/cleanup/plan", a.dotProtected(a.dotCleanupPlan))
 mux.HandleFunc("POST /api/dot/workspace", a.dotProtected(a.dotWorkspace))
 return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
  w.Header().Set("X-Content-Type-Options", "nosniff")
  w.Header().Set("Referrer-Policy","no-referrer")
  mux.ServeHTTP(w,r)
 })
}
func (a *API) protected(next http.HandlerFunc) http.HandlerFunc {
 return func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Cache-Control","no-store")
  if a.Token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-NexusForge-Token")), []byte(a.Token)) != 1 { reply(w,401,map[string]string{"error":"invalid access token"});return }
  next(w,r)
 }
}
func (a *API) chat(w http.ResponseWriter, r *http.Request) {
 r.Body = http.MaxBytesReader(w,r.Body,64<<10)
 defer r.Body.Close()
 var req ChatRequest
 decoder:=json.NewDecoder(r.Body)
 if err:=decoder.Decode(&req);err!=nil || len(req.Messages)==0 || len(req.Messages)>30 { reply(w,400,map[string]string{"error":"invalid chat request"});return }
 var trailing json.RawMessage
 if decoder.Decode(&trailing)!=io.EOF { reply(w,400,map[string]string{"error":"invalid chat request"});return }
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
const maxProviderResponseBytes = 1 << 20

func (r Router) Chat(ctx context.Context, messages []Message) (ChatResponse,error) {
 client:=r.Client; if client==nil {client=&http.Client{Timeout:25*time.Second}}
 // Never move prompts or credentials beyond the configured provider route.
 // A value copy preserves caller transport/timeouts without mutating its policy.
 strictClient:=*client
 strictClient.CheckRedirect=func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
 for _,p:=range r.Providers {
  if err:=ctx.Err();err!=nil {return ChatResponse{},err}
  reqbody,_:=json.Marshal(map[string]any{"model":p.Model,"messages":messages,"max_tokens":1024})
  req,err:=http.NewRequestWithContext(ctx,http.MethodPost,p.Endpoint,bytes.NewReader(reqbody));if err!=nil {continue}
  if p.Key != "" { req.Header.Set("Authorization","Bearer "+p.Key) }
  req.Header.Set("Content-Type","application/json")
  if p.Name==hunterName { req.Header.Set("X-Route-Hunter-Free-Only","1") }
  resp,err:=strictClient.Do(req);if err!=nil {continue}
  if p.Name==hunterName && (resp.Header.Get("X-Route-Hunter-Cost-Tier")!="free" ||
   (resp.Header.Get("X-Route-Hunter-Stage")!="1" && resp.Header.Get("X-Route-Hunter-Stage")!="2")) {
   resp.Body.Close();continue
  }
  if resp.StatusCode!=http.StatusOK {resp.Body.Close();continue}
  limited:=io.LimitReader(resp.Body,maxProviderResponseBytes+1)
  data,readErr:=io.ReadAll(limited);resp.Body.Close()
  if readErr!=nil || len(data)>maxProviderResponseBytes {continue}
  var parsed struct { Choices []struct { Message struct { Content string `json:"content"` } `json:"message"` } `json:"choices"` }
  if json.Unmarshal(data,&parsed)!=nil || len(parsed.Choices)==0 || strings.TrimSpace(parsed.Choices[0].Message.Content)=="" {continue}
  if err:=ctx.Err();err!=nil {return ChatResponse{},err}
  return ChatResponse{Provider:p.Name,Model:p.Model,Content:parsed.Choices[0].Message.Content},nil
 }
 if err:=ctx.Err();err!=nil {return ChatResponse{},err}
 return ChatResponse{},fmt.Errorf("%w (%d configured)",errUnavailable,len(r.Providers))
}
func reply(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
const shutdownGrace = 8 * time.Second
const requestReadTimeout = 30 * time.Second

func newHTTPServer(handler http.Handler, readTimeout time.Duration) *http.Server {
 return &http.Server{Handler:handler, ReadTimeout:readTimeout, ReadHeaderTimeout:10*time.Second, IdleTimeout:60*time.Second}
}

func Listen(addr string) error {
 return ListenContext(context.Background(),addr)
}

// ListenContext closes the listener and drains active requests on shutdown.
func ListenContext(ctx context.Context,addr string) error {
 a:=New()
 host, _, err := net.SplitHostPort(addr)
 if err != nil { return fmt.Errorf("invalid bind address: %w",err) }
 if a.Token == "" && !isLoopback(host) { return errors.New("NEXUSFORGE_ACCESS_TOKEN is mandatory for non-loopback binding") }
 if ctx.Err()!=nil { return nil }
 listener,err:=net.Listen("tcp",addr)
 if err!=nil { return err }
 log.Printf("NexusForge listening at %s",listener.Addr())
 srv:=newHTTPServer(a.Handler(),requestReadTimeout); srv.Addr=addr
 return serveUntilCanceled(ctx,srv,listener,shutdownGrace)
}

func serveUntilCanceled(ctx context.Context,srv *http.Server,listener net.Listener,grace time.Duration) error {
 done:=make(chan error,1)
 go func(){done<-srv.Serve(listener)}()
 select {
 case err:=<-done:
  if errors.Is(err,http.ErrServerClosed){return nil}
  return err
 case <-ctx.Done():
  // The cancel signal closes the listener, but is not the requests' deadline.
  drain,cancel:=context.WithTimeout(context.Background(),grace)
  defer cancel()
  if err:=srv.Shutdown(drain);err!=nil{
   _=srv.Close()
   <-done
   return fmt.Errorf("graceful shutdown: %w",err)
  }
  err:=<-done
  if errors.Is(err,http.ErrServerClosed){return nil}
  return err
 }
}
