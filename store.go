package main

import(
 "encoding/json"
 "errors"
 "io/fs"
 "os"
 "path/filepath"
)
type State struct{ Users map[string]*User `json:"users"`; Market map[string]*Series `json:"market"` }
func loadState(path string)(*State,error){
 st:=&State{Users:map[string]*User{},Market:map[string]*Series{}}
 b,err:=os.ReadFile(path)
 if err==nil{err=json.Unmarshal(b,st)}else if errors.Is(err,fs.ErrNotExist){err=nil}
 if err!=nil{return nil,err}
 for name,sp:=range specs{if s:=st.Market[name];s==nil||len(s.Candles)==0{st.Market[name]=newSeries(sp)}}
 return st,nil
}
func saveState(path string,st *State)error{
 b,err:=json.Marshal(st);if err!=nil{return err}
 f,err:=os.CreateTemp(filepath.Dir(path),".state-*");if err!=nil{return err}
 defer os.Remove(f.Name())
 _,werr:=f.Write(b)
 if err:=errors.Join(werr,f.Sync(),f.Close());err!=nil{return err}
 return os.Rename(f.Name(),path)
}
