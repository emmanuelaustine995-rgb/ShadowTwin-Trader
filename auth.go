package main

import("crypto/pbkdf2";"crypto/rand";"crypto/sha256";"crypto/subtle";"encoding/hex";"regexp";"sync";"time")
const(iterations=600_000;sessionLife=12*time.Hour)
var namePattern=regexp.MustCompile(`^[a-z0-9_]{3,24}$`)
type User struct{Salt []byte `json:"salt"`;Hash []byte `json:"hash"`;Account *Account `json:"account"`}
var hashSlots=make(chan struct{},4)
func hashPassword(password string,salt []byte)[]byte{hashSlots<-struct{}{};defer func(){<-hashSlots}();h,err:=pbkdf2.Key(sha256.New,password,salt,iterations,32);if err!=nil{panic(err)};return h}
func checkPassword(password string,salt,want []byte)bool{return subtle.ConstantTimeCompare(hashPassword(password,salt),want)==1}
func randomBytes(n int)[]byte{b:=make([]byte,n);rand.Read(b);return b}
type session struct{user string;expires time.Time}
type Sessions struct{mu sync.Mutex;m map[[32]byte]session}
func NewSessions()*Sessions{return &Sessions{m:map[[32]byte]session{}}}
func(s *Sessions)Create(user string)string{token:=hex.EncodeToString(randomBytes(32));s.mu.Lock();defer s.mu.Unlock();for k,v:=range s.m{if time.Now().After(v.expires){delete(s.m,k)}};s.m[sha256.Sum256([]byte(token))]=session{user,time.Now().Add(sessionLife)};return token}
func(s *Sessions)User(token string)(string,bool){s.mu.Lock();defer s.mu.Unlock();v,ok:=s.m[sha256.Sum256([]byte(token))];if !ok||time.Now().After(v.expires){return "",false};return v.user,true}
func(s *Sessions)Delete(token string){s.mu.Lock();defer s.mu.Unlock();delete(s.m,sha256.Sum256([]byte(token)))}
type Limiter struct{mu sync.Mutex;max int;window time.Duration;reset time.Time;count map[string]int}
func NewLimiter(max int,window time.Duration)*Limiter{return &Limiter{max:max,window:window,count:map[string]int{}}}
func(l *Limiter)Allow(key string)bool{l.mu.Lock();defer l.mu.Unlock();if time.Now().After(l.reset){l.count,l.reset=map[string]int{},time.Now().Add(l.window)};l.count[key]++;return l.count[key]<=l.max}
