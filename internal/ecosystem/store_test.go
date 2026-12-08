package ecosystem

import (
 "encoding/json"
 "os"
 "strings"
 "testing"
 "time"
)

func TestStoreRoundTrip(t *testing.T){
 s:=Store{Dir:t.TempDir()}
 v:=Snapshot{Repository:"owner/repo",Revision:strings.Repeat("a",40),ScannedAt:time.Now().UTC(),ManifestFound:true,Analysis:ManifestAnalysis{Stack:[]string{"TypeScript"},Evidence:[]Evidence{{Path:"package.json",Dependency:"bullmq",Category:"event-stream-queue"}}}}
 if err:=s.Save(v);err!=nil{t.Fatal(err)}
 got,err:=s.Load("OWNER/REPO",v.Revision)
 if err!=nil||got.Revision!=v.Revision||len(got.Analysis.Evidence)!=1{t.Fatalf("got=%+v err=%v",got,err)}
 if _,err:=s.Load(v.Repository,strings.Repeat("b",40));!os.IsNotExist(err){t.Fatalf("expected cache miss: %v",err)}
 path,err:=s.path(v.Repository,v.Revision);if err!=nil{t.Fatal(err)}
 info,err:=os.Stat(path);if err!=nil{t.Fatal(err)}
 if info.Mode().Perm()&0077!=0{t.Fatal("snapshot permissions too broad")}
 if err:=os.WriteFile(path,[]byte("broken"),0600);err!=nil{t.Fatal(err)}
 if _,err:=s.Load(v.Repository,v.Revision);err==nil{t.Fatal("accepted corrupt snapshot")}
}
func TestStoreRejectInvalidKey(t *testing.T){
 s:=Store{Dir:t.TempDir()}
 if _,err:=s.Load("../escape","bad");err==nil{t.Fatal("accepted invalid key")}
}

func TestStoreRejectsInvalidAnalysisOnSaveAndLoad(t *testing.T) {
 base := Snapshot{Repository:"owner/repo",Revision:strings.Repeat("a",40),ScannedAt:time.Now().UTC(),
  ManifestFound:true,Analysis:ManifestAnalysis{Stack:[]string{"JavaScript"},Evidence:[]Evidence{}}}
 cases:=[]struct{name string; alter func(*Snapshot)}{
  {"manifest missing",func(v *Snapshot){v.ManifestFound=false}},
  {"missing stack",func(v *Snapshot){v.Analysis.Stack=nil}},
  {"missing evidence field",func(v *Snapshot){v.Analysis.Evidence=nil}},
  {"wrong category",func(v *Snapshot){v.Analysis.Evidence=[]Evidence{{Path:"package.json",Dependency:"bullmq",Category:"api-interface"}}}},
  {"unknown dependency",func(v *Snapshot){v.Analysis.Evidence=[]Evidence{{Path:"package.json",Dependency:"made-up",Category:"api-interface"}}}},
  {"duplicate dependency",func(v *Snapshot){
   e:=Evidence{Path:"package.json",Dependency:"bullmq",Category:"event-stream-queue"}
   v.Analysis.Evidence=[]Evidence{e,e}
  }},
 }
 for _,tc:=range cases{
  t.Run(tc.name,func(t *testing.T){
   s:=Store{Dir:t.TempDir()}
   if err:=s.Save(base);err!=nil {t.Fatalf("no-evidence manifest must be cacheable: %v",err)}
   v:=base;tc.alter(&v)
   if err:=s.Save(v);err==nil{t.Fatal("invalid snapshot was saved")}
   path,err:=s.path(base.Repository,base.Revision);if err!=nil{t.Fatal(err)}
   raw,err:=json.Marshal(v);if err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}
   if _,err:=s.Load(base.Repository,base.Revision);err==nil{t.Fatal("invalid snapshot was returned")}
  })
 }
}
