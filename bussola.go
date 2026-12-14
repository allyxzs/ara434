// ARA 434 Bússola — dívida técnica viva, apontada no mapa.
//
// Varre código local atrás de marcadores TODO/FIXME/HACK/XXX/NOTE,
// descobre idade e autor pelo git blame local (somente leitura) quando
// há um repositório Git, ou pela data escrita no próprio marcador, e
// ordena os baixios por idade × severidade. Nada sai da máquina:
// sem rede, sem telemetria, sem executar o código varrido.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const slogan = "A dívida, apontada no mapa"

// demoRef é a data de referência fixa da demonstração: com ela, as
// idades do exemplo embutido são determinísticas em qualquer dia.
const demoRef = "2026-12-14"

const (
	maxFiles   = 2000
	maxFileMB  = 2
	maxLineLen = 8192
)

// Pesos de severidade: FIXME é recife à flor da água; NOTE é só uma
// anotação de margem na carta.
var markerWeights = map[string]int{
	"FIXME": 5,
	"HACK":  4,
	"XXX":   3,
	"TODO":  2,
	"NOTE":  1,
}

var markerOrder = []string{"FIXME", "HACK", "XXX", "TODO", "NOTE"}

// Debt é um marcador encontrado: um baixio sinalizado na carta.
type Debt struct {
	Marker   string `json:"marker"`
	Weight   int    `json:"weight"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Module   string `json:"module"`
	Text     string `json:"text"`
	Author   string `json:"author"`
	Date     string `json:"date"`      // AAAA-MM-DD, ou "" se desconhecida
	AgeDays  int    `json:"age_days"`  // -1 quando não há data
	Score    int    `json:"score"`     // idade × peso; 0 sem data
	DateFrom string `json:"date_from"` // "git blame", "data no marcador" ou "sem data"
}

// ModuleStat é a concentração de dívida numa ilha da carta.
type ModuleStat struct {
	Module   string  `json:"module"`
	Count    int     `json:"count"`
	SharePct float64 `json:"share_pct"`
	Score    int     `json:"score"`
	Oldest   string  `json:"oldest"` // data do marcador mais antigo, ou ""
	Files    int     `json:"files"`
}

// FileStat é a concentração de dívida num arquivo (um recife).
type FileStat struct {
	File   string `json:"file"`
	Module string `json:"module"`
	Count  int    `json:"count"`
	Score  int    `json:"score"`
}

// AuthorStat é quantos baixios cada navegador deixou na carta.
type AuthorStat struct {
	Author string `json:"author"`
	Count  int    `json:"count"`
	Score  int    `json:"score"`
}

// AgeBucket é uma faixa de idade dos marcadores.
type AgeBucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Report é o resultado completo de uma varredura.
type Report struct {
	Source       string         `json:"source"`
	RefDate      string         `json:"ref_date"`
	GitRepo      bool           `json:"git_repo"`
	FilesScanned int            `json:"files_scanned"`
	LinesScanned int            `json:"lines_scanned"`
	Total        int            `json:"total"`
	ByMarker     map[string]int `json:"by_marker"`
	TotalScore   int            `json:"total_score"`
	Oldest       *Debt          `json:"oldest,omitempty"`
	Debts        []Debt         `json:"debts"` // ranking: idade × severidade
	Modules      []ModuleStat   `json:"modules"`
	Files        []FileStat     `json:"files"`
	Authors      []AuthorStat   `json:"authors"`
	AgeBuckets   []AgeBucket    `json:"age_buckets"`
	Warnings     []string       `json:"warnings"`
}

var (
	// TODO, FIXME(autor):, HACK(autor, 2023-03-14) -, XXX: ...
	reMarker = regexp.MustCompile(`\b(TODO|FIXME|HACK|XXX|NOTE)\b\s*(?:\(([^)]{0,80})\))?\s*[:\-]?\s*(.*)$`)
	reDate   = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
)

// textExts são as extensões tratadas como código/texto varrível.
var textExts = map[string]bool{
	".go": true, ".py": true, ".js": true, ".ts": true, ".tsx": true,
	".jsx": true, ".rs": true, ".c": true, ".h": true, ".cpp": true,
	".hpp": true, ".java": true, ".rb": true, ".php": true, ".sh": true,
	".bash": true, ".zsh": true, ".md": true, ".txt": true, ".toml": true,
	".yaml": true, ".yml": true, ".json": true, ".html": true, ".css": true,
	".sql": true, ".lua": true, ".pl": true, ".swift": true, ".kt": true,
	".scala": true, ".ex": true, ".exs": true, ".erl": true, ".hs": true,
	".ml": true, ".clj": true, ".vim": true, ".el": true, ".r": true,
	".jl": true, ".dart": true, ".vue": true, ".svelte": true, ".tf": true,
	".proto": true, ".graphql": true, ".ini": true, ".cfg": true,
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true,
	"build": true, "target": true, "__pycache__": true, ".venv": true,
}

// parseMarker extrai um marcador de uma linha, se houver. A heurística
// é textual de propósito: qualquer TODO em maiúsculas conta, mesmo
// dentro de uma string — a limitação está documentada no README.
func parseMarker(line string) (marker, author, date, text string, ok bool) {
	m := reMarker.FindStringSubmatch(line)
	if m == nil {
		return "", "", "", "", false
	}
	marker = m[1]
	inside := strings.TrimSpace(m[2])
	text = strings.TrimSpace(m[3])
	if inside != "" {
		if d := reDate.FindString(inside); d != "" {
			date = d
			inside = strings.Trim(strings.Replace(inside, d, "", 1), " ,;")
		}
		author = strings.TrimSpace(inside)
	}
	if date == "" {
		// Data solta logo depois do marcador: TODO 2024-01-20: ...
		if d := reDate.FindString(text); d != "" && strings.Index(text, d) < 12 {
			date = d
			text = strings.Trim(strings.Replace(text, d, "", 1), " :-")
		}
	}
	if r := []rune(text); len(r) > 160 {
		text = string(r[:160]) + "…"
	}
	if text == "" {
		text = "(sem descrição)"
	}
	return marker, author, date, text, true
}

func moduleOf(rel string) string {
	rel = filepath.ToSlash(rel)
	if i := strings.Index(rel, "/"); i > 0 {
		return rel[:i]
	}
	return "(raiz)"
}

// blameLine é o que o git blame diz de uma linha.
type blameLine struct {
	author string
	date   string
}

// gitRoot devolve a raiz do repositório Git que contém dir, ou "".
// Somente leitura: rev-parse não altera nada.
func gitRoot(dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// gitBlame lê autor e data de cada linha de um arquivo versionado.
// Linhas ainda não commitadas voltam sem autor nem data.
func gitBlame(root, absFile string) map[int]blameLine {
	rel, err := filepath.Rel(root, absFile)
	if err != nil || strings.HasPrefix(rel, "..") {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", root, "blame", "--porcelain", "--", rel).Output()
	if err != nil {
		return nil
	}
	result := map[int]blameLine{}
	// O porcelain só detalha autor/data na primeira linha de cada
	// commit; as seguintes repetem só o sha. Guardamos por sha.
	commits := map[string]blameLine{}
	var sha, author string
	var authorTime int64
	var finalLine int
	flush := func() {
		if finalLine == 0 {
			return
		}
		if strings.Trim(sha, "0") == "" || author == "Not Committed Yet" {
			return // linha local, ainda sem commit: sem idade conhecida
		}
		if author == "" {
			if known, ok := commits[sha]; ok {
				result[finalLine] = known
			}
			return
		}
		date := time.Unix(authorTime, 0).UTC().Format("2006-01-02")
		bl := blameLine{author: author, date: date}
		commits[sha] = bl
		result[finalLine] = bl
	}
	for _, ln := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(ln, "\t"):
			flush()
			sha, author, authorTime, finalLine = "", "", 0, 0
		case strings.HasPrefix(ln, "author "):
			author = strings.TrimPrefix(ln, "author ")
		case strings.HasPrefix(ln, "author-time "):
			authorTime, _ = strconv.ParseInt(strings.TrimPrefix(ln, "author-time "), 10, 64)
		default:
			// Cabeçalho do bloco: <sha> <orig> <final> [<n>]
			fields := strings.Fields(ln)
			if len(fields) >= 3 && len(fields[0]) >= 7 {
				if n, err := strconv.Atoi(fields[2]); err == nil {
					sha, finalLine = fields[0], n
				}
			}
		}
	}
	return result
}

// scanPath varre um arquivo ou pasta local e monta o relatório.
// ref é a data de referência (AAAA-MM-DD) para o cálculo das idades.
func scanPath(path, label, ref string) (Report, error) {
	return scanPathGit(path, label, ref, true)
}

// scanPathGit é o scanPath com o git blame ligável: a demo desliga o blame
// para ser determinística mesmo dentro de um clone (no CI, o blame dataria
// os exemplos pelo commit do upload e zeraria as idades).
func scanPathGit(path, label, ref string, useGit bool) (Report, error) {
	refTime, err := time.Parse("2006-01-02", ref)
	if err != nil {
		return Report{}, fmt.Errorf("data de referência inválida %q: use AAAA-MM-DD", ref)
	}
	info, err := os.Stat(path)
	if err != nil {
		return Report{}, fmt.Errorf("caminho não encontrado: %s", label)
	}
	base := path
	if !info.IsDir() {
		base = filepath.Dir(path)
	}

	type found struct {
		debt    Debt
		absFile string
	}
	var founds []found
	filesScanned, linesScanned := 0, 0
	var warnings []string

	scanFile := func(absFile, rel string) {
		data, err := os.ReadFile(absFile)
		if err != nil {
			warnings = append(warnings, "ilegível, pulado: "+rel)
			return
		}
		if int64(len(data)) > maxFileMB<<20 {
			warnings = append(warnings, fmt.Sprintf("grande demais (>%d MB), pulado: %s", maxFileMB, rel))
			return
		}
		if bytes.IndexByte(data, 0) >= 0 {
			warnings = append(warnings, "binário, pulado: "+rel)
			return
		}
		filesScanned++
		for i, ln := range strings.Split(string(data), "\n") {
			linesScanned++
			if len(ln) > maxLineLen {
				ln = ln[:maxLineLen]
			}
			marker, author, date, text, ok := parseMarker(ln)
			if !ok {
				continue
			}
			founds = append(founds, found{
				absFile: absFile,
				debt: Debt{
					Marker: marker, Weight: markerWeights[marker],
					File: filepath.ToSlash(rel), Line: i + 1,
					Module: moduleOf(rel), Text: text,
					Author: author, Date: date,
				},
			})
		}
	}

	if !info.IsDir() {
		scanFile(path, filepath.Base(path))
	} else {
		err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				warnings = append(warnings, "sem acesso, pulado: "+p)
				return nil
			}
			if d.IsDir() {
				name := d.Name()
				if p != path && (skipDirs[name] || strings.HasPrefix(name, ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			if filesScanned >= maxFiles {
				return filepath.SkipAll
			}
			ext := strings.ToLower(filepath.Ext(d.Name()))
			if !textExts[ext] && d.Name() != "Makefile" && d.Name() != "Dockerfile" {
				return nil
			}
			rel, _ := filepath.Rel(path, p)
			scanFile(p, rel)
			return nil
		})
		if err != nil {
			return Report{}, err
		}
		if filesScanned >= maxFiles {
			warnings = append(warnings, fmt.Sprintf("teto de %d arquivos atingido; o resto da pasta ficou fora da carta", maxFiles))
		}
	}

	// Idade e autor pelo git blame local, quando há repositório.
	// O blame manda na data; a data escrita no marcador é o reserva.
	root := ""
	if useGit {
		root = gitRoot(base)
	}
	blameCache := map[string]map[int]blameLine{}
	debts := make([]Debt, 0, len(founds))
	for _, f := range founds {
		d := f.debt
		if root != "" {
			bl, cached := blameCache[f.absFile]
			if !cached {
				bl = gitBlame(root, f.absFile)
				blameCache[f.absFile] = bl
			}
			if b, ok := bl[d.Line]; ok {
				d.Date = b.date
				d.DateFrom = "git blame"
				if b.author != "" {
					d.Author = b.author
				}
			}
		}
		if d.DateFrom == "" {
			if d.Date != "" {
				d.DateFrom = "data no marcador"
			} else {
				d.DateFrom = "sem data"
			}
		}
		if d.Author == "" {
			d.Author = "(desconhecido)"
		}
		if d.Date != "" {
			if t, err := time.Parse("2006-01-02", d.Date); err == nil {
				age := int(refTime.Sub(t).Hours() / 24)
				if age < 0 {
					age = 0
				}
				d.AgeDays = age
				d.Score = age * d.Weight
			} else {
				d.Date, d.AgeDays, d.DateFrom = "", -1, "sem data"
			}
		} else {
			d.AgeDays = -1
		}
		debts = append(debts, d)
	}

	// Ranking: idade × severidade; desempate por peso, arquivo e linha.
	sort.Slice(debts, func(i, j int) bool {
		if debts[i].Score != debts[j].Score {
			return debts[i].Score > debts[j].Score
		}
		if debts[i].Weight != debts[j].Weight {
			return debts[i].Weight > debts[j].Weight
		}
		if debts[i].File != debts[j].File {
			return debts[i].File < debts[j].File
		}
		return debts[i].Line < debts[j].Line
	})

	rep := Report{
		Source: label, RefDate: ref, GitRepo: root != "",
		FilesScanned: filesScanned, LinesScanned: linesScanned,
		Total: len(debts), ByMarker: map[string]int{},
		Debts: debts, Warnings: warnings,
	}
	if rep.Debts == nil {
		rep.Debts = []Debt{}
	}
	if rep.Warnings == nil {
		rep.Warnings = []string{}
	}
	for _, m := range markerOrder {
		rep.ByMarker[m] = 0
	}

	modMap := map[string]*ModuleStat{}
	modFiles := map[string]map[string]bool{}
	fileMap := map[string]*FileStat{}
	authorMap := map[string]*AuthorStat{}
	buckets := []AgeBucket{
		{Label: "menos de 30 dias"}, {Label: "30 a 179 dias"},
		{Label: "180 a 364 dias"}, {Label: "1 a 2 anos"},
		{Label: "mais de 2 anos"}, {Label: "sem data"},
	}
	for _, d := range debts {
		rep.ByMarker[d.Marker]++
		rep.TotalScore += d.Score
		if rep.Oldest == nil || (d.Date != "" && (rep.Oldest.Date == "" || d.Date < rep.Oldest.Date)) {
			cp := d
			rep.Oldest = &cp
		}
		ms := modMap[d.Module]
		if ms == nil {
			ms = &ModuleStat{Module: d.Module}
			modMap[d.Module] = ms
			modFiles[d.Module] = map[string]bool{}
		}
		ms.Count++
		ms.Score += d.Score
		modFiles[d.Module][d.File] = true
		if d.Date != "" && (ms.Oldest == "" || d.Date < ms.Oldest) {
			ms.Oldest = d.Date
		}
		fk := d.File
		fst := fileMap[fk]
		if fst == nil {
			fst = &FileStat{File: d.File, Module: d.Module}
			fileMap[fk] = fst
		}
		fst.Count++
		fst.Score += d.Score
		as := authorMap[d.Author]
		if as == nil {
			as = &AuthorStat{Author: d.Author}
			authorMap[d.Author] = as
		}
		as.Count++
		as.Score += d.Score
		switch {
		case d.AgeDays < 0:
			buckets[5].Count++
		case d.AgeDays < 30:
			buckets[0].Count++
		case d.AgeDays < 180:
			buckets[1].Count++
		case d.AgeDays < 365:
			buckets[2].Count++
		case d.AgeDays < 730:
			buckets[3].Count++
		default:
			buckets[4].Count++
		}
	}
	rep.AgeBuckets = buckets
	for _, ms := range modMap {
		ms.Files = len(modFiles[ms.Module])
		if rep.Total > 0 {
			ms.SharePct = float64(ms.Count) * 100 / float64(rep.Total)
		}
		rep.Modules = append(rep.Modules, *ms)
	}
	sort.Slice(rep.Modules, func(i, j int) bool {
		if rep.Modules[i].Score != rep.Modules[j].Score {
			return rep.Modules[i].Score > rep.Modules[j].Score
		}
		return rep.Modules[i].Module < rep.Modules[j].Module
	})
	for _, fst := range fileMap {
		rep.Files = append(rep.Files, *fst)
	}
	sort.Slice(rep.Files, func(i, j int) bool {
		if rep.Files[i].Score != rep.Files[j].Score {
			return rep.Files[i].Score > rep.Files[j].Score
		}
		return rep.Files[i].File < rep.Files[j].File
	})
	for _, as := range authorMap {
		rep.Authors = append(rep.Authors, *as)
	}
	sort.Slice(rep.Authors, func(i, j int) bool {
		if rep.Authors[i].Score != rep.Authors[j].Score {
			return rep.Authors[i].Score > rep.Authors[j].Score
		}
		return rep.Authors[i].Author < rep.Authors[j].Author
	})
	if rep.Modules == nil {
		rep.Modules = []ModuleStat{}
	}
	if rep.Files == nil {
		rep.Files = []FileStat{}
	}
	if rep.Authors == nil {
		rep.Authors = []AuthorStat{}
	}
	return rep, nil
}

// coordFor inventa a coordenada de carta de um baixio, de forma
// determinística a partir do arquivo e da linha: mesma dívida, mesma
// posição no mapa, em qualquer máquina.
func coordFor(file string, line int) string {
	h := 0
	for _, r := range file {
		h = (h*31 + int(r)) % 100000
	}
	latDeg := 5 + (h+line)%28
	latMin := (h/7 + line*3) % 60
	lonDeg := 34 + (h/13+line)%20
	lonMin := (h/29 + line*7) % 60
	return fmt.Sprintf("%02d°%02d′S %02d°%02d′W", latDeg, latMin, lonDeg, lonMin)
}
