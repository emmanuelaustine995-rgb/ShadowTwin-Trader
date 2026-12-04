package main

import("embed";"encoding/json";"io";"io/fs";"log";"net";"net/http";"net/url";"strings";"sync";"time")
//go:embed web
var webFiles embed.FS
type Server struct{mu sync.Mutex;state *State;path string;secure bool;sessions *Sessions;byIP *Limiter;logins *Limiter;tests *Limiter}
func NewServer(st *State,path string,secure bool)*Server{return &Server{state:st,path:path,secure:secure,sessions:NewSessions(),byIP:NewLimiter(600,time.Minute),logins:NewLimiter(10,15*time.Minute),tests:NewLimiter(20,time.Minute)}}
func(s *Server)save(){if err:=saveState(s.path,s.state);err!=nil{log.Printf("save failed: %v",err)}}
func(s *Server)Tick(){s.mu.Lock();defer s.mu.Unlock();changed:=false;for name,sp:=range specs{m:=s.state.Market[name];m.Tick(sp);for _,u:=range s.state.Users{changed=u.Account.Settle(name,m.Price)||changed}};if changed{s.save()}}
func reply(w http.ResponseWriter,code int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,code int,msg string){reply(w,code,map[string]string{"error":msg})}
func read(w http.ResponseWriter,r *http.Request,v any)bool{d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096));d.DisallowUnknownFields();if d.Decode(v)!=nil||d.Decode(&struct{}{})!=io.EOF{fail(w,400,"invalid request");return false};return true}
func clientIP(r *http.Request)string{host,_,err:=net.SplitHostPort(r.RemoteAddr);if err!=nil{return r.RemoteAddr};return host}
func(s *Server)protect(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 h:=w.Header();h.Set("Content-Security-Policy","default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'");h.Set("X-Content-Type-Options","nosniff");h.Set("X-Frame-Options","DENY");h.Set("Referrer-Policy","no-referrer");h.Set("Cache-Control","no-store");if s.secure{h.Set("Strict-Transport-Security","max-age=31536000")}
 if !s.byIP.Allow(clientIP(r)){fail(w,429,"too many requests");return}
 if r.Method!=http.MethodGet&&r.Method!=http.MethodHead{o:=r.Header.Get("Origin");u,err:=url.Parse(o);if r.Header.Get("X-Requested-With")!="shadowtwin"||!strings.HasPrefix(r.Header.Get("Content-Type"),"application/json")||(o!=""&&(err!=nil||u.Host!=r.Host)){fail(w,403,"request blocked");return}}
 next.ServeHTTP(w,r)
})}
type credentials struct{Name string `json:"name"`;Password string `json:"password"`}
func(s *Server)startSession(w http.ResponseWriter,name string){http.SetCookie(w,&http.Cookie{Name:"session",Value:s.sessions.Create(name),Path:"/",HttpOnly:true,Secure:s.secure,SameSite:http.SameSiteStrictMode,MaxAge:int(sessionLife.Seconds())});reply(w,200,map[string]string{"name":name})}
func(s *Server)register(w http.ResponseWriter,r *http.Request){var c credentials;if !read(w,r,&c){return};if !s.logins.Allow("reg:"+clientIP(r)){fail(w,429,"too many attempts, try later");return};if !namePattern.MatchString(c.Name)||len(c.Password)<12||len(c.Password)>128{fail(w,400,"name: 3-24 of a-z, 0-9, _ ; password: 12-128 characters");return}
 salt:=randomBytes(16);hash:=hashPassword(c.Password,salt);s.mu.Lock();_,taken:=s.state.Users[c.Name];full:=len(s.state.Users)>=1000;if !taken&&!full{s.state.Users[c.Name]=&User{salt,hash,newAccount()};s.save()};s.mu.Unlock();if taken||full{fail(w,409,"that name is not available");return};s.startSession(w,c.Name)}
func(s *Server)login(w http.ResponseWriter,r *http.Request){var c credentials;if !read(w,r,&c){return};if !s.logins.Allow("login:"+clientIP(r)+":"+c.Name)||len(c.Password)>128{fail(w,429,"too many attempts, try later");return}
 s.mu.Lock();u:=s.state.Users[c.Name];s.mu.Unlock();salt,hash:=make([]byte,16),make([]byte,32);if u!=nil{salt,hash=u.Salt,u.Hash};if !checkPassword(c.Password,salt,hash)||u==nil{fail(w,401,"wrong name or password");return};s.startSession(w,c.Name)}
func(s *Server)logout(w http.ResponseWriter,r *http.Request){if c,err:=r.Cookie("session");err==nil{s.sessions.Delete(c.Value)};http.SetCookie(w,&http.Cookie{Name:"session",Path:"/",MaxAge:-1,HttpOnly:true,Secure:s.secure});reply(w,200,map[string]bool{"ok":true})}
func(s *Server)authed(next func(http.ResponseWriter,*http.Request,string))http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){c,err:=r.Cookie("session");if err!=nil{fail(w,401,"please sign in");return};name,ok:=s.sessions.User(c.Value);if !ok{fail(w,401,"please sign in");return};next(w,r,name)}}
func(s *Server)state_(w http.ResponseWriter,_ *http.Request,name string){s.mu.Lock();b,err:=json.Marshal(map[string]any{"name":name,"account":s.state.Users[name].Account,"market":s.state.Market,"specs":specs});s.mu.Unlock();if err!=nil{fail(w,500,"server error");return};w.Header().Set("Content-Type","application/json");w.Write(b)}
func(s *Server)change(w http.ResponseWriter,name string,act func(*Account)error){s.mu.Lock();err:=act(s.state.Users[name].Account);if err==nil{s.save()};s.mu.Unlock();if err!=nil{fail(w,400,err.Error());return};reply(w,200,map[string]bool{"ok":true})}
func(s *Server)open(w http.ResponseWriter,r *http.Request,name string){var o Order;if read(w,r,&o){s.change(w,name,func(a *Account)error{return a.Open(o,s.state.Market[o.Symbol])})}}
type edit struct{ID int `json:"id"`;SL float64 `json:"sl"`;TP float64 `json:"tp"`}
func(s *Server)price(a *Account,id int)float64{t,err:=a.find(id);if err!=nil{return 0};return s.state.Market[t.Symbol].Price}
func(s *Server)closeTrade(w http.ResponseWriter,r *http.Request,name string){var e edit;if read(w,r,&e){s.change(w,name,func(a *Account)error{return a.Close(e.ID,s.price(a,e.ID))})}}
func(s *Server)modify(w http.ResponseWriter,r *http.Request,name string){var e edit;if read(w,r,&e){s.change(w,name,func(a *Account)error{return a.Modify(e.ID,e.SL,e.TP,s.price(a,e.ID))})}}
func(s *Server)backtest(w http.ResponseWriter,r *http.Request,name string){var q TestRequest;if !read(w,r,&q){return};if !s.tests.Allow(name){fail(w,429,"too many tests, wait a minute");return};res,err:=Backtest(q);if err!=nil{fail(w,400,err.Error());return};reply(w,200,res)}
func(s *Server)Handler()http.Handler{static,err:=fs.Sub(webFiles,"web");if err!=nil{log.Fatal(err)};mux:=http.NewServeMux()
 mux.HandleFunc("GET /health",func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]string{"status":"ok","mode":"simulation","broker":"not_connected"})})
 mux.Handle("GET /",http.FileServerFS(static));mux.HandleFunc("POST /api/register",s.register);mux.HandleFunc("POST /api/login",s.login);mux.HandleFunc("POST /api/logout",s.logout);mux.HandleFunc("GET /api/state",s.authed(s.state_));mux.HandleFunc("POST /api/open",s.authed(s.open));mux.HandleFunc("POST /api/close",s.authed(s.closeTrade));mux.HandleFunc("POST /api/modify",s.authed(s.modify));mux.HandleFunc("POST /api/backtest",s.authed(s.backtest));return s.protect(mux)}
