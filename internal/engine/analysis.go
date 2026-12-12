package engine

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "sort"
 "strings"
)

const maxAnalysisOutput = 64 << 10

// All analysis operates on permission-checked virtual records, never host files.
func inspect(s State,a Action)(string,error){
 p,err:=Resolve(s.CWD,a.Path);if err!=nil{return "",err}
 if a.Kind=="file.search"{
  if _,err:=List(s,p);err!=nil{return "",err}
  if len(a.Text)==0||len(a.Text)>512{return "",fmt.Errorf("enter a search term of 1–512 bytes")}
  if a.Target!=""&&a.Target!="name"&&a.Target!="content"{return "",fmt.Errorf("invalid search mode")}
  keys:=make([]string,0,len(s.Files));for k:=range s.Files{if k!=p&&(p=="/"||strings.HasPrefix(k,p+"/")){keys=append(keys,k)}};sort.Strings(keys)
  var out strings.Builder
  for _,k:=range keys{n,e:=Read(s,k);if e!=nil{continue};match:=strings.Contains(strings.ToLower(k),strings.ToLower(a.Text));if a.Target=="content"{match=!n.Directory&&strings.Contains(n.Text,a.Text)};if !match{continue};if out.Len()+len(k)+1>maxAnalysisOutput-64{out.WriteString("[results truncated]\n");break};out.WriteString(k+"\n")}
  return strings.TrimSuffix(out.String(),"\n"),nil
 }
 n,err:=Read(s,p);if err!=nil{return "",err}
 switch a.Kind{
 case "file.stat":
  kind:="file";if n.Directory{kind="directory"}
  return fmt.Sprintf("Path: %s\nType: %s\nOwner: %s\nGroup: %s\nPermissions: %04o\nBytes: %d\nModified (virtual ms): %d",p,kind,n.Owner,nodeGroup(n),n.Mode,len(n.Text),n.Modified),nil
 case "file.hash","file.hex","file.diff","file.concat.hash","file.grep":
  if n.Directory{return "",fmt.Errorf("expected a file")}
 default:return "",fmt.Errorf("unknown analysis action")
 }
 switch a.Kind{
 case "file.hash":h:=sha256.Sum256([]byte(n.Text));return hex.EncodeToString(h[:]),nil
 case "file.hex":
  b:=[]byte(n.Text);const limit=4096;if len(b)>limit{return hex.Dump(b[:limit])+"[first 4096 bytes; full file preserved]\n",nil};return hex.Dump(b),nil
 case "file.concat.hash","file.diff":
  q,e:=Resolve(s.CWD,a.Target);if e!=nil{return "",e};m,e:=Read(s,q);if e!=nil{return "",e};if m.Directory{return "",fmt.Errorf("expected a file")}
  if a.Kind=="file.concat.hash"{if p==q{return "",fmt.Errorf("distinct source files required")};h:=sha256.New();h.Write([]byte(n.Text));h.Write([]byte(m.Text));return hex.EncodeToString(h.Sum(nil)),nil}
  return lineDiff(p,n.Text,q,m.Text),nil
 case "file.grep":
  if a.Text==""||len(a.Text)>512{return "",fmt.Errorf("invalid search term")};var out strings.Builder;for i,line:=range strings.Split(n.Text,"\n"){if strings.Contains(line,a.Text){v:=fmt.Sprintf("%d: %s\n",i+1,line);if out.Len()+len(v)>maxAnalysisOutput-64{out.WriteString("[results truncated]\n");break};out.WriteString(v)}};return out.String(),nil
 }
 return "",fmt.Errorf("unknown analysis action")
}
// LCS-based line comparison with a bounded matrix and output budget.
func lineDiff(p,left,q,right string)string{
 if left==right{return "Files are identical."}
 a,b:=strings.Split(left,"\n"),strings.Split(right,"\n");if len(a)>1000||len(b)>1000{return "Files differ. Line comparison limited to 1000 lines per file; use search or metadata."}
 cols:=len(b)+1;dp:=make([]uint16,(len(a)+1)*cols)
 for i:=len(a)-1;i>=0;i--{for j:=len(b)-1;j>=0;j--{k:=i*cols+j;if a[i]==b[j]{dp[k]=1+dp[(i+1)*cols+j+1]}else if dp[(i+1)*cols+j]>=dp[k+1]{dp[k]=dp[(i+1)*cols+j]}else{dp[k]=dp[k+1]}}}
 var out strings.Builder;out.WriteString("--- "+p+"\n+++ "+q+"\n");i,j:=0,0
 for i<len(a)||j<len(b){var line string
  if i<len(a)&&j<len(b)&&a[i]==b[j]{line="  "+a[i];i++;j++}else if i<len(a)&&(j==len(b)||dp[(i+1)*cols+j]>=dp[i*cols+j+1]){line="- "+a[i];i++}else{line="+ "+b[j];j++}
  if out.Len()+len(line)+1>maxAnalysisOutput-64{out.WriteString("[comparison truncated]\n");break};out.WriteString(line+"\n")
 }
 return out.String()
}
