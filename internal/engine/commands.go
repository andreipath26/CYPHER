package engine
import("encoding/json";"fmt";"strconv";"strings";"unicode")
const CommandHelp="Virtual commands:\ncampaign start confirm | status | next | side <SIDE-ID>; mission offer/status/progress/options/accept/connect/preview/confirm/recover/debrief/archive, net status|scan HOST|acquire SOURCE quiet/burst/interview|cooldown, ls [path], cd [path], pwd, whoami, id, cat <file>, mkdir <path>, touch <file>, cp <source> <destination>, mv <source> <destination>, rm <path> (trash), chmod <octal> <path>, chgrp <group> <path>, stat <file>, find <directory> <term>, grep <literal> <file>, diff <file> <file>, hex <file>, sha256sum <file>, sha256sum --concat <file> <file>, tree [path], head/tail [-n count] <file>, less <file>, du [path], notebook [list|add <text>|link <observed-source-id> <text>|delete <line> confirm|clear confirm], uname, hostname, uptime, ps, free, df, man <command>, addon list/activate/disable/remove/rollback/stock, mail list/read/archive/draft/send, browser go/page/back/forward/search/bookmark, marlowe <message>/memory/history/episodes/proactive/export/forget, world contacts/calendar/news/ledger/favors, contact chat/interview, favor offer/accept/decline/settle, mail attachments/attachment/save-attachment, whaxon start/scope/findings/evidence/audit/validate/seal/hypothesis/link/report, help. Quote paths containing spaces. No host shell, pipes, substitutions or execution."
func splitCommand(s string)([]string,error){
 if len(s)>4096{return nil,fmt.Errorf("command too long")}
 var args []string;var b strings.Builder;var quote rune;escaped,started:=false,false
 flush:=func(){if started{args=append(args,b.String());b.Reset();started=false}}
 for _,r:=range s{
  if escaped{b.WriteRune(r);escaped=false;started=true;continue}
  if r=='\\'&&quote!='\''{escaped=true;started=true;continue}
  if quote!=0{if r==quote{quote=0}else{b.WriteRune(r)};continue}
  if r=='\''||r=='"'{quote=r;started=true;continue}
  if unicode.IsSpace(r){flush();continue}
  if strings.ContainsRune("|;&<>`$",r){return nil,fmt.Errorf("shell operators are not supported")}
  b.WriteRune(r);started=true
 }
 if escaped||quote!=0{return nil,fmt.Errorf("unterminated quote or escape")};flush();if len(args)>16{return nil,fmt.Errorf("too many arguments")};return args,nil
}
func terminal(s *State,a Action)(string,error){
 args,err:=splitCommand(a.Text);if err!=nil{return "",err};if len(args)==0{return "",nil}
 cmd:=args[0];args=args[1:];v:=Action{ID:a.ID,Expected:a.Expected}
 exact:=func(n int)bool{return len(args)==n}
 switch cmd{
 case "campaign":if len(args)==2&&args[0]=="start"&&args[1]=="confirm"{v.Kind="campaign.start";v.Enabled=true;return apply(s,v)};if exact(1)&&args[0]=="status"{v.Kind="campaign.status";return apply(s,v)};if exact(1)&&args[0]=="next"{v.Kind="campaign.next";return apply(s,v)};if len(args)==2&&args[0]=="side"{v.Kind="campaign.side";v.Target=args[1];return apply(s,v)}
 case "net":if exact(1)&&(args[0]=="status"||args[0]=="cooldown"){v.Kind="operation."+args[0];return apply(s,v)};if exact(2)&&args[0]=="scan"{v.Kind="operation.scan";v.Target=args[1];return apply(s,v)};if exact(3)&&args[0]=="acquire"{v.Kind="operation.acquire";v.Target=args[1];v.Text=args[2];return apply(s,v)}
 case "notebook":return notebookCommand(s,a,args)
 case "workspace":if len(args)==2&&args[0]=="monaco"&&args[1]=="confirm"{v.Kind="workspace.monaco";v.Enabled=true;v.Rect=Rect{Width:1672,Height:881};return apply(s,v)}
 case "mission":if len(args)==1&&(args[0]=="offer"||args[0]=="status"||args[0]=="progress"||args[0]=="options"||args[0]=="debrief"){v.Kind="mission."+args[0];return apply(s,v)};if len(args)==2&&(args[0]=="accept"||args[0]=="recover"||args[0]=="archive")&&args[1]=="confirm"{v.Kind="mission."+args[0];v.Enabled=true;return apply(s,v)};if len(args)==2&&args[0]=="connect"{v.Kind="mission.connect";v.Target=args[1];return apply(s,v)};if len(args)==2&&args[0]=="preview"{v.Kind="mission.preview";v.Target=args[1];return apply(s,v)};if len(args)==3&&args[0]=="confirm"&&args[2]=="confirm"{v.Kind="mission.confirm";v.Text=args[1];v.Enabled=true;return apply(s,v)}
 case "world":if exact(1){switch args[0]{case "contacts","calendar","news","ledger","favors":v.Kind="world."+args[0];return apply(s,v)}}
 case "contact":if len(args)==3&&args[0]=="renounce"&&args[2]=="confirm"{v.Kind="contact.renounce";v.Target=args[1];v.Enabled=true;return apply(s,v)};if len(args)==3&&args[0]=="chat"{v.Kind="contact.chat";v.Target=args[1];v.Text=args[2];return apply(s,v)};if len(args)==5&&args[0]=="interview"&&args[4]=="confirm"{v.Kind="contact.interview";v.Target=args[1];v.Path=args[2];v.Text=args[3];v.Enabled=true;return apply(s,v)};if len(args)==3&&args[0]=="clear"&&args[2]=="confirm"{v.Kind="contact.clear";v.Target=args[1];v.Enabled=true;return apply(s,v)}
 case "favor":if len(args)==2&&args[0]=="offer"{v.Kind="favor.offer";v.Target=args[1];return apply(s,v)};if len(args)==3&&args[2]=="confirm"{switch args[0]{case "accept","decline","settle":v.Kind="favor."+args[0];v.Target=args[1];v.Enabled=true;return apply(s,v)}}
 case "whaxon":return whaxonCommand(s,a,args)
 case "uname","hostname","uptime","ps","free","df":if !exact(0){break};v.Kind="system.summary";v.Target=cmd;return apply(s,v)
 case "tree","du":if len(args)>1{break};v.Kind="file."+cmd;v.Path=s.CWD;if len(args)==1{v.Path=args[0]};return apply(s,v)
 case "less":if !exact(1){break};v.Kind="file.read";v.Path=args[0];return apply(s,v)
 case "head","tail":v.Kind="file."+cmd;v.Number=10;if len(args)==1{v.Path=args[0]}else if len(args)==3&&args[0]=="-n"{n,e:=strconv.Atoi(args[1]);if e!=nil{return "",fmt.Errorf("invalid line count")};v.Number=n;v.Path=args[2]}else{break};return apply(s,v)
 case "man":if !exact(1){break};if h,ok:=manual[args[0]];ok{return h,nil};return "",fmt.Errorf("manual unavailable; type help")
 case "addon":
  if (len(args)==2&&args[0]=="inspect")||(len(args)==4&&args[0]=="install"&&args[3]=="confirm"){p,e:=Resolve(s.CWD,args[1]);if e!=nil{return "",e};n,e:=Read(*s,p);if e!=nil||n.Directory{return "",fmt.Errorf("package file inaccessible")};v.Kind="addon.inspect";v.Text=n.Text;if args[0]=="install"{v.Kind="addon.install";v.Target=args[2];v.Enabled=true};return apply(s,v)}
  if len(args)==1&&(args[0]=="list"||args[0]=="stock"||args[0]=="example"){v.Kind="addon."+args[0];return apply(s,v)};if len(args)==3&&args[2]=="confirm"&&(args[0]=="activate"||args[0]=="disable"||args[0]=="remove"||args[0]=="rollback"){v.Kind="addon."+args[0];v.Target=args[1];v.Enabled=true;return apply(s,v)}
 case "marlowe":if len(args)==1&&(args[0]=="history"||args[0]=="episodes"){v.Kind="marlowe."+args[0];return apply(s,v)};if len(args)==2&&args[0]=="history"{v.Kind="marlowe.history.read";v.Target=args[1];return apply(s,v)};if len(args)==1&&args[0]=="memory"{v.Kind="marlowe.memory";return apply(s,v)};if len(args)==3&&args[0]=="forget"&&args[2]=="confirm"{v.Kind="marlowe.forget";v.Target=args[1];v.Enabled=true;return apply(s,v)};if len(args)==2&&args[0]=="proactive"&&(args[1]=="on"||args[1]=="off"){v.Kind="marlowe.proactive";v.Enabled=args[1]=="on";return apply(s,v)};if len(args)==3&&args[0]=="export"&&args[2]=="confirm"{v.Kind="marlowe.export";v.Path=args[1];v.Enabled=true;return apply(s,v)};if len(args)==0{return "Open the Marlowe tab in Terminal, or type marlowe followed by a message.",nil};v.Kind="marlowe.chat";v.Text=strings.Join(args," ");return apply(s,v)
 case "mail":
  if len(args)==2&&args[0]=="attachments"{v.Kind="mail.attachment.list";v.Target=args[1];return apply(s,v)};if len(args)==3&&args[0]=="attachment"{v.Kind="mail.attachment.read";v.Target=args[1];v.Path=args[2];return apply(s,v)};if len(args)==4&&args[0]=="save-attachment"&&args[3]=="confirm"{v.Kind="mail.attachment.save";v.Target=args[1];v.Path=args[2];v.Enabled=true;return apply(s,v)}
  if len(args)==1&&args[0]=="list"{v.Kind="mail.list";return apply(s,v)};if len(args)==2&&(args[0]=="read"||args[0]=="archive"){v.Kind="mail."+args[0];v.Target=args[1];return apply(s,v)};if len(args)==4&&args[0]=="draft"{v.Kind="mail.draft";v.Target=args[1];v.Path=args[2];v.Text=args[3];return apply(s,v)};if len(args)==2&&args[0]=="send"&&args[1]=="confirm"{v.Kind="mail.send";v.Enabled=true;return apply(s,v)}
 case "browser":
  if len(args)==1&&(args[0]=="page"||args[0]=="back"||args[0]=="forward"||args[0]=="bookmark"){v.Kind="browser."+args[0];return apply(s,v)};if len(args)==2&&(args[0]=="go"||args[0]=="search"){v.Kind="browser."+args[0];v.Target=args[1];v.Text=args[1];return apply(s,v)}
 case "id":if !exact(0){break};v.Kind="system.identity";return apply(s,v)
 case "chgrp":if !exact(2){break};v.Kind="file.chgrp";v.Text=args[0];v.Path=args[1];return apply(s,v)
 case "help","pwd","whoami":
  if !exact(0){break};if cmd=="help"{return CommandHelp,nil};if cmd=="pwd"{return s.CWD,nil};return "operative",nil
 case "ls","cd":
  if len(args)>1{break};v.Kind="file.list";v.Path=s.CWD;if cmd=="cd"{v.Kind="file.cwd";v.Path=Home};if len(args)==1{v.Path=args[0]};return apply(s,v)
 case "cat","mkdir","touch","rm","stat","hex":
  if !exact(1){break};v.Kind=map[string]string{"cat":"file.read","mkdir":"file.mkdir","touch":"file.create","rm":"file.trash","stat":"file.stat","hex":"file.hex"}[cmd];v.Path=args[0];return apply(s,v)
 case "cp","mv","diff":
  if !exact(2){break};v.Kind=map[string]string{"cp":"file.copy","mv":"file.move","diff":"file.diff"}[cmd];v.Path=args[0];v.Target=args[1];return apply(s,v)
 case "chmod":
  if !exact(2){break};mode,e:=strconv.ParseUint(args[0],8,9);if e!=nil{return "",fmt.Errorf("invalid octal mode")};v.Kind="file.chmod";v.Number=int(mode);v.Path=args[1];return apply(s,v)
 case "find":
  if !exact(2){break};v.Kind="file.search";v.Path=args[0];v.Text=args[1];v.Target="name";return apply(s,v)
 case "grep":
  if !exact(2){break};v.Kind="file.grep";v.Path=args[1];v.Text=args[0];return apply(s,v)
 case "sha256sum":
  if exact(1){v.Kind="file.hash";v.Path=args[0];return apply(s,v)};if exact(3)&&args[0]=="--concat"{v.Kind="file.concat.hash";v.Path=args[1];v.Target=args[2];return apply(s,v)}
 default:return "",fmt.Errorf("unknown virtual command; type help")
 }
 return "",fmt.Errorf("invalid arguments; type help")
}

func whaxonCommand(s *State,a Action,args []string)(string,error){
 v:=Action{ID:a.ID,Expected:a.Expected}
 if len(args)==0{return "whaxon start [CASE] | catalog | archive [ATTEMPT] | host HOST | export FILE confirm | media list/open/mark | network | index TERM | timeline | rubric | proof create FILE FILE | proof verify DIGEST | scope | findings | evidence | audit | validate ID | seal ID | hypothesis TEXT | link ID supports/contradicts/context/remove | report preview | report submit TOKEN",nil}
 switch args[0]{
 case "start":if len(args)>2{break};v.Kind="whaxon.start";if len(args)==2{v.Target=args[1]};return apply(s,v)
 case "archive":if len(args)==4&&args[1]=="artifact"{v.Kind="whaxon.archive.artifact";v.Path=args[2];v.Target=args[3];return apply(s,v)};if len(args)==4&&args[1]=="proof"{v.Kind="whaxon.archive.proof";v.Path=args[2];v.Target=args[3];return apply(s,v)};if len(args)==1{v.Kind="whaxon.archive";return apply(s,v)};if len(args)==2{v.Kind="whaxon.archive.read";v.Target=args[1];return apply(s,v)}
 case "host":if len(args)!=2{break};v.Kind="whaxon.host";v.Target=args[1];return apply(s,v)
 case "export":if len(args)!=3||args[2]!="confirm"{break};v.Kind="whaxon.export";v.Path=args[1];v.Enabled=true;return apply(s,v)
 case "media":if len(args)==2&&args[1]=="list"{v.Kind="whaxon.media.list";return apply(s,v)};if len(args)==3&&args[1]=="open"{v.Kind="whaxon.media.open";v.Target=args[2];out,e:=apply(s,v);if e!=nil{return "",e};var item struct{Record MediaRecord;Data string};if e=json.Unmarshal([]byte(out),&item);e!=nil{return "",e};return caseJSON(item.Record),nil};if len(args)==5&&args[1]=="mark"{n,e:=strconv.Atoi(args[3]);if e!=nil{return "",e};v.Kind="whaxon.media.mark";v.Target=args[2];v.Number=n;v.Text=args[4];return apply(s,v)}
 case "catalog","network","timeline","debrief","rubric","scope","findings","evidence","audit":if len(args)!=1{break};v.Kind="whaxon."+args[0];return apply(s,v)
 case "index":if len(args)!=2{break};v.Kind="whaxon.index";v.Text=args[1];return apply(s,v)
 case "proof":if len(args)==4&&args[1]=="create"{v.Kind="whaxon.proof.create";v.Path=args[2];v.Target=args[3];return apply(s,v)};if len(args)==3&&args[1]=="verify"{v.Kind="whaxon.proof.verify";v.Text=args[2];return apply(s,v)}
 case "validate","seal":if len(args)!=2{break};v.Kind="whaxon."+args[0];v.Target=args[1];return apply(s,v)
 case "hypothesis":if len(args)!=2{break};v.Kind="whaxon.hypothesis";v.Text=args[1];return apply(s,v)
 case "link":if len(args)!=3{break};v.Kind="whaxon.link";v.Target=args[1];v.Text=args[2];return apply(s,v)
 case "report":
  if len(args)==2&&args[1]=="preview"{v.Kind="whaxon.report.preview";out,e:=apply(s,v);if e==nil&&s.Investigation.Pending!=""{out+="Confirmation token: "+s.Investigation.Pending+"\n"};return out,e}
  if len(args)==3&&args[1]=="submit"{v.Kind="whaxon.report.submit";v.Enabled=true;v.Text=args[2];return apply(s,v)}
 }
 return "",fmt.Errorf("invalid WHAXON command; type whaxon")
}

var manual=map[string]string{
 "ls":"ls [path] — list readable virtual directory entries.",
 "cd":"cd [path] — change working directory; no argument selects home.",
 "cat":"cat <file> — read a virtual text file; quote names containing spaces.",
 "grep":"grep <literal> <file> — find case-sensitive literal matches.",
 "find":"find <directory> <term> — find readable virtual records by name.",
 "diff":"diff <file> <file> — compare lines in two virtual records.",
 "sha256sum":"sha256sum <file> or sha256sum --concat <file> <file> — exact byte hashes.",
 "head":"head [-n count] <file> — read first lines, default 10.",
 "tail":"tail [-n count] <file> — read last lines, default 10.",
 "whaxon":"whaxon — list local assessment commands.",
 "marlowe":"marlowe <message> — send a message to the local handler preview; chat tab is available without commands.",
 "mail":"mail list | read ID | archive ID | draft bureau@bureau.example SUBJECT BODY | send confirm.",
 "browser":"browser go ADDRESS | page | back | forward | search TERM | bookmark. Fictional addresses only.",
 "addon":"addon inspect FILE | install FILE DIGEST confirm | list | example | activate/disable/remove/rollback ID confirm | stock. FILE is a readable virtual file containing base64 ZIP data.",
 "tree":"tree [path] — list readable descendants.",
 "rm":"rm <path> — move virtual files to trash, not host deletion.",
 "cp":"cp <source> <destination> — copy virtual records.",
 "mv":"mv <source> <destination> — move virtual records.",
 "chmod":"chmod <octal> <path> — change permissions of owned virtual records.",
 "chgrp":"chgrp <group> <path> — set operative or bureau group on an owned virtual record.",
}
