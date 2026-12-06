package portfolio

import (
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
)

type State struct {
 Version int `json:"version"`
 CompletedSprint int `json:"completed_sprint"`
 Policy Policy `json:"policy"`
}

func (s State) validate() error {
 if s.Version != 1 || s.CompletedSprint < 0 || s.CompletedSprint > 10 || s.Policy.AdvisorCalls < 0 || s.Policy.AdvisorCalls > 3 { return fmt.Errorf("invalid portfolio state") }
 for step, hashes := range s.Policy.Failures {
  if len(hashes)>2 { return fmt.Errorf("invalid retry history") }
  var p Policy
  for _, h := range hashes { if _, err := p.RecordFailure(step,h); err != nil { return err } }
 }
 return nil
}

// LoadState fails closed on malformed or unsupported state.
func LoadState(path string) (State,error) {
 var s State
 f,err:=os.Open(path)
 if os.IsNotExist(err) { return State{Version:1},nil }
 if err!=nil { return s,err }
 defer f.Close()
 info,err:=f.Stat()
 if err!=nil { return s,err }
 if !info.Mode().IsRegular() || info.Size()>1<<20 { return s,fmt.Errorf("invalid state file") }
 d:=json.NewDecoder(io.LimitReader(f,1<<20))
 d.DisallowUnknownFields()
 if err=d.Decode(&s);err!=nil { return s,fmt.Errorf("invalid state JSON") }
 var extra any
 if d.Decode(&extra)!=io.EOF { return s,fmt.Errorf("trailing state data") }
 return s,s.validate()
}

// SaveState uses atomic replacement. The coordinator must serialize writers.
func SaveState(path string,s State) error {
 if err:=s.validate();err!=nil{return err}
 data,err:=json.Marshal(s)
 if err!=nil{return err}
 if len(data)>1<<20{return fmt.Errorf("state too large")}
 dir:=filepath.Dir(path)
 f,err:=os.CreateTemp(dir,".portfolio-state-*")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 defer f.Close()
 if _,err=f.Write(data);err!=nil{return err}
 if err=f.Sync();err!=nil{return err}
 if err=f.Close();err!=nil{return err}
 if err=os.Rename(f.Name(),path);err!=nil{return err}
 d,err:=os.Open(dir)
 if err!=nil{return err}
 defer d.Close()
 return d.Sync()
}
