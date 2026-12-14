![ARA 434 Bússola em ação: carta náutica antiga com ilhas, rota pontilhada e baixios sinalizados](assets/demo.gif)

# ARA 434 Bússola

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 434 Bússola: rosa dos ventos em papel de carta náutica" width="150">
</p>

## A dívida, apontada no mapa

O **ARA 434 Bússola** é um levantador de **dívida técnica viva**
**100% local**: ele varre o código no seu próprio disco atrás dos
marcadores `TODO`, `FIXME`, `HACK`, `XXX` e `NOTE`, descobre **idade e
autor** de cada um pelo `git blame` local (somente leitura) quando há
um repositório Git — ou pela data escrita no próprio marcador — e
ordena os **baixios** por **idade × severidade**. Um `FIXME` de ontem
preocupa; um `TODO` de três anos atrás, esquecido num módulo que
ninguém abre, preocupa mais ainda. A Bússola mostra os dois na mesma
carta, com a conta feita.

A interface é uma **carta náutica antiga** sobre a mesa do navegador:
papel de navegação com **grade de coordenadas** (latitude e longitude
gravadas nas bordas), **cartucho do título** com filete duplo, **rosa
dos ventos desenhada** com dezesseis pontas e as letras N, L, S, O,
os **módulos como ilhas** de costa irregular ligadas por uma **rota
pontilhada** com navio, cada dívida como um **baixio sinalizado** com
cruz dentro de círculo pontilhado ao largo da sua ilha, **anotações de
margem** levemente inclinadas e o **derroteiro** ao pé da carta.
Nada de cabeçalho genérico com cartões: é um objeto só, e ele navega.

![Print da carta do Bússola com os valores da demo](assets/print.png)

## O que ele faz

- **Varre do disco**: um arquivo ou uma pasta (recursiva) de código —
  `.go`, `.py`, `.js`, `.ts`, `.rs`, `.java`, `.rb`, `.sh`, `.md` e
  dezenas de outras extensões de texto, mais `Makefile` e
  `Dockerfile`. Pastas ocultas, `.git`, `node_modules`, `vendor`,
  `dist`, `build` e `target` ficam fora da carta; teto de 2.000
  arquivos e 2 MB por arquivo. Arquivo binário ou ilegível vira
  **aviso** no relatório, sem quebrar a varredura.
- **Reconhece os cinco marcadores**, com autor e data quando escritos:
  `TODO:`, `FIXME(marina):`, `HACK(marina, 2023-03-14):`,
  `XXX 2025-02-10:` e `NOTE(joao):`. Só maiúsculas contam — `todo:`
  em minúsculas e palavras coladas como `TODOS` ficam de fora.
- **Pesa a severidade**: `FIXME` vale 5, `HACK` 4, `XXX` 3, `TODO` 2
  e `NOTE` 1. A pontuação de cada baixio é **idade em dias × peso**.
- **Idade e autor pelo Git, sem tocar no repositório**: se a pasta
  varrida está num repositório Git local, a Bússola roda
  `git blame --porcelain` (somente leitura) nos arquivos com
  marcadores e usa o autor e a data de cada linha. Linhas ainda não
  commitadas ficam **sem data** — a Bússola não inventa idade.
  Sem Git, valem autor e data escritos no marcador
  (`TODO(marina, 2024-01-20):`); sem nenhum dos dois, o baixio entra
  no fim do ranking com 0 pontos e o selo "sem data".
- **Concentração por ilha, recife e navegador**: totais e pontuação
  por **módulo** (primeiro nível da pasta), por **arquivo** e por
  **autor**, com a participação percentual de cada módulo e a data do
  marcador mais antigo de cada um.
- **Faixas de idade**: menos de 30 dias, 30–179, 180–364, 1–2 anos,
  mais de 2 anos e sem data — para ver de relance quanto da dívida é
  recente e quanto já virou paisagem.
- **Coordenadas de carta**: cada baixio ganha uma latitude/longitude
  determinística (derivada do arquivo e da linha), a mesma em
  qualquer máquina — é enfeite de carta, não geografia.

## Valores-âncora da demo

O exemplo embutido em `examples/` é um projeto fictício de navegação
com **12 marcadores em 5 arquivos e 3 módulos** (`navegacao`, `porto`
e `tesouro`), todos com autor e data escritos, e a demo usa a **data
de referência fixa 2026-12-14** — os números abaixo são os mesmos em
qualquer dia:

- Por marcador: `FIXME=2`, `HACK=2`, `XXX=2`, `TODO=4`, `NOTE=2`.
- **Pontuação total: 27.015** (idade × severidade somados).
- Topo do derroteiro: `FIXME` em `navegacao/rota.go:5`, de
  **2022-06-01** (rafael) — **1.657 dias × 5 = 8.285 pontos**.
- Segundo: `HACK` em `porto/fila.py:4`, de 2023-03-14 (marina) —
  1.371 dias × 4 = 5.484 pontos.
- Ilha mais carregada: **navegacao**, com 5 baixios (41,7%) e
  17.136 pontos; porto tem 4 (33,3%, 7.499 pontos) e tesouro 3
  (25,0%, 2.380 pontos).
- Recife mais perigoso: `navegacao/rota.go` (3 baixios, 11.614
  pontos). Navegador com mais dívida: **rafael** (4 baixios,
  13.490 pontos), seguido de marina (4, 8.031) e joao (3, 5.494).
- Faixas de idade: menos de 30 dias=1, 30–179=1, 180–364=1,
  1–2 anos=2, mais de 2 anos=6, sem data=1.
- O `FIXME` mais novo (porto/fila.py:9, 13 dias × 5 = 65 pontos)
  fica em penúltimo: gravidade sem idade ainda não é recife.
- O único baixio sem data (`TODO` em `tesouro/cofre.rs:5`) fecha o
  ranking com 0 pontos e autor "(desconhecido)".

![Gráfico da carta gerado pelo código a partir da demo](assets/grafico.svg)

## Como usar

Requer Go 1.22+ no `PATH` (só biblioteca padrão, zero dependências).
O lançador `bin/ara434` compila e roda a partir do código-fonte local:

```sh
bin/ara434 demo                 # varre examples/ com a data fixa da demo
bin/ara434 demo --json          # o mesmo relatório em JSON
bin/ara434 scan ~/meu-projeto   # varre uma pasta (ou arquivo) do disco
bin/ara434 scan ~/meu-projeto --ref 2026-12-14   # idade até uma data
bin/ara434 serve                # carta em http://127.0.0.1:4340
bin/ara434 grafico              # regenera assets/grafico.svg da demo
bin/ara434 help                 # ajuda
```

Na carta web, digite o caminho do projeto no campo **"Rumo a
varrer"** e clique em **Traçar rumo**: as ilhas, os baixios e o
derroteiro são redesenhados com os dados daquele projeto. Passar o
mouse sobre um baixio mostra o marcador, o arquivo e o texto.

### API JSON

O servidor escuta **somente em `127.0.0.1:4340`**:

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | a carta náutica (HTML offline, sem CDN) |
| `/api/health` | GET | `{"status":"ok","app":"ARA 434 Bússola","port":4340,"bind":"127.0.0.1","offline":true}` |
| `/api/demo` | GET | relatório da demo (data fixa 2026-12-14) |
| `/api/scan?path=<caminho>` | GET | relatório da varredura |
| `/api/scan` com `{"path":"...","ref":"AAAA-MM-DD"}` | POST | idem |

Erros seguem o contrato: **400** para caminho ausente/inexistente,
JSON inválido ou data de referência inválida; **404** para rota
desconhecida; **405** para método não permitido (com cabeçalho
`Allow`). O relatório JSON traz `total`, `by_marker`, `total_score`,
`oldest`, `debts` (ranking com arquivo, linha, módulo, texto, autor,
data, idade, pontuação e origem da data), `modules`, `files`,
`authors`, `age_buckets` e `warnings`.

## Privacidade

- **100% local, sem rede**: nenhum código, caminho ou resultado sai
  desta máquina. Não há telemetria, conta, nuvem nem CDN — a carta
  usa fontes do sistema e desenha tudo com SVG e CSS próprios.
- O servidor só escuta em **`127.0.0.1:4340`**; ninguém na rede local
  alcança a carta.
- A varredura **lê** arquivos de texto e, havendo repositório Git,
  roda apenas comandos de leitura (`git rev-parse` e
  `git blame --porcelain`). Nada do código varrido é executado, e o
  repositório não é alterado.
- A API só lê caminhos que a própria pessoa digita na máquina dela.

## Limitações honestas

- **Heurística textual**: qualquer `TODO`/`FIXME`/etc. em maiúsculas
  conta, mesmo dentro de uma string, de um teste ou deste README.
  Não há análise sintática por linguagem — é uma carta de sinais,
  não um sonar.
- **Blame opcional e aproximado**: a idade pelo Git é a data do
  commit que tocou a linha por último; mover ou reformatar a linha
  "rejuvenesce" o marcador. Sem Git e sem data escrita, não há idade
  — o baixio fica no fim do ranking, sinalizado como "sem data".
- **Módulo = primeiro nível da pasta**: projetos com estrutura
  diferente (monorepos profundos, pacotes aninhados) podem querer
  varrer subpastas separadamente para ilhas mais fiéis.
- **Pesos fixos**: 5/4/3/2/1 é uma convenção da casa, não uma lei da
  natureza. O ranking é um ponto de partida para a conversa, não um
  veredito sobre quem escreveu o quê.
- Tetos de varredura: 2.000 arquivos, 2 MB por arquivo, linhas
  cortadas em 8.192 caracteres; o que fica fora vira aviso.

## Estrutura

```
ara434/
├── bin/ara434            lançador (compila e roda do código local)
├── bussola.go            varredura, marcadores, blame, ranking
├── main.go               CLI demo/scan/serve/grafico/help
├── server.go             API JSON em 127.0.0.1:4340
├── ui.go                 a carta náutica (HTML/CSS/JS offline)
├── grafico.go            gera assets/grafico.svg da demo
├── bussola_test.go       testes (inclui blame num repo Git real)
├── examples/             projeto fictício da demo (12 marcadores)
│   ├── navegacao/        rota.go, mapa.go
│   ├── porto/            fila.py, catraca.js
│   └── tesouro/          cofre.rs
├── assets/               logo.svg, demo.gif, print.png, grafico.svg
├── tools/make_assets.py  gera print.png e demo.gif (820×460, PIL)
├── Makefile              test / demo / grafico / serve
└── .github/workflows/    CI (ubuntu-24.04, Go 1.22)
```

## Testes

```sh
make test        # ou: go test ./...
```

São 18 testes: parsing dos marcadores e variantes, pesos, âncoras da
demo (12 baixios, 27.015 pontos, topo de 8.285), concentração por
módulo/arquivo/autor, faixas de idade, ranking idade × severidade,
pulos de `.git`/`vendor`/`node_modules`/binário, arquivo único,
erros, data futura, **idade e autor via `git blame` num repositório
real criado no teste** (incluindo linha sem commit), coordenadas
determinísticas, **gráfico conferido byte a byte** contra
`assets/grafico.svg`, status da API (200/400/404/405), UI offline
sem CDN e códigos de saída da CLI.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
