package main
import("fmt";"log";"os";"path/filepath";"github.com/andreipath26/CYPHER/internal/desktop";"github.com/andreipath26/CYPHER/internal/engine";"github.com/andreipath26/CYPHER/internal/persistence";"github.com/wailsapp/wails/v2";"github.com/wailsapp/wails/v2/pkg/options";"github.com/wailsapp/wails/v2/pkg/options/assetserver")
func main(){
 dir,err:=os.UserConfigDir();if err!=nil{log.Fatal(err)}
 store:=persistence.New(filepath.Join(dir,"CYPHER","profiles","default"));s,recovered,err:=store.Load("default");if err!=nil{log.Fatal(err)};if recovered{fmt.Println("Recovered previous valid workstation save")}
 e,err:=engine.Open(s,store.Save);if err!=nil{log.Fatal(err)}
 bridge:=desktop.New(e,func(){fmt.Println("CYPHER_NATIVE_BRIDGE_READY")})
 if err=wails.Run(&options.App{Title:"CYPHER OS",Width:1280,Height:800,MinWidth:800,MinHeight:540,AssetServer:&assetserver.Options{Assets:desktop.Assets()},Bind:[]interface{}{bridge}});err!=nil{log.Fatal(err)}
}
