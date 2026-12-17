package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1000 — River Monitor</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 15% -10%,#0e3a52,transparent),radial-gradient(800px 500px at 110% 110%,#083344,transparent),#06121d;color:#e8f6ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cfe9f7;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#38bdf8);color:#04202e}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9fc6da;max-width:720px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(280px,420px) 1fr;gap:18px;margin-top:22px}
@media(max-width:820px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.gauge{display:flex;gap:20px;align-items:stretch}
.ruler{position:relative;width:74px;height:380px;border-radius:18px;overflow:hidden;flex:none;border:1px solid rgba(255,255,255,.25)}
.band{position:absolute;left:0;right:0}.b1{bottom:0;height:50%;background:#22c55e99}.b2{bottom:50%;height:17%;background:#facc1599}.b3{bottom:67%;height:16%;background:#fb923c99}.b4{bottom:83%;height:17%;background:#ef444499}
.needle{position:absolute;left:0;right:0;height:4px;background:#fff;box-shadow:0 0 14px #22d3ee;transition:bottom .6s}
.big{font-size:64px;font-weight:800;line-height:1}.unit{color:#7dd3fc;font-size:22px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block}.kpi span{color:#9fc6da;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.alert{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #38bdf8}
.alert.flood{border-color:#ef4444}.alert.alertst{border-color:#fb923c}.alert.attention{border-color:#facc15}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#04101a;color:#e8f6ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#38bdf8);color:#04202e;cursor:pointer;margin-top:12px}
.note{color:#8fb4c8;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1000</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="gauge"></h2><div class="gauge">
<div class="ruler"><div class="band b1"></div><div class="band b2"></div><div class="band b3"></div><div class="band b4"></div><div class="needle" id="needle" style="bottom:77%"></div></div>
<div><div class="big"><span id="maxlevel">–</span><span class="unit"> m</span></div>
<p><span data-i18n="worst"></span>: <strong id="worst">–</strong></p>
<p class="note" data-i18n="bands"></p></div></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="reaches"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="meanflow"></span><b id="k-flow">–</b></div>
<div class="kpi"><span data-i18n="rain"></span><b id="k-rain">–</b></div>
<div class="kpi"><span data-i18n="alerts"></span><b id="k-alerts">–</b></div></div>
<h2 data-i18n="alertlist"></h2><div id="alerts"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"River Monitor",subtitle:"A local fluviometric station panel: level, flow, turbidity and rain per reach, with alert bands — private and offline.",gauge:"Level gauge",worst:"Highest reach",bands:"Bands: normal < 3 m · attention 3–4 m · alert 4–5 m · flood ≥ 5 m.",indicators:"Indicators",reaches:"Reaches",meanflow:"Mean flow m³/s",rain:"Rain total mm",alerts:"Active alerts",alertlist:"Alerts by reach",try:"Analyze your readings",tryhint:"Paste JSON like the example ({\"readings\":[...]}) and analyze locally.",analyze:"Analyze",limits:"Honest limits: a local organizer of readings you provide. It does not replace official monitoring agencies or civil defense; in an emergency follow official guidance.",normal:"normal",attention:"attention",alert:"alert",flood:"flood",trend:"trend",ok:"Analysis updated.",err:"Invalid JSON or readings."},
pt:{title:"Monitor de Rios",subtitle:"Painel local de estação fluviométrica: nível, vazão, turbidez e chuva por trecho, com faixas de alerta — privado e offline.",gauge:"Régua de nível",worst:"Trecho mais alto",bands:"Faixas: normal < 3 m · atenção 3–4 m · alerta 4–5 m · enchente ≥ 5 m.",indicators:"Indicadores",reaches:"Trechos",meanflow:"Vazão média m³/s",rain:"Chuva total mm",alerts:"Alertas ativos",alertlist:"Alertas por trecho",try:"Analise suas leituras",tryhint:"Cole JSON como o exemplo ({\"readings\":[...]}) e analise localmente.",analyze:"Analisar",limits:"Limites honestos: organizador local das leituras que você fornece. Não substitui órgãos oficiais de monitoramento nem a defesa civil; em emergência siga as orientações oficiais.",normal:"normal",attention:"atenção",alert:"alerta",flood:"enchente",trend:"tendência",ok:"Análise atualizada.",err:"JSON ou leituras inválidas."},
es:{title:"Monitor de Ríos",subtitle:"Panel local de estación fluviométrica: nivel, caudal, turbidez y lluvia por tramo, con bandas de alerta — privado y sin conexión.",gauge:"Regla de nivel",worst:"Tramo más alto",bands:"Bandas: normal < 3 m · atención 3–4 m · alerta 4–5 m · inundación ≥ 5 m.",indicators:"Indicadores",reaches:"Tramos",meanflow:"Caudal medio m³/s",rain:"Lluvia total mm",alerts:"Alertas activas",alertlist:"Alertas por tramo",try:"Analiza tus lecturas",tryhint:"Pega JSON como el ejemplo ({\"readings\":[...]}) y analiza localmente.",analyze:"Analizar",limits:"Límites honestos: organizador local de las lecturas que aportas. No sustituye a los organismos oficiales de monitoreo ni a defensa civil; en una emergencia sigue las indicaciones oficiales.",normal:"normal",attention:"atención",alert:"alerta",flood:"inundación",trend:"tendencia",ok:"Análisis actualizado.",err:"JSON o lecturas no válidos."}};
let lang=localStorage.getItem("ara1000-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("maxlevel").textContent=d.max_level_m.toFixed(2);
 document.getElementById("worst").textContent=d.worst_reach;
 document.getElementById("needle").style.bottom=Math.min(98,d.max_level_m/6*100)+"%";
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-flow").textContent=d.mean_flow_m3s;
 document.getElementById("k-rain").textContent=d.total_rain_mm;
 document.getElementById("k-alerts").textContent=d.alerts.length;
 document.getElementById("alerts").innerHTML=d.alerts.map(a=>'<div class="alert '+(a.status==="alert"?"alertst":a.status)+'"><strong>'+a.reach+'</strong><span>'+a.level_m.toFixed(2)+' m · '+t[a.status]+' · '+t.trend+' '+(a.trend_m>=0?"+":"")+a.trend_m.toFixed(2)+' m</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1000-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({readings:[{reach:"Bridge km 42",level_m:4.62,flow_m3s:186,turbidity_ntu:142,rain_mm:38.5,previous_level_m:4.1}]},null,2);
apply();
</script></body></html>`
