package engine
import "fmt"

// Presentation is a projection of fictional state, not an authority over it.
// Campaign content can later supply heat and recovery signals through typed events.
type AudioSettings struct{ Ambience,Effects,Voice int; ReducedMotion,AtmosphereDisabled bool }
func audioDefaults()AudioSettings{return AudioSettings{15,35,70,false,false}}
func audioSettings(s State)AudioSettings{if s.Settings.Audio==nil{return audioDefaults()};return *s.Settings.Audio}
func atmosphere(s State)string{
 if m:=s.Mission;m!=nil{switch m.Status{case "COMPLETED","FAILED","RECOVERY":return "aftermath";case "ACTIVE":if m.Heat>=2||m.ElapsedMS>=monacoBudget*9/10{return "critical"};if m.Heat>=1||m.ElapsedMS>=monacoBudget*3/4{return "elevated"}}};c:=s.Investigation;if c==nil{return "ordinary"};if c.Submitted!=""{return "aftermath"}
 if s.Marlowe!=nil&&s.Marlowe.Beat!=nil&&s.Marlowe.Beat.Attempt==c.Attempt{
  if s.Marlowe.Beat.SilenceDue>0{return "critical"}
  if s.Marlowe.Beat.Tier>=2{return "elevated"}
 };return "ordinary"
}
func presentationAction(s *State,a Action)(string,error){
 v:=audioSettings(*s)
 switch a.Kind{
 case "presentation.status":return caseJSON(struct{State string; Audio AudioSettings}{atmosphere(*s),v}),nil
 case "settings.audio":
  if a.Number<0||a.Number>100{return "",fmt.Errorf("volume must be 0–100")}
  switch a.Target{case "ambience":v.Ambience=a.Number;case "effects":v.Effects=a.Number;case "voice":v.Voice=a.Number;default:return "",fmt.Errorf("unknown audio channel")}
 case "settings.motion":v.ReducedMotion=a.Enabled
 case "settings.atmosphere":v.AtmosphereDisabled=!a.Enabled
 default:return "",fmt.Errorf("unknown presentation setting")
 };s.Settings.Audio=&v;return "",nil
}
func validateAudio(s State)error{v:=audioSettings(s);for _,n:=range []int{v.Ambience,v.Effects,v.Voice}{if n<0||n>100{return fmt.Errorf("invalid audio setting")}};return nil}
