package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1928 — Chocolate Tasting Notebook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#22d3ee33,transparent),radial-gradient(820px 520px at 112% 112%,#f59e0b2b,transparent),#080a10;color:#f2f5f9}
.wrap{max-width:1160px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{font-weight:800;letter-spacing:.14em;color:#22d3ee}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#f59e0b);color:#0a0e16}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:780px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0;margin-top:18px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere;color:#22d3ee}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.hero-title{font-size:13px;text-transform:uppercase;letter-spacing:.12em;color:#a9bccd;margin-bottom:12px}
.verdict{font-size:clamp(20px,3vw,28px);font-weight:800;line-height:1.3}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #22d3ee}
.row small{color:#a9bccd;display:block}
textarea{width:100%;min-height:170px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#f59e0b);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.hero{display:flex;flex-wrap:wrap;gap:12px;justify-content:center;align-items:stretch;min-height:190px}
.unit{position:relative;flex:1 1 100px;max-width:170px;min-height:180px;border-radius:50% 50% 46% 46%/62% 62% 38% 38%;overflow:hidden;background:linear-gradient(180deg,rgba(245,158,11,.20),rgba(120,53,15,.35));border:2px solid rgba(245,158,11,.45)}
.unit .fill{position:absolute;left:12%;right:12%;bottom:8%;border-radius:50% 50% 46% 46%/62% 62% 38% 38%;background:linear-gradient(180deg,#22d3ee,#0369a1);opacity:.85}
.unit span{position:absolute;left:0;right:0;top:14px;text-align:center;font-weight:800;color:#e0f7ff;text-shadow:0 1px 3px rgba(0,0,0,.6)}
@media(max-width:640px){.wrap{padding:14px}.card{padding:16px}}
</style></head><body><div class="wrap">
<header><div class="brand">ARA 1928</div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><div class="hero-title" data-i18n="hero"></div><div id="hero" class="hero"></div>
<div class="kpis"><div class="kpi"><b id="k1v">–</b><span data-i18n="k1"></span></div><div class="kpi"><b id="k2v">–</b><span data-i18n="k2"></span></div><div class="kpi"><b id="k3v">–</b><span data-i18n="k3"></span></div></div>
<p class="verdict" id="verdict"></p></section>
<section class="card"><div class="hero-title" data-i18n="items"></div><div id="rows"></div></section>
<section class="card"><div class="hero-title" data-i18n="try"></div><p class="sub" data-i18n="tryhint"></p>
<textarea id="input" spellcheck="false">{
 "entries": [
  {
   "origin": "Ecuador Nacional",
   "cacao": 70,
   "aroma": 9,
   "acidity": 6,
   "bitterness": 5,
   "astringency": 3,
   "finish": 9
  },
  {
   "origin": "Madagascar Sambirano",
   "cacao": 72,
   "aroma": 8,
   "acidity": 9,
   "bitterness": 4,
   "astringency": 2,
   "finish": 8
  },
  {
   "origin": "Ghana Forastero",
   "cacao": 75,
   "aroma": 7,
   "acidity": 3,
   "bitterness": 7,
   "astringency": 5,
   "finish": 7
  },
  {
   "origin": "Venezuela Chuao",
   "cacao": 68,
   "aroma": 10,
   "acidity": 5,
   "bitterness": 4,
   "astringency": 2,
   "finish": 10
  }
 ]
}</textarea>
<button class="btn" id="run" data-i18n="run"></button><p class="note" id="status"></p></section>
<p class="note" data-i18n="limits"></p>
</div><script>
const I18N={"en":{"title":"Chocolate Tasting Notebook","subtitle":"A tasting notebook for single-origin bars: aroma, acidity, bitterness, astringency and finish — ranked, profiled and paired, pod section by pod section.","hero":"Cacao pod sections · overall score","k1":"Top origin","k2":"Top score","k3":"Bars tasted","items":"Highlights","try":"Try it with your own JSON","tryhint":"Edit the example and run it locally. Nothing leaves this machine.","run":"Run analysis","ok":"Done — result updated below.","err":"Could not parse that JSON. Check commas and quotes.","result":"Result","score":"Score","limits":"Honest limits: scores are your own 0–10 tasting notes — palates, batches and storage vary, and origin character is a tendency, not a guarantee. Cacao percentage alone does not mean quality. Mind caffeine/theobromine and allergies if they matter to you; this notebook does not assess health effects.","v_floral":"Aromatic and floral bars lead your notebook — try a delicate tea pairing.","v_bright":"Bright acidity leads — fresh fruit or a citrus note will sing beside it.","v_deep":"Deep, bitter and long — coffee or roasted nuts are natural partners.","v_balanced":"Evenly balanced notebook — your next bar can go in any direction."},"pt":{"title":"Chocolate Tasting Notebook","subtitle":"Um caderno de degustação para barras de origem única: aroma, acidez, amargor, adstringência e final — ranqueado, perfilado e harmonizado, seção a seção da vagem.","hero":"Seções da vagem de cacau · pontuação geral","k1":"Origem destaque","k2":"Maior pontuação","k3":"Barras degustadas","items":"Destaques","try":"Teste com seu próprio JSON","tryhint":"Edite o exemplo e rode localmente. Nada sai desta máquina.","run":"Executar análise","ok":"Pronto — resultado atualizado abaixo.","err":"Não consegui ler esse JSON. Confira vírgulas e aspas.","result":"Resultado","score":"Pontuação","limits":"Limites honestos: as pontuações são suas notas de degustação de 0–10 — paladares, lotes e armazenamento variam, e o caráter da origem é tendência, não garantia. Percentual de cacau sozinho não significa qualidade. Atenção a cafeína/teobromina e alergias se isso importa para você; este caderno não avalia efeitos na saúde.","v_floral":"Barras aromáticas e florais lideram seu caderno — tente harmonizar com um chá delicado.","v_bright":"A acidez vibrante lidera — fruta fresca ou nota cítrica canta ao lado.","v_deep":"Profundo, amargo e longo — café ou castanhas tostadas são parceiros naturais.","v_balanced":"Caderno bem equilibrado — sua próxima barra pode ir em qualquer direção."},"es":{"title":"Chocolate Tasting Notebook","subtitle":"Un cuaderno de cata para barras de origen único: aroma, acidez, amargor, astringencia y final — clasificado, perfilado y maridado, sección a sección de la mazorca.","hero":"Secciones de la mazorca de cacao · puntuación general","k1":"Origen destacado","k2":"Mayor puntuación","k3":"Barras catadas","items":"Destacados","try":"Pruébalo con tu propio JSON","tryhint":"Edita el ejemplo y ejecútalo localmente. Nada sale de esta máquina.","run":"Ejecutar análisis","ok":"Listo — resultado actualizado abajo.","err":"No pude leer ese JSON. Revisa comas y comillas.","result":"Resultado","score":"Puntuación","limits":"Límites honestos: las puntuaciones son tus notas de cata de 0–10 — paladares, lotes y almacenamiento varían, y el carácter del origen es una tendencia, no una garantía. El porcentaje de cacao por sí solo no significa calidad. Atención a la cafeína/teobromina y alergias si te importan; este cuaderno no evalúa efectos en la salud.","v_floral":"Las barras aromáticas y florales lideran tu cuaderno — prueba maridar con un té delicado.","v_bright":"La acidez brillante lidera — fruta fresca o una nota cítrica cantará a su lado.","v_deep":"Profundo, amargo y largo — café o frutos secos tostados son socios naturales.","v_balanced":"Cuaderno equilibrado — tu próxima barra puede ir en cualquier dirección."}};
let lang=localStorage.getItem("ara1928-lang")||"en";if(!I18N[lang])lang="en";
let current=null;
function t(k){return I18N[lang][k]||k}
function render(d){current=d;document.getElementById("k1v").textContent=d.kpis[0];document.getElementById("k2v").textContent=d.kpis[1];document.getElementById("k3v").textContent=d.kpis[2];
document.getElementById("verdict").textContent=t("v_"+d.verdict);
const hero=document.getElementById("hero");hero.innerHTML="";
d.items.forEach(function(it,i){const u=document.createElement("div");u.className="unit";u.title=it.label;
const fill=document.createElement("div");fill.className="fill";fill.style.height=Math.max(4,Math.min(100,it.level))+"%";u.appendChild(fill);
const cap=document.createElement("span");cap.textContent=it.value;u.appendChild(cap);
if(it.x!==undefined&&it.x!==null){u.style.left=it.x+"%";u.style.top=it.y+"%"}
hero.appendChild(u)});
const rows=document.getElementById("rows");rows.innerHTML="";
d.items.forEach(function(it){const r=document.createElement("div");r.className="row";
const left=document.createElement("div");left.innerHTML="<b></b><small></small>";left.querySelector("b").textContent=it.label;left.querySelector("small").textContent=it.sub;
const right=document.createElement("b");right.textContent=it.value;r.appendChild(left);r.appendChild(right);rows.appendChild(r)})}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.getAttribute("data-i18n"))});
document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-lang")===lang)});
if(current)render(current)}
document.querySelectorAll("[data-lang]").forEach(function(b){b.addEventListener("click",function(){lang=b.getAttribute("data-lang");localStorage.setItem("ara1928-lang",lang);apply()})});
document.getElementById("run").addEventListener("click",function(){
let body;try{body=JSON.parse(document.getElementById("input").value)}catch(e){document.getElementById("status").textContent=t("err");return}
fetch("/api/tasting",{method:"POST",headers:{"content-type":"application/json"},body:JSON.stringify(body)})
.then(function(r){return r.json()}).then(function(d){if(d.error){document.getElementById("status").textContent=t("err");return}
render(d);document.getElementById("status").textContent=t("ok")})
.catch(function(){document.getElementById("status").textContent=t("err")})});
apply();
fetch("/api/demo").then(function(r){return r.json()}).then(render);
</script></body></html>
`
