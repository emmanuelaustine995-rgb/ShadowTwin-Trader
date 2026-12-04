package main

import "errors"
type TestRequest struct{Symbol string `json:"symbol"`;Rule string `json:"rule"`;StopX float64 `json:"stopX"`;Reward float64 `json:"reward"`}
type TestResult struct{Trades int `json:"trades"`;Wins int `json:"wins"`;Net float64 `json:"net"`;DrawdownPct float64 `json:"drawdownPct"`}
func ruleSignal(rule string,c []Candle,i int)int{
 avg:=func(end,n int)(s float64){for _,k:=range c[end-n+1:end+1]{s+=k.C};return s/float64(n)}
 switch rule{
 case "cross":now,before:=avg(i,10)-avg(i,30),avg(i-1,10)-avg(i-1,30);if now>0&&before<=0{return 1};if now<0&&before>=0{return -1}
 case "break":hi,lo:=c[i-20].H,c[i-20].L;for _,k:=range c[i-20:i]{hi,lo=max(hi,k.H),min(lo,k.L)};if c[i].C>hi{return 1};if c[i].C<lo{return -1}
 case "fade":up,down:=0,0;for _,k:=range c[i-4:i+1]{if k.C>k.O{up++}else if k.C<k.O{down++}};if down==5{return 1};if up==5{return -1}
 };return 0
}
// Backtest runs a rule on a fresh random history at 1% risk, ignoring spread.
func Backtest(r TestRequest)(TestResult,error){
 var out TestResult;sp,ok:=specs[r.Symbol]
 if !ok||(r.Rule!="cross"&&r.Rule!="break"&&r.Rule!="fade")||!within(r.StopX,1,20)||!within(r.Reward,0.5,10){return out,errors.New("invalid test settings")}
 s:=newSeries(sp);var c []Candle;for len(c)<3000{s.Tick(sp);if s.Ticks==0{c=append(c,s.Candles[len(s.Candles)-2])}}
 equity,peak:=10000.0,10000.0;var dir int;var sl,tp,risk float64
 for i:=31;i<len(c);i++{k:=c[i];if dir!=0{lost:=(dir>0&&k.L<=sl)||(dir<0&&k.H>=sl);won:=(dir>0&&k.H>=tp)||(dir<0&&k.L<=tp);if lost||won{if lost{equity-=risk}else{equity+=risk*r.Reward;out.Wins++};out.Trades++;dir=0;peak=max(peak,equity);out.DrawdownPct=max(out.DrawdownPct,(peak-equity)/peak*100)};continue}
 if dir=ruleSignal(r.Rule,c,i);dir!=0{dist:=averageRange(c[:i+1])*r.StopX;sl,tp,risk=k.C-float64(dir)*dist,k.C+float64(dir)*dist*r.Reward,equity*0.01}}
 out.Net=equity-10000;return out,nil
}
