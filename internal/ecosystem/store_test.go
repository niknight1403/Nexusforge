package ecosystem

import (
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
