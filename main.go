// ARA 434 Bússola — ponto de entrada da CLI.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func projectRoot() string {
	if r := os.Getenv("ARA434_ROOT"); r != "" {
		return r
	}
	if _, err := os.Stat(filepath.Join("examples", "navegacao", "rota.go")); err == nil {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, cand := range []string{dir, filepath.Dir(dir)} {
			if _, err := os.Stat(filepath.Join(cand, "examples", "navegacao", "rota.go")); err == nil {
				return cand
			}
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func resolveUserPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if cwd := os.Getenv("ARA434_CWD"); cwd != "" {
		cand := filepath.Join(cwd, p)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return p
}

func demoReport() (Report, error) {
	return scanPathGit(filepath.Join(projectRoot(), "examples"), "examples/", demoRef, false)
}

func printReport(rep Report) {
	fmt.Printf("ARA 434 Bússola — %s\n", slogan)
	origem := "sem repositório Git (datas dos próprios marcadores)"
	if rep.GitRepo {
		origem = "repositório Git local (idade e autor via git blame, somente leitura)"
	}
	fmt.Printf("Fonte: %s · %s\n", rep.Source, origem)
	fmt.Printf("Data de referência: %s · arquivos varridos: %d · linhas: %d\n",
		rep.RefDate, rep.FilesScanned, rep.LinesScanned)
	parts := []string{}
	for _, m := range markerOrder {
		parts = append(parts, fmt.Sprintf("%s=%d (peso %d)", m, rep.ByMarker[m], markerWeights[m]))
	}
	fmt.Printf("Baixios sinalizados: %d · %s\n", rep.Total, strings.Join(parts, " · "))
	fmt.Printf("Pontuação total (idade × severidade): %d\n", rep.TotalScore)
	if rep.Oldest != nil && rep.Oldest.Date != "" {
		fmt.Printf("Mais antigo: %s em %s:%d, de %s (%s, %d dias)\n",
			rep.Oldest.Marker, rep.Oldest.File, rep.Oldest.Line,
			rep.Oldest.Date, rep.Oldest.Author, rep.Oldest.AgeDays)
	}

	fmt.Println("\n[derroteiro — do baixio mais perigoso para o menos, idade × severidade]")
	for i, d := range rep.Debts {
		idade := "sem data"
		if d.AgeDays >= 0 {
			idade = fmt.Sprintf("%d dias", d.AgeDays)
		}
		fmt.Printf("  %2d. [%s peso %d] %s:%d · %s · %s · %d pontos\n",
			i+1, d.Marker, d.Weight, d.File, d.Line, coordFor(d.File, d.Line), idade, d.Score)
		fmt.Printf("      %s — %s (%s)\n", d.Text, d.Author, d.DateFrom)
	}

	fmt.Println("\n[ilhas — concentração por módulo]")
	for _, ms := range rep.Modules {
		fmt.Printf("  %-14s %2d baixios (%s) · %d pontos · %d arquivo(s) · mais antigo: %s\n",
			ms.Module, ms.Count, pct(ms.SharePct), ms.Score, ms.Files, orDash(ms.Oldest))
	}
	fmt.Println("\n[recifes — concentração por arquivo]")
	for _, f := range rep.Files {
		fmt.Printf("  %-28s %2d baixios · %d pontos\n", f.File, f.Count, f.Score)
	}
	fmt.Println("\n[navegadores — quem deixou cada baixio]")
	for _, a := range rep.Authors {
		fmt.Printf("  %-16s %2d baixios · %d pontos\n", a.Author, a.Count, a.Score)
	}
	bucketParts := []string{}
	for _, b := range rep.AgeBuckets {
		bucketParts = append(bucketParts, fmt.Sprintf("%s=%d", b.Label, b.Count))
	}
	fmt.Printf("\nFaixas de idade: %s\n", strings.Join(bucketParts, " · "))
	for _, w := range rep.Warnings {
		fmt.Printf("\naviso: %s\n", w)
	}
	fmt.Println("\nAnálise 100% local: nenhum código saiu desta máquina e nada foi executado.")
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func usage() {
	fmt.Println("ARA 434 Bússola — " + slogan)
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  bin/ara434 demo [--json]                 varre o exemplo embutido (examples/, data fixa " + demoRef + ")")
	fmt.Println("  bin/ara434 scan <caminho> [--json] [--ref AAAA-MM-DD]")
	fmt.Println("                                           varre um arquivo ou pasta de código do disco")
	fmt.Println("  bin/ara434 serve                         sobe a carta em http://127.0.0.1:4340")
	fmt.Println("  bin/ara434 grafico [arquivo]             gera assets/grafico.svg a partir da demo")
	fmt.Println("  bin/ara434 help                          mostra esta ajuda")
}

func run(args []string) int {
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	rest := []string{}
	if len(args) > 1 {
		rest = args[1:]
	}
	asJSON := false
	ref := ""
	positional := []string{}
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--json":
			asJSON = true
		case rest[i] == "--ref" && i+1 < len(rest):
			i++
			ref = rest[i]
		case strings.HasPrefix(rest[i], "--ref="):
			ref = strings.TrimPrefix(rest[i], "--ref=")
		default:
			positional = append(positional, rest[i])
		}
	}
	emit := func(rep Report) int {
		if asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rep)
			return 0
		}
		printReport(rep)
		return 0
	}

	switch cmd {
	case "demo":
		rep, err := demoReport()
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		return emit(rep)
	case "scan":
		if len(positional) < 1 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo ou a pasta de código: bin/ara434 scan <caminho>")
			return 2
		}
		if ref == "" {
			ref = time.Now().Format("2006-01-02")
		}
		rep, err := scanPath(resolveUserPath(positional[0]), positional[0], ref)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		return emit(rep)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		return 0
	case "grafico":
		rep, err := demoReport()
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		out := filepath.Join(projectRoot(), "assets", "grafico.svg")
		if len(positional) > 0 {
			out = resolveUserPath(positional[0])
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		if err := os.WriteFile(out, []byte(generateGrafico(rep)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		fmt.Println("gráfico gerado:", out)
		return 0
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		fmt.Fprintln(os.Stderr, "erro: comando desconhecido:", cmd)
		usage()
		return 2
	}
}

func main() {
	os.Exit(run(os.Args[1:]))
}
