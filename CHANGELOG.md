# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 434 Bússola: dívida técnica viva 100% local
  em Go (só biblioteca padrão), porta 4340 apenas em `127.0.0.1`.
- Varredura de marcadores `TODO`/`FIXME`/`HACK`/`XXX`/`NOTE` em código
  local, com pesos de severidade (5/4/3/2/1).
- Idade e autor pelo `git blame` local (somente leitura) quando há
  repositório Git; sem Git, valem autor e data escritos no marcador.
- Ranking por idade × severidade, concentração por módulo (ilhas),
  por arquivo (recifes) e por autor (navegadores), faixas de idade.
- CLI `demo` / `scan <caminho>` / `serve` / `grafico` / `help` e API
  JSON (`/api/health`, `/api/demo`, `/api/scan`) com 200/400/404/405.
- Interface de carta náutica antiga: papel de navegação com grade de
  coordenadas, cartucho do título, rosa dos ventos desenhada, ilhas
  ligadas por rota pontilhada, baixios sinalizados, anotações de
  margem e derroteiro. Offline, sem CDN.
- Exemplo determinístico em `examples/` (12 marcadores, 3 módulos,
  data de referência fixa 2026-12-14), gráfico SVG gerado pelo código
  e conferido byte a byte nos testes.
