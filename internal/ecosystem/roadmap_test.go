package ecosystem

import (
 "bytes"
 "errors"
 "strings"
 "encoding/json"
 "os"
 "path/filepath"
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

func TestRoadmapRejectsMismatchedStoredBlueprint(t *testing.T){
 r:=Roadmap{Dir:t.TempDir()}
 s:=Snapshot{Repository:"owner/source",Revision:strings.Repeat("a",40),ManifestFound:true,Analysis:ManifestAnalysis{Evidence:[]Evidence{{Path:"package.json",Dependency:"bullmq",Category:"event-stream-queue"}}}}
 b:=Candidates(s,"owner/target",[]string{"event-stream-queue"})[0]
 task,err:=r.Accept(b);if err!=nil{t.Fatal(err)}
 task.Blueprint.Target="owner/other"
 data,err:=json.Marshal(task);if err!=nil{t.Fatal(err)}
 if err=os.WriteFile(filepath.Join(r.Dir,"roadmap",task.ID+".json"),data,0600);err!=nil{t.Fatal(err)}
 if _,err=r.List();err==nil{t.Fatal("mismatched stored blueprint accepted")}
 if _,err=r.Accept(b);err==nil{t.Fatal("mismatched duplicate accepted")}
}

func TestRoadmapDirectorySyncRejectsMissingStorage(t *testing.T) {
 dir:=t.TempDir()
 if err:=syncRoadmapEntries(dir);err!=nil {t.Fatalf("temporary storage could not sync: %v",err)}
 if err:=syncRoadmapEntries(dir,filepath.Join(dir,"missing"));!os.IsNotExist(err) {t.Fatalf("missing child was accepted: %v",err)}
}

func TestRoadmapRejectsInvalidStoredBlueprintWithUnchangedID(t *testing.T) {
	cases := []struct {
		name  string
		alter func(*Blueprint)
	}{
		{"empty evidence", func(b *Blueprint) { b.Evidence = []Evidence{} }},
		{"empty prompt", func(b *Blueprint) { b.Prompt = "" }},
		{"wrong blueprint status", func(b *Blueprint) { b.Status = "completed" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := Roadmap{Dir: t.TempDir()}
			snapshot := Snapshot{
				Repository:    "owner/source",
				Revision:      strings.Repeat("a", 40),
				ManifestFound: true,
				Analysis:      ManifestAnalysis{Evidence: []Evidence{{Path: "package.json", Dependency: "bullmq", Category: "event-stream-queue"}}},
			}
			b := Candidates(snapshot, "owner/target", []string{"event-stream-queue"})[0]
			task, err := r.Accept(b)
			if err != nil {
				t.Fatal(err)
			}
			tc.alter(&task.Blueprint)
			if got := roadmapID(task.Blueprint); got != task.ID {
				t.Fatalf("fixture changed task ID: %s", got)
			}
			if _, err = r.Accept(task.Blueprint); err == nil {
				t.Fatal("invalid input accepted")
			}
			data, err := json.Marshal(task)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(r.Dir, "roadmap", task.ID+".json")
			if err = os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if items, err := r.List(); err == nil || len(items) != 0 {
				t.Fatalf("bad record returned: %v, %v", items, err)
			}
			if retried, err := r.Accept(b); err == nil || retried.ID != "" {
				t.Fatalf("bad record returned on retry: %+v, %v", retried, err)
			}
			stored, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(stored, data) {
				t.Fatal("rejected record was overwritten")
			}
		})
	}
}

func TestRoadmapResumeReturnsStoredTaskUnchanged(t *testing.T) {
 dir := t.TempDir()
 r := Roadmap{Dir: dir}
 s := Snapshot{Repository: "owner/source", Revision: strings.Repeat("a", 40), ManifestFound: true, Analysis: ManifestAnalysis{Evidence: []Evidence{{Path: "package.json", Dependency: "bullmq", Category: "event-stream-queue"}}}}
 b := Candidates(s, "owner/target", []string{"event-stream-queue"})[0]
 task, err := r.Accept(b); if err != nil { t.Fatal(err) }
 resumed, err := (Roadmap{Dir: dir}).Resume(b.Source, b.Target, b.Category, b.Revision)
 if err != nil || resumed.ID != task.ID || !resumed.CreatedAt.Equal(task.CreatedAt) || resumed.Status != "planned" { t.Fatalf("resume mismatch: %+v %v", resumed, err) }
 for _, tc := range []struct{ source, target, category, revision string }{
  {"owner/source", "owner/target", "", strings.Repeat("a", 40)},
  {"owner/source", "owner/source", "event-stream-queue", strings.Repeat("a", 40)},
  {"owner/source", "owner/target", "event-stream-queue", "not-a-revision"},
  {"./source", "owner/target", "event-stream-queue", strings.Repeat("a", 40)},
 } {
  if _, err := (Roadmap{Dir: dir}).Resume(tc.source, tc.target, tc.category, tc.revision); !errors.Is(err, ErrInvalidRoadmapKey) {
   t.Fatalf("expected invalid key error for %+v, got %v", tc, err)
  }
 }
 if _, err := (Roadmap{Dir: dir}).Resume("owner/source", "owner/target", "event-stream-queue", strings.Repeat("b", 40)); !os.IsNotExist(err) {
  t.Fatalf("expected not-exist for unknown key, got %v", err)
 }
}
