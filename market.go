package main

import "math/rand/v2"

const ( ticksPerCandle=6; keepCandles=90 )

// Spec describes a simulated instrument. These are not real market prices.
type Spec struct{ Start, Step, Spread float64 }
var specs=map[string]Spec{
 "EURUSD":{1.085,0.00022,0.00008},
 "GBPUSD":{1.27,0.0003,0.0001},
 "XAUUSD":{2400,0.9,0.3},
 "BTCUSD":{65000,70,15},
}
type Candle struct { O float64 `json:"o"`; H float64 `json:"h"`; L float64 `json:"l"`; C float64 `json:"c"` }
type Series struct { Price float64 `json:"price"`; Ticks int `json:"ticks"`; Candles []Candle `json:"candles"` }
func(s *Series) Tick(sp Spec){
 s.Price=max(sp.Start*0.3,s.Price+rand.NormFloat64()*sp.Step*0.5)
 c:=&s.Candles[len(s.Candles)-1]; c.H,c.L,c.C=max(c.H,s.Price),min(c.L,s.Price),s.Price
 if s.Ticks++; s.Ticks>=ticksPerCandle { s.Ticks=0; s.Candles=append(s.Candles,Candle{s.Price,s.Price,s.Price,s.Price}); if len(s.Candles)>keepCandles{s.Candles=s.Candles[1:]} }
}
func newSeries(sp Spec)*Series{
 p:=sp.Start; s:=&Series{Price:p,Candles:[]Candle{{p,p,p,p}}}
 for range keepCandles*ticksPerCandle{s.Tick(sp)}
 return s
}
func averageRange(c []Candle)float64{
 if len(c)>20{c=c[len(c)-20:]}
 sum:=0.0; for _,k:=range c{sum+=k.H-k.L}; return sum/float64(len(c))
}
