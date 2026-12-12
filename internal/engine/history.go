package engine

import("fmt";"strconv";"strings";"unicode/utf8")

// Archived chunks reside in the profile save. This is bounded persisted
// history, not a separately paged database. Only a selected, bounded
// social exchange may enter the model context; no archive body in snapshots.
const retainedSegments=16
const segmentTurns=32
type TranscriptSegment struct{ First,Last uint64; ArchivedMS int64; Turns []ChatTurn }
type Episode struct{ Topic string; First,Last,Count uint64; TimeMS int64 }
type SegmentInfo struct{ First,Last uint64; ArchivedMS int64; Count int }
func appendDialogue(s *State,q,reply string){
 m:=ensureMarlowe(s);s.Apps.Chat=append(s.Apps.Chat,ChatTurn{q,reply})
 if len(s.Apps.Chat)>200{
  // Flush fixed-size segments. This keeps 169–200 recent exchanges and
  // a further 512 older exchanges, without a lifetime turn ceiling.
  first:=m.Turn-uint64(len(s.Apps.Chat))+1
  seg:=TranscriptSegment{first,first+segmentTurns-1,s.TimeMS,append([]ChatTurn{},s.Apps.Chat[:segmentTurns]...)}
  m.Segments=append(m.Segments,seg);if len(m.Segments)>retainedSegments{m.Segments=m.Segments[len(m.Segments)-retainedSegments:]}
  s.Apps.Chat=append([]ChatTurn{},s.Apps.Chat[segmentTurns:]...)
 }
 if ordinaryDialogue(q){
  if t:=lexicalTopic(q);t!=""{if m.Episodes==nil{m.Episodes=map[string]Episode{}};e:=m.Episodes[t];if e.Count==0{e=Episode{Topic:t,First:m.Turn}};e.Last=m.Turn;e.Count++;e.TimeMS=s.TimeMS;m.Episodes[t]=e}
 }
}
func episodeRecall(s *State,q string)(string,bool){
 m:=s.Marlowe
 low:=strings.ToLower(q);if !strings.Contains(low,"we discuss")&&!strings.Contains(low,"we talk")&&!strings.Contains(low,"our conversation")&&!strings.Contains(low,"last time"){return "",false}
 t:=lexicalTopic(q);if t==""{return "",false}
 e,ok:=m.Episodes[t];if !ok{return "I don't have a retained note of us discussing "+t+". We can start now.",true}
 prefix:=fmt.Sprintf("Yes. My notes record %d previous messages about %s, most recently at turn %d.",e.Count,e.Topic,e.Last)
 if t,ok:=retainedTurn(*s,e.Last,m.Turn-1);ok&&ordinaryDialogue(t.Reply)&&len(t.Reply)<=500{return prefix+" My earlier reply was: "+t.Reply,true};return prefix+" The exact exchange may no longer be retained. Which part shall we revisit?",true
}
func validateHistory(s State)error{
 m:=s.Marlowe;if m==nil{return nil}
 if len(m.Segments)>retainedSegments||len(m.Episodes)>len(topicWords){return fmt.Errorf("dialogue history limit")}
 var last uint64
 for _,seg:=range m.Segments{if seg.First==0||seg.First<=last||seg.Last<seg.First||seg.Last-seg.First!=segmentTurns-1||seg.Last>m.Turn||len(seg.Turns)!=segmentTurns||seg.ArchivedMS<0||seg.ArchivedMS>s.TimeMS{return fmt.Errorf("invalid transcript segment")};last=seg.Last;for _,t:=range seg.Turns{if t.Player==""||t.Reply==""||len(t.Player)>2048||len(t.Reply)>2048||!utf8.ValidString(t.Player)||!utf8.ValidString(t.Reply){return fmt.Errorf("invalid archived exchange")}}}
 if s.Apps!=nil&&(uint64(len(s.Apps.Chat))>m.Turn||last>m.Turn-uint64(len(s.Apps.Chat))){return fmt.Errorf("transcript overlap")}
 for k,e:=range m.Episodes{if _,ok:=topicWords[k];!ok||k!=e.Topic||e.First==0||e.Last<e.First||e.Last>m.Turn||e.Count==0||e.Count>e.Last-e.First+1||e.TimeMS<0||e.TimeMS>s.TimeMS{return fmt.Errorf("invalid episode")}}
 return nil
}
func historyAction(s *State,a Action)(string,error){
 m:=ensureMarlowe(s)
 switch a.Kind{
 case "marlowe.history":
  out:=[]SegmentInfo{};for _,v:=range m.Segments{out=append(out,SegmentInfo{v.First,v.Last,v.ArchivedMS,len(v.Turns)})};return caseJSON(out),nil
 case "marlowe.history.read":
  n,e:=strconv.ParseUint(a.Target,10,64);if e!=nil{return "",fmt.Errorf("invalid segment selector")}
  for _,v:=range m.Segments{if v.First==n{return caseJSON(v),nil}};return "",fmt.Errorf("transcript segment unavailable")
 case "marlowe.episodes":return caseJSON(m.Episodes),nil
 }
 return "",fmt.Errorf("unknown history action")
}

func retainedTurn(s State,n,end uint64)(ChatTurn,bool){
 if n==0||n>end||s.Marlowe==nil{return ChatTurn{},false}
 if s.Apps!=nil&&end-n<uint64(len(s.Apps.Chat)){return s.Apps.Chat[len(s.Apps.Chat)-1-int(end-n)],true}
 for _,v:=range s.Marlowe.Segments{if n>=v.First&&n<=v.Last{return v.Turns[int(n-v.First)],true}}
 return ChatTurn{},false
}
func contextualPair(t ChatTurn)bool{return len(t.Player)+len(t.Reply)<=600&&ordinaryDialogue(t.Player)&&ordinaryDialogue(t.Reply)}
func olderTopicPair(s State,q string)(ChatTurn,bool){
 if s.Marlowe==nil||s.Apps==nil{return ChatTurn{},false}
 topic:=lexicalTopic(q);if topic==""{return ChatTurn{},false}
 // Search at most the retained 712 exchanges, newest first, excluding
 // the two most recent turns. Topic identity and exact text are provenance.
 for offset:=uint64(2);offset<712&&offset<s.Marlowe.Turn;offset++{
  t,ok:=retainedTurn(s,s.Marlowe.Turn-offset,s.Marlowe.Turn);if !ok{continue}
  if lexicalTopic(t.Player)==topic&&contextualPair(t){return t,true}
 }
 return ChatTurn{},false
}
