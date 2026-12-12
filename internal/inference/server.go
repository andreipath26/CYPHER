// Package inference is the operator-configured native local model adapter.
package inference

import(
 "bufio"
 "bytes"
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "time"
 "github.com/andreipath26/CYPHER/internal/engine"
)
const CandidateSHA="74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db"
type Server struct{ cancel context.CancelFunc; done chan struct{}; client *http.Client; base,key string; slot chan struct{}; once sync.Once }
func verifyFile(p,want string,max int64)error{
 if !filepath.IsAbs(p)||len(want)!=64{return fmt.Errorf("absolute path and SHA-256 required")}
 f,e:=os.Open(p);if e!=nil{return e};defer f.Close();st,e:=f.Stat();if e!=nil{return e};if !st.Mode().IsRegular()||st.Size()<1||st.Size()>max{return fmt.Errorf("invalid artifact size or type")}
 h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return e};if hex.EncodeToString(h.Sum(nil))!=strings.ToLower(want){return fmt.Errorf("artifact checksum mismatch")};return nil
}
func Start(runtime,runtimeSHA,model string)(*Server,error){
 if e:=verifyFile(runtime,runtimeSHA,128<<20);e!=nil{return nil,fmt.Errorf("runtime: %w",e)};if e:=verifyFile(model,CandidateSHA,600<<20);e!=nil{return nil,fmt.Errorf("model: %w",e)}
 l,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return nil,e};port:=l.Addr().(*net.TCPAddr).Port;_ = l.Close()
 var key [24]byte;if _,e=rand.Read(key[:]);e!=nil{return nil,e};secret:=hex.EncodeToString(key[:]);addr:="127.0.0.1:"+strconv.Itoa(port)
 ctx,cancel:=context.WithCancel(context.Background());cmd:=exec.CommandContext(ctx,runtime,"-m",model,"--host","127.0.0.1","--port",strconv.Itoa(port),"--api-key",secret,"-t","4","-tb","4","-c","2048","-np","1","-ngl","0","--no-webui")
 cmd.Dir=filepath.Dir(runtime);cmd.Stdout=io.Discard;cmd.Stderr=io.Discard
 for _,v:=range os.Environ(){name:=strings.ToUpper(strings.SplitN(v,"=",2)[0]);if strings.HasPrefix(name,"LLAMA_ARG_")||strings.HasPrefix(name,"HF_")||name=="HTTP_PROXY"||name=="HTTPS_PROXY"||name=="ALL_PROXY"||name=="NO_PROXY"{continue};cmd.Env=append(cmd.Env,v)}
 transport:=&http.Transport{Proxy:nil,DialContext:func(ctx context.Context,network,target string)(net.Conn,error){if target!=addr{return nil,fmt.Errorf("non-local model endpoint rejected")};return (&net.Dialer{Timeout:2*time.Second}).DialContext(ctx,"tcp4",target)},MaxConnsPerHost:1,ResponseHeaderTimeout:30*time.Second}
 client:=&http.Client{Transport:transport,Timeout:45*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return fmt.Errorf("model redirect rejected")}}
 s:=&Server{cancel:cancel,done:make(chan struct{}),client:client,base:"http://"+addr,key:secret,slot:make(chan struct{},1)}
 if e=cmd.Start();e!=nil{cancel();return nil,e};go func(){_ = cmd.Wait();close(s.done)}()
 until:=time.Now().Add(60*time.Second)
 for time.Now().Before(until){select{case <-s.done:s.Close();return nil,fmt.Errorf("local model exited");default:}
  c,cc:=context.WithTimeout(context.Background(),2*time.Second);req,_:=http.NewRequestWithContext(c,"GET",s.base+"/health",nil);req.Header.Set("Authorization","Bearer "+secret);resp,e:=client.Do(req);ok:=e==nil&&resp.StatusCode==200;if resp!=nil{resp.Body.Close()};cc();if ok{return s,nil};time.Sleep(250*time.Millisecond)
 };s.Close();return nil,fmt.Errorf("local model startup timeout")
}
func(s *Server)Close(){s.once.Do(func(){s.cancel();s.client.CloseIdleConnections();<-s.done})}
func(s *Server)Generate(ctx context.Context,messages []engine.ModelMessage,progress func(int))(string,error){
 select{case s.slot<-struct{}{}:defer func(){<-s.slot}();case <-ctx.Done():return "",ctx.Err();case <-s.done:return "",fmt.Errorf("local model stopped")}
 if len(messages)<2||len(messages)>6{return "",fmt.Errorf("context message limit")}
 total:=0;for _,m:=range messages{if m.Role!="system"&&m.Role!="user"&&m.Role!="assistant"{return "",fmt.Errorf("invalid message role")};total+=len(m.Content)};if total>4096{return "",fmt.Errorf("context byte limit")}
 body,_:=json.Marshal(map[string]any{"messages":messages,"stream":true,"temperature":0.65,"max_tokens":64,"seed":20261212})
 req,e:=http.NewRequestWithContext(ctx,"POST",s.base+"/v1/chat/completions",bytes.NewReader(body));if e!=nil{return "",e};req.Header.Set("Content-Type","application/json");req.Header.Set("Authorization","Bearer "+s.key)
 resp,e:=s.client.Do(req);if e!=nil{return "",e};defer resp.Body.Close();if resp.StatusCode!=200{return "",fmt.Errorf("local generation HTTP %d",resp.StatusCode)}
 return decodeStream(resp.Body,progress)
}
func decodeStream(r io.Reader,progress func(int))(string,error){
 scanner:=bufio.NewScanner(io.LimitReader(r,256<<10));scanner.Buffer(make([]byte,4096),64<<10);var out strings.Builder;done:=false
 for scanner.Scan(){line:=scanner.Text();if !strings.HasPrefix(line,"data: "){continue};line=strings.TrimSpace(strings.TrimPrefix(line,"data: "));if line=="[DONE]"{done=true;break}
  var frame struct{Choices []struct{Delta struct{Content string; ToolCalls json.RawMessage `json:"tool_calls"`}}};if e:=json.Unmarshal([]byte(line),&frame);e!=nil{return "",e}
  for _,v:=range frame.Choices{if len(v.Delta.ToolCalls)>0&&string(v.Delta.ToolCalls)!="null"{return "",fmt.Errorf("tool output rejected")};out.WriteString(v.Delta.Content);if out.Len()>2048{return "",fmt.Errorf("generation output limit")};if progress!=nil{progress(out.Len())}}
 };if e:=scanner.Err();e!=nil{return "",e};if !done||strings.TrimSpace(out.String())==""{return "",fmt.Errorf("incomplete local generation")};return strings.TrimSpace(out.String()),nil
}
