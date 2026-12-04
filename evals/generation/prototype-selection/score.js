const fs=require('fs');const html=fs.readFileSync('lgn-577-selection.html','utf8');
const logic=fs.readFileSync('logic.js','utf8');const CASES=JSON.parse(html.match(/const CASES=(.*?);\nconst O=/s)[1]);
const select=new Function(logic+';return select')();
for(const hints of [false,true])for(const conflict of ["first","last","dominant"]){let t=0,ok=0,bad=[];
for(const [id,c,e] of CASES){const r=select(c,{hints,unknown:"model",conflict},1);for(const k of ["class","species","background","level"]){const f=r[k];if(e[k]!==undefined){t++;if(f.value===e[k])ok++;else bad.push(`${id}:${k}=${f.value}`)}else if(f.source!=="sorteado"&&f.value&&f.source!=="padrão")bad.push(`${id}:extra ${k}=${f.value}(${f.why})`)}}
console.log(hints,conflict,ok+'/'+t,bad.join(' | '))}
