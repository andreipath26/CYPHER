package engine
import("testing";"strings";"reflect")
func TestCaseDefinitions(t *testing.T){for _,d:=range definitions(){if err:=validateDefinition(d);err!=nil{t.Fatal(d.ID,err)}};d:=definitions()[1];d.Sources=append([]CaseSource{},d.Sources...);d.Sources[1].Origin=d.Sources[0].Origin;if validateDefinition(d)==nil{t.Fatal("nonindependent proof accepted")}}
func TestGenericInvestigation(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed action mutated")};return r}
 run(Action{Kind:"whaxon.start",Target:proofID},true)
 run(Action{Kind:"file.read",Path:labRoot+"/dispatch.txt"},false)
 run(Action{Kind:"whaxon.proof.verify",Text:caseDigest([]byte("abc"))},false)
 for _,p:=range []string{"fragment-a.txt","fragment-b.txt","claim.txt","consultation.txt"}{run(Action{Kind:"file.read",Path:proofRoot+"/"+p},true)}
 for _,id:=range []string{"P01","P02","P03","P04"}{run(Action{Kind:"whaxon.validate",Target:id},true)}
 if e.Snapshot().Investigation.Findings["P03"].Verdict!="REFUTED"{t.Fatal("refutation")}
 run(Action{Kind:"whaxon.seal",Target:"P03"},false)
 for _,id:=range []string{"P01","P02"}{run(Action{Kind:"whaxon.seal",Target:id},true)}
 run(Action{Kind:"whaxon.report.preview"},true);if e.Snapshot().Investigation.Pending!=""{t.Fatal("missing proof accepted")}
 run(Action{Kind:"whaxon.proof.create",Path:proofRoot+"/fragment-b.txt",Target:proofRoot+"/fragment-a.txt"},false)
 r:=run(Action{Kind:"terminal.exec",Text:"whaxon proof create "+proofRoot+"/fragment-a.txt "+proofRoot+"/fragment-b.txt"},true);if r.Output!=caseDigest([]byte("abc")){t.Fatal(r.Output)}
 run(Action{Kind:"whaxon.proof.verify",Text:r.Output},true)
 run(Action{Kind:"whaxon.rubric"},true)
 r=run(Action{Kind:"whaxon.report.preview"},true);if !strings.Contains(r.Output,"Coverage: COMPLETE"){t.Fatal(r.Output)}
 run(Action{Kind:"whaxon.report.submit",Enabled:true,Text:r.State.Investigation.Pending},true)
 run(Action{Kind:"whaxon.start",Target:labID},true)
 if len(e.Snapshot().CaseArchive)!=1{t.Fatal("archive missing")}
 run(Action{Kind:"file.read",Path:proofRoot+"/fragment-a.txt"},false)
}
