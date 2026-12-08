package ecosystem

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
)

const maxSnapshotBytes=4<<20

// Store persists revision-specific dependency evidence. The configured
// directory must be private and mounted on durable storage for deployments.
type Store struct { Dir string }

func(s Store) path(repo,revision string)(string,error){
 parts:=strings.Split(repo,"/")
 if s.Dir==""||len(parts)!=2||!repoPart.MatchString(parts[0])||!repoPart.MatchString(parts[1])||!revisionPattern.MatchString(revision){return "",errors.New("invalid snapshot key or store")}
 key:=sha256.Sum256([]byte(strings.ToLower(repo)+"\n"+revision))
 return filepath.Join(s.Dir,hex.EncodeToString(key[:])+".json"),nil
}

// Only positive scans with a structurally valid evidence contract are cacheable.
func validCachedSnapshot(v Snapshot) bool {
 if !v.ManifestFound || v.ScannedAt.IsZero() || len(v.Analysis.Stack)==0 || v.Analysis.Evidence==nil {return false}
 for _,item:=range v.Analysis.Stack {if strings.TrimSpace(item)=="" {return false}}
 seen:=make(map[string]bool,len(v.Analysis.Evidence))
 for _,e:=range v.Analysis.Evidence{
  category,ok:=manifestCategories[e.Dependency]
  if !ok || category!=e.Category || e.Path!="package.json" || seen[e.Dependency] {return false}
  seen[e.Dependency]=true
 }
 return true
}

func(s Store) Save(v Snapshot)error{
 path,err:=s.path(v.Repository,v.Revision);if err!=nil{return err}
 if !validCachedSnapshot(v){return errors.New("invalid snapshot analysis")}
 data,err:=json.Marshal(v);if err!=nil{return err}
 if len(data)>maxSnapshotBytes{return errors.New("snapshot too large")}
 if err=os.MkdirAll(s.Dir,0700);err!=nil{return err}
 f,err:=os.CreateTemp(s.Dir,".snapshot-*");if err!=nil{return err}
 defer os.Remove(f.Name())
 if _,err=f.Write(data);err!=nil{f.Close();return err}
 if err=f.Sync();err!=nil{f.Close();return err}
 if err=f.Close();err!=nil{return err}
 if err=os.Rename(f.Name(),path);err!=nil{return err}
 return nil
}

func(s Store) Load(repo,revision string)(Snapshot,error){
 path,err:=s.path(repo,revision);if err!=nil{return Snapshot{},err}
 f,err:=os.Open(path);if err!=nil{return Snapshot{},err};defer f.Close()
 data,err:=io.ReadAll(io.LimitReader(f,maxSnapshotBytes+1));if err!=nil{return Snapshot{},err}
 var v Snapshot
 if len(data)>maxSnapshotBytes||json.Unmarshal(data,&v)!=nil||!strings.EqualFold(v.Repository,repo)||v.Revision!=revision||!validCachedSnapshot(v){return Snapshot{},errors.New("invalid stored snapshot")}
 return v,nil
}
