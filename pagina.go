package main

import (
	"fmt"
	"html"
)

// Página única: azul profundo, vidro fosco, neon azul pontual,
// relógios analógicos (um por amigo/cidade), pílulas de navegação,
// números grandes, cartões arredondados. Sem CDN, sem rede externa.
func paginaHTML() string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 222 — Amizades à Distância</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;
background:radial-gradient(1100px 600px at 85%% -10%%,#123a8f 0,transparent 60%%),
radial-gradient(900px 700px at -10%% 110%%,#0a2a6b 0,transparent 55%%),#030b24;color:#eaf2ff;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:28px 20px 60px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:end;justify-content:space-between}
h1{font-size:42px;margin:0;letter-spacing:-.5px}h1 span{color:#38bdf8;text-shadow:0 0 24px rgba(56,189,248,.65)}
.sub{color:#9db9e8;margin:6px 0 0;font-size:16px}
nav{display:flex;gap:8px;flex-wrap:wrap}
nav a{color:#cfe4ff;text-decoration:none;padding:9px 18px;border-radius:999px;
background:rgba(56,189,248,.10);border:1px solid rgba(125,211,252,.35);backdrop-filter:blur(8px)}
nav a:hover{background:rgba(56,189,248,.25)}
.grade{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;margin:24px 0}
.cartao{background:linear-gradient(160deg,rgba(37,99,235,.20),rgba(8,25,64,.55));
border:1px solid rgba(125,211,252,.28);border-radius:22px;padding:18px;
box-shadow:0 18px 40px rgba(0,0,0,.35);backdrop-filter:blur(10px)}
.num{font-size:52px;font-weight:800;line-height:1;color:#7dd3fc}
.rotulo{color:#9db9e8;font-size:13px;text-transform:uppercase;letter-spacing:.12em;margin-top:8px}
h2{font-size:24px;margin:34px 0 14px}
.relogios{display:grid;grid-template-columns:repeat(auto-fill,minmax(250px,1fr));gap:14px}
.relogio{text-align:center}
.relogio .nome{font-size:20px;font-weight:700}
.cidade{color:#9db9e8}
.hora{font-size:34px;font-weight:800;color:#7dd3fc}
.pilula{display:inline-block;padding:4px 12px;border-radius:999px;font-size:12px;font-weight:700}
.emdia{background:rgba(52,211,153,.18);color:#6ee7b7;border:1px solid #34d399}
.vence{background:rgba(167,139,250,.18);color:#c4b5fd;border:1px solid #a78bfa}
.atrasado{background:rgba(245,158,11,.18);color:#fcd34d;border:1px solid #f59e0b}
.muito{background:rgba(251,113,133,.18);color:#fda4af;border:1px solid #fb7185}
.linha{display:flex;justify-content:space-between;gap:14px;flex-wrap:wrap;padding:12px 4px;
border-bottom:1px solid rgba(125,211,252,.16)}
.linha small{color:#9db9e8;display:block;margin-top:3px}
textarea{width:100%%;min-height:220px;background:rgba(3,11,36,.7);color:#dbeafe;
border:1px solid rgba(125,211,252,.35);border-radius:16px;padding:14px;font-family:ui-monospace,monospace}
button{background:#0284c7;color:#fff;border:0;border-radius:999px;padding:12px 26px;
font-size:16px;font-weight:700;cursor:pointer;box-shadow:0 0 22px rgba(56,189,248,.45)}
button:hover{background:#0ea5e9}
#erro{color:#fda4af;min-height:20px}
footer{color:#7ea6e0;margin-top:36px;font-size:13px}
</style></head><body><div class="wrap">
<header><div><h1>ARA <span>222</span> — Amizades à Distância</h1>
<p class="sub">Um relógio para cada amigo longe: cadência, rituais e a janela certa para ligar. Só nesta máquina (127.0.0.1:2220).</p></div>
<nav><a href="#relogios">Relógios</a><a href="#rituais">Rituais</a><a href="#janela">Janela de ligação</a><a href="#placar">Placar</a><a href="#analisar">Analisar os meus</a></nav></header>

<section id="placar" class="grade"></section>
<h2 id="relogios">Relógios de quem mora longe</h2>
<section class="relogios" id="grade-relogios"></section>
<h2 id="rituais">Rituais de contato</h2>
<section class="cartao" id="lista-rituais"></section>
<h2 id="janela">Janela boa para ligar (9h–21h dos dois lados)</h2>
<section class="cartao" id="lista-janelas"></section>

<h2 id="analisar">Analisar os meus vínculos</h2>
<p class="sub">Edite o JSON (referência no seu relógio, seu fuso e os amigos) e analise aqui mesmo — nada sai da máquina, telefones e e-mails só voltam mascarados.</p>
<textarea id="entrada">%s</textarea>
<p><button id="botao">Analisar vínculos</button> <span id="erro"></span></p>
<footer>ARA 222 · Go só com biblioteca padrão · sem nuvem, sem conta, sem telemetria · janela social 9h–21h locais para ambos os lados.</footer>
</div>
<script>
function esc(s){return String(s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];});}
function classeStatus(s){return s==='em dia'?'emdia':s==='vence hoje'?'vence':s==='muito atrasado'?'muito':'atrasado';}
function relogioSVG(hora){
  var p=hora.split(':'),h=+p[0],m=+p[1];
  var ah=((h%%12)+m/60)*30, am=m*6, ticks='';
  for(var i=0;i<12;i++){var a=i*30*Math.PI/180;
    ticks+='<line x1="'+(60+48*Math.sin(a))+'" y1="'+(60-48*Math.cos(a))+'" x2="'+(60+54*Math.sin(a))+'" y2="'+(60-54*Math.cos(a))+'" stroke="#7dd3fc" stroke-width="2"/>';}
  return '<svg width="120" height="120" viewBox="0 0 120 120" role="img" aria-label="Relógio marcando '+hora+'">'
   +'<circle cx="60" cy="60" r="57" fill="rgba(3,11,36,.65)" stroke="#38bdf8" stroke-width="2"/>'+ticks
   +'<line x1="60" y1="60" x2="60" y2="30" stroke="#eaf2ff" stroke-width="5" stroke-linecap="round" transform="rotate('+ah+' 60 60)"/>'
   +'<line x1="60" y1="60" x2="60" y2="18" stroke="#38bdf8" stroke-width="3" stroke-linecap="round" transform="rotate('+am+' 60 60)"/>'
   +'<circle cx="60" cy="60" r="5" fill="#38bdf8"/></svg>';
}
function renderizar(d){
  var p=d.placar;
  document.getElementById('placar').innerHTML=
    [['Pontuação média',p.pontuacao_media+'/100'],['Vínculos',p.total_vinculos],
     ['Em dia',p.em_dia],['Vencendo hoje',p.vencendo_hoje],
     ['Atrasados',p.atrasados+p.muito_atrasados],['Média sem contato',p.media_dias_sem_contato+' dias']]
    .map(function(x){return '<div class="cartao"><div class="num">'+esc(x[1])+'</div><div class="rotulo">'+esc(x[0])+'</div></div>';}).join('');
  document.getElementById('grade-relogios').innerHTML=d.amigos.map(function(m){
    return '<div class="cartao relogio">'+relogioSVG(m.hora_la)
     +'<div class="nome">'+esc(m.nome)+'</div><div class="cidade">'+esc(m.cidade)+' · '+esc(m.fuso)+'</div>'
     +'<div class="hora">'+esc(m.hora_la)+'</div><div class="cidade">'+esc(m.dia_la)+'</div>'
     +'<p><span class="pilula '+classeStatus(m.status)+'">'+esc(m.status)+' · '+m.pontuacao+'/100</span></p>'
     +'<div class="cidade">'+m.dias_desde_ultimo_contato+' dias sem contato · cadência de '+m.cadencia_dias+' dias</div></div>';
  }).join('');
  document.getElementById('lista-rituais').innerHTML=d.amigos.map(function(m){
    return '<div class="linha"><div><strong>'+esc(m.ritual)+'</strong> com '+esc(m.nome)
     +'<small>'+esc(m.proximo_ritual_info)+(m.contato_mascarado?' · contato '+esc(m.contato_mascarado):'')+'</small></div>'
     +'<span class="pilula '+classeStatus(m.status)+'">'+esc(m.proximo_ritual_sugerido)+'</span></div>';
  }).join('');
  document.getElementById('lista-janelas').innerHTML=d.amigos.map(function(m){
    return '<div class="linha"><div><strong>'+esc(m.nome)+'</strong> · '+esc(m.cidade)
     +'<small>'+esc(m.janela_resumo)+'</small></div>'
     +'<span class="pilula '+(m.bom_para_ligar_agora?'emdia':'atrasado')+'">'
     +(m.bom_para_ligar_agora?'boa hora agora':'agora não')+'</span></div>';
  }).join('');
}
fetch('/api/demo').then(function(r){return r.json();}).then(renderizar);
document.getElementById('botao').addEventListener('click',function(){
  var erro=document.getElementById('erro');erro.textContent='';
  fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:document.getElementById('entrada').value})
   .then(function(r){return r.json().then(function(j){if(!r.ok)throw new Error(j.erro||'erro');return j;});})
   .then(renderizar).catch(function(e){erro.textContent=e.message;});
});
</script></body></html>`, html.EscapeString(string(exemploJSON)))
}
