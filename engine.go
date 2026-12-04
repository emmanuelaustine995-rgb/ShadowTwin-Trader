package main

import("errors";"math")
const(startCents=1_000_000;maxOpen=5;maxHistory=200;maxLeverage=30)
type Trade struct{
 ID int `json:"id"`; Symbol string `json:"symbol"`; Dir int `json:"dir"`; Units float64 `json:"units"`
 Entry float64 `json:"entry"`; SL float64 `json:"sl"`; TP float64 `json:"tp"`; FirstSL float64 `json:"firstSl"`; FirstTP float64 `json:"firstTp"`
 Reason string `json:"reason"`; YouDone bool `json:"youDone"`; YouCents int64 `json:"youCents"`; TwinDone bool `json:"twinDone"`; TwinCents int64 `json:"twinCents"`; EndedBy string `json:"endedBy"`
}
type Account struct{Balance int64 `json:"balance"`;NextID int `json:"nextId"`;Trades []*Trade `json:"trades"`}
type Order struct{Symbol string `json:"symbol"`;Side string `json:"side"`;RiskPct float64 `json:"riskPct"`;StopX float64 `json:"stopX"`;Reward float64 `json:"reward"`;Reason string `json:"reason"`}
var reasons=map[string]bool{"Trend":true,"Breakout":true,"Bounce":true,"News":true,"Gut feeling":true}
func newAccount()*Account{return &Account{Balance:startCents,NextID:1}}
func within(v,lo,hi float64)bool{return v>=lo&&v<=hi}
func exitPrice(t *Trade,mid float64)float64{return mid-float64(t.Dir)*specs[t.Symbol].Spread/2}
func pnlCents(t *Trade,exit float64)int64{return int64(math.Round((exit-t.Entry)*float64(t.Dir)*t.Units*100))}
func(a *Account)openCount()(n int){for _,t:=range a.Trades{if !t.YouDone{n++}};return}
func(a *Account)Open(o Order,s *Series)error{
 sp,ok:=specs[o.Symbol];dir:=map[string]int{"buy":1,"sell":-1}[o.Side]
 switch{
 case !ok||s==nil||dir==0||!reasons[o.Reason]:return errors.New("unknown symbol, side or reason")
 case !within(o.RiskPct,0.1,5):return errors.New("risk must be between 0.1% and 5%")
 case !within(o.StopX,1,20)||!within(o.Reward,0.5,10):return errors.New("stop must be 1 to 20 and reward 0.5 to 10")
 case a.Balance<=0:return errors.New("balance is empty")
 case a.openCount()>=maxOpen:return errors.New("five trades are already open")
 case len(a.Trades)>=maxHistory&&!a.dropOldest():return errors.New("trade history is full")
 }
 d:=float64(dir);entry:=s.Price+d*sp.Spread/2;dist:=max(averageRange(s.Candles)*o.StopX,sp.Spread*3)
 balance:=float64(a.Balance)/100;units:=min(balance*o.RiskPct/100/dist,balance*maxLeverage/entry)
 sl,tp:=entry-d*dist,entry+d*dist*o.Reward
 a.Trades=append(a.Trades,&Trade{ID:a.NextID,Symbol:o.Symbol,Dir:dir,Units:units,Entry:entry,SL:sl,TP:tp,FirstSL:sl,FirstTP:tp,Reason:o.Reason});a.NextID++;return nil
}
func(a *Account)dropOldest()bool{for i,t:=range a.Trades{if t.YouDone&&t.TwinDone{a.Trades=append(a.Trades[:i],a.Trades[i+1:]...);return true}};return false}
func(a *Account)find(id int)(*Trade,error){for _,t:=range a.Trades{if t.ID==id&&!t.YouDone{return t,nil}};return nil,errors.New("no open trade with that number")}
func(a *Account)closeYou(t *Trade,price float64,how string){t.YouDone,t.YouCents,t.EndedBy=true,pnlCents(t,price),how;a.Balance+=t.YouCents}
func(a *Account)Close(id int,mid float64)error{t,err:=a.find(id);if err!=nil{return err};a.closeYou(t,exitPrice(t,mid),"your early close");return nil}
func(a *Account)Modify(id int,sl,tp,mid float64)error{
 t,err:=a.find(id);if err!=nil{return err};x,d:=exitPrice(t,mid),float64(t.Dir)
 if !within(sl,1e-9,1e9)||!within(tp,1e-9,1e9)||(x-sl)*d<=0||(tp-x)*d<=0{return errors.New("stop and target must sit on opposite, correct sides of the price")}
 t.SL,t.TP=sl,tp;return nil
}
func hit(t *Trade,mid,sl,tp float64)(float64,string,bool){
 x,d:=exitPrice(t,mid),float64(t.Dir)
 if(x-sl)*d<=0{return sl,"stop loss",true};if(x-tp)*d>=0{return tp,"take profit",true};return 0,"",false
}
func(a *Account)Settle(symbol string,mid float64)(changed bool){
 for _,t:=range a.Trades{if t.Symbol!=symbol{continue}
  if !t.YouDone{if p,how,ok:=hit(t,mid,t.SL,t.TP);ok{a.closeYou(t,p,how);changed=true}}
  if !t.TwinDone{if p,_,ok:=hit(t,mid,t.FirstSL,t.FirstTP);ok{t.TwinDone,t.TwinCents=true,pnlCents(t,p);changed=true}}
 };return
}
