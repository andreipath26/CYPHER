package persistence
import "testing"
func TestInstanceLockRelease(t *testing.T){
 p:=NewProfiles(t.TempDir());release,err:=p.Acquire();if err!=nil{t.Fatal(err)}
 if _,err=p.Acquire();err==nil{t.Fatal("second lock acquired")}
 release();release();next,err:=p.Acquire();if err!=nil{t.Fatal(err)};next()
}
