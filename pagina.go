package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1400 — Observatory · Orbits</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 85% -10%,#0c3552,transparent),radial-gradient(760px 520px at -10% 110%,#082a44,transparent),#030d18;color:#eaf7ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(125,211,252,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cdeffd;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#7dd3fc,#38bdf8);color:#03202f}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#a8d4ec;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,520px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(125,211,252,.28);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);min-width:0}
.rings{width:100%;height:auto;display:block}
.big{font-size:clamp(44px,7vw,68px);font-weight:800;line-height:1;color:#7dd3fc}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(125,211,252,.22);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:28px;display:block;overflow-wrap:anywhere}.kpi span{color:#a8d4ec;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.sat{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:center;width:100%;text-align:left;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.05);margin-top:10px;border:1px solid transparent;border-left:6px solid #7dd3fc;color:#eaf7ff;cursor:pointer;font:inherit}
.sat.sel{border-color:#7dd3fc;background:rgba(125,211,252,.14)}
.sat.LEO{border-left-color:#7dd3fc}.sat.MEO{border-left-color:#a78bfa}.sat.GEO{border-left-color:#fbbf24}.sat.HEO{border-left-color:#fb7185}
.tag{font-size:12px;font-weight:800;letter-spacing:.06em;padding:4px 10px;border-radius:999px;background:rgba(125,211,252,.18);color:#bae6fd}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(125,211,252,.35);background:#020a14;color:#eaf7ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#7dd3fc,#38bdf8);color:#03202f;cursor:pointer;margin-top:12px}
.note{color:#93c2de;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1400 · <span data-i18n="original"></span></strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="console"></h2>
<svg class="rings" id="rings" viewBox="0 0 480 480" role="img" aria-label="Orbital rings"></svg>
<p class="note" data-i18n="ringhint"></p></section>
<section class="card"><h2 id="selname">–</h2>
<div class="big" id="selperiod">–</div>
<p><span class="tag" id="selregime">–</span> <span id="selmeta"></span></p>
<div class="kpis">
<div class="kpi"><span data-i18n="velocity"></span><b id="k-vel">–</b></div>
<div class="kpi"><span data-i18n="orbitsday"></span><b id="k-orbits">–</b></div>
<div class="kpi"><span data-i18n="footprint"></span><b id="k-foot">–</b></div>
<div class="kpi"><span data-i18n="eclipse"></span><b id="k-eclipse">–</b></div>
<div class="kpi"><span data-i18n="altitude"></span><b id="k-alt">–</b></div>
<div class="kpi"><span data-i18n="inclination"></span><b id="k-inc">–</b></div>
</div>
<p class="note" id="selexplain"></p>
<h2 data-i18n="catalog"></h2><div id="sats"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{original:"Observatório · Órbitas",title:"Observatory · Orbits",subtitle:"An orbital ring console that records and explains satellite orbits and passes: period, speed, regime, footprint and eclipse share — local, private and offline.",console:"Orbital ring console",ringhint:"Rings are spaced by log altitude (not to scale). Click a satellite in the catalog to focus its ring.",velocity:"Velocity km/s",orbitsday:"Orbits / day",footprint:"Horizon footprint km",eclipse:"Eclipse share",altitude:"Altitude km",inclination:"Inclination",catalog:"Satellite catalog",try:"Compute your orbit",tryhint:"Paste JSON like the example ({\"satellites\":[...]}) with altitude_km, inclination_deg and eccentricity, and compute locally.",analyze:"Compute orbits",limits:"Honest limits: simplified two-body Kepler estimates from altitude, inclination and eccentricity only. They do not replace official ephemerides or TLE data, and real passes depend on epoch, drag and maneuvers.",ok:"Orbits updated.",err:"Invalid JSON or satellite data.",perorbit:"per orbit"},
pt:{original:"Observatório · Órbitas",title:"Observatório · Órbitas",subtitle:"Console de anéis orbitais que registra e explica órbitas e passagens de satélites: período, velocidade, regime, pegada e fração de eclipse — local, privado e offline.",console:"Console de anéis orbitais",ringhint:"Anéis espaçados por altitude em escala log (fora de escala real). Clique num satélite do catálogo para focar o anel dele.",velocity:"Velocidade km/s",orbitsday:"Órbitas / dia",footprint:"Pegada no horizonte km",eclipse:"Fração de eclipse",altitude:"Altitude km",inclination:"Inclinação",catalog:"Catálogo de satélites",try:"Calcule sua órbita",tryhint:"Cole JSON como o exemplo ({\"satellites\":[...]}) com altitude_km, inclination_deg e eccentricity, e calcule localmente.",analyze:"Calcular órbitas",limits:"Limites honestos: estimativas simplificadas de Kepler de dois corpos, só a partir de altitude, inclinação e excentricidade. Não substituem efemérides nem TLE oficiais, e passagens reais dependem de época, arrasto e manobras.",ok:"Órbitas atualizadas.",err:"JSON ou dados de satélite inválidos.",perorbit:"por órbita"},
es:{original:"Observatório · Órbitas",title:"Observatorio · Órbitas",subtitle:"Consola de anillos orbitales que registra y explica órbitas y pasadas de satélites: periodo, velocidad, régimen, huella y fracción de eclipse — local, privada y sin conexión.",console:"Consola de anillos orbitales",ringhint:"Anillos espaciados por altitud en escala log (fuera de escala real). Haz clic en un satélite del catálogo para enfocar su anillo.",velocity:"Velocidad km/s",orbitsday:"Órbitas / día",footprint:"Huella en el horizonte km",eclipse:"Fracción de eclipse",altitude:"Altitud km",inclination:"Inclinación",catalog:"Catálogo de satélites",try:"Calcula tu órbita",tryhint:"Pega JSON como el ejemplo ({\"satellites\":[...]}) con altitude_km, inclination_deg y eccentricity, y calcula localmente.",analyze:"Calcular órbitas",limits:"Límites honestos: estimaciones simplificadas de Kepler de dos cuerpos, solo desde altitud, inclinación y excentricidad. No sustituyen efemérides ni TLE oficiales, y las pasadas reales dependen de época, arrastre y maniobras.",ok:"Órbitas actualizadas.",err:"JSON o datos de satélite no válidos.",perorbit:"por órbita"}};
let lang=localStorage.getItem("ara1400-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, sel=0;
const COLORS={LEO:"#7dd3fc",MEO:"#a78bfa",GEO:"#fbbf24",HEO:"#fb7185"};
function radius(alt){return 52+ (Math.log10(alt)-Math.log10(300))/(Math.log10(40000)-Math.log10(300))*168;}
function rings(){const svg=document.getElementById("rings");let h="";
 for(let i=0;i<28;i++){const a=i*2.39996,r=225-(i%5)*9;h+='<circle cx="'+(240+r*Math.cos(a)).toFixed(1)+'" cy="'+(240+r*Math.sin(a)).toFixed(1)+'" r="1.6" fill="#bae6fd" opacity="0.5"/>';}
 data.reports.forEach((r,i)=>{const rad=radius(r.altitude_km),c=COLORS[r.regime],on=i===sel;
  h+='<ellipse cx="240" cy="240" rx="'+rad.toFixed(1)+'" ry="'+(rad*0.82).toFixed(1)+'" fill="none" stroke="'+c+'" stroke-width="'+(on?3.4:1.4)+'" opacity="'+(on?1:0.45)+'" transform="rotate('+(-18+i*7)+' 240 240)"/>';
  const ang=i*1.13+0.6,x=240+rad*Math.cos(ang),y=240+rad*0.82*Math.sin(ang);
  h+='<circle cx="'+x.toFixed(1)+'" cy="'+y.toFixed(1)+'" r="'+(on?8:5)+'" fill="'+c+'" stroke="#eaf7ff" stroke-width="2"/>';
  if(on)h+='<text x="'+(x+12).toFixed(1)+'" y="'+(y-10).toFixed(1)+'" fill="#eaf7ff" font-size="15" font-weight="700" font-family="monospace">'+r.name+'</text>';});
 h+='<circle cx="240" cy="240" r="40" fill="#0b3a5c" stroke="#7dd3fc" stroke-width="2.5"/>';
 h+='<path d="M214 226 Q240 208 266 228 Q252 246 228 242 Q210 238 214 226" fill="#38bdf8" opacity="0.85"/>';
 h+='<text x="240" y="252" text-anchor="middle" fill="#eaf7ff" font-size="13" font-weight="700" font-family="monospace">EARTH</text>';
 svg.innerHTML=h;}
function render(){const t=I18N[lang],r=data.reports[sel];
 document.getElementById("selname").textContent=r.name+(r.purpose?" · "+r.purpose:"");
 document.getElementById("selperiod").textContent=r.period_human;
 document.getElementById("selregime").textContent=r.regime;
 document.getElementById("selmeta").textContent=t.perorbit;
 document.getElementById("k-vel").textContent=r.velocity_km_s.toFixed(3);
 document.getElementById("k-orbits").textContent=r.orbits_per_day.toFixed(2);
 document.getElementById("k-foot").textContent=Math.round(r.footprint_km).toLocaleString(lang);
 document.getElementById("k-eclipse").textContent="~"+Math.round(r.eclipse_fraction*100)+"%";
 document.getElementById("k-alt").textContent=Math.round(r.altitude_km).toLocaleString(lang);
 document.getElementById("k-inc").textContent=r.inclination_deg.toFixed(1)+"°";
 document.getElementById("selexplain").textContent=lang==="pt"?r.explanation_pt:lang==="es"?r.explanation_es:r.explanation_en;
 document.getElementById("sats").innerHTML=data.reports.map((s,i)=>'<button class="sat '+s.regime+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+s.name+'</strong><span>'+s.period_human+' · '+s.velocity_km_s.toFixed(2)+' km/s</span><span class="tag">'+s.regime+'</span></button>').join("");
 document.querySelectorAll(".sat").forEach(b=>b.onclick=()=>{sel=+b.dataset.i;render();});
 rings();}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1400-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/orbita",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({satellites:[{name:"My CubeSat",altitude_km:510,inclination_deg:97.4,eccentricity:0.001,purpose:"earth observation"}]},null,2);
apply();
</script></body></html>`
