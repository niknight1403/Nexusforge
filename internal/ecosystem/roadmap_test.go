package ecosystem

import (
 "strings"
 "testing"
)

func TestRoadmapPersistence(t *testing.T){
 dir:=t.TempDir()
 r:=Roadmap{Dir:dir}
 s:=Snapshot{Repository:"owner/source",Revision:strings.Repeat("a",40),ManifestFound:true,Analysis:ManifestAnalysis{Evidence:[]Evidence{{Path:"package.json",Dependency:"bullmq",Category:"event-stream-queue"}}}}
 b:=Candidates(s,"owner/target",[]string{"event-stream-queue"})[0]
 first,err:=r.Accept(b);if err!=nil{t.Fatal(err)}
 second,err:=r.Accept(b);if err!=nil{t.Fatal(err)}
 if first.ID!=second.ID||!first.CreatedAt.Equal(second.CreatedAt)||second.Status!="planned"{t.Fatal("duplicate task created")}
 items,err:=(Roadmap{Dir:dir}).List();if err!=nil||len(items)!=1||items[0].ID!=first.ID{t.Fatalf("persisted items=%+v err=%v",items,err)}
 b.Target=b.Source
 if _,err:=r.Accept(b);err==nil{t.Fatal("self integration accepted")}
}
