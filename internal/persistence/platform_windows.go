//go:build windows

package persistence

import (
 "os"
 "syscall"
 "unsafe"
)

var kernel32=syscall.NewLazyDLL("kernel32.dll")
var lockFileEx=kernel32.NewProc("LockFileEx")
var unlockFileEx=kernel32.NewProc("UnlockFileEx")
var moveFileEx=kernel32.NewProc("MoveFileExW")

func lockFile(f *os.File)error{
 var o syscall.Overlapped
 // LOCKFILE_FAIL_IMMEDIATELY | LOCKFILE_EXCLUSIVE_LOCK, first byte.
 r,_,err:=lockFileEx.Call(f.Fd(),3,0,1,0,uintptr(unsafe.Pointer(&o)))
 if r==0{return err};return nil
}
func unlockFile(f *os.File)error{
 var o syscall.Overlapped
 r,_,err:=unlockFileEx.Call(f.Fd(),0,1,0,uintptr(unsafe.Pointer(&o)))
 if r==0{return err};return nil
}
func replaceFile(from,to string)error{
 a,err:=syscall.UTF16PtrFromString(from);if err!=nil{return err}
 b,err:=syscall.UTF16PtrFromString(to);if err!=nil{return err}
 // MOVEFILE_REPLACE_EXISTING | MOVEFILE_WRITE_THROUGH.
 r,_,err:=moveFileEx.Call(uintptr(unsafe.Pointer(a)),uintptr(unsafe.Pointer(b)),9)
 if r==0{return err};return nil
}
