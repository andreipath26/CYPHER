package engine
import "fmt"

// Source status is persistent, independent of temporary availability.
// Only authored reducer events can change it; no model or generic action can.
func sourceClosed(c ContactState)bool{return c.Status!=""&&c.Status!="active"}
func closeSource(s *State,id,status,reason string)error{
 w:=ensureWorld(s);c,ok:=w.Contacts[id];if !ok||sourceClosed(c)||status!="burned"&&status!="withdrawn"||reason!="training-renunciation"{return fmt.Errorf("invalid source consequence")}
 c.Status=status;c.StatusReason=reason;c.StatusMS=s.TimeMS;c.Trust=0;c.Tension=100;w.Contacts[id]=c
 events:=[]WorldEvent{};for _,e:=range w.Events{if e.Contact!=id{events=append(events,e)}};w.Events=events
 for i,f:=range w.Favors{if f.Contact==id&&f.Status=="offered"{f.Status="declined";w.Favors[i]=f}}
 appendContact(s,id,id,"Our cooperation has ended. Existing records remain available to you.","")
 return nil
}
func validateSourceStatus(c ContactState,now int64)error{
 switch c.Status{case "","active":if c.StatusReason!=""||c.StatusMS!=0{return fmt.Errorf("invalid active source")}
 case "burned","withdrawn":if c.StatusReason!="training-renunciation"||c.StatusMS<0||c.StatusMS>now{return fmt.Errorf("invalid source consequence")}
 default:return fmt.Errorf("unknown source status")}
 return nil
}
