import json
d=json.load(open('/home/pmv/programming/legnaris/evals/generation/suites/fifth_character_v1/dataset.json'))
cases=[[x['description'],x['vars']['concept'],x['metadata']['expected']] for x in d]+json.load(open('extra.json'))
logic=open('logic.js').read()
html='''<!doctype html><html lang="pt-BR"><meta charset="utf-8"><title>PROTÓTIPO LGN-577</title>
<style>body{font:15px/1.5 system-ui;max-width:1000px;margin:32px auto;padding:0 16px;color:#222}textarea{width:100%;font:inherit;padding:8px}button{font:inherit;padding:5px 12px;margin:2px;cursor:pointer}button.on{background:#3b4cca;color:#fff}table{border-collapse:collapse;width:100%;font-size:13px}td,th{border-bottom:1px solid #ddd;padding:4px 6px;text-align:left;vertical-align:top}.lido{color:#176b2c}.pista{color:#9a6200}.sorteado,.modelo{color:#8a2be2}.bad{background:#fde2e2}small{color:#666}</style>
<h1>PROTÓTIPO (descartável): do conceito ao recorte</h1>
<p>Pergunta: como o código lê classe, espécie, antecedente e nível de um conceito livre, e o que faz com o que não está escrito? Troque as regras e veja o efeito.</p>
<div id="opts"></div>
<h2>Experimente</h2><div id="tabs"></div><p id="note"></p>
<textarea id="c" rows="3"></textarea><button id="again">Gerar de novo (novo sorteio)</button><div id="out"></div>
<h2>Dataset do eval + casos pt-BR inventados</h2><p id="score"></p><label><input type="checkbox" id="only"> só erros</label><table id="t"></table>
<script>''' + logic + '</script><script>const CASES=' + json.dumps(cases,ensure_ascii=False).replace('<','\\u003c') + ''';
const O={hints:false,unknown:"draw",conflict:"first"};let seed=1;
const CHOICES={hints:["Pistas indiretas (samurai → Fighter)",[[false,"ignorar"],[true,"usar"]]],unknown:["Campo não encontrado",[["draw","código sorteia"],["model","modelo escolhe (enum)"]]],conflict:["Duas classes/espécies",[["first","primeira citada"],["last","última"],["dominant","perto de 'principal'"],["draw","sorteia entre elas"]]]};
const SC=[["Caso claro","Uma clériga anã de nível 4, devota da forja.","Tudo lido; só o antecedente falta."],["Multiclasse","A halfling who learned ranger craft but earns a living as a rogue, with the rogue as the dominant path.","Alterne a regra de duas classes."],["Fora do SRD","A samurai sworn to a provincial lord, trained with a katana and a bow.","Compare pistas ligadas e desligadas; clique em gerar de novo."],["Negação","Um draconato que não é um paladino, é um bruxo.","A classe negada deve ser ignorada."],["Falso positivo","Ana, sábia moradora de uma vila, busca o irmão mais novo.","Nome e adjetivo viram espécie e antecedente?"]];
const el=id=>document.getElementById(id),esc=s=>String(s).replace(/[&<>]/g,m=>({"&":"&amp;","<":"&lt;",">":"&gt;"}[m]));
const cell=f=>`<span class="${f.source}">${f.value??"(livre)"}</span> <small>${f.source}${f.why?" “"+esc(f.why)+"”":""}${f.among?" · "+(f.among.length>4?f.among.length+" opções":f.among.join("/")):""}</small>`;
const L={class:"Classe",species:"Espécie",background:"Antecedente",level:"Nível",subclass:"Subclasse"};
function render(){
 el("opts").innerHTML=Object.entries(CHOICES).map(([k,[label,v]])=>`<div><b>${label}:</b> ${v.map(([val,t])=>`<button class="${O[k]===val?"on":""}" data-k="${k}" data-v="${val}">${t}</button>`).join("")}</div>`).join("");
 const s=select(el("c").value,O,seed);
 el("out").innerHTML="<table>"+Object.entries(s).map(([k,f])=>`<tr><th>${L[k]}</th><td>${cell(f)}</td></tr>`).join("")+"</table>";
 let total=0,ok=0,rows="";
 for(const [id,c,exp] of CASES){const r=select(c,O,seed);let bad=false;
  const tds=["class","species","background","level"].map(k=>{const f=r[k];let wrong=false;
   if(exp[k]!==undefined){total++;wrong=f.value!==exp[k];if(!wrong)ok++}else wrong=f.source==="lido";
   bad=bad||wrong;return `<td class="${wrong?"bad":""}">${cell(f)}${wrong&&exp[k]!==undefined?"<br><small>esperado "+exp[k]+"</small>":""}</td>`}).join("");
  if(!el("only").checked||bad)rows+=`<tr><td><b>${id}</b><br><small>${esc(c)}</small></td>${tds}</tr>`}
 el("score").textContent=`Campos esperados corretos: ${ok}/${total}. Vermelho: errado, ou lido onde o dataset não espera nada.`;
 el("t").innerHTML="<tr><th>Conceito</th><th>Classe</th><th>Espécie</th><th>Antecedente</th><th>Nível</th></tr>"+rows;
}
document.addEventListener("click",e=>{const k=e.target.dataset.k;if(k){const v=e.target.dataset.v;O[k]=k==="hints"?v==="true":v;render()}});
SC.forEach(([n,c,note])=>{const b=document.createElement("button");b.textContent=n;b.onclick=()=>{el("c").value=c;el("note").textContent=note;seed=1;render()};el("tabs").append(b)});
el("c").value=SC[0][1];el("note").textContent=SC[0][2];el("c").oninput=render;el("only").onchange=render;el("again").onclick=()=>{seed++;render()};render();
</script>'''
open('lgn-577-selection.html','w').write(html)
