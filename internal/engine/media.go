package engine

import("bytes";"encoding/base64";"encoding/binary";"fmt";"strings";"image";"image/color";"image/png")

// Deterministic fictional training media. No actual recorded person or live feed.
func sampleReconImage()string{
 img:=image.NewRGBA(image.Rect(0,0,320,180))
 for y:=0;y<180;y++{for x:=0;x<320;x++{c:=color.RGBA{24,45,59,255};if y>100{c=color.RGBA{52,78,88,255}};if x>70&&x<250&&y>65&&y<116{c=color.RGBA{158,145,112,255}};if y>120&&x>135&&x<185{c=color.RGBA{210,180,90,255}};img.SetRGBA(x,y,c)}}
 var b bytes.Buffer;_ = png.Encode(&b,img);return "data:image/png;base64,"+base64.StdEncoding.EncodeToString(b.Bytes())
}
func sampleSignal()string{
 // Four seconds of synthetic calibration pulses at 8 kHz, mono signed PCM16.
 const rate=8000;const count=rate*4;var b bytes.Buffer
 write:=func(v any){_ = binary.Write(&b,binary.LittleEndian,v)}
 b.WriteString("RIFF");write(uint32(36+count*2));b.WriteString("WAVEfmt ");write(uint32(16));write(uint16(1));write(uint16(1));write(uint32(rate));write(uint32(rate*2));write(uint16(2));write(uint16(16));b.WriteString("data");write(uint32(count*2))
 for i:=0;i<count;i++{v:=int16(0);if i%rate<rate/4{if i%20<10{v=1600}else{v=-1600}};write(v)}
 return "data:audio/wav;base64,"+base64.StdEncoding.EncodeToString(b.Bytes())
}
type MediaRecord struct{ ID,Path,Kind,Caption,Transcript,Source string; DurationMS int }
func caseMedia(c *Investigation)[]MediaRecord{
 if c.ID!=proofID{return nil}
 return []MediaRecord{{"recon-image",proofRoot+"/recon.png","image","Synthetic archive-yard diagram. Illustrative training media, not a live feed.","Static image: building and highlighted rectangle; no identifiable people.","training-recon",0},{"calibration",proofRoot+"/calibration.wav","audio","Synthetic four-second calibration signal. Not a recording of speech.","0s pulse; 1s pulse; 2s pulse; 3s pulse. No spoken content.","training-signal",4000}}
}
func mediaAction(s *State,a Action)(string,error){
 c:=s.Investigation;if c==nil{return "",fmt.Errorf("open a training case")}
 if a.Kind=="whaxon.media.list"{return caseJSON(caseMedia(c)),nil}
 for _,m:=range caseMedia(c){if a.Target!=m.ID{continue};n,e:=Read(*s,m.Path);if e!=nil{return "",e};src,ok:=caseSource(c,m.ID,false);if !ok||n.Text!=src.Text{return "",fmt.Errorf("media integrity failure")}
 if a.Kind=="whaxon.media.open"{observe(s,m.Path,n);return caseJSON(struct{Record MediaRecord; Data string}{m,n.Text}),nil}
 if a.Kind=="whaxon.media.mark"{if c.Submitted!=""||!c.Reads[m.ID]||len(a.Text)>512||strings.TrimSpace(a.Text)==""||a.Number<0||a.Number>m.DurationMS||len(c.Markers)>=32{return "",fmt.Errorf("invalid media annotation")};c.Markers=append(c.Markers,MediaMarker{m.ID,a.Number,a.Text});c.Pending="";addAudit(c,"media-mark",m.ID);return "Media annotation saved as player interpretation.",nil}
 }
 return "",fmt.Errorf("unknown scoped media")
}
type MediaMarker struct{ Source string; TimeMS int; Note string }
func validateMarkers(c *Investigation)error{if len(c.Markers)>32{return fmt.Errorf("marker limit")};for _,v:=range c.Markers{ok:=false;for _,m:=range caseMedia(c){if m.ID==v.Source&&v.TimeMS>=0&&v.TimeMS<=m.DurationMS&&c.Reads[m.ID]&&strings.TrimSpace(v.Note)!=""&&len(v.Note)<=512{ok=true}};if !ok{return fmt.Errorf("invalid media marker")}};return nil}
