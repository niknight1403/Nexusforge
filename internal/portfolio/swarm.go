package portfolio

import (
 "context"
 "fmt"
 "sync"
 "time"
)

type AuditResult struct {
 Repository string
 Facts []string
 Error string
}

// AuditFunc must perform read-only operations and honor cancellation.
type AuditFunc func(context.Context, Repository) ([]string,error)

// AuditSwarm executes at most four concurrent repository audits.
func AuditSwarm(ctx context.Context,repos []Repository,audit AuditFunc) ([]AuditResult,error) {
 if audit==nil{return nil,fmt.Errorf("audit function required")}
 results:=make([]AuditResult,len(repos))
 jobs:=make(chan int)
 var wg sync.WaitGroup
 for worker:=0;worker<4;worker++ {
  wg.Add(1)
  go func(){
   defer wg.Done()
   for i:=range jobs {
    if ctx.Err()!=nil{return}
    task,cancel:=context.WithTimeout(ctx,30*time.Second)
    facts,err:=audit(task,repos[i])
    taskErr:=task.Err()
    cancel()
    result:=AuditResult{Repository:repos[i].FullName}
    if err!=nil||taskErr!=nil {result.Error="audit failed or timed out"} else {result.Facts=append([]string(nil),facts...)}
    results[i]=result
   }
  }()
 }
 for i:=range repos {
  select {
  case jobs<-i:
  case <-ctx.Done():
   close(jobs);wg.Wait();return nil,ctx.Err()
  }
 }
 close(jobs)
 wg.Wait()
 if ctx.Err()!=nil{return nil,ctx.Err()}
 return results,nil
}
