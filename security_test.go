package main

import(
 "math"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"
)
func testServer(t *testing.T)(*Server,http.Handler){path:=filepath.Join(t.TempDir(),"s.json");st,err:=loadState(path);if err!=nil{t.Fatal(err)};s:=NewServer(st,path,false);return s,s.Handler()}
func call(h http.Handler,method,path,body string,c *http.Cookie,change func(*http.Request))*httptest.ResponseRecorder{
 r:=httptest.NewRequest(method,path,strings.NewReader(body));r.Header.Set("Content-Type","application/json");r.Header.Set("X-Requested-With","shadowtwin");if c!=nil{r.AddCookie(c)};if change!=nil{change(r)};w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
}
func signUp(t *testing.T,h http.Handler,name string)*http.Cookie{w:=call(h,"POST","/api/register",`{"name":"`+name+`","password":"correct horse battery"}`,nil,nil);if w.Code!=200{t.Fatalf("register: %d %s",w.Code,w.Body)};return w.Result().Cookies()[0]}
const order=`{"symbol":"EURUSD","side":"buy","riskPct":1,"stopX":3,"reward":2,"reason":"Trend"}`
func want(t *testing.T,what string,w *httptest.ResponseRecorder,code int){t.Helper();if w.Code!=code{t.Errorf("%s: got %d want %d (%s)",what,w.Code,code,w.Body)}}
func TestAttacksAreRejected(t *testing.T){
 s,h:=testServer(t);alice,mallory:=signUp(t,h,"alice"),signUp(t,h,"mallory")
 want(t,"normal order",call(h,"POST","/api/open",order,alice,nil),200)
 want(t,"no session",call(h,"GET","/api/state","",nil,nil),401)
 want(t,"forged session",call(h,"GET","/api/state","",&http.Cookie{Name:"session",Value:"abc"},nil),401)
 want(t,"close another user's trade",call(h,"POST","/api/close",`{"id":1}`,mallory,nil),400)
 want(t,"foreign origin",call(h,"POST","/api/open",order,alice,func(r *http.Request){r.Header.Set("Origin","https://evil.example")}),403)
 want(t,"missing header",call(h,"POST","/api/open",order,alice,func(r *http.Request){r.Header.Del("X-Requested-With")}),403)
 want(t,"client sets price",call(h,"POST","/api/open",strings.Replace(order,"{",`{"entry":0.01,`,1),alice,nil),400)
 want(t,"huge risk",call(h,"POST","/api/open",strings.Replace(order,`"riskPct":1`,`"riskPct":1000`,1),alice,nil),400)
 want(t,"negative risk",call(h,"POST","/api/open",strings.Replace(order,`"riskPct":1`,`"riskPct":-1`,1),alice,nil),400)
 want(t,"oversized body",call(h,"POST","/api/open",`{"symbol":"`+strings.Repeat("A",10000)+`"}`,alice,nil),400)
 want(t,"two objects",call(h,"POST","/api/open",order+order,alice,nil),400)
 want(t,"data file download",call(h,"GET","/s.json","",nil,nil),404)
 want(t,"source download",call(h,"GET","/auth.go","",nil,nil),404)
 for range 10{call(h,"POST","/api/login",`{"name":"alice","password":"wrong password!!"}`,nil,nil)}
 want(t,"password guessing",call(h,"POST","/api/login",`{"name":"alice","password":"wrong password!!"}`,nil,nil),429)
 call(h,"POST","/api/logout",`{}`,alice,nil)
 want(t,"session after sign out",call(h,"GET","/api/state","",alice,nil),401)
 if got:=s.state.Users["alice"].Account;len(got.Trades)!=1||got.Trades[0].YouDone{t.Error("an attack changed alice's account")}
}
func TestTwinKeepsFirstPlan(t *testing.T){
 a:=newAccount();m:=newSeries(specs["EURUSD"]);o:=Order{"EURUSD","buy",1,3,2,"Trend"};if err:=a.Open(o,m);err!=nil{t.Fatal(err)}
 tr:=a.Trades[0];if err:=a.Close(tr.ID,m.Price);err!=nil{t.Fatal(err)}
 if !a.Settle("EURUSD",tr.FirstTP+1)||!tr.TwinDone||tr.TwinCents<=tr.YouCents{t.Fatalf("twin did not run to target: %+v",tr)}
 if a.Balance!=startCents+tr.YouCents{t.Error("balance must only follow the real trade")}
 if a.Close(tr.ID,m.Price)==nil{t.Error("closed twice")}
 o.RiskPct=math.NaN();if a.Open(o,m)==nil{t.Error("NaN accepted")}
}
