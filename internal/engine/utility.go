package engine
import("fmt";"sort";"strings")
func utility(s *State,a Action)(string,error){
 if a.Kind=="system.summary"{
  r:=Resources(*s)
  switch a.Target{
  case "uname":return "CYPHER OS virtual Linux-compatible workstation",nil
  case "hostname":return "cypher",nil
  case "uptime":return fmt.Sprintf("%d seconds simulated active time",s.TimeMS/1000),nil
  case "free":return fmt.Sprintf("Virtual memory: %d / %d MiB",r.MemoryMB,r.CapacityMB),nil
  case "df":return fmt.Sprintf("Virtual storage: %d / %d bytes",r.Bytes,r.CapacityBytes),nil
  case "ps":var b strings.Builder;for _,id:=range []string{"init","desktop"}{p:=s.Processes[id];if p.Running{fmt.Fprintf(&b,"%s %s %d virtual MiB\n",p.ID,p.Name,p.MemoryMB)}};ids:=[]string{};for id:=range s.Windows{ids=append(ids,id)};sort.Strings(ids);for _,id:=range ids{fmt.Fprintf(&b,"app-%s 12 virtual MiB\n",id)};return b.String(),nil
  default:return "",fmt.Errorf("unknown virtual system query")
  }
 }
 p,e:=Resolve(s.CWD,a.Path);if e!=nil{return "",e};n,e:=Read(*s,p);if e!=nil{return "",e}
 switch a.Kind{
 case "file.head","file.tail":
  if n.Directory||a.Number<1||a.Number>1000{return "",fmt.Errorf("expected file and line count 1–1000")}
  lines:=strings.Split(n.Text,"\n");if len(lines)>1&&lines[len(lines)-1]==""{lines=lines[:len(lines)-1]}
  if len(lines)<=a.Number{observe(s,p,n)};if len(lines)>a.Number{if a.Kind=="file.head"{lines=lines[:a.Number]}else{lines=lines[len(lines)-a.Number:]}}
  out:=strings.Join(lines,"\n");if len(out)>maxAnalysisOutput{return "",fmt.Errorf("output too large; use a smaller line count")};return out,nil
 case "file.tree","file.du":
  if n.Directory{if _,e=List(*s,p);e!=nil{return "",e}}
  keys:=[]string{};size:=0
  for k:=range s.Files{if k==p||p=="/"||strings.HasPrefix(k,p+"/"){v,e:=Read(*s,k);if e==nil{keys=append(keys,k);size+=len(v.Text)}}}
  if a.Kind=="file.du"{return fmt.Sprintf("%d virtual bytes in readable records",size),nil}
  sort.Strings(keys);var out strings.Builder
  for _,k:=range keys{if out.Len()+len(k)+1>maxAnalysisOutput-64{out.WriteString("[results truncated]\n");break};out.WriteString(k+"\n")};return out.String(),nil
 }
 return "",fmt.Errorf("unknown utility")
}
