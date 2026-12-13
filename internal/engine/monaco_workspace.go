package engine

import "fmt"

// Apply an explicitly requested workspace arrangement atomically. No files,
// mission state, mail, settings or other-workspace windows are destroyed.
func monacoWorkspace(s *State,a Action)(string,error){
 if !a.Enabled{return "",fmt.Errorf("confirm workspace arrangement")}
 if s.Mission==nil{return "",fmt.Errorf("request the Monaco briefing first")}
 width,height:=a.Rect.Width,a.Rect.Height
 if width<640||width>8192||height<400||height>8192{return "",fmt.Errorf("unsupported workspace dimensions")}
 // The approved composition is 1672 x 941 including a 32 px OS panel.
 // The virtual desktop begins below that panel, so these coordinates use
 // its 1672 x 909 content area.
 type slot struct{ID string;X,Y,W,H int}
 // Z ordering follows the reference: monitor above terminal, WHAXON in front
 // of the message reader, and the file manager as a rear window.
 slots:=[]slot{{"files",109,28,517,345},{"terminal",195,385,469,519},{"mail",642,117,811,360},{"monitor",5,670,206,230},{"whaxon",679,487,749,392}}
 for _,p:=range slots{
  r:=Rect{X:p.X*width/1672,Y:p.Y*height/909,Width:p.W*width/1672,Height:p.H*height/909}
  if r.Width<240{r.Width=240};if r.Height<140{r.Height=140}
  if r.X+r.Width>width{r.X=width-r.Width};if r.Y+r.Height>height{r.Y=height-r.Height}
  if !validRect(r){return "",fmt.Errorf("invalid preset geometry")}
  w:=Window{ID:p.ID,Workspace:0,Rect:r};focus(s,&w);s.Windows[p.ID]=w
 }
 return "Monaco workspace arranged. Existing records and other applications retained.",nil
}
