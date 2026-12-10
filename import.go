package main

// Import of a project made with the previous tool: a <folder>/.eldonut directory becomes a
// <folder>/.donut one next to it. Nothing in the old directory is changed or removed; big files
// (reports, images) are shown from where they are. Running it again only adds what is new.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const oldDir = ".eldonut"

type ImportIn struct {
	Folder  string `json:"folder"`
	Lang    string `json:"lang"`
	Agents  string `json:"agents"` // folder holding the old agent files
	Team    string `json:"team"`   // team.json of the old tool, when it cannot be found
	Prefix  string `json:"prefix"`
	Session string `json:"session"`
}

type oldProject struct {
	Name, Phase, Objective, Created string
	Cycle                           int
}

type oldTask struct {
	ID, Title, Owner, Status, Detail, Created, Updated, Report, Note string
}

type oldLine struct {
	T, Agent, Title, File, Task, Type, Unit, Source, Verdict, Kind, Msg, State string
	Data                                                                       [][]any
	Scores                                                                     map[string]float64
}

type oldTeam struct {
	Bureaux []struct{ ID, Label, Blurb string }
	Agents  []struct{ ID, Label, Bureau, Model, Role string }
}

// importMark remembers what a previous import already brought in.
type importMark struct {
	Log   int               `json:"log"`
	Tasks map[string]string `json:"tasks"`
	Brief string            `json:"brief"`
}

// stamp turns "2026-01-02T15:04:05" (local time, no zone) into the format of this app.
func stamp(s string) string {
	if t, err := time.ParseInLocation("2006-01-02T15:04:05", s, time.Local); err == nil {
		return t.Format("2006-01-02T15:04:05.000Z07:00")
	}
	return s
}

func modStamp(path string) string {
	if st, err := os.Stat(path); err == nil {
		return st.ModTime().Format("2006-01-02T15:04:05.000Z07:00")
	}
	return now()
}

func readLines(path string, fn func(i int, l oldLine)) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 4<<20)
	n := 0
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var l oldLine
		if json.Unmarshal(sc.Bytes(), &l) == nil {
			fn(n, l)
		}
		n++
	}
	return n
}

// oldID gives the id an old agent takes here. The three roles this app relies on keep its names.
func oldID(id, prefix string) string {
	id = strings.TrimPrefix(strings.ReplaceAll(id, `\`, "/"), "agents/")
	switch strings.TrimPrefix(id, prefix) {
	case "chef":
		return "director"
	case "controle":
		return "quality"
	case "optimiseur":
		return "workshop"
	}
	return slug(strings.TrimPrefix(id, prefix))
}

var (
	spanRe  = regexp.MustCompile("`[^`\n]*`")
	oldCall = regexp.MustCompile(`python\s+"[^"]*donut\.py"(\s+--project\s+"[^"]*")?`)
	toolDir = regexp.MustCompile(`python\s+"([^"]*)[/\\]bin[/\\]donut\.py"`)
	itemRe  = regexp.MustCompile(`^\s*\d+[.)]\s+(.+)$`)
)

// convertPrompt keeps the instructions of an old agent and swaps the calls to the old tool for the new commands.
func convertPrompt(body, d string) string {
	q := "`"
	skip := false
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "**") { // the three blocks that only explained the old commands
			skip = strings.HasPrefix(t, "**Avant de commencer") || strings.HasPrefix(t, "**Pendant") || strings.HasPrefix(t, "**À la fin")
		} else if strings.HasPrefix(t, "#") {
			skip = false
		}
		if skip || (strings.Contains(line, "donut.py") && strings.Contains(line, " install")) {
			continue
		}
		line = spanRe.ReplaceAllStringFunc(line, func(s string) string {
			in := strings.Trim(s, "`")
			has := func(w string) bool { return strings.Contains(in, w) }
			switch {
			case strings.HasPrefix(in, "--status "):
				return q + d + " task T<n> " + strings.ReplaceAll(in, "--status panel", "--status review") + q
			case !has("donut.py"):
				return s
			case has(" score "):
				return q + d + ` deliver T<n> --to you --report --title "<ton avis en une phrase>" --note "note <globale>/10, plaisir <n>, clarté <n>, retour <n>, achat <n>" --file <ton rapport>` + q
			case has(" task set"):
				return q + d + " task T<n> --status review" + q
			case has(" image"):
				return q + d + ` deliver T<n> --more --to you --title "<titre>" --file <image>` + q
			case has(" chart"):
				return q + d + ` deliver T<n> --more --to you --title "<titre>" --note "<critère : note ; critère : note>"` + q
			case has(" report"):
				return q + d + ` deliver T<n> --to you --report --title "<titre>" --file <rapport>` + q
			case has(" status") && has("blocked"):
				return q + d + ` block T<n> "<pourquoi>"` + q
			case has(" status"):
				return q + d + ` start T<n> --steps "<étape>|<étape>"` + q
			case has(" log "):
				return q + d + " step T<n>" + q
			}
			return q + strings.TrimSpace(oldCall.ReplaceAllString(in, d)) + q
		})
		line = strings.Replace(line, " (El Donut Agents)", "", 1)
		out = append(out, strings.ReplaceAll(line, oldDir+"/BRIEF.md", ".donut/BRIEF.md"))
	}
	return strings.TrimSpace(strings.Join(out, "\n")) + "\n"
}

// frontMatter splits an agent file into its header fields and its body.
func frontMatter(s string) (map[string]string, string) {
	head := map[string]string{}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return head, s
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return head, s
	}
	for _, l := range strings.Split(s[4:4+end], "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok {
			head[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	body := s[4+end+4:]
	if i := strings.Index(body, "\n"); i >= 0 {
		body = body[i+1:]
	}
	return head, body
}

func plain(s string) string {
	return strings.TrimSpace(strings.NewReplacer("`", "", "**", "", "__", "").Replace(s))
}

// shortTitle keeps the first clause of a sentence, for a roadmap pill.
func shortTitle(s string) string {
	s = plain(s)
	for _, sep := range []string{" (", " : ", ", ", ". ", " ; "} {
		if i := strings.Index(s, sep); i >= 14 {
			s = s[:i]
		}
	}
	return cut(strings.TrimRight(s, ".:;, "), 64)
}

func chartSVG(title, unit string, data [][]any, line bool) string {
	type pt struct {
		l string
		v float64
	}
	var pts []pt
	top := 0.0
	for _, d := range data {
		if len(d) < 2 {
			continue
		}
		v, _ := d[1].(float64)
		pts = append(pts, pt{fmt.Sprint(d[0]), v})
		if v > top {
			top = v
		}
	}
	if top == 0 {
		top = 1
	}
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace
	num := func(v float64) string { return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".") }
	rowH, left, w := 34, 190, 720
	h := 64 + rowH*len(pts)
	b := &strings.Builder{}
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" font-family="-apple-system,'SF Pro Text','Segoe UI',sans-serif"><rect width="%d" height="%d" rx="18" fill="#FFF8F6"/>`, w, h, w, h)
	fmt.Fprintf(b, `<text x="24" y="34" font-size="17" font-weight="600" fill="#2A1418">%s</text>`, esc(cut(title, 70)))
	var path []string
	for i, p := range pts {
		y := 56 + i*rowH
		bw := p.v / top * float64(w-left-110)
		fmt.Fprintf(b, `<text x="%d" y="%d" font-size="13" text-anchor="end" fill="#6B5057">%s</text>`, left-12, y+16, esc(cut(p.l, 24)))
		if line {
			path = append(path, fmt.Sprintf("%.1f,%d", float64(left)+bw, y+11))
			fmt.Fprintf(b, `<circle cx="%.1f" cy="%d" r="4.5" fill="#BE0348"/>`, float64(left)+bw, y+11)
		} else {
			fmt.Fprintf(b, `<rect x="%d" y="%d" width="%.1f" height="22" rx="7" fill="#BE0348" opacity="%.2f"/>`, left, y, bw, 1-0.45*float64(i%2))
		}
		fmt.Fprintf(b, `<text x="%.1f" y="%d" font-size="13" font-weight="600" fill="#2A1418">%s %s</text>`, float64(left)+bw+10, y+16, num(p.v), esc(unit))
	}
	if line && len(path) > 1 {
		fmt.Fprintf(b, `<polyline points="%s" fill="none" stroke="#BE0348" stroke-width="2" opacity=".5"/>`, strings.Join(path, " "))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func (r *Registry) importOld(in ImportIn) (string, string, error) {
	folder, err := filepath.Abs(filepath.Clean(in.Folder))
	if err != nil {
		return "", "", err
	}
	old := filepath.Join(folder, oldDir)
	op := oldProject{}
	if err := readJSON(filepath.Join(old, "project.json"), &op); err != nil {
		return "", "", errors.New("no " + oldDir + " project in " + folder)
	}
	if in.Lang != "en" {
		in.Lang = "fr"
	}
	if in.Prefix == "" {
		in.Prefix = "donut-"
	}

	// the project: the one already in the folder, or a new one
	dir := filepath.Join(folder, ".donut")
	var l *Live
	if id, err := r.register(folder); err == nil {
		if l, err = r.get(id); err != nil {
			return "", "", err
		}
	} else {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", "", err
		}
		p := &Project{ID: rid(4), Lang: in.Lang, Stage: "ready", Created: stamp(op.Created), Usage: 2, Size: "large", Seen: now(), Folder: folder, Depth: 8,
			Q: []Question{}, Tools: []Tool{}, Tasks: []*Task{}, Packages: []*Package{}, Asks: []*Ask{}, Roadmap: []Phase{}, Inbox: []Inbox{}, Sessions: []Session{}}
		l = newLive(p)
		r.mu.Lock()
		r.live[p.ID] = l
		r.Dirs[p.ID] = dir
		r.save()
		r.mu.Unlock()
	}
	l.attach(in.Session)
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.P
	mark := importMark{Tasks: map[string]string{}}
	_ = readJSON(filepath.Join(dir, "import.json"), &mark)
	if mark.Tasks == nil {
		mark.Tasks = map[string]string{}
	}
	first := len(p.Agents) == 0
	count := map[string]int{}
	rel := func(parts ...string) string {
		return filepath.ToSlash(filepath.Join(append([]string{oldDir}, parts...)...))
	}

	if p.Name == "" {
		p.Name = op.Name
	}
	if p.Idea == "" {
		p.Idea = op.Objective
	}
	p.Stage = "ready"

	// the brief: copied, because every agent reads .donut/BRIEF.md. A copy edited here is left alone.
	if b, err := os.ReadFile(filepath.Join(old, "BRIEF.md")); err == nil {
		sum := func(x []byte) string { h := sha256.Sum256(x); return hex.EncodeToString(h[:8]) }
		dst := filepath.Join(dir, "BRIEF.md")
		if cur, err := os.ReadFile(dst); err != nil || sum(cur) == mark.Brief {
			_ = writeFile(dst, b)
			mark.Brief = sum(b)
		}
	}

	// ---- the team
	files, _ := filepath.Glob(filepath.Join(in.Agents, in.Prefix+"*.md"))
	sort.Strings(files)
	type src struct{ id, label, about, model, tools, body string }
	var found []src
	root := ""
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		head, body := frontMatter(string(b))
		s := src{id: strings.TrimSuffix(filepath.Base(f), ".md"), about: head["description"], model: head["model"], tools: head["tools"], body: body}
		for _, line := range strings.Split(body, "\n") {
			if strings.HasPrefix(line, "# ") {
				s.label = strings.TrimSpace(line[2:])
				break
			}
		}
		if m := toolDir.FindStringSubmatch(body); m != nil && root == "" {
			root = m[1]
		}
		found = append(found, s)
	}
	team := oldTeam{}
	if in.Team == "" && root != "" {
		in.Team = filepath.Join(filepath.FromSlash(root), "team.json")
	}
	if in.Team != "" {
		_ = readJSON(in.Team, &team)
	}
	info := map[string]int{}
	for i, a := range team.Agents {
		info[a.ID] = i + 1
	}
	for _, c := range team.Bureaux {
		if p.cat(slug(c.ID)) == nil {
			p.addCategory(Category{ID: slug(c.ID), Name: c.Label, Blurb: c.Blurb})
		}
	}
	coreCats, core := coreTeam(p)
	lead, shop := "lead", "atelier"
	if i := info["chef"]; i > 0 {
		lead = slug(team.Agents[i-1].Bureau)
	}
	if i := info[in.Prefix+"optimiseur"]; i > 0 {
		shop = slug(team.Agents[i-1].Bureau)
	}
	needCat := func(id string) {
		if p.cat(id) != nil {
			return
		}
		for _, c := range coreCats {
			if c.ID == id {
				p.addCategory(c)
				return
			}
		}
		p.addCategory(Category{ID: id, Name: tr(p.Lang, "Équipe", "Team")})
	}
	addCore := func(id, cat string) {
		if p.agent(id) != nil {
			return
		}
		for _, a := range core {
			if a.ID == id {
				if cat != "" {
					a.Category = cat
				}
				needCat(a.Category)
				p.addAgent(a)
			}
		}
	}
	addCore("director", lead)
	weights := map[string]int{"opus": 3, "sonnet": 2, "haiku": 1}
	for _, s := range found {
		id := oldID(s.id, in.Prefix)
		if id == "" || p.agent(id) != nil {
			continue
		}
		a := &Agent{ID: id, Role: s.label, About: s.about, Model: s.model, Pinned: true, Tools: s.tools, Weight: weights[s.model], Category: "team", Skills: []Skill{}}
		if i := info[s.id]; i > 0 {
			t := team.Agents[i-1]
			a.Role, a.Category = t.Label, slug(t.Bureau)
			if t.Role != "" {
				a.About = t.Role
			}
		}
		if a.Role == "" {
			a.Role = id
		}
		if !has([]string{"opus", "sonnet", "haiku", "inherit"}, a.Model) {
			a.Model, a.Pinned = "", false
		}
		a.Core = id == "quality" || id == "workshop"
		role, _, _ := strings.Cut(a.Role, " (")
		if a.Station = guessStation(role); a.Station == "write" { // nothing in the title: the old office says it
			a.Station = map[string]string{"direction": "planning", "lancement": "planning", "recherche": "research", "creation": "design", "production": "code", "qualite": "qa", "panel": "people", "meta": "workshop"}[a.Category]
			if a.Station == "" {
				a.Station = guessStation(a.About)
			}
		}
		if id == "quality" {
			a.Station = "qa"
		} else if id == "workshop" {
			a.Station = "workshop"
		}
		needCat(a.Category)
		p.addAgent(a)
		_ = writeFile(filepath.Join(dir, "prompts", id+".md"), []byte(convertPrompt(s.body, donutCmd())))
		count["agents"]++
	}
	addCore("reporter", lead)
	addCore("quality", "")
	addCore("workshop", "")
	if w := p.agent("workshop"); w != nil && shop == "atelier" {
		shop = w.Category
	}
	addCore("saver", shop)
	who := func(id string) string {
		if n := oldID(id, in.Prefix); p.agent(n) != nil {
			return n
		}
		return "director"
	}

	// what each agent was doing on the old board
	if first {
		states, _ := filepath.Glob(filepath.Join(old, "agents", "*.json"))
		for _, f := range states {
			var s struct{ ID, State, Task, Note, Updated string }
			if readJSON(f, &s) != nil {
				continue
			}
			a := p.agent(oldID(s.ID, in.Prefix))
			st := map[string]string{"working": "working", "waiting": "waiting", "blocked": "blocked", "done": "done"}[s.State]
			if a == nil || st == "" {
				continue
			}
			a.Status, a.Since, a.Note = st, stamp(s.Updated), s.Note
			if st == "working" {
				a.Since = now() // it gets the usual time before anybody worries
			}
			if a.Note == "" && st != "done" {
				a.Note = s.Task
			}
		}
	}

	// ---- tasks
	tasks, _ := filepath.Glob(filepath.Join(old, "tasks", "*.json"))
	sort.Strings(tasks)
	status := map[string]string{"todo": "todo", "doing": "doing", "review": "review", "panel": "review", "done": "done", "blocked": "blocked"}
	for _, f := range tasks {
		ot := oldTask{}
		if readJSON(f, &ot) != nil || ot.ID == "" {
			continue
		}
		stamp2 := ot.Updated + "|" + ot.Status
		if mark.Tasks[ot.ID] == stamp2 {
			continue
		}
		t := p.task(ot.ID)
		if t == nil {
			t = &Task{ID: ot.ID, Created: stamp(ot.Created)}
			p.Tasks = append(p.Tasks, t)
			count["tasks"]++
		} else {
			count["tasks updated"]++
		}
		t.Title, t.Detail, t.Note, t.Owner = cut(ot.Title, 120), ot.Detail, ot.Note, who(ot.Owner)
		t.Status = status[ot.Status]
		if t.Status == "" {
			t.Status = "todo"
		}
		t.Started, t.Finished = "", ""
		if t.Status != "todo" {
			t.Started = t.Created
		}
		if t.Status == "done" || t.Status == "review" {
			t.Finished = stamp(ot.Updated)
		}
		mark.Tasks[ot.ID] = stamp2
	}

	// ---- what the agents produced, shown from where it is
	known := map[string]bool{}
	for _, k := range p.Packages {
		if k.Src != "" {
			known[k.Src] = true
		}
	}
	pack := func(kind, key, agent, task, title, note, t string, report bool, paths ...string) {
		key = "old:" + kind + ":" + key
		if known[key] {
			return
		}
		k := &Package{From: who(agent), To: "you", Title: cut(title, 120), Note: note, T: t, Report: report, Src: key, Files: []File{}}
		for _, f := range paths {
			if x, err := l.file(f); err == nil {
				k.Files = append(k.Files, x)
			}
		}
		if len(k.Files) == 0 {
			return
		}
		if tk := p.task(task); tk != nil {
			k.Task = tk.ID
		}
		p.Seq++
		k.ID = "P" + itoa(p.Seq)
		p.Packages = append(p.Packages, k)
		known[key] = true
		count[kind+"s"]++
	}
	listed := map[string]bool{}
	readLines(filepath.Join(old, "reports", "index.jsonl"), func(i int, x oldLine) {
		listed[filepath.ToSlash(x.File)] = true
		pack("report", x.File, x.Agent, x.Task, x.Title, "", stamp(x.T), true, rel("reports", x.File))
	})
	_ = filepath.WalkDir(filepath.Join(old, "reports"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		f, _ := filepath.Rel(filepath.Join(old, "reports"), path)
		f = filepath.ToSlash(f)
		if !listed[f] {
			agent, _, _ := strings.Cut(f, "/")
			pack("report", f, agent, "", strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)), "", modStamp(path), true, rel("reports", f))
		}
		return nil
	})
	readLines(filepath.Join(old, "images.jsonl"), func(i int, x oldLine) {
		pack("image", x.File, x.Agent, x.Task, x.Title, "", stamp(x.T), false, rel("images", x.File))
	})
	made := func(name, text string) string {
		_ = writeFile(filepath.Join(dir, "imported", name), []byte(text))
		return filepath.ToSlash(filepath.Join(".donut", "imported", name))
	}
	readLines(filepath.Join(old, "charts.jsonl"), func(i int, x oldLine) {
		name := fmt.Sprintf("chart-%02d-%s", i+1, cut(slug(x.Title), 40))
		b := &strings.Builder{}
		fmt.Fprintf(b, "# %s\n\n| | %s |\n|---|---|\n", x.Title, x.Unit)
		for _, d := range x.Data {
			if len(d) > 1 {
				fmt.Fprintf(b, "| %v | %v |\n", d[0], d[1])
			}
		}
		if x.Source != "" {
			fmt.Fprintf(b, "\n%s : %s\n", tr(p.Lang, "Source", "Source"), x.Source)
		}
		pack("chart", x.T+x.Title, x.Agent, x.Task, x.Title, x.Source, stamp(x.T), false, made(name+".svg", chartSVG(x.Title, x.Unit, x.Data, x.Type == "line")), made(name+".md", b.String()))
	})
	readLines(filepath.Join(old, "scores.jsonl"), func(i int, x oldLine) {
		keys := make([]string, 0, len(x.Scores))
		for k := range x.Scores {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		title := tr(p.Lang, "Avis simulé", "Simulated opinion")
		if v, ok := x.Scores["note"]; ok {
			title += fmt.Sprintf(" : %v/10", v)
		}
		b := &strings.Builder{}
		fmt.Fprintf(b, "# %s\n\n%s\n\n> %s\n\n| | /10 |\n|---|---|\n", title, tr(p.Lang, "Avis d'un profil de joueur simulé par un agent. Ce n'est pas un vrai joueur.", "Opinion of a player profile simulated by an agent. Not a real player."), x.Verdict)
		for _, k := range keys {
			fmt.Fprintf(b, "| %s | %v |\n", k, x.Scores[k])
		}
		pack("score", x.T+x.Agent+x.Task, x.Agent, x.Task, title, x.Verdict, stamp(x.T), false, made(fmt.Sprintf("score-%02d-%s.md", i+1, oldID(x.Agent, in.Prefix)), b.String()))
	})

	// decisions, hand-over notes: readable in the app, and the director is told to read them
	notes, _ := filepath.Glob(filepath.Join(old, "*.md"))
	sort.Strings(notes)
	var nextUp []string
	for _, f := range notes {
		name := filepath.Base(f)
		if strings.EqualFold(name, "BRIEF.md") {
			continue
		}
		pack("doc", name, "chef", "", strings.TrimSuffix(name, ".md"), "", modStamp(f), true, rel(name))
		if !has(p.Read, rel(name)) {
			p.Read = append(p.Read, rel(name))
		}
		if b, err := os.ReadFile(f); err == nil && len(nextUp) == 0 {
			in := false
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "#") {
					h := accents.Replace(strings.ToLower(strings.TrimSpace(strings.TrimLeft(line, "# "))))
					in = strings.HasPrefix(h, "ensuite") || strings.HasPrefix(h, "la suite") || strings.HasPrefix(h, "next")
				} else if m := itemRe.FindStringSubmatch(line); in && m != nil {
					nextUp = append(nextUp, strings.TrimSpace(m[1]))
				}
			}
		}
	}
	sort.SliceStable(p.Packages, func(i, j int) bool { return p.Packages[i].T < p.Packages[j].T })

	// ---- roadmap, only when the project has none yet
	if len(p.Roadmap) == 0 {
		for c := 1; c < op.Cycle; c++ {
			p.Roadmap = append(p.Roadmap, Phase{Title: fmt.Sprintf("Cycle %d", c), Status: "done"})
		}
		title := tr(p.Lang, "En cours", "In progress")
		if op.Cycle > 0 {
			title = fmt.Sprintf("Cycle %d", op.Cycle)
		}
		if op.Phase != "" {
			title += " · " + op.Phase
		}
		p.Roadmap = append(p.Roadmap, Phase{Title: title, Goal: op.Objective, Status: "doing"})
		for _, s := range nextUp {
			p.Roadmap = append(p.Roadmap, Phase{Title: shortTitle(s), Goal: plain(s), Status: "todo"})
		}
		if p.Focus == "" {
			p.Focus = op.Objective
		}
	}

	// ---- the journal: added to the history, without any notification
	kind := map[string]string{"task": "task", "status": "step", "info": "note", "image": "package", "report": "package", "chart": "package", "score": "package", "phase": "phase", "chef": "say", "client": "you"}
	var fresh []Event
	total := readLines(filepath.Join(old, "log.jsonl"), func(i int, x oldLine) {
		if i < mark.Log || x.Msg == "" {
			return
		}
		k := kind[x.Kind]
		if k == "" {
			k = "note"
		}
		fresh = append(fresh, Event{T: stamp(x.T), Kind: k, Agent: who(x.Agent), Text: x.Msg})
	})
	if len(fresh) > 0 {
		var all []Event
		path := filepath.Join(dir, "events.jsonl")
		if f, err := os.Open(path); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(nil, 1<<20)
			for sc.Scan() {
				var e Event
				if json.Unmarshal(sc.Bytes(), &e) == nil {
					all = append(all, e)
				}
			}
			f.Close()
		}
		all = append(all, fresh...)
		sort.SliceStable(all, func(i, j int) bool { return all[i].T < all[j].T })
		b := &strings.Builder{}
		for _, e := range all {
			x, _ := json.Marshal(e)
			b.Write(x)
			b.WriteByte('\n')
		}
		if err := writeFile(path, []byte(b.String())); err != nil {
			return "", "", err
		}
		if n := len(all); n > 600 {
			all = all[n-600:]
		}
		l.Events = all
		count["journal lines"] = len(fresh)
	}
	mark.Log = total

	_ = writeJSON(filepath.Join(dir, "import.json"), mark)
	l.writeAgents()
	l.allowCommand()
	l.save()

	var parts []string
	for _, k := range []string{"agents", "tasks", "tasks updated", "reports", "images", "charts", "scores", "docs", "journal lines"} {
		if count[k] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", count[k], k))
		}
	}
	sum := "nothing new"
	if len(parts) > 0 {
		sum = strings.Join(parts, ", ")
	}
	return p.ID, fmt.Sprintf("Imported into %s: %s.\nThe old %s folder was not changed. Agent types are da-<id> in %s.\n%s", dir, sum, oldDir, filepath.Join(folder, ".claude", "agents"), l.resume()), nil
}
