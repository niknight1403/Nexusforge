package portfolio

import (
 "context"
 "errors"
 "fmt"
 "sync/atomic"
 "testing"
 "time"
)

func TestAuditSwarmConcurrency(t *testing.T) {
 repos:=make([]Repository,12)
 for i:=range repos {repos[i].FullName=fmt.Sprintf("owner/repo-%d",i)}
 var active,peak atomic.Int32
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
 defer cancel()
 ready:=make(chan struct{},4)
 release:=make(chan struct{})
 done:=make(chan struct{})
 var results []AuditResult
 var err error
 go func(){
  defer close(done)
  results,err=AuditSwarm(ctx,repos,func(ctx context.Context,r Repository)([]string,error){
   n:=active.Add(1)
   defer active.Add(-1)
   for p:=peak.Load();n>p&&!peak.CompareAndSwap(p,n);p=peak.Load(){}
   select {case ready<-struct{}{}:default:}
   select {case <-release:return []string{r.FullName},nil;case <-ctx.Done():return nil,ctx.Err()}
  })
 }()
 for i:=0;i<4;i++ {select {case <-ready:case <-ctx.Done():close(release);<-done;t.Fatal("workers did not start")}}
 close(release)
 <-done
 if err!=nil||len(results)!=len(repos)||peak.Load()!=4 {t.Fatalf("unexpected audit outcome: peak=%d err=%v",peak.Load(),err)}
 for i,r:=range results {if r.Repository!=repos[i].FullName||len(r.Facts)!=1||r.Error!="" {t.Fatalf("invalid result %d",i)}}
}

func TestAuditSwarmFailure(t *testing.T){
 results,err:=AuditSwarm(context.Background(),[]Repository{{FullName:"owner/a"}},func(context.Context,Repository)([]string,error){return nil,errors.New("private diagnostic")})
 if err!=nil||len(results)!=1||results[0].Error!="audit failed or timed out" {t.Fatal("failure not sanitized")}
}

func TestAuditSwarmCancelled(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 _,err:=AuditSwarm(ctx,[]Repository{{FullName:"owner/a"}},func(context.Context,Repository)([]string,error){return nil,nil})
 if !errors.Is(err,context.Canceled){t.Fatal("cancellation not propagated")}
}
