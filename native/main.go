package main
import("flag";"fmt";"github.com/andreipath26/CYPHER/internal/inference";"log";"os";"path/filepath";"github.com/andreipath26/CYPHER/internal/desktop";"github.com/andreipath26/CYPHER/internal/persistence";"github.com/wailsapp/wails/v2";"github.com/wailsapp/wails/v2/pkg/options";"github.com/wailsapp/wails/v2/pkg/options/assetserver")
func main(){
 smoke:=flag.Bool("smoke",false,"native smoke");dialogueSmoke:=flag.Bool("dialogue-smoke",false,"native model smoke");runtimePath:=flag.String("dialogue-runtime","","absolute path to reviewed local llama-server");runtimeSHA:=flag.String("dialogue-runtime-sha256","","reviewed executable SHA-256");modelPath:=flag.String("dialogue-model","","absolute path to pinned GGUF candidate");flag.Parse()
 dir,err:=os.UserConfigDir();if err!=nil{log.Fatal(err)}
 profile:="default";dir=filepath.Join(dir,"CYPHER","profiles");if *smoke||*dialogueSmoke{profile="native-smoke";if *dialogueSmoke{profile="native-dialogue-smoke"};dir,err=os.MkdirTemp("","cypher-native-smoke-");if err!=nil{log.Fatal(err)};defer os.RemoveAll(dir)}
 profiles:=persistence.NewProfiles(dir);release,err:=profiles.Acquire();if err!=nil{log.Fatal(err)};defer release()
 e,recovered,err:=profiles.Open(profile);var b *desktop.Bridge
 if err!=nil{if *smoke||*dialogueSmoke{fmt.Fprintln(os.Stderr,err);return};b=desktop.NewRecovery(profiles,"Default profile could not be opened. Existing saves are preserved. Select another valid profile or create a new one.")}else if recovered{b=desktop.NewRecovered(e,func(){fmt.Println("CYPHER_NATIVE_BRIDGE_READY")},profiles)}else{b=desktop.NewWithProfiles(e,func(){fmt.Println("CYPHER_NATIVE_BRIDGE_READY")},profiles)}
 if !*smoke&&(*dialogueSmoke||*runtimePath!=""||*runtimeSHA!=""||*modelPath!=""){server,e:=inference.Start(*runtimePath,*runtimeSHA,*modelPath);if e!=nil{if *dialogueSmoke{log.Fatal(e)};fmt.Fprintln(os.Stderr,"Local dialogue unavailable; using authored fallback:",e)}else{defer server.Close();desktop.NewWithGenerator(b,server)}}
 if err=wails.Run(&options.App{Title:"CYPHER OS",Width:1280,Height:800,MinWidth:800,MinHeight:540,WindowStartState:options.Fullscreen,AssetServer:&assetserver.Options{Assets:desktop.Assets()},Bind:[]interface{}{b}});err!=nil{fmt.Fprintln(os.Stderr,err)}
}
