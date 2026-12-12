package engine
import("testing";"strings")
func TestArchiveProofAndTamper(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};return r}
 r:=run(Action{Kind:"whaxon.start",Target:proofID},true);attempt:=r.State.Investigation.Attempt
 for _,p:=range []string{"fragment-a.txt","fragment-b.txt"}{run(Action{Kind:"file.read",Path:proofRoot+"/"+p},true)}
 for _,id:=range []string{"P01","P02"}{run(Action{Kind:"whaxon.validate",Target:id},true);run(Action{Kind:"whaxon.seal",Target:id},true)}
 run(Action{Kind:"whaxon.proof.verify",Text:caseDigest([]byte("abc"))},true)
 r=run(Action{Kind:"whaxon.report.preview"},true);run(Action{Kind:"whaxon.report.submit",Enabled:true,Text:r.State.Investigation.Pending},true)
 run(Action{Kind:"whaxon.start",Target:labID},true)
 if r:=run(Action{Kind:"whaxon.archive.proof",Path:attempt+"/fragment-a",Target:attempt+"/fragment-b"},true);r.Output!=caseDigest([]byte("abc")){t.Fatal(r.Output)}
 run(Action{Kind:"whaxon.archive.proof",Path:attempt+"/fragment-a",Target:attempt+"/fragment-a"},false)
 if r:=run(Action{Kind:"whaxon.archive.artifact",Path:attempt,Target:"fragment-a"},true);r.Output!="a"{t.Fatal(r.Output)}
 run(Action{Kind:"whaxon.archive.artifact",Path:attempt,Target:"claim"},false)
 st:=e.Snapshot();st.CaseArchive[0].Artifacts[0].Text="tampered";st.CaseArchive[0].Artifacts[0].SHA256=caseDigest([]byte("tampered"));st.CaseArchive[0].Manifest=archiveManifest(st.CaseArchive[0]);if Validate(st)==nil{t.Fatal("tampered archive accepted")}
 r=run(Action{Kind:"whaxon.archive"},true);if strings.Contains(r.Output,"\"Text\""){t.Fatal("archive summary leaked artifact body")}
 run(Action{Kind:"file.head",Path:labRoot+"/dispatch.txt",Number:1},true);if e.Snapshot().Investigation.Reads["dispatch"]{t.Fatal("partial read seeded finding")}
}
