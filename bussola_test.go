package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseMarkerComAutorEData(t *testing.T) {
	marker, author, date, text, ok := parseMarker("// FIXME(rafael, 2022-06-01): a rota ignora a maré")
	if !ok || marker != "FIXME" || author != "rafael" || date != "2022-06-01" || text != "a rota ignora a maré" {
		t.Fatalf("parse inesperado: %q %q %q %q %v", marker, author, date, text, ok)
	}
}

func TestParseMarkerVariantes(t *testing.T) {
	casos := []struct {
		linha, marker, author, date string
	}{
		{"# TODO: revisar depois", "TODO", "", ""},
		{"// HACK(marina) - ordena pelo nome", "HACK", "marina", ""},
		{"/* XXX 2025-02-10: senha do papagaio */", "XXX", "", "2025-02-10"},
		{"// NOTE(joao, 2026-10-01): graus decimais", "NOTE", "joao", "2026-10-01"},
		{"x := 1 // TODO(2024-01-20): sem autor", "TODO", "", "2024-01-20"},
	}
	for _, c := range casos {
		marker, author, date, _, ok := parseMarker(c.linha)
		if !ok || marker != c.marker || author != c.author || date != c.date {
			t.Errorf("%q -> %q %q %q (ok=%v), esperado %q %q %q",
				c.linha, marker, author, date, ok, c.marker, c.author, c.date)
		}
	}
}

func TestParseMarkerIgnoraMinusculasEColadas(t *testing.T) {
	for _, linha := range []string{"// todo: minúsculo não conta", "TODOS := []string{}", "func note() {}"} {
		if _, _, _, _, ok := parseMarker(linha); ok {
			t.Errorf("não devia reconhecer: %q", linha)
		}
	}
}

func TestPesosDeSeveridade(t *testing.T) {
	esperado := map[string]int{"FIXME": 5, "HACK": 4, "XXX": 3, "TODO": 2, "NOTE": 1}
	for m, p := range esperado {
		if markerWeights[m] != p {
			t.Errorf("%s: peso %d, esperado %d", m, markerWeights[m], p)
		}
	}
}

func TestDemoAncoras(t *testing.T) {
	rep, err := demoReport()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 12 || rep.FilesScanned != 5 || rep.RefDate != demoRef || rep.GitRepo {
		t.Fatalf("demo: total=%d arquivos=%d ref=%s git=%v", rep.Total, rep.FilesScanned, rep.RefDate, rep.GitRepo)
	}
	porMarcador := map[string]int{"FIXME": 2, "HACK": 2, "XXX": 2, "TODO": 4, "NOTE": 2}
	for m, n := range porMarcador {
		if rep.ByMarker[m] != n {
			t.Errorf("%s=%d, esperado %d", m, rep.ByMarker[m], n)
		}
	}
	if rep.TotalScore != 27015 {
		t.Errorf("pontuação total %d, esperado 27015", rep.TotalScore)
	}
	topo := rep.Debts[0]
	if topo.Marker != "FIXME" || topo.File != "navegacao/rota.go" || topo.Line != 5 ||
		topo.AgeDays != 1657 || topo.Score != 8285 || topo.Author != "rafael" {
		t.Errorf("topo do ranking inesperado: %+v", topo)
	}
	ultimo := rep.Debts[len(rep.Debts)-1]
	if ultimo.DateFrom != "sem data" || ultimo.AgeDays != -1 || ultimo.Score != 0 {
		t.Errorf("sem data devia fechar o ranking: %+v", ultimo)
	}
	if rep.Oldest == nil || rep.Oldest.Date != "2022-06-01" {
		t.Errorf("mais antigo inesperado: %+v", rep.Oldest)
	}
}

func TestDemoConcentracao(t *testing.T) {
	rep, err := demoReport()
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Modules) != 3 || rep.Modules[0].Module != "navegacao" ||
		rep.Modules[0].Count != 5 || rep.Modules[0].Score != 17136 || rep.Modules[0].Files != 2 {
		t.Fatalf("ilhas inesperadas: %+v", rep.Modules)
	}
	if rep.Files[0].File != "navegacao/rota.go" || rep.Files[0].Score != 11614 {
		t.Errorf("recife do topo inesperado: %+v", rep.Files[0])
	}
	if rep.Authors[0].Author != "rafael" || rep.Authors[0].Count != 4 || rep.Authors[0].Score != 13490 {
		t.Errorf("navegador do topo inesperado: %+v", rep.Authors[0])
	}
	esperado := []int{1, 1, 1, 2, 6, 1}
	for i, b := range rep.AgeBuckets {
		if b.Count != esperado[i] {
			t.Errorf("faixa %q=%d, esperado %d", b.Label, b.Count, esperado[i])
		}
	}
}

func TestRankingIdadeVezesSeveridade(t *testing.T) {
	dir := t.TempDir()
	// FIXME novo (10 dias × 5 = 50) perde para TODO velho (100 dias × 2 = 200).
	escreve(t, filepath.Join(dir, "a.go"),
		"package a\n// FIXME(ana, 2026-12-04): novo mas grave\n// TODO(ana, 2026-09-05): velho e leve\n")
	rep, err := scanPath(dir, dir, "2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Debts[0].Marker != "TODO" || rep.Debts[0].Score != 200 || rep.Debts[1].Score != 50 {
		t.Fatalf("ranking inesperado: %+v", rep.Debts)
	}
}

func TestScanPulaGitBinarioEVendor(t *testing.T) {
	dir := t.TempDir()
	escreve(t, filepath.Join(dir, "ok.go"), "package ok\n// TODO: visível\n")
	escreve(t, filepath.Join(dir, ".git", "x.go"), "// TODO: dentro do .git\n")
	escreve(t, filepath.Join(dir, "vendor", "y.go"), "// TODO: dentro do vendor\n")
	escreve(t, filepath.Join(dir, "node_modules", "z.js"), "// TODO: dentro do node_modules\n")
	if err := os.WriteFile(filepath.Join(dir, "bin.go"), []byte("// TODO: binário\x00aqui"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := scanPath(dir, dir, "2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 1 || rep.Debts[0].Text != "visível" {
		t.Fatalf("devia sobrar só o visível: %+v", rep.Debts)
	}
	if len(rep.Warnings) == 0 {
		t.Error("binário pulado devia virar aviso")
	}
}

func TestScanArquivoUnicoEModuloRaiz(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "solo.py")
	escreve(t, arq, "# NOTE: anotação solta\n")
	rep, err := scanPath(arq, "solo.py", "2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 1 || rep.Debts[0].Module != "(raiz)" || rep.Modules[0].Module != "(raiz)" {
		t.Fatalf("arquivo único inesperado: %+v", rep)
	}
}

func TestScanErros(t *testing.T) {
	if _, err := scanPath(filepath.Join(t.TempDir(), "nada"), "nada", "2026-12-14"); err == nil {
		t.Error("caminho inexistente devia dar erro")
	}
	if _, err := scanPath(t.TempDir(), "x", "14/12/2026"); err == nil {
		t.Error("data de referência inválida devia dar erro")
	}
}

func TestDataFuturaNaoFicaNegativa(t *testing.T) {
	dir := t.TempDir()
	escreve(t, filepath.Join(dir, "a.go"), "package a\n// TODO(ana, 2027-01-01): do futuro\n")
	rep, err := scanPath(dir, dir, "2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Debts[0].AgeDays != 0 || rep.Debts[0].Score != 0 {
		t.Fatalf("idade futura devia travar em 0: %+v", rep.Debts[0])
	}
}

func TestBlameLocalIdadeEAutor(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não disponível")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_DATE=2023-03-14T12:00:00Z", "GIT_COMMITTER_DATE=2023-03-14T12:00:00Z")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.name", "Marina Navegadora")
	git("config", "user.email", "marina@exemplo.invalid")
	escreve(t, filepath.Join(dir, "porto.go"), "package porto\n// FIXME: atraca sem calado\n")
	git("add", ".")
	git("commit", "-q", "-m", "primeira carta")
	// Linha nova, ainda sem commit: sem idade conhecida.
	escreve(t, filepath.Join(dir, "porto.go"),
		"package porto\n// FIXME: atraca sem calado\n// TODO: linha local nova\n")

	rep, err := scanPath(dir, dir, "2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.GitRepo || rep.Total != 2 {
		t.Fatalf("repo Git não reconhecido: %+v", rep)
	}
	velho := rep.Debts[0]
	if velho.Marker != "FIXME" || velho.DateFrom != "git blame" ||
		velho.Date != "2023-03-14" || velho.Author != "Marina Navegadora" || velho.AgeDays != 1371 {
		t.Errorf("blame inesperado: %+v", velho)
	}
	novo := rep.Debts[1]
	if novo.DateFrom != "sem data" || novo.AgeDays != -1 {
		t.Errorf("linha sem commit devia ficar sem data: %+v", novo)
	}
}

func TestCoordDeterministica(t *testing.T) {
	a := coordFor("navegacao/rota.go", 5)
	if a != coordFor("navegacao/rota.go", 5) || !strings.Contains(a, "°") || !strings.Contains(a, "S ") {
		t.Errorf("coordenada estranha: %q", a)
	}
	if a == coordFor("porto/fila.py", 4) {
		t.Error("coordenadas de baixios distintos não deviam coincidir aqui")
	}
}

func TestGraficoConfereByteAByte(t *testing.T) {
	rep, err := demoReport()
	if err != nil {
		t.Fatal(err)
	}
	gerado := generateGrafico(rep)
	commitado, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if gerado != string(commitado) {
		t.Error("assets/grafico.svg difere do gerado: rode bin/ara434 grafico")
	}
	for _, trecho := range []string{"BÚSSOLA · 434", slogan, "DERROTEIRO", "navegacao", "12 baixios"} {
		if !strings.Contains(gerado, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

func TestAPIStatus(t *testing.T) {
	h := newHandler()
	casos := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/health", "", 200},
		{"GET", "/api/demo", "", 200},
		{"GET", "/api/scan", "", 400},
		{"GET", "/api/scan?path=/nao/existe/mesmo", "", 400},
		{"GET", "/api/scan?path=examples&ref=ontem", "", 400},
		{"POST", "/api/scan", `{"path":"examples"}`, 200},
		{"POST", "/api/scan", `{json quebrado`, 400},
		{"GET", "/rota/que/nao/existe", "", 404},
		{"DELETE", "/api/demo", "", 405},
		{"PUT", "/api/scan", "", 405},
		{"POST", "/", "", 405},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s -> %d, esperado %d", c.method, c.path, rec.Code, c.want)
		}
	}
}

func TestAPIHealthEDemoJSON(t *testing.T) {
	h := newHandler()
	req := httptest.NewRequest("GET", "/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["app"] != "ARA 434 Bússola" || health["port"] != float64(4340) || health["bind"] != "127.0.0.1" {
		t.Errorf("health inesperado: %v", health)
	}
	req = httptest.NewRequest("GET", "/api/demo", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var rep Report
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Total != 12 || rep.TotalScore != 27015 {
		t.Errorf("demo via API inesperada: total=%d score=%d", rep.Total, rep.TotalScore)
	}
}

func TestUIEhCartaNauticaOffline(t *testing.T) {
	for _, trecho := range []string{
		"BÚSSOLA · 434", slogan, "rosa dos ventos", "DERROTEIRO",
		"anotação de margem", "Traçar rumo", "/api/demo", "/api/scan",
	} {
		if !strings.Contains(indexHTML, trecho) {
			t.Errorf("UI sem %q", trecho)
		}
	}
	for _, proibido := range []string{"http://", "https://", "//cdn", "googleapis"} {
		if strings.Contains(indexHTML, proibido) {
			t.Errorf("UI não devia referenciar %q (offline, sem CDN)", proibido)
		}
	}
}

func TestRunComandos(t *testing.T) {
	if run([]string{"help"}) != 0 {
		t.Error("help devia sair 0")
	}
	if run([]string{"demo"}) != 0 {
		t.Error("demo devia sair 0")
	}
	if run([]string{"scan"}) != 2 {
		t.Error("scan sem caminho devia sair 2")
	}
	if run([]string{"comando-que-nao-existe"}) != 2 {
		t.Error("comando desconhecido devia sair 2")
	}
}

func escreve(t *testing.T, path, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}
