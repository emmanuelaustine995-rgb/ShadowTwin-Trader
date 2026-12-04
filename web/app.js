"use strict";
const $ = id => document.getElementById(id);
const money = cents => (cents / 100).toLocaleString("en-US", {style:"currency",currency:"USD"});
let data = null, openKey = "", lastSymbol = "";
async function api(path, body) {
  const res = await fetch("/api/" + path, body === undefined ? {} : {method:"POST",headers:{"Content-Type":"application/json","X-Requested-With":"shadowtwin"},body:JSON.stringify(body)});
  const out = await res.json().catch(() => ({error:"Unexpected server response"}));
  if (!res.ok) { const e = new Error(out.error || "Request failed"); e.status = res.status; throw e; }
  return out;
}
async function run(fn) { try { $("msg").textContent=""; await fn(); await refresh(); } catch(e) { $("msg").textContent=e.message || "Something went wrong"; } }
function el(tag,text){const n=document.createElement(tag);if(text!==undefined)n.textContent=text;return n;}
function pnl(t){const exit=data.market[t.symbol].price-t.dir*data.specs[t.symbol].Spread/2;return Math.round((exit-t.entry)*t.dir*t.units*100);}
async function refresh(){
  try{data=await api("state");}catch(e){if(e.status===401){data=null;$("auth").hidden=false;$("app").hidden=true;return;}throw e;}
  $("auth").hidden=true;$("app").hidden=false;
  const h=new Date().getHours();$("greeting").textContent=(h<12?"Good morning":h<18?"Good afternoon":"Good evening")+", "+data.name;
  render();
}
function render(){
  const symbols=Object.keys(data.specs).sort();
  if(!$('symbol').options.length) symbols.forEach(s=>$('symbol').add(new Option(s)));
  if(!symbols.includes($('symbol').value)) $('symbol').value=symbols[0];
  const trades=data.account.trades||[], live=trades.filter(t=>!t.youDone), done=trades.filter(t=>t.youDone);
  let floating=0,realized=0,twin=0;
  for(const t of trades){const actual=t.youDone?t.youCents:pnl(t);const twinResult=t.twinDone?t.twinCents:pnl(t);if(t.youDone)realized+=t.youCents;else floating+=actual; twin+=twinResult;}
  $('balance').textContent=money(data.account.balance);
  $('open-count').textContent=String(live.length);
  $('pnl').textContent=money(realized+floating);$('pnl').style.color=(realized+floating)>=0?'var(--green)':'var(--red)';
  $('score').textContent=`Shadow Twin comparison: ${money(realized+floating-twin)} difference`;
  const symbol=$('symbol').value, series=data.market[symbol];$('price').textContent=series.price.toPrecision(7);$('chart-symbol').textContent=symbol;
  const key=data.name+live.map(t=>`${t.id}:${t.sl}:${t.tp}`).join();
  if(key!==openKey){openKey=key;$('open').replaceChildren(...(live.length?live.map(positionRow):[el('p','No open positions yet.')]));}
  for(const t of live){const node=$('pl'+t.id);if(node)node.textContent=money(pnl(t));}
  $('journal-list').replaceChildren(...(done.slice().reverse().map(journalRow)));
  if(!done.length)$('journal-list').append(el('p','Your trade comparisons will appear here.'));
  draw(live);
}
function positionRow(t){
  const box=el('div');box.className='row';const title=el('strong',`${t.dir>0?'BUY':'SELL'} ${t.symbol} · ${t.units.toFixed(2)} units`);const result=el('b');result.id='pl'+t.id;
  const field=(label,value)=>{const l=el('label',label),i=el('input');i.type='number';i.step='any';i.value=Number(value).toPrecision(7);l.append(i);box.append(l);return i;};
  box.append(title,result);const sl=field('Stop loss',t.sl),tp=field('Take profit',t.tp);const move=el('button','Update levels'),close=el('button','Close position');
  move.onclick=()=>run(()=>api('modify',{id:t.id,sl:+sl.value,tp:+tp.value}));close.onclick=()=>run(()=>api('close',{id:t.id}));box.append(move,close);return box;
}
function journalRow(t){const d=t.youCents-t.twinCents;let verdict=!t.twinDone?'Twin still running':d===0?'Matched original plan':d>0?`Plan change improved result by ${money(d)}`:`Plan change reduced result by ${money(-d)}`;return el('p',`${t.dir>0?'BUY':'SELL'} ${t.symbol} · ${t.reason} · Actual ${money(t.youCents)} · Original-plan twin ${t.twinDone?money(t.twinCents):'still open'} · ${verdict}.`);}
function draw(live){
  const cv=$('chart'),rect=cv.getBoundingClientRect(),ratio=window.devicePixelRatio||1,W=Math.max(1,rect.width),H=Math.max(1,rect.height);cv.width=Math.round(W*ratio);cv.height=Math.round(H*ratio);
  const ctx=cv.getContext('2d');ctx.setTransform(ratio,0,0,ratio,0,0);ctx.clearRect(0,0,W,H);
  const c=data.market[$('symbol').value].candles;if(!c||!c.length)return;
  let lo=Math.min(...c.map(k=>k.l)),hi=Math.max(...c.map(k=>k.h));const pad=(hi-lo||1)*.09;lo-=pad;hi+=pad;
  const y=v=>H-12-(v-lo)/(hi-lo)*(H-24),step=W/c.length,cw=Math.max(2,step*.58);
  ctx.strokeStyle='#1c2a3d';ctx.lineWidth=1;for(let n=1;n<5;n++){const yy=H*n/5;ctx.beginPath();ctx.moveTo(0,yy);ctx.lineTo(W,yy);ctx.stroke();}
  c.forEach((k,i)=>{const x=i*step+step/2,up=k.c>=k.o,col=up?'#32c69a':'#f16f7b';ctx.strokeStyle=col;ctx.fillStyle=col;ctx.beginPath();ctx.moveTo(x,y(k.h));ctx.lineTo(x,y(k.l));ctx.stroke();const top=Math.min(y(k.o),y(k.c)),height=Math.max(1,Math.abs(y(k.o)-y(k.c)));ctx.fillRect(x-cw/2,top,cw,height);});
  for(const t of live.filter(t=>t.symbol===$('symbol').value)){for(const [v,color] of [[t.sl,'#6e9cff'],[t.tp,'#6e9cff'],[t.firstSl,'#a78bfa'],[t.firstTp,'#a78bfa']]){ctx.strokeStyle=color;ctx.setLineDash([5,4]);ctx.beginPath();ctx.moveTo(0,y(v));ctx.lineTo(W,y(v));ctx.stroke();ctx.setLineDash([]);}}
}
$('auth').onsubmit=e=>{e.preventDefault();const action=e.submitter&&e.submitter.name==='register'?'register':'login';run(async()=>{await api(action,{name:$('name').value.trim(),password:$('password').value});$('password').value='';});};
$('logout').onclick=()=>run(()=>api('logout',{}));
for(const side of ['buy','sell'])$(side).onclick=()=>run(()=>api('open',{symbol:$('symbol').value,side,riskPct:+$('risk').value,stopX:+$('stop').value,reward:+$('reward').value,reason:$('reason').value}));
$('symbol').onchange=()=>{if(data)render();};
$('test').onclick=()=>run(async()=>{const r=await api('backtest',{symbol:$('symbol').value,rule:$('rule').value,stopX:+$('stop').value,reward:+$('reward').value});$('result').textContent=`${r.trades} trades · ${r.wins} wins · Net ${money(Math.round(r.net*100))} · Maximum observed drawdown ${r.drawdownPct.toFixed(1)}%. Generated random demo history; not evidence of a profitable strategy.`;});
let resizeHandle;window.addEventListener('resize',()=>{clearTimeout(resizeHandle);resizeHandle=setTimeout(()=>{if(data)draw((data.account.trades||[]).filter(t=>!t.youDone));},100);});
async function loop(){try{await refresh();}catch(e){$('msg').textContent='Cannot reach the server. Check the service logs and try again.';}window.setTimeout(loop,1000);}loop();