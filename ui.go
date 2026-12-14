package main

// A interface é uma carta náutica antiga sobre a mesa do navegador:
// papel de navegação com grade de coordenadas, cartucho do título,
// rosa dos ventos desenhada, módulos como ilhas ligadas por rota
// pontilhada, dívidas como baixios sinalizados com cruz, anotações de
// margem e o derroteiro ao pé. Fontes do sistema, sem CDN, offline.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 434 Bússola — A dívida, apontada no mapa</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 28px 16px 40px;
    background: #2e2114 radial-gradient(ellipse at 50% 0%, #453218 0%, #2e2114 70%);
    font-family: Georgia, "Times New Roman", serif; color: #3d2f16;
  }
  .carta {
    max-width: 1080px; margin: 0 auto; position: relative;
    background:
      repeating-linear-gradient(to right, transparent 0 81px, rgba(138,109,59,.28) 81px 82px),
      repeating-linear-gradient(to bottom, transparent 0 45px, rgba(138,109,59,.28) 45px 46px),
      radial-gradient(ellipse at 18% 8%, #f4ead0 0%, #e9dcba 55%, #dfcda0 100%);
    border: 3px solid #6b5322; outline: 1px solid #6b5322; outline-offset: -10px;
    box-shadow: 0 24px 60px rgba(0,0,0,.65), inset 0 0 90px rgba(138,109,59,.35);
    padding: 34px 40px 30px;
  }
  .coords { display: flex; justify-content: space-between; font-size: 11px; letter-spacing: 2px; color: #8a6d3b; margin: -14px 2px 10px; }
  .topo { display: flex; gap: 24px; align-items: flex-start; }
  .cartucho {
    border: 2px solid #6b5322; outline: 1px solid #6b5322; outline-offset: -6px;
    background: rgba(242,231,201,.75); padding: 18px 34px 14px; text-align: center; flex: 1;
  }
  .cartucho .pre { font-size: 11px; letter-spacing: 4px; color: #8a6d3b; }
  .cartucho h1 { margin: 4px 0 2px; font-size: 42px; letter-spacing: 7px; font-weight: normal; }
  .cartucho .slogan { font-style: italic; font-size: 17px; color: #6b5322; }
  .cartucho .levantada { margin-top: 8px; font-size: 12.5px; color: #6b5322; }
  .rosa { flex: 0 0 168px; text-align: center; }
  .rosa figcaption { font-size: 11px; font-style: italic; color: #8a6d3b; margin-top: 2px; }
  .rumo {
    margin: 20px 0 6px; display: flex; gap: 12px; align-items: baseline; flex-wrap: wrap;
    border-top: 1px solid #8a6d3b; border-bottom: 1px solid #8a6d3b; padding: 12px 4px;
  }
  .rumo label { font-style: italic; color: #6b5322; }
  .rumo input {
    flex: 1; min-width: 240px; font-family: "Courier New", monospace; font-size: 15px;
    background: transparent; border: none; border-bottom: 1px dotted #6b5322;
    color: #3d2f16; padding: 4px 2px; outline: none;
  }
  .rumo button {
    font-family: Georgia, serif; font-size: 15px; letter-spacing: 1px; cursor: pointer;
    background: #3d2f16; color: #f2e7c9; border: 1px solid #3d2f16; padding: 7px 18px;
  }
  .rumo button:hover { background: #a4261f; border-color: #a4261f; }
  .rumo .dica { width: 100%; font-size: 12px; font-style: italic; color: #8a6d3b; }
  #aviso { min-height: 20px; font-style: italic; color: #a4261f; margin: 6px 2px 0; }
  .mar { position: relative; margin-top: 4px; }
  .mar svg { width: 100%; height: auto; display: block; }
  .margem {
    position: absolute; right: 6px; top: 8px; width: 196px; transform: rotate(1.6deg);
    font-style: italic; font-size: 13.5px; line-height: 1.55; color: #5c4630;
    border-left: 1px dotted #8a6d3b; padding-left: 12px;
  }
  .margem b { color: #a4261f; font-style: normal; }
  .sinais { display: flex; gap: 22px; flex-wrap: wrap; margin: 2px 2px 0; font-size: 13px; color: #6b5322; }
  .sinais .sinal { display: inline-block; width: 11px; height: 11px; border-radius: 50%; margin-right: 6px; vertical-align: -1px; }
  h2 {
    font-size: 15px; letter-spacing: 4px; font-weight: normal; color: #6b5322;
    border-bottom: 1px solid #8a6d3b; padding-bottom: 5px; margin: 26px 0 10px;
  }
  .derroteiro { list-style: none; margin: 0; padding: 0; counter-reset: rumo; }
  .derroteiro li { padding: 7px 2px; border-bottom: 1px dotted rgba(138,109,59,.55); }
  .derroteiro .linha1 { display: flex; align-items: baseline; gap: 10px; }
  .derroteiro .num { font-style: italic; color: #8a6d3b; width: 30px; }
  .derroteiro .marca { font-weight: bold; letter-spacing: 1px; }
  .derroteiro .onde { font-family: "Courier New", monospace; font-size: 13.5px; }
  .derroteiro .coord { font-family: "Courier New", monospace; font-size: 12px; color: #8a6d3b; }
  .derroteiro .pontos { margin-left: auto; font-style: italic; color: #6b5322; white-space: nowrap; }
  .derroteiro .texto { margin: 2px 0 0 40px; font-size: 14.5px; }
  .derroteiro .texto .quem { font-style: italic; color: #8a6d3b; font-size: 13px; }
  .anotacoes { display: flex; gap: 36px; flex-wrap: wrap; }
  .anotacoes section { flex: 1; min-width: 220px; }
  .anotacoes ul { list-style: none; margin: 0; padding: 0; font-size: 14.5px; line-height: 1.9; }
  .anotacoes .n { float: right; font-style: italic; color: #6b5322; }
  .rodape { margin-top: 28px; text-align: center; font-style: italic; font-size: 12.5px; color: #8a6d3b; }
  @media (max-width: 760px) {
    .carta { padding: 24px 18px; }
    .topo { flex-direction: column; align-items: center; }
    .cartucho h1 { font-size: 30px; }
    .margem { position: static; width: auto; transform: none; border-left: none; margin-top: 8px; }
  }
</style>
</head>
<body>
<main class="carta">
  <div class="coords"><span>58°W</span><span>52°W</span><span>46°W</span><span>40°W</span><span>34°W</span></div>
  <div class="topo">
    <div class="cartucho">
      <div class="pre">CARTA DE NAVEGAÇÃO DA DÍVIDA TÉCNICA</div>
      <h1>BÚSSOLA · 434</h1>
      <div class="slogan">A dívida, apontada no mapa</div>
      <div class="levantada" id="levantada">levantando a carta…</div>
    </div>
    <figure class="rosa">
      <svg id="rosa" width="168" height="168" viewBox="0 0 168 168" role="img" aria-label="Rosa dos ventos"></svg>
      <figcaption>rosa dos ventos da carta</figcaption>
    </figure>
  </div>

  <form class="rumo" id="rumo">
    <label for="caminho">Rumo a varrer:</label>
    <input id="caminho" type="text" placeholder="/caminho/do/seu/projeto" autocomplete="off" spellcheck="false">
    <button type="submit">Traçar rumo</button>
    <span class="dica">a varredura é local: o código não sai desta máquina, nada é executado e o git blame é só leitura</span>
  </form>
  <p id="aviso" role="alert"></p>

  <div class="mar">
    <svg id="mar" viewBox="0 0 1000 400" role="img" aria-label="Ilhas de módulos ligadas por rota pontilhada, com baixios sinalizados"></svg>
    <aside class="margem" id="margem"></aside>
  </div>
  <div class="sinais" id="sinais"></div>

  <h2>DERROTEIRO — DO BAIXIO MAIS PERIGOSO PARA O MENOS</h2>
  <ol class="derroteiro" id="derroteiro"></ol>

  <div class="anotacoes">
    <section><h2>ILHAS</h2><ul id="ilhas"></ul></section>
    <section><h2>NAVEGADORES</h2><ul id="navegadores"></ul></section>
    <section><h2>IDADES</h2><ul id="idades"></ul></section>
  </div>

  <p class="rodape">carta levantada localmente · 127.0.0.1:4340 · nenhum código sai desta máquina</p>
</main>
<script>
"use strict";
var CORES = { FIXME: "#a4261f", HACK: "#c25e1e", XXX: "#8a6d1f", TODO: "#2e5a6b", NOTE: "#5c6b3c" };
var PESOS = { FIXME: 5, HACK: 4, XXX: 3, TODO: 2, NOTE: 1 };

function esc(s) {
  return String(s).replace(/[&<>"']/g, function (c) {
    return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
  });
}
function hash(s) {
  var h = 7;
  for (var i = 0; i < s.length; i++) { h = (h * 31 + s.charCodeAt(i)) % 9973; }
  return h;
}
function coord(file, line) {
  var h = 0;
  for (var i = 0; i < file.length; i++) { h = (h * 31 + file.charCodeAt(i)) % 100000; }
  function pad(n) { return (n < 10 ? "0" : "") + n; }
  return pad(5 + (h + line) % 28) + "°" + pad((Math.floor(h / 7) + line * 3) % 60) + "′S " +
         pad(34 + (Math.floor(h / 13) + line) % 20) + "°" + pad((Math.floor(h / 29) + line * 7) % 60) + "′W";
}
function desenhaRosa() {
  var cx = 84, cy = 84, r = 62, out = "";
  out += '<circle cx="' + cx + '" cy="' + cy + '" r="' + r + '" fill="none" stroke="#6b5322" stroke-width="1.5"/>';
  out += '<circle cx="' + cx + '" cy="' + cy + '" r="' + (r * 0.78) + '" fill="none" stroke="#6b5322" stroke-dasharray="2 4"/>';
  for (var i = 0; i < 16; i++) {
    var ang = i * Math.PI / 8, len = r * 0.55, fill = "#8a6d3b";
    if (i % 4 === 0) { len = r; fill = "#3d2f16"; }
    else if (i % 2 === 0) { len = r * 0.78; fill = "#a4261f"; }
    var tx = cx + len * Math.sin(ang), ty = cy - len * Math.cos(ang);
    var lx = cx + r * 0.15 * Math.sin(ang - 0.42), ly = cy - r * 0.15 * Math.cos(ang - 0.42);
    var rx = cx + r * 0.15 * Math.sin(ang + 0.42), ry = cy - r * 0.15 * Math.cos(ang + 0.42);
    out += '<polygon points="' + tx + "," + ty + " " + lx + "," + ly + " " + rx + "," + ry +
           '" fill="' + fill + '" fill-opacity="0.88"/>';
  }
  out += '<circle cx="' + cx + '" cy="' + cy + '" r="5" fill="#e9dcba" stroke="#3d2f16" stroke-width="1.5"/>';
  var letras = [["N", 0, -r - 6, "bold"], ["L", r + 12, 5, "normal"], ["S", 0, r + 18, "normal"], ["O", -r - 12, 5, "normal"]];
  letras.forEach(function (l) {
    out += '<text x="' + (cx + l[1]) + '" y="' + (cy + l[2]) + '" text-anchor="middle" ' +
           'font-family="Georgia, serif" font-size="16" font-weight="' + l[3] + '" fill="#3d2f16">' + l[0] + "</text>";
  });
  document.getElementById("rosa").innerHTML = out;
}
function costa(cx, cy, r, nome) {
  var h = hash(nome), pts = [];
  for (var i = 0; i < 12; i++) {
    var ang = i * Math.PI / 6;
    var wobble = 0.72 + ((h >> (i % 9)) % 40) / 100;
    pts.push((cx + r * wobble * 1.4 * Math.cos(ang)).toFixed(1) + "," +
             (cy + r * wobble * 0.74 * Math.sin(ang)).toFixed(1));
  }
  return pts.join(" ");
}
function desenhaMar(rep) {
  var slots = [[190, 250], [480, 180], [740, 300], [330, 330], [640, 130], [130, 130], [860, 170], [520, 330]];
  var centros = rep.modules.map(function (m, i) { return slots[i % slots.length]; });
  var out = "";
  if (centros.length > 1) {
    out += '<polyline points="' + centros.map(function (c) { return c[0] + "," + c[1]; }).join(" ") +
           '" fill="none" stroke="#a4261f" stroke-width="2.4" stroke-dasharray="1 8" stroke-linecap="round"/>';
    var sx = (centros[0][0] + centros[1][0]) / 2, sy = (centros[0][1] + centros[1][1]) / 2 - 16;
    out += '<path d="M ' + (sx - 15) + " " + sy + " l 30 0 l -7 9 l -16 0 z\" fill=\"#3d2f16\"/>";
    out += '<path d="M ' + sx + " " + sy + " l 0 -24 l 15 24 z\" fill=\"#f2e7c9\" stroke=\"#3d2f16\"/>";
    out += '<path d="M ' + (sx - 2) + " " + sy + " l 0 -19 l -12 19 z\" fill=\"#a4261f\"/>";
  }
  var porModulo = {};
  rep.debts.forEach(function (d) {
    porModulo[d.module] = (porModulo[d.module] || 0) + 1;
  });
  var vistos = {};
  rep.modules.forEach(function (ms, i) {
    var c = centros[i], r = Math.min(40 + ms.count * 6, 78);
    out += '<polygon points="' + costa(c[0], c[1], r, ms.module) + '" fill="#dcc48d" stroke="#6b5322" stroke-width="2"/>';
    out += '<polygon points="' + costa(c[0], c[1], r * 0.68, ms.module) + '" fill="none" stroke="#8a6d3b" stroke-dasharray="3 4"/>';
    out += '<text x="' + c[0] + '" y="' + (c[1] - 2) + '" text-anchor="middle" font-family="Georgia, serif" ' +
           'font-size="19" font-style="italic" fill="#3d2f16">' + esc(ms.module) + "</text>";
    out += '<text x="' + c[0] + '" y="' + (c[1] + 18) + '" text-anchor="middle" font-family="Georgia, serif" ' +
           'font-size="12.5" fill="#6b5322">' + ms.count + " baixios · " +
           ms.share_pct.toFixed(1).replace(".", ",") + "%</text>";
    vistos[ms.module] = { c: c, r: r, n: 0 };
  });
  rep.debts.forEach(function (d) {
    var v = vistos[d.module];
    if (!v) { return; }
    var total = porModulo[d.module];
    var ang = (v.n / Math.max(total, 1)) * Math.PI * 2 - Math.PI / 2;
    v.n++;
    var bx = v.c[0] + Math.cos(ang) * v.r * 1.55;
    var by = v.c[1] + Math.sin(ang) * v.r * 0.95;
    out += '<g><title>' + esc(d.marker + " " + d.file + ":" + d.line + " — " + d.text) + "</title>" +
           '<circle cx="' + bx + '" cy="' + by + '" r="12" fill="none" stroke="' + CORES[d.marker] + '" stroke-dasharray="2 3"/>' +
           '<path d="M ' + (bx - 5) + " " + (by - 5) + " l 10 10 M " + (bx + 5) + " " + (by - 5) + " l -10 10\" " +
           'stroke="' + CORES[d.marker] + '" stroke-width="2.2"/></g>';
  });
  if (rep.modules.length === 0) {
    out += '<text x="500" y="200" text-anchor="middle" font-family="Georgia, serif" font-style="italic" ' +
           'font-size="19" fill="#6b5322">mar aberto: nenhum baixio sinalizado nestas águas</text>';
  }
  document.getElementById("mar").innerHTML = out;
}
function render(rep) {
  document.getElementById("levantada").textContent =
    rep.total + " baixios em " + rep.modules.length + " ilhas · " + rep.files_scanned +
    " arquivos varridos · carta levantada em " + rep.ref_date +
    (rep.git_repo ? " · idade e autor pelo git blame local" : " · datas dos próprios marcadores");
  var margem = "anotação de margem — pontuação total <b>" + rep.total_score + "</b> (idade × severidade).";
  if (rep.oldest && rep.oldest.date) {
    margem += " O baixio mais antigo é de <b>" + esc(rep.oldest.date) + "</b> (" +
              rep.oldest.age_days + " dias), deixado por " + esc(rep.oldest.author) + ".";
  }
  if (rep.warnings && rep.warnings.length) {
    margem += " Avisos: " + rep.warnings.map(esc).join("; ") + ".";
  }
  document.getElementById("margem").innerHTML = margem;
  document.getElementById("sinais").innerHTML = Object.keys(CORES).map(function (m) {
    return '<span><span class="sinal" style="background:' + CORES[m] + '"></span>' + m +
           " · peso " + PESOS[m] + " · " + (rep.by_marker[m] || 0) + "</span>";
  }).join("");
  desenhaMar(rep);
  document.getElementById("derroteiro").innerHTML = rep.debts.map(function (d, i) {
    var idade = d.age_days >= 0 ? d.age_days + " dias × " + d.weight + " = " + d.score + " pontos" : "sem data";
    return "<li><div class=\"linha1\"><span class=\"num\">" + (i + 1) + ".</span>" +
      '<span class="marca" style="color:' + CORES[d.marker] + '">' + d.marker + "</span>" +
      '<span class="onde">' + esc(d.file) + ":" + d.line + "</span>" +
      '<span class="coord">' + coord(d.file, d.line) + "</span>" +
      '<span class="pontos">' + idade + "</span></div>" +
      '<p class="texto">' + esc(d.text) + ' <span class="quem">— ' + esc(d.author) +
      (d.date ? ", " + d.date : "") + " (" + esc(d.date_from) + ")</span></p></li>";
  }).join("") || '<li>nenhum baixio: a carta está limpa.</li>';
  document.getElementById("ilhas").innerHTML = rep.modules.map(function (ms) {
    return "<li>" + esc(ms.module) + '<span class="n">' + ms.count + " · " + ms.score + " pts</span></li>";
  }).join("");
  document.getElementById("navegadores").innerHTML = rep.authors.map(function (a) {
    return "<li>" + esc(a.author) + '<span class="n">' + a.count + " · " + a.score + " pts</span></li>";
  }).join("");
  document.getElementById("idades").innerHTML = rep.age_buckets.map(function (b) {
    return "<li>" + esc(b.label) + '<span class="n">' + b.count + "</span></li>";
  }).join("");
}
function carrega(url, opts) {
  document.getElementById("aviso").textContent = "";
  fetch(url, opts).then(function (r) {
    return r.json().then(function (data) {
      if (!r.ok) { throw new Error(data.error || ("HTTP " + r.status)); }
      render(data);
    });
  }).catch(function (err) {
    document.getElementById("aviso").textContent = "não deu para traçar esse rumo: " + err.message;
  });
}
document.getElementById("rumo").addEventListener("submit", function (ev) {
  ev.preventDefault();
  var caminho = document.getElementById("caminho").value.trim();
  if (!caminho) {
    document.getElementById("aviso").textContent = "escreva o caminho do projeto para traçar o rumo.";
    return;
  }
  carrega("/api/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ path: caminho })
  });
});
desenhaRosa();
carrega("/api/demo");
</script>
</body>
</html>
`
