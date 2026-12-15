package main

// UI-objeto: placa de madeira de fazenda — tábuas horizontais com veios e
// pregos, letreiro entalhado pendurado por correntes, mapa de trilha
// pintado à mão com paradas clicáveis e plaquinhas de roteiro pregadas.
// Sem CDN, sem fonte externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 585 — Turismo Rural · placa da fazenda</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;
background:linear-gradient(#a8c6d8 0 180px,#7d9b57 180px 100%);color:#4a3419;
min-height:100vh;padding:22px 12px 44px}
.postes{max-width:940px;margin:0 auto;position:relative}
.postes:before,.postes:after{content:"";position:absolute;top:60px;bottom:-30px;
width:26px;background:repeating-linear-gradient(90deg,#6e4f2a 0 5px,#5d4222 5px 10px);
border-radius:4px;z-index:0}
.postes:before{left:26px}.postes:after{right:26px}
.placa{position:relative;z-index:1;margin:0 8px;border:4px solid #4f3a1c;border-radius:8px;
background:repeating-linear-gradient(0deg,#9c7443 0 54px,#8a6536 54px 58px);
box-shadow:0 20px 40px rgba(40,30,10,.5);padding:20px 30px 26px}
.prego{position:absolute;width:11px;height:11px;border-radius:50%;
background:radial-gradient(circle at 35% 35%,#d8d8d8,#6e6e6e)}
.letreiro{text-align:center;background:#6e4f2a;border:3px solid #4f3a1c;border-radius:8px;
color:#f3ead2;padding:14px 10px 10px;position:relative;
box-shadow:inset 0 0 0 3px #8a6536}
.letreiro:before,.letreiro:after{content:"";position:absolute;top:-26px;width:4px;height:26px;
background:repeating-linear-gradient(0deg,#555 0 5px,transparent 5px 10px)}
.letreiro:before{left:70px}.letreiro:after{right:70px}
.letreiro h1{margin:0;font-size:34px;letter-spacing:3px;text-transform:uppercase;
text-shadow:2px 2px 0 #4f3a1c}
.letreiro p{margin:4px 0 2px;font-style:italic;color:#e2d3ac}
.mapa{margin-top:18px;background:#efe3c2;border:3px solid #4f3a1c;border-radius:6px;
padding:14px 18px;box-shadow:inset 0 0 40px rgba(138,101,54,.35)}
.mapa h2{margin:0 0 4px;font-variant:small-caps;letter-spacing:2px;font-size:18px}
.mapa svg{width:100%;height:auto;display:block}
.parada{cursor:pointer}.parada circle{fill:#b3402e;stroke:#f3ead2;stroke-width:3}
.parada text{font-family:Georgia,serif;font-size:15px;fill:#4a3419;font-weight:bold}
.parada.selecionada circle{fill:#2e6f5e}
#detalhe-parada{font-size:16px;margin:8px 2px 2px;min-height:24px}
.plaquinhas{display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));
gap:14px;margin-top:18px}
.plaquinha{background:#7d5a30;border:3px solid #4f3a1c;border-radius:6px;color:#f3ead2;
padding:12px 14px;position:relative;transform:rotate(-.6deg);
box-shadow:3px 4px 0 rgba(0,0,0,.3)}
.plaquinha:nth-child(even){transform:rotate(.7deg)}
.plaquinha:before{content:"";position:absolute;top:6px;left:50%;margin-left:-5px;
width:10px;height:10px;border-radius:50%;background:radial-gradient(circle at 35% 35%,#d8d8d8,#6e6e6e)}
.plaquinha h3{margin:10px 0 6px;font-size:17px;text-align:center}
.plaquinha p{margin:3px 0;font-size:14.5px;text-align:center}
.carimbo-lotado{display:inline-block;border:3px double #ff9d8a;color:#ffb4a2;
padding:2px 10px;transform:rotate(-5deg);border-radius:4px;font-weight:bold;letter-spacing:2px}
.alta{color:#ffe08a;font-weight:bold}
.quadro{margin-top:18px;background:#f7efda;border:3px solid #4f3a1c;border-radius:6px;
padding:16px 22px}
.quadro h2{margin:0 0 10px;font-variant:small-caps;letter-spacing:2px;font-size:18px}
table{width:100%;border-collapse:collapse;font-size:15.5px}
td,th{padding:7px 8px;border-bottom:1px dashed #b8a97f;text-align:left}
.barra{height:12px;background:#e7ddc4;border-radius:6px;overflow:hidden;min-width:130px}
.barra i{display:block;height:100%;background:#5b7d2a}
form{display:flex;gap:10px;flex-wrap:wrap;align-items:end;margin-top:12px}
label{font-size:13px;display:flex;flex-direction:column;gap:4px}
input{font-family:inherit;font-size:16px;padding:7px 9px;border:1px solid #b8a97f;
border-radius:6px;background:#fffdf4;width:130px}
button{font-family:inherit;background:#5b7d2a;color:#f7efda;border:0;padding:10px 18px;
border-radius:6px;cursor:pointer;font-size:15px}
#resultado{font-size:17px;font-weight:bold}
.ressalva{margin-top:16px;border:2px dashed #8a6536;background:rgba(247,239,218,.85);
padding:12px 16px;border-radius:8px}
.rodape{text-align:center;color:#f3ead2;margin-top:44px;font-size:13px;font-style:italic;
text-shadow:1px 1px 2px rgba(0,0,0,.5)}
@media(max-width:640px){.placa{padding:16px 16px 22px}.letreiro h1{font-size:25px}}
</style></head><body>
<div class="postes"><div class="placa">
<span class="prego" style="top:10px;left:10px"></span><span class="prego" style="top:10px;right:10px"></span>
<span class="prego" style="bottom:10px;left:10px"></span><span class="prego" style="bottom:10px;right:10px"></span>
<header class="letreiro">
<h1 id="fazenda">Fazenda</h1>
<p>ARA 585 — Turismo Rural · roteiros no campo, hospedagem e experiências locais · dados fictícios de exemplo</p>
<p id="placar">…</p>
</header>

<section class="mapa">
<h2>Mapa da trilha pintado na placa — toque numa parada</h2>
<svg viewBox="0 0 860 240" role="img" aria-label="Mapa de trilha da fazenda">
<path d="M40 200 C 180 90, 300 210, 430 120 S 700 40, 820 90" fill="none"
 stroke="#8a6536" stroke-width="5" stroke-dasharray="12 9" stroke-linecap="round"/>
<path d="M40 215 q30 -26 60 0 q30 -26 60 0" fill="none" stroke="#5b7d2a" stroke-width="4"/>
<circle cx="790" cy="46" r="26" fill="#e8b93e" stroke="#c9971f" stroke-width="3"/>
<path d="M120 60 l18 -34 l18 34 Z M150 66 l15 -28 l15 28 Z" fill="#5b7d2a"/>
<path d="M640 190 l18 -34 l18 34 Z M672 196 l15 -28 l15 28 Z" fill="#5b7d2a"/>
<g id="paradas"></g>
</svg>
<p id="detalhe-parada">As paradas são os roteiros da fazenda, na ordem da placa.</p>
</section>

<div class="plaquinhas" id="plaquinhas"></div>

<section class="quadro">
<h2>Hospedagem simples — noites do mês</h2>
<table><thead><tr><th>onde dormir</th><th>noites</th><th>ocupação</th><th></th><th>receita</th></tr></thead>
<tbody id="corpo-hospedagem"></tbody></table>
<p id="proxima"></p>
<h2 style="margin-top:18px">Estimar uma estadia</h2>
<form id="form-estimativa">
<label>Preço da noite (R$)<input id="preco" type="number" step="0.01" value="280" required></label>
<label>Noites<input id="noites" type="number" step="1" value="3" required></label>
<label>Hóspedes<input id="hospedes" type="number" step="1" value="4" required></label>
<label>Taxa de limpeza (R$)<input id="limpeza" type="number" step="0.01" value="60" required></label>
<button type="submit">Estimar</button>
<span id="resultado" aria-live="polite"></span>
</form>
<div class="ressalva"><strong>Ressalva:</strong> <span id="ressalva"></span></div>
</section>
</div></div>
<p class="rodape">placa gerada localmente pelo ARA 585 · 127.0.0.1:5850 · nenhum dado sai da fazenda</p>
<script>
function brl(v){return 'R$ '+v.toFixed(2).replace('.',',').replace(/\B(?=(\d{3})+(?!\d))/g,'.')}
function pct(v){return v.toFixed(1).replace('.',',')+'%'}
var pontos=[[70,192],[320,168],[520,104],[790,88]];
fetch('/api/demo').then(function(r){return r.json()}).then(function(d){
  var r=d.resumo;
  document.getElementById('fazenda').textContent=r.fazenda.replace(' (exemplo)','');
  document.getElementById('placar').textContent='roteiros '+pct(r.ocupacaoRoteiros)+' ocupados ('+
    r.reservadasTotal+'/'+r.vagasTotal+' vagas) · hospedagem '+pct(r.ocupacaoHospedagem)+
    ' · referência '+r.referencia;
  document.getElementById('paradas').innerHTML=r.roteiros.map(function(rot,i){
    var p=pontos[i%pontos.length];
    return '<g class="parada" data-i="'+i+'"><circle cx="'+p[0]+'" cy="'+p[1]+'" r="13"></circle>'+
      '<text x="'+(p[0]+18)+'" y="'+(p[1]+5)+'">'+rot.nome+'</text></g>';
  }).join('');
  document.querySelectorAll('.parada').forEach(function(g){
    g.addEventListener('click',function(){
      document.querySelectorAll('.parada').forEach(function(x){x.classList.toggle('selecionada',x===g)});
      var rot=r.roteiros[+g.dataset.i];
      document.getElementById('detalhe-parada').textContent=rot.nome+': '+rot.reservadas+'/'+rot.vagas+
        ' vagas ('+pct(rot.ocupacao)+'), restam '+rot.vagasRestantes+' · '+brl(rot.preco)+
        ' por pessoa · '+String(rot.duracaoH).replace('.',',')+' h'+(rot.lotado?' · LOTADO':'')+
        (rot.emAltaNoMes?' · em alta neste mês':'');
    });
  });
  document.getElementById('plaquinhas').innerHTML=r.roteiros.map(function(rot){
    return '<div class="plaquinha"><h3>'+rot.nome+'</h3>'+
      '<p>'+rot.reservadas+'/'+rot.vagas+' vagas · '+pct(rot.ocupacao)+'</p>'+
      '<p>'+brl(rot.preco)+' por pessoa · '+String(rot.duracaoH).replace('.',',')+' h</p>'+
      '<p>receita '+brl(rot.receita)+' de '+brl(rot.receitaPotencial)+'</p>'+
      (rot.lotado?'<p><span class="carimbo-lotado">LOTADO</span></p>':'<p>restam '+rot.vagasRestantes+' vagas</p>')+
      (rot.emAltaNoMes?'<p class="alta">★ em alta neste mês</p>':'')+'</div>';
  }).join('');
  document.getElementById('corpo-hospedagem').innerHTML=r.hospedagem.map(function(h){
    return '<tr><td>'+h.nome+'<br><small>'+h.tipo+' para '+h.capacidade+' · '+brl(h.precoNoite)+'/noite</small></td>'+
      '<td>'+h.noitesOcupadas+'/'+h.noitesDisponiveis+'</td><td>'+pct(h.ocupacao)+'</td>'+
      '<td><div class="barra"><i style="width:'+h.ocupacao+'%"></i></div></td><td>'+brl(h.receita)+'</td></tr>';
  }).join('');
  if(r.proximaReserva){var p=r.proximaReserva;
    document.getElementById('proxima').textContent='Próxima reserva: '+p.experiencia+' em '+p.data+
      ' ('+p.pessoas+' pessoas), daqui a '+p.diasAte+' dias · '+r.reservasFuturas+
      ' reservas futuras ('+r.pessoasFuturas+' pessoas).';}
  document.getElementById('ressalva').textContent=r.ressalva;
});
document.getElementById('form-estimativa').addEventListener('submit',function(ev){
  ev.preventDefault();
  fetch('/api/estimativa',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
    precoNoite:parseFloat(document.getElementById('preco').value),
    noites:parseInt(document.getElementById('noites').value,10),
    hospedes:parseInt(document.getElementById('hospedes').value,10),
    taxaLimpeza:parseFloat(document.getElementById('limpeza').value)})})
  .then(function(r){return r.json()}).then(function(d){
    document.getElementById('resultado').textContent=d.erro?d.erro:
      ('Total '+brl(d.total)+' · '+brl(d.porPessoa)+' por pessoa');
  });
});
</script></body></html>
`
