package portfolio

import (
 "os"
 "path/filepath"
 "testing"
)

func TestStateRoundTrip(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"state.json")
 s,err:=LoadState(path)
 if err!=nil || s.Version!=1 { t.Fatalf("initial state: %v",err) }
 h:=Fingerprint("test",1,"failure")
 s.Policy.RecordFailure("ci",h)
 s.Policy.ReserveAdvisor(Security)
 if err=SaveState(path,s);err!=nil { t.Fatal(err) }
 s,err=LoadState(path)
 if err!=nil { t.Fatal(err) }
 if s.Policy.AdvisorCalls!=1 { t.Fatal("lost advisor budget") }
 got,err:=s.Policy.RecordFailure("ci",h)
 if err!=nil || got!="ESCALATE" { t.Fatalf("lost retry history: %s %v",got,err) }
}

func TestStateRejectsInvalid(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"state.json")
 for _,data:=range []string{"{", "{\"version\":2}", "{\"version\":1} {}", "{\"version\":1,\"completed_sprint\":11}"} {
  if err:=os.WriteFile(path,[]byte(data),0600);err!=nil { t.Fatal(err) }
  if _,err:=LoadState(path);err==nil { t.Fatal("invalid state accepted") }
 }
}
