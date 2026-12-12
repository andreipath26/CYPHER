package engine

import "fmt"

// Apply an explicitly requested workspace arrangement atomically. No files,
// mission state, mail, settings or other-workspace windows are destroyed.
func monacoWorkspace(s *State,a Action)(string,error){
 if !a.Enabled{return "",fmt.Errorf("confirm workspace arrangement")}
 if s.Mission==nil{return "",fmt.Errorf("request the Monaco briefing first")}
 width,height:=a.Rect.Width,a.Rect.Height
 if width<640||width>8192||height<400||height>8192{return "",fmt.Errorf("unsupported workspace dimensions")}
 // Coordinates in a 1672 x 881 reference working area.
 type slot struct{ID string;X,Y,W,H int}
 slots:=[]slot{{"files",140,34,610,428},{"mail",765,30,795,385},{"terminal",130,480,620,365},{"monitor",1175,445,385,385},{"whaxon",650,390,690,430}}
 for _,p:=range slots{
  r:=Rect{X:p.X*width/1672,Y:p.Y*height/881,Width:p.W*width/1672,Height:p.H*height/881}
  if r.Width<240{r.Width=240};if r.Height<140{r.Height=140}
  if r.X+r.Width>width{r.X=width-r.Width};if r.Y+r.Height>height{r.Y=height-r.Height}
  if !validRect(r){return "",fmt.Errorf("invalid preset geometry")}
  w:=Window{ID:p.ID,Workspace:0,Rect:r};focus(s,&w);s.Windows[p.ID]=w
 }
 return "Monaco workspace arranged. Existing records and other applications retained.",nil
}
