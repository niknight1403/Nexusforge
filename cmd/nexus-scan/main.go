package main

import (
 "context"
 "flag"
 "fmt"
 "io"
 "os"
 "os/signal"
 "path/filepath"
 "strings"
 "text/tabwriter"
 "time"

 "github.com/niknight1403/Nexusforge/internal/ecosystem"
)

type values []string
func(v *values)String()string{return strings.Join(*v,",")}
func(v *values)Set(s string)error{if strings.TrimSpace(s)==""{return fmt.Errorf("empty repository input")};*v=append(*v,s);return nil}

func run(ctx context.Context,args []string,out io.Writer)error{
 fs:=flag.NewFlagSet("nexus-scan",flag.ContinueOnError)
 fs.SetOutput(out)
 var local,repos values
 fs.Var(&local,"local","Local Git root (repeatable)")
 fs.Var(&repos,"repo","GitHub owner/repo (repeatable)")
 owner:=fs.String("owner",os.Getenv("NEXUSFORGE_GITHUB_OWNER"),"Owner filter for discovered repositories")
 dest:=fs.String("out","data/nexus-graph.json","Private graph output path")
 timeout:=fs.Duration("timeout",20*time.Minute,"Whole scan timeout")
 if err:=fs.Parse(args);err!=nil{return err}
 if fs.NArg()!=0||*timeout<=0||strings.TrimSpace(*dest)==""{return fmt.Errorf("invalid scan arguments")}
 ctx,cancel:=context.WithTimeout(ctx,*timeout);defer cancel()
 token:=os.Getenv("NEXUSFORGE_GITHUB_TOKEN");if token==""{token=os.Getenv("GITHUB_TOKEN")}
 client:=ecosystem.Client{Token:token}
 inputs:=[]ecosystem.GraphInput{}
 for _,dir:=range local{
  absolute,err:=filepath.Abs(dir);if err!=nil{return err}
  inputs=append(inputs,ecosystem.GraphInput{ID:"local:"+absolute,Name:filepath.Base(absolute),Source:"local",Location:absolute})
 }
 for _,slug:=range repos{inputs=append(inputs,ecosystem.GraphInput{ID:slug,Name:slug,Source:"github",Location:slug})}
 if len(inputs)==0{
  inventory,err:=client.Discover(ctx);if err!=nil{return err}
  for _,r:=range inventory.Repositories{
   if *owner!=""&&!strings.EqualFold(strings.SplitN(r.FullName,"/",2)[0],*owner){continue}
   inputs=append(inputs,ecosystem.GraphInput{ID:r.FullName,Name:r.FullName,Source:"github",Location:r.FullName,Branch:r.DefaultBranch})
  }
 }
 if len(inputs)==0{return fmt.Errorf("no repositories selected")}
 graph,err:=client.BuildGraph(ctx,inputs,time.Now().UTC());if err!=nil{return err}
 if err=ecosystem.WriteGraph(*dest,graph);err!=nil{return err}
 w:=tabwriter.NewWriter(out,0,2,2,' ',0)
 fmt.Fprintln(w,"REPOSITORY\tREVISION\tSTACK\tCAPABILITIES\tHYGIENE")
 for _,r:=range graph.Repos{revision:=r.Revision;if len(revision)>12{revision=revision[:12]};if revision==""{revision="(empty)"};fmt.Fprintf(w,"%q\t%s\t%s\t%d\t%s\n",r.Name,revision,strings.Join(r.Stack,","),len(r.Capabilities),r.Hygiene.Status)}
 if err=w.Flush();err!=nil{return err}
 _,err=fmt.Fprintf(out,"Scanned %d repositories, %d hygiene green, %d empty. Graph: %q\n",graph.Summary.TotalRepos,graph.Summary.GreenRepos,graph.Summary.EmptyRepos,*dest)
 return err
}
func main(){
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 if err:=run(ctx,os.Args[1:],os.Stdout);err!=nil{fmt.Fprintln(os.Stderr,"scan:",err);os.Exit(1)}
}
