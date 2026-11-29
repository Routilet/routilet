package main

import (
 "errors"
 "os"
 "path/filepath"
 "runtime"

 "github.com/Routilet/routilet/desktop/internal/tooltemp"
)

type ToolTempState struct {
 Available bool `json:"available"`
 Directory string `json:"directory"`
 Override string `json:"override"`
 Error string `json:"error,omitempty"`
}

func(d *Desktop) ToolTempStatus() ToolTempState {
 s:=ToolTempState{Available:runtime.GOOS=="windows"}
 if !s.Available{return s}
 s.Override=os.Getenv("ROUTILET_TEMP")
 p,err:=tooltemp.LoadPreference();s.Directory=p.Directory;if err!=nil{s.Error=err.Error()}
 return s
}
func(d *Desktop) ChooseToolTemp() (ToolTempState,error) {
 if runtime.GOOS!="windows"{return ToolTempState{},errors.New("此设置仅适用于 Windows")}
 path,err:=d.native.Dialog.OpenFile().SetTitle("选择工具链临时目录").CanChooseFiles(false).CanChooseDirectories(true).PromptForSingleSelection()
 if err!=nil||path==""{return d.ToolTempStatus(),err}
 if err=tooltemp.CheckDirectory(path);err!=nil{return d.ToolTempStatus(),err}
 if err=d.storeToolTemp(path);err!=nil{return d.ToolTempStatus(),err}
 return d.ToolTempStatus(),nil
}
func(d *Desktop) ResetToolTemp()(ToolTempState,error){
 if runtime.GOOS!="windows"{return ToolTempState{},errors.New("此设置仅适用于 Windows")}
 if err:=d.storeToolTemp("");err!=nil{return d.ToolTempStatus(),err};return d.ToolTempStatus(),nil
}
func(d *Desktop) storeToolTemp(dir string)error{
 d.manager.mu.Lock();defer d.manager.mu.Unlock()
 if err:=os.MkdirAll(d.manager.root,0700);err!=nil{return err}
 return atomicJSON(filepath.Join(d.manager.root,"toolchain-temp.json"),tooltemp.Preference{Directory:dir})
}
func(d *Desktop) CheckToolTemp()(string,error){
 if runtime.GOOS!="windows"{return "",errors.New("此设置仅适用于 Windows")}
 path,err:=tooltemp.Mkdir("routilet-check-");if err!=nil{return "",err}
 if err=os.WriteFile(filepath.Join(path,"check"),[]byte("ok"),0600);err!=nil{_ = os.RemoveAll(path);return "",err}
 if err=os.RemoveAll(path);err!=nil{return "",err}
 return filepath.Dir(path),nil
}
