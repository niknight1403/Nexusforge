package portfolio

import "testing"

func TestRepeatedFailure(t *testing.T) {
 var p Policy
 h := Fingerprint("go test", 1, "failure")
 for i, want := range []string{"RETRY","ESCALATE","STOP"} {
  got, err := p.RecordFailure("ci", h)
  if err != nil || got != want { t.Fatalf("attempt %d: got %s, %v", i, got, err) }
 }
}

func TestAdvisorBudget(t *testing.T) {
 var p Policy
 if p.ReserveAdvisor("UNKNOWN") { t.Fatal("unknown trigger accepted") }
 for i:=0;i<3;i++ { if !p.ReserveAdvisor(Security) { t.Fatal("valid trigger rejected") } }
 if p.ReserveAdvisor(MergeGate) { t.Fatal("budget exceeded") }
}

func TestDifferentFailuresStop(t *testing.T) {
 var p Policy
 p.RecordFailure("ci", Fingerprint("go test",1,"first"))
 got, err := p.RecordFailure("ci", Fingerprint("go test",1,"second"))
 if err != nil || got != "STOP" { t.Fatalf("got %s, %v",got,err) }
}
