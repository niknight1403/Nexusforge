package ecosystem

import (
 "bytes"
 "io"
 "context"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "time"
)

type GraphInput struct { ID, Name, Source, Location, Branch string }
type GraphEvidence struct {
 Tag string `json:"tag"`
 Path string `json:"path"`
 Signal string `json:"signal"`
}
type GraphHygiene struct {
 HasReadme bool `json:"hasReadme"`
 HasGitignore bool `json:"hasGitignore"`
 HasEnvExample bool `json:"hasEnvExample"`
 HasCIWorkflow bool `json:"hasCiWorkflow"`
 LeakedEnvFiles []string `json:"leakedEnvFiles"`
 SensitivePaths []string `json:"sensitivePaths"`
 BuildArtifacts []string `json:"buildArtifacts"`
 Status string `json:"status"`
}
type GraphRepo struct {
 ID string `json:"id"`
 Name string `json:"name"`
 SourceType string `json:"sourceType"`
 ScanStatus string `json:"scanStatus"`
 Revision string `json:"revision"`
 LastScannedAt time.Time `json:"lastScannedAt"`
 Stack []string `json:"stack"`
 Entrypoints []string `json:"entrypoints"`
 Scripts []string `json:"scripts"`
 Dependencies map[string]string `json:"dependencies"`
 Capabilities []string `json:"capabilities"`
 Evidence []GraphEvidence `json:"evidence"`
 Hygiene GraphHygiene `json:"hygiene"`
 Warnings []string `json:"warnings"`
}
type GraphSummary struct {
 TotalRepos int `json:"totalRepos"`
 GreenRepos int `json:"greenRepos"`
 EmptyRepos int `json:"emptyRepos"`
 TopCapabilities map[string]int `json:"topCapabilities"`
}
type NexusGraph struct {
 SchemaVersion string `json:"schemaVersion"`
 GeneratedAt time.Time `json:"generatedAt"`
 Repos []GraphRepo `json:"repos"`
 Summary GraphSummary `json:"summary"`
}
type graphEntry struct { Path, SHA, Mode string; Size int64 }
type graphSource struct { empty bool; revision string; entries []graphEntry; unignored []string; read func(context.Context,graphEntry)([]byte,error) }

const graphManifestLimit=256
const graphBlobLimit=256<<10

// Reuse the bounded local Git pattern from feat/wp-01-nexus-graph.
type graphOutputBuffer struct { bytes.Buffer; limit int }
func (b *graphOutputBuffer) Write(p []byte)(int,error){
 if len(p)>b.limit-b.Len(){return 0,errors.New("local Git output exceeds limit")}
 return b.Buffer.Write(p)
}
func gitOutput(ctx context.Context,dir string,args ...string)([]byte,error) {
 // Read-only fixed subcommands; no checkout, hooks, scripts or package execution.
 cmd:=exec.CommandContext(ctx,"git",append([]string{"--no-pager","--no-replace-objects","-c","core.fsmonitor=false","-c","core.hooksPath=/dev/null","-C",dir},args...)...)
 for _,value:=range os.Environ(){if !strings.HasPrefix(value,"GIT_"){cmd.Env=append(cmd.Env,value)}}
 cmd.Env=append(cmd.Env,"GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","GIT_OPTIONAL_LOCKS=0","GIT_NO_LAZY_FETCH=1","GIT_TERMINAL_PROMPT=0","GIT_ALLOW_PROTOCOL=")
 limit:=32<<20
 if len(args)>0&&args[0]=="cat-file"{limit=graphBlobLimit}
 out:=&graphOutputBuffer{limit:limit};cmd.Stdout=out;cmd.Stderr=io.Discard
 if err:=cmd.Run();err!=nil{return nil,errors.New("local Git snapshot unavailable or exceeds limit")}
 return out.Bytes(),nil
}
func localGraphSource(ctx context.Context,location string)(graphSource,error){
 dir,err:=filepath.Abs(location);if err!=nil{return graphSource{},err}
 bare,err:=gitOutput(ctx,dir,"rev-parse","--is-bare-repository");if err!=nil{return graphSource{},err}
 isBare:=strings.TrimSpace(string(bare))=="true"
 if !isBare{
  root,err:=gitOutput(ctx,dir,"rev-parse","--show-toplevel");if err!=nil{return graphSource{},err}
  dir=strings.TrimSuffix(string(root),"\n");if dir==""{return graphSource{},errors.New("missing Git root")}
 }
 rev,err:=gitOutput(ctx,dir,"rev-parse","--verify","HEAD");if err!=nil{return graphSource{},err}
 revision:=strings.TrimSpace(string(rev));if !revisionPattern.MatchString(revision){return graphSource{},errors.New("invalid local revision")}
 data,err:=gitOutput(ctx,dir,"ls-tree","-r","-l","-z",revision);if err!=nil{return graphSource{},err}
 src:=graphSource{revision:revision,entries:[]graphEntry{},unignored:[]string{}}
 for _,line:=range strings.Split(string(data),"\x00"){
  if line==""{continue};header,path,ok:=strings.Cut(line,"\t");fields:=strings.Fields(header)
  if !ok||len(fields)!=4{return graphSource{},errors.New("invalid local tree entry")}
  if fields[1]!="blob"{continue}
  var size int64
  if _,err:=fmt.Sscan(fields[3],&size);err!=nil{return graphSource{},errors.New("invalid local blob size")}
  src.entries=append(src.entries,graphEntry{path,fields[2],fields[0],size})
 }
 if !isBare{
  others,err:=gitOutput(ctx,dir,"ls-files","--cached","--others","--exclude-standard","-z");if err!=nil{return graphSource{},err}
  for _,path:=range strings.Split(string(others),"\x00"){if graphEnvPath(path){src.unignored=append(src.unignored,path)}}
 }
 src.read=func(ctx context.Context,e graphEntry)([]byte,error){
  if e.Size>graphBlobLimit||!revisionPattern.MatchString(e.SHA){return nil,errors.New("invalid or oversized local manifest")}
  return gitOutput(ctx,dir,"cat-file","blob",e.SHA)
 }
 return src,nil
}
func (c Client) githubGraphSource(ctx context.Context,in GraphInput)(graphSource,error){
 parts:=strings.Split(in.Location,"/")
 if len(parts)!=2||!repoPart.MatchString(parts[0])||!repoPart.MatchString(parts[1])||parts[0]=="."||parts[0]==".."||parts[1]=="."||parts[1]==".."{return graphSource{},errors.New("invalid GitHub repository")}
 base:="/repos/"+url.PathEscape(parts[0])+"/"+url.PathEscape(parts[1])
 branch:=in.Branch
 if branch==""{
  var metadata struct{DefaultBranch string `json:"default_branch"`}
  if _,err:=c.readJSON(ctx,base,&metadata);err!=nil{return graphSource{},err};branch=metadata.DefaultBranch
 }
 if branch==""{return graphSource{},errors.New("missing default branch")}
 var commit struct{SHA string `json:"sha"`;Commit struct{Tree struct{SHA string `json:"sha"`} `json:"tree"`} `json:"commit"`}
 status,err:=c.readJSON(ctx,base+"/commits/"+url.PathEscape(branch),&commit)
 if err!=nil{
  if status==409{
   var metadata struct{Size *int64 `json:"size"`}
   if _,metaErr:=c.readJSON(ctx,base,&metadata);metaErr==nil&&metadata.Size!=nil&&*metadata.Size==0{
    return graphSource{empty:true,entries:[]graphEntry{},unignored:[]string{}},nil
   }
  }
  return graphSource{},err
 }
 if !revisionPattern.MatchString(commit.SHA)||!revisionPattern.MatchString(commit.Commit.Tree.SHA){return graphSource{},errors.New("invalid remote revision")}
 var tree struct{Truncated bool `json:"truncated"`;Tree []struct{Path string `json:"path"`;SHA string `json:"sha"`;Mode string `json:"mode"`;Type string `json:"type"`;Size int64 `json:"size"`} `json:"tree"`}
 if _,err:=c.readJSON(ctx,base+"/git/trees/"+commit.Commit.Tree.SHA+"?recursive=1",&tree);err!=nil{return graphSource{},err}
 if tree.Truncated||tree.Tree==nil{return graphSource{},errors.New("incomplete GitHub tree")}
 src:=graphSource{revision:commit.SHA,entries:[]graphEntry{},unignored:[]string{}}
 for _,e:=range tree.Tree{if e.Type=="blob"{src.entries=append(src.entries,graphEntry{e.Path,e.SHA,e.Mode,e.Size})}}
 src.read=func(ctx context.Context,e graphEntry)([]byte,error){
  if !revisionPattern.MatchString(e.SHA)||e.Size>graphBlobLimit{return nil,errors.New("invalid or oversized remote manifest")}
  var blob struct{Content string `json:"content"`;Encoding string `json:"encoding"`}
  if _,err:=c.readJSON(ctx,base+"/git/blobs/"+e.SHA,&blob);err!=nil{return nil,err}
  if blob.Encoding!="base64"{return nil,errors.New("unsupported remote encoding")}
  data,err:=base64.StdEncoding.DecodeString(blob.Content);if err!=nil||len(data)>graphBlobLimit{return nil,errors.New("invalid remote manifest")}
  return data,nil
 }
 return src,nil
}
func graphEnvPath(path string)bool{
 name:=strings.ToLower(filepath.Base(path))
 if name!=".env"&&!strings.HasPrefix(name,".env."){return false}
 for _,suffix:=range []string{".example",".sample",".template"}{if strings.HasSuffix(name,suffix){return false}}
 return true
}
func graphManifestPath(path string)bool{
 for _,part:=range strings.Split(path,"/"){switch strings.ToLower(part){case ".git","node_modules","vendor","dist","build","fixtures","testdata":return false}}
 name:=strings.ToLower(filepath.Base(path))
 switch name{case "package.json","pyproject.toml","requirements.txt","go.mod","build.gradle","build.gradle.kts","dockerfile","pubspec.yaml","cargo.toml":return true}
 return strings.HasPrefix(path,".github/workflows/")&&(strings.HasSuffix(name,".yml")||strings.HasSuffix(name,".yaml"))
}
var graphSafeDependency=regexp.MustCompile("^[A-Za-z0-9_@./+-]{1,160}$")
// Only conventional numeric version constraints are emitted. Never emit URL specs.
var graphSafeVersion=regexp.MustCompile("^[vV]?[0-9.*^~<>=| ,!+-]{1,100}$")
var graphRequirementLine=regexp.MustCompile("^([A-Za-z0-9_.-]+)(?:\\[[^]]+\\])?\\s*((?:[<>=!~].*)?)$")
var graphQuotedRequirement=regexp.MustCompile("[\"']([A-Za-z0-9_.-]+(?:\\[[^]]+\\])?(?:\\s*[<>=!~][^\"']*)?)[\"']")
var graphGradleDep=regexp.MustCompile("(?:implementation|api|runtimeOnly|testImplementation)\\s*\\(?\\s*[\"']([A-Za-z0-9_.-]+):([A-Za-z0-9_.-]+):([^\"']+)[\"']")
var graphWorkflowUse=regexp.MustCompile("(?m)^\\s*(?:-\\s*)?uses:\\s*['\"]?([A-Za-z0-9_.-]+/[A-Za-z0-9_./-]+)@")
var graphDependencySignals=map[string]string{
 "expo":"mobile-expo","react-native":"mobile-react-native","openai":"llm-routing","litellm":"llm-routing","ollama":"llm-routing","openrouter":"llm-routing","@openrouter/ai-sdk-provider":"llm-routing","@modelcontextprotocol/sdk":"mcp-tools","@modelcontextprotocol/client":"mcp-tools","@neondatabase/serverless":"postgres-db","drizzle-orm":"database-orm","ai":"llm-client","mcp":"mcp-tools","pg":"postgres-db","psycopg":"postgres-db","psycopg2":"postgres-db","asyncpg":"postgres-db","postgres":"postgres-db","@trpc/server":"api-interface","fastapi":"api-interface","express":"api-interface","bullmq":"event-stream-queue","stripe":"payment-integration","expo-audio":"audio-dsp","expo-av":"audio-media","react-native-midi":"hardware-audio-media","librosa":"audio-dsp","pyaudio":"audio-dsp",
}
func graphOrdered(values map[string]bool)[]string{out:=make([]string,0,len(values));for v:=range values{out=append(out,v)};sort.Strings(out);return out}

func analyzeGraphSource(ctx context.Context,in GraphInput,src graphSource,now time.Time)(GraphRepo,error){
 r:=GraphRepo{ID:in.ID,Name:in.Name,SourceType:in.Source,ScanStatus:"scanned",Revision:src.revision,LastScannedAt:now,Dependencies:map[string]string{},Evidence:[]GraphEvidence{},Warnings:[]string{}}
 r.Hygiene=GraphHygiene{LeakedEnvFiles:[]string{},SensitivePaths:[]string{},BuildArtifacts:[]string{}}
 if src.empty{
  r.ScanStatus="empty"
  r.Stack=[]string{};r.Entrypoints=[]string{};r.Scripts=[]string{};r.Capabilities=[]string{}
  r.Hygiene.Status="warn";r.Warnings=append(r.Warnings,"GitHub reports no commit and repository size zero")
  return r,nil
 }
 stacks,tags,entries,envPaths,sensitive,artifacts,scripts:=map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{}
 add:=func(tag,path,signal string){tags[tag]=true;r.Evidence=append(r.Evidence,GraphEvidence{tag,path,signal})}
 dep:=func(path,name,version string){
  if !graphSafeDependency.MatchString(name){return}
  if !graphSafeVersion.MatchString(version){version="unspecified"}
  key:=name
  if old,ok:=r.Dependencies[key];ok&&old!=version{key=path+":"+name}
  r.Dependencies[key]=version
  if tag,ok:=graphDependencySignals[strings.ToLower(name)];ok{add(tag,path,name)}
 }
 requirement:=func(path,line string){m:=graphRequirementLine.FindStringSubmatch(strings.TrimSpace(line));if m!=nil{dep(path,m[1],strings.TrimSpace(m[2]))}}
 sort.Slice(src.entries,func(i,j int)bool{return src.entries[i].Path<src.entries[j].Path})
 count:=0
 for _,e:=range src.entries{
  if err:=ctx.Err();err!=nil{return GraphRepo{},err}
  p:=e.Path;name:=strings.ToLower(filepath.Base(p));low:=strings.ToLower(p)
  if name=="readme.md"&&p==filepath.Base(p){r.Hygiene.HasReadme=true}
  if p==".gitignore"{r.Hygiene.HasGitignore=true}
  if p==".env.example"{r.Hygiene.HasEnvExample=true}
  if graphEnvPath(p){envPaths[p]=true}
  if strings.HasSuffix(low,".pem")||strings.HasSuffix(low,".key")||strings.HasSuffix(low,".jks")||strings.HasSuffix(low,".keystore")||name=="id_rsa"||name=="id_ed25519"{sensitive[p]=true}
  if strings.HasSuffix(low,".apk")||strings.HasSuffix(low,".aab")||strings.HasSuffix(low,".ipa")||strings.Contains("/"+low,"/node_modules/")||strings.Contains("/"+low,"/dist/")||strings.Contains("/"+low,"/build/"){artifacts[p]=true}
  switch name{case "main.go","main.py","app.py","server.py","index.ts","index.js","main.kt","mainactivity.kt","mainactivity.java","app.tsx","app.js":entries[p]=true}
  if strings.HasPrefix(p,".github/workflows/")&&(strings.HasSuffix(name,".yml")||strings.HasSuffix(name,".yaml"))&& (e.Mode=="100644"||e.Mode=="100755"){r.Hygiene.HasCIWorkflow=true;add("ci-github-actions",p,"tracked workflow file")}
  // Path-level signals are explicitly weaker than inspected dependency evidence.
  switch {
  case low=="compose.litellm.yaml"||low=="config/litellm/config.yaml":add("llm-routing",p,"routing configuration path")
  case strings.Contains(low,"free-route-hunter")||strings.Contains(low,"free_route_hunter"):if !strings.Contains(low,"test")&&!strings.HasSuffix(low,".md"){add("llm-routing",p,"routing component path")}
  case name=="tool_catalog.py"||name=="dottoolcatalog.kt"||name=="capability_manifest.py":add("tool-catalog",p,"tool catalog component path")
  }
  if !graphManifestPath(p){continue}
  if e.Mode!="100644"&&e.Mode!="100755"{r.Warnings=append(r.Warnings,"non-regular manifest skipped: "+p);continue}
  count++;if count>graphManifestLimit{r.Warnings=append(r.Warnings,"manifest budget exceeded; skipped: "+p);continue}
  if e.Size>graphBlobLimit{r.Warnings=append(r.Warnings,"oversized manifest skipped: "+p);continue}
  data,err:=src.read(ctx,e);if err!=nil{return GraphRepo{},fmt.Errorf("cannot read manifest %s: %w",p,err)}
  if len(data)>graphBlobLimit{return GraphRepo{},errors.New("manifest exceeds read limit")}
  text:=string(data);lower:=strings.ToLower(text)
  switch name{
  case "package.json":
   var manifest struct{Dependencies map[string]string `json:"dependencies"`;DevDependencies map[string]string `json:"devDependencies"`;Main string `json:"main"`;Scripts map[string]string `json:"scripts"`}
   if !strings.HasPrefix(strings.TrimSpace(text),"{")||json.Unmarshal(data,&manifest)!=nil{r.Warnings=append(r.Warnings,"invalid JSON: "+p);continue}
   stacks["JavaScript"]=true
   for _,deps:=range []map[string]string{manifest.Dependencies,manifest.DevDependencies}{keys:=make([]string,0,len(deps));for k:=range deps{keys=append(keys,k)};sort.Strings(keys);for _,k:=range keys{dep(p,k,deps[k]);if k=="typescript"{stacks["TypeScript"]=true};if k=="expo"{stacks["Expo"]=true};if k=="react-native"{stacks["React Native"]=true}}}
   for k:=range manifest.Scripts{if graphSafeDependency.MatchString(k){scripts[p+":"+k]=true}}
   if manifest.Main!=""&&graphSafeDependency.MatchString(manifest.Main)&&!strings.Contains(manifest.Main,".."){entries[filepath.ToSlash(filepath.Join(filepath.Dir(p),manifest.Main))]=true}
  case "requirements.txt":
   stacks["Python"]=true
   for _,line:=range strings.Split(text,"\n"){line=strings.TrimSpace(strings.SplitN(line,"#",2)[0]);if line!=""{requirement(p,line)}}
  case "pyproject.toml":
   stacks["Python"]=true;section:="";inDeps:=false
   for _,line:=range strings.Split(text,"\n"){
    line=strings.TrimSpace(line);if strings.HasPrefix(line,"#")||line==""{continue}
    if strings.HasPrefix(line,"[")&&!inDeps{section=line;continue}
    if section=="[project]"&&(strings.HasPrefix(line,"dependencies")||inDeps){
     if !inDeps&&!strings.Contains(line,"["){r.Warnings=append(r.Warnings,"unsupported dependencies declaration: "+p);continue}
     for _,m:=range graphQuotedRequirement.FindAllStringSubmatch(line,-1){requirement(p,m[1])}
     inDeps=!strings.HasSuffix(strings.TrimSpace(strings.SplitN(line,"#",2)[0]),"]");continue
    }
    if section=="[tool.poetry.dependencies]"||strings.HasPrefix(section,"[tool.poetry.group.")&&strings.HasSuffix(section,".dependencies]"){k,v,ok:=strings.Cut(line,"=");if ok{dep(p,strings.TrimSpace(k),strings.Trim(strings.TrimSpace(v),"\"'"))}}
   }
   if inDeps{r.Warnings=append(r.Warnings,"incomplete dependency array: "+p)}
  case "go.mod":
   stacks["Go"]=true
   inRequire:=false
   for _,line:=range strings.Split(text,"\n"){
    fields:=strings.Fields(strings.SplitN(line,"//",2)[0]);if len(fields)==0{continue}
    if fields[0]=="require"{if len(fields)==2&&fields[1]=="("{inRequire=true;continue};if len(fields)>=3{dep(p,fields[1],fields[2])};continue}
    if fields[0]==")"{inRequire=false;continue}
    if inRequire&&len(fields)>=2{dep(p,fields[0],fields[1])}
   }
  case "cargo.toml":stacks["Rust"]=true
  case "pubspec.yaml":stacks["Dart/Flutter"]=true;add("mobile-flutter",p,"pubspec.yaml")
  case "dockerfile":add("container-build",p,"Dockerfile")
  case "build.gradle","build.gradle.kts":
   stacks["Gradle"]=true
   if strings.Contains(lower,"com.android.application")||strings.Contains(lower,"com.android.library"){stacks["Android"]=true;add("android-build",p,"Android plugin")}
   if strings.Contains(lower,"org.jetbrains.kotlin.android")||strings.Contains(lower,"kotlin-android"){stacks["Kotlin"]=true;add("android-kotlin",p,"Kotlin Android plugin")}
   for _,m:=range graphGradleDep.FindAllStringSubmatch(text,-1){dep(p,m[1]+"/"+m[2],m[3])}
  default:
   for _,m:=range graphWorkflowUse.FindAllStringSubmatch(text,-1){
    switch m[1]{case "actions/setup-go":add("ci-go",p,m[1]);case "actions/setup-node":add("ci-node",p,m[1]);case "actions/setup-python":add("ci-python",p,m[1]);case "actions/setup-java":add("ci-java",p,m[1]);case "reactivecircus/android-emulator-runner":add("ci-android",p,m[1])}
   }
  }
 }
 for _,p:=range src.unignored{envPaths[p]=true}
 r.Stack=graphOrdered(stacks);r.Entrypoints=graphOrdered(entries);r.Scripts=graphOrdered(scripts);r.Capabilities=graphOrdered(tags)
 r.Hygiene.LeakedEnvFiles=graphOrdered(envPaths);r.Hygiene.SensitivePaths=graphOrdered(sensitive);r.Hygiene.BuildArtifacts=graphOrdered(artifacts)
 r.Hygiene.Status="green"
 if !r.Hygiene.HasReadme||!r.Hygiene.HasGitignore||!r.Hygiene.HasEnvExample||!r.Hygiene.HasCIWorkflow||len(r.Warnings)>0{r.Hygiene.Status="warn"}
 if len(envPaths)>0||len(sensitive)>0||len(artifacts)>0{r.Hygiene.Status="fail"}
 sort.Slice(r.Evidence,func(i,j int)bool{a,b:=r.Evidence[i],r.Evidence[j];if a.Tag!=b.Tag{return a.Tag<b.Tag};if a.Path!=b.Path{return a.Path<b.Path};return a.Signal<b.Signal})
 return r,nil
}
func (c Client) BuildGraph(ctx context.Context,inputs []GraphInput,now time.Time)(NexusGraph,error){
 if len(inputs)==0||now.IsZero(){return NexusGraph{},errors.New("empty graph input or timestamp")}
 graph:=NexusGraph{SchemaVersion:"1.0.0",GeneratedAt:now.UTC(),Repos:[]GraphRepo{},Summary:GraphSummary{TopCapabilities:map[string]int{}}}
 inputs=append([]GraphInput(nil),inputs...);sort.Slice(inputs,func(i,j int)bool{return inputs[i].ID<inputs[j].ID})
 seen:=map[string]bool{}
 for _,in:=range inputs{
  if in.ID==""||in.Name==""||seen[strings.ToLower(in.ID)]{return NexusGraph{},errors.New("invalid or duplicate graph input")};seen[strings.ToLower(in.ID)]=true
  var src graphSource;var err error
  switch in.Source{case "local":src,err=localGraphSource(ctx,in.Location);case "github":src,err=c.githubGraphSource(ctx,in);default:err=errors.New("unsupported source")}
  if err!=nil{return NexusGraph{},fmt.Errorf("%s: %w",in.ID,err)}
  r,err:=analyzeGraphSource(ctx,in,src,graph.GeneratedAt);if err!=nil{return NexusGraph{},fmt.Errorf("%s: %w",in.ID,err)}
  graph.Repos=append(graph.Repos,r);if r.ScanStatus=="empty"{graph.Summary.EmptyRepos++};if r.Hygiene.Status=="green"{graph.Summary.GreenRepos++};for _,tag:=range r.Capabilities{graph.Summary.TopCapabilities[tag]++}
 }
 graph.Summary.TotalRepos=len(graph.Repos);return graph,graph.Validate()
}
func (g NexusGraph) Validate()error{
 if g.SchemaVersion!="1.0.0"||g.GeneratedAt.IsZero()||len(g.Repos)==0||g.Summary.TotalRepos!=len(g.Repos){return errors.New("invalid graph header")}
 counts:=map[string]int{};green,empty:=0,0;seen:=map[string]bool{}
 for _,r:=range g.Repos{
  if r.ID==""||r.Name==""||seen[strings.ToLower(r.ID)]||!r.LastScannedAt.Equal(g.GeneratedAt)||(r.SourceType!="local"&&r.SourceType!="github"){return errors.New("invalid graph repository")};seen[strings.ToLower(r.ID)]=true
  switch r.ScanStatus{
  case "scanned":if !revisionPattern.MatchString(r.Revision){return errors.New("invalid scanned revision")}
  case "empty":if r.SourceType!="github"||r.Revision!=""||r.Hygiene.Status!="warn"||len(r.Capabilities)!=0||len(r.Evidence)!=0||len(r.Dependencies)!=0{return errors.New("invalid empty repository")};empty++
  default:return errors.New("invalid scan status")
  }
  if r.Hygiene.Status=="green"{green++}else if r.Hygiene.Status!="warn"&&r.Hygiene.Status!="fail"{return errors.New("invalid hygiene status")}
  tags:=map[string]bool{};for _,e:=range r.Evidence{if e.Tag==""||e.Path==""||e.Signal==""{return errors.New("invalid capability evidence")};tags[e.Tag]=true}
  if len(tags)!=len(r.Capabilities){return errors.New("capability evidence mismatch")}
  for _,tag:=range r.Capabilities{if !tags[tag]{return errors.New("capability evidence missing")};delete(tags,tag);counts[tag]++}
 }
 if green!=g.Summary.GreenRepos||empty!=g.Summary.EmptyRepos||len(counts)!=len(g.Summary.TopCapabilities){return errors.New("graph summary mismatch")}
 for tag,n:=range counts{if g.Summary.TopCapabilities[tag]!=n{return errors.New("graph summary mismatch")}}
 return nil
}
func WriteGraph(path string,g NexusGraph)error{
 if err:=g.Validate();err!=nil{return err}
 data,err:=json.MarshalIndent(g,"","  ");if err!=nil{return err};data=append(data,'\n')
 dir:=filepath.Dir(path);if err=os.MkdirAll(dir,0700);err!=nil{return err}
 f,err:=os.CreateTemp(dir,".nexus-graph-*.tmp");if err!=nil{return err};defer os.Remove(f.Name());defer f.Close()
 if _,err=f.Write(data);err!=nil{return err};if err=f.Sync();err!=nil{return err};if err=f.Close();err!=nil{return err}
 if err=os.Rename(f.Name(),path);err!=nil{return err}
 d,err:=os.Open(dir);if err!=nil{return err};defer d.Close();return d.Sync()
}
