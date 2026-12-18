package main

const paginaHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1684 · Relativity Notebook</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#22d3ee33,transparent),#070b16;color:#eef2ff}
.wrap{max-width:1080px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-block;padding:6px 14px;border:1px solid #22d3ee88;border-radius:999px;color:#22d3ee;font-weight:700;letter-spacing:.08em}
.langs button{background:#ffffff14;color:#eef2ff;border:1px solid #ffffff2a;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#22d3ee;color:#0b1020;border-color:#22d3ee}
h1{font-size:clamp(30px,5vw,52px);margin:14px 0 6px;line-height:1.05}.sub{color:#aeb9d4;max-width:720px;font-size:17px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(290px,1fr));gap:18px;margin-top:22px}
.card{background:linear-gradient(160deg,#ffffff14,#ffffff07);border:1px solid #ffffff1f;border-radius:24px;padding:22px;backdrop-filter:blur(8px);box-shadow:0 18px 40px #0008}
.hero svg{width:100%;height:auto;display:block}.big{font-size:clamp(38px,6vw,62px);font-weight:800;color:#22d3ee;word-break:break-word}
.field{display:block;margin:14px 0}.field span{display:block;color:#c6d0ea;margin-bottom:6px;font-weight:600}
input{width:100%;padding:13px 15px;border-radius:14px;border:1px solid #ffffff2a;background:#0b1226;color:#fff;font-size:17px}
.btn{background:#22d3ee;color:#0b1020;border:0;border-radius:999px;padding:13px 24px;font-weight:800;cursor:pointer;font-size:16px;margin:8px 8px 0 0}
.btn.ghost{background:#ffffff14;color:#eef2ff;border:1px solid #ffffff2a}
.bar-row{display:grid;grid-template-columns:minmax(90px,1fr) 2fr auto;gap:10px;align-items:center;margin:12px 0;font-size:14px}
.bar{height:14px;background:#ffffff14;border-radius:999px;overflow:hidden}.bar i{display:block;height:100%;width:0;background:linear-gradient(90deg,#22d3ee,#ffffffcc);border-radius:999px;transition:width .4s}
.note{color:#aeb9d4;line-height:1.55}footer{color:#7f8cab;padding:22px 4px;font-size:14px}
@media(max-width:560px){.bar-row{grid-template-columns:1fr auto}.bar{grid-column:1/-1;order:3}}
</style></head><body><div class="wrap">
<header><span class="pill">ARA 1684 · Go</span><nav class="langs">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card hero"><svg viewBox="0 0 300 190" role="img"><rect x="55" y="25" width="190" height="12" rx="6" fill="#22d3ee"/><rect x="55" y="155" width="190" height="12" rx="6" fill="#22d3ee"/><path d="M80 145 L150 40 L220 145" fill="none" stroke="#fff" stroke-width="4" stroke-dasharray="8 7"/><circle cx="150" cy="40" r="8" fill="#fff"/><circle cx="80" cy="145" r="8" fill="#22d3ee"/><circle cx="220" cy="145" r="8" fill="#22d3ee"/></svg>
<p class="note" data-i18n="note"></p><p class="note" data-i18n="disclaimer"></p></section>
<section class="card"><label class="field"><span data-i18n="in0"></span><input id="in0" type="number" step="any" value="0.8"></label><label class="field"><span data-i18n="in1"></span><input id="in1" type="number" step="any" value="10"></label><label class="field"><span data-i18n="in2"></span><input id="in2" type="number" step="any" value="20"></label>
<button class="btn" id="calc" data-i18n="calculate"></button><button class="btn ghost" id="demoBtn" data-i18n="demo"></button>
<p class="note" data-i18n="resultLabel"></p><div class="big" id="result">–</div>
<h3 data-i18n="breakdown"></h3><div class="bar-row"><span data-i18n="part0"></span><div class="bar"><i id="bar0"></i></div><b id="val0">–</b></div><div class="bar-row"><span data-i18n="part1"></span><div class="bar"><i id="bar1"></i></div><b id="val1">–</b></div><div class="bar-row"><span data-i18n="part2"></span><div class="bar"><i id="bar2"></i></div><b id="val2">–</b></div></section>
</div><footer><span data-i18n="privacy"></span> · ara1684 · 127.0.0.1:16840</footer></div>
<script>
const I18N={"en": {"title": "Relativity Notebook", "subtitle": "Special relativity notebook: Lorentz factor, time dilation and length contraction for a traveler moving at a fraction of light speed.", "note": "γ = 1/√(1−β²); dilated time = γ·τ; contracted length = L/γ.", "disclaimer": "Local and private: your data never leaves this machine.", "resultLabel": "Lorentz factor γ (γ)", "calculate": "Calculate", "result": "Result", "breakdown": "Breakdown", "demo": "Load demo", "privacy": "Local only · 127.0.0.1 · no account · no telemetry", "how": "How it works", "share": "Share of total", "in0": "Speed (fraction of c)", "in1": "Proper time (years)", "in2": "Distance at rest (light-years)", "part0": "γ", "part1": "Dilated time (y)", "part2": "Contracted (ly)"}, "pt": {"title": "Caderno de Relatividade", "subtitle": "Caderno de relatividade restrita: fator de Lorentz, dilatação do tempo e contração do comprimento para um viajante a uma fração da velocidade da luz.", "note": "γ = 1/√(1−β²); tempo dilatado = γ·τ; comprimento contraído = L/γ.", "disclaimer": "Local e privado: seus dados nunca saem desta máquina.", "resultLabel": "Fator de Lorentz γ (γ)", "calculate": "Calcular", "result": "Resultado", "breakdown": "Detalhamento", "demo": "Carregar demo", "privacy": "Somente local · 127.0.0.1 · sem conta · sem telemetria", "how": "Como funciona", "share": "Parte do total", "in0": "Velocidade (fraction of c)", "in1": "Tempo próprio (years)", "in2": "Distância em repouso (light-years)", "part0": "γ", "part1": "Tempo dilatado (anos)", "part2": "Contraído (anos-luz)"}, "es": {"title": "Cuaderno de Relatividad", "subtitle": "Cuaderno de relatividad especial: factor de Lorentz, dilatación del tiempo y contracción de longitud para un viajero a una fracción de la velocidad de la luz.", "note": "γ = 1/√(1−β²); tiempo dilatado = γ·τ; longitud contraída = L/γ.", "disclaimer": "Local y privado: tus datos nunca salen de esta máquina.", "resultLabel": "Factor de Lorentz γ (γ)", "calculate": "Calcular", "result": "Resultado", "breakdown": "Desglose", "demo": "Cargar demo", "privacy": "Solo local · 127.0.0.1 · sin cuenta · sin telemetría", "how": "Cómo funciona", "share": "Parte del total", "in0": "Velocidad (fraction of c)", "in1": "Tiempo propio (years)", "in2": "Distancia en reposo (light-years)", "part0": "γ", "part1": "Tiempo dilatado (años)", "part2": "Contraído (años luz)"}};let lang=localStorage.getItem("ara1684-lang")||"en";if(!I18N[lang])lang="en";
function fmt(v){return Math.abs(v)>=1000||(Math.abs(v)<0.01&&v!==0)?v.toExponential(3):v.toFixed(2)}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1684-lang",lang);apply();});
async function calc(){const body={x:+document.getElementById("in0").value,y:+document.getElementById("in1").value,z:+document.getElementById("in2").value};
const r=await fetch("/api/calc",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});const d=await r.json();
document.getElementById("result").textContent=fmt(d.value);
const mx=Math.max(...d.parts.map(Math.abs),1e-9);
d.parts.forEach((p,i)=>{document.getElementById("bar"+i).style.width=(Math.abs(p)/mx*100)+"%";document.getElementById("val"+i).textContent=fmt(p);});}
document.getElementById("calc").onclick=calc;
document.getElementById("demoBtn").onclick=async()=>{const d=await (await fetch("/api/demo")).json();
["x","y","z"].forEach((k,i)=>document.getElementById("in"+i).value=d.inputs[k]);calc();};
apply();calc();
</script></body></html>`
