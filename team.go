package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

var palette = []string{"#BE0348", "#E8590C", "#E0A100", "#2F9E44", "#0C8599", "#1C7ED6", "#6741D9", "#C2255C", "#8D6E63", "#5C6B7A"}

var stations = []string{"podium", "code", "design", "paint", "model3d", "write", "research", "data", "finance", "audio", "video", "marketing", "qa", "servers", "legal", "workshop", "meter", "lab", "people", "archive", "planning", "support", "shop"}

var hats = []string{"crown", "beret", "cap", "beanie", "hard", "headset", "detective", "grad", "wizard", "bow", "party", "toque", "tophat", "visor", "antenna", "cowboy", "propeller", "bucket", "bun", "band"}

var stationHat = map[string]string{"podium": "crown", "code": "beanie", "design": "beret", "paint": "beret", "model3d": "hard", "write": "band", "research": "detective", "data": "visor", "finance": "tophat", "audio": "headset", "video": "bucket", "marketing": "party", "qa": "cap", "servers": "propeller", "legal": "grad", "workshop": "hard", "meter": "visor", "lab": "antenna", "people": "bun", "archive": "grad", "planning": "cowboy", "support": "headset", "shop": "toque"}

var firstNames = strings.Fields("Ada Basile Capucine Dario Elio Fanny Gaspard Hana Ilan Jade Kenzo Léonie Malo Nour Oscar Paloma Quentin Rosa Sacha Tessa Ugo Violette Wassim Yuna Zadig Alba Côme Dune Eden Flore Gus Inès Jules Lou Milo Nina Otis Prune Rémi Suzie Tom Iris Noé Mina Axel Lila Theo Maya")

// modelFor turns the usage slider (0 to 4) and the weight of an agent (1 to 3) into a model and an effort.
func modelFor(usage, weight int) (string, string) {
	m := [5][3]string{
		{"haiku", "haiku", "sonnet"},
		{"haiku", "sonnet", "sonnet"},
		{"haiku", "sonnet", "opus"},
		{"sonnet", "opus", "opus"},
		{"opus", "opus", "opus"},
	}
	e := [5][3]string{
		{"low", "low", "low"},
		{"low", "low", "medium"},
		{"low", "medium", "medium"},
		{"medium", "medium", "high"},
		{"high", "high", "xhigh"},
	}
	usage, weight = clamp(usage, 0, 4), clamp(weight, 1, 3)
	return m[usage][weight-1], e[usage][weight-1]
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func tr(lang, fr, en string) string {
	if lang == "fr" {
		return fr
	}
	return en
}

// coreTeam is the part of the team every project keeps.
func coreTeam(p *Project) ([]Category, []*Agent) {
	l := p.Lang
	cats := []Category{
		{"lead", tr(l, "Direction", "Direction"), palette[0], tr(l, "Décide et répartit", "Decides and delegates")},
		{"quality", tr(l, "Qualité", "Quality"), palette[3], tr(l, "Vérifie avant toi", "Checks before you do")},
		{"atelier", tr(l, "Atelier", "Workshop"), palette[9], tr(l, "Améliore l'équipe", "Makes the team better")},
	}
	ag := []*Agent{
		{ID: "director", Role: tr(l, "Direction de projet", "Project director"), Category: "lead", Station: "podium", Hat: "crown", Weight: 3, Core: true, Model: "session",
			About: tr(l, "C'est ta conversation Claude. Elle comprend ta demande, la découpe, la confie aux bons agents et te rend compte.", "This is your Claude conversation. It understands what you ask, splits it, hands it to the right agents and reports back.")},
		{ID: "reporter", Role: tr(l, "Comptes rendus", "Reports"), Category: "lead", Station: "archive", Hat: "grad", Weight: 1, Core: true,
			About: tr(l, "Écrit un compte rendu clair à la fin de chaque phase : ce qui est fait, ce qui a été décidé, ce qui reste.", "Writes a clear report at the end of each phase: what is done, what was decided, what is left."),
			Skills: []Skill{{Name: tr(l, "Compte rendu de phase", "Phase report"), Description: tr(l, "Résumer une phase en une page lisible par tous.", "Sum up a phase on one page anyone can read."), How: splitTr(l,
				"Lire les tâches finies et les livraisons de la phase, rien d'autre.|Écrire une page : en bref, fait, décidé, à surveiller, la suite.|Lier chaque fait à son fichier. Aucun chiffre sans source.|Livrer à « you » avec --report.",
				"Read the finished tasks and deliveries of the phase, nothing else.|Write one page: in short, done, decided, to watch, next.|Link each fact to its file. No figure without a source.|Deliver to \"you\" with --report.")}}},
		{ID: "quality", Role: tr(l, "Contrôle qualité", "Quality control"), Category: "quality", Station: "qa", Hat: "cap", Weight: 3, Core: true,
			About: tr(l, "Vérifie chaque livraison contre la demande et le brief. Accepte, ou renvoie avec des retours précis.", "Checks every delivery against the request and the brief. Accepts it, or sends it back with precise feedback."),
			Skills: []Skill{{Name: tr(l, "Vérifier une livraison", "Check a delivery"), Description: tr(l, "Juger un livrable sur pièces, jamais sur description.", "Judge a deliverable on evidence, never on a description."), How: splitTr(l,
				"Ouvrir les vrais fichiers. Pour un visuel, regarder l'image ; pour du code, le lancer.|Passer chaque critère de fini et noter le résultat.|Corriger soi-même ce qui prend moins de deux minutes.|Rendre un verdict : accepté, ou à refaire avec au plus cinq retours précis.",
				"Open the real files. For a visual, look at the image; for code, run it.|Go through each acceptance criterion and note the result.|Fix anything that takes under two minutes.|Give a verdict: accepted, or redo with at most five precise points.")}}},
		{ID: "workshop", Role: tr(l, "Atelier des agents", "Agent workshop"), Category: "atelier", Station: "workshop", Hat: "hard", Weight: 2, Core: true,
			About: tr(l, "Améliore les agents et leurs savoir-faire à partir de tes commentaires et de ce qui a coincé.", "Improves agents and their skills from your comments and from what went wrong."),
			Skills: []Skill{{Name: tr(l, "Améliorer un savoir-faire", "Improve a skill"), Description: tr(l, "Changer le comportement d'un agent sans casser ce qui marche.", "Change how an agent behaves without breaking what works."), How: splitTr(l,
				"Lire le savoir-faire et le commentaire du client.|Changer le moins possible : une règle nette, un exemple, un piège à éviter.|Garder le document sous une page.|Dire en une phrase ce qui change.",
				"Read the skill and the client's comment.|Change as little as possible: one clear rule, one example, one trap to avoid.|Keep the document under a page.|Say in one sentence what changes.")}}},
		{ID: "saver", Role: tr(l, "Consommation", "Usage"), Category: "atelier", Station: "meter", Hat: "visor", Weight: 1, Core: true,
			About: tr(l, "Surveille les jetons de chaque agent et propose où économiser sans perdre en qualité.", "Watches each agent's tokens and suggests where to save without losing quality."),
			Skills: []Skill{{Name: tr(l, "Audit de consommation", "Usage audit"), Description: tr(l, "Trouver ce qui coûte trop pour ce que ça rapporte.", "Find what costs too much for what it brings."), How: splitTr(l,
				"Lancer « donut usage » : c'est la seule source de chiffres.|Comparer chaque agent à ce qu'il a livré.|Chercher les relectures inutiles, les modèles trop forts, les tâches trop vagues.|Proposer au plus trois changements, avec le gain attendu.",
				"Run \"donut usage\": it is the only source of figures.|Compare each agent with what it delivered.|Look for needless re-reading, models that are too strong, vague tasks.|Suggest at most three changes, with the expected gain.")}}},
	}
	return cats, ag
}

func splitTr(l, fr, en string) []string { return strings.Split(tr(l, fr, en), "|") }

// addCategory merges a category by id and gives it a colour nobody uses yet.
func (p *Project) addCategory(c Category) {
	if c.ID == "" {
		c.ID = slug(c.Name)
	}
	if old := p.cat(c.ID); old != nil {
		if c.Name != "" {
			old.Name = c.Name
		}
		if c.Blurb != "" {
			old.Blurb = c.Blurb
		}
		if validColor(c.Color) {
			old.Color = c.Color
		}
		return
	}
	if !validColor(c.Color) {
		used := map[string]bool{}
		for _, x := range p.Cats {
			used[x.Color] = true
		}
		c.Color = palette[len(p.Cats)%len(palette)]
		for _, h := range palette {
			if !used[h] {
				c.Color = h
				break
			}
		}
	}
	if c.Name == "" {
		c.Name = c.ID
	}
	p.Cats = append(p.Cats, c)
}

func validColor(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	return strings.Trim(strings.ToLower(c[1:]), "0123456789abcdef") == ""
}

// addAgent fills what is missing: name, desk, hat, model.
func (p *Project) addAgent(a *Agent) *Agent {
	if a.ID == "" {
		a.ID = a.Role
	}
	a.ID = slug(a.ID)
	if old := p.agent(a.ID); old != nil {
		if a.Role != "" {
			old.Role = a.Role
		}
		if a.Name != "" {
			old.Name = a.Name
		}
		if a.About != "" {
			old.About = a.About
		}
		if p.cat(a.Category) != nil {
			old.Category = a.Category
		}
		if has(stations, a.Station) {
			old.Station = a.Station
		}
		if has(hats, a.Hat) {
			old.Hat = a.Hat
		}
		if a.Weight > 0 {
			old.Weight = a.Weight
		}
		if len(a.Skills) > 0 {
			old.Skills = a.Skills
		}
		if len(a.MCP) > 0 {
			old.MCP, old.Tools = a.MCP, ""
		}
		a = old
	} else {
		if p.cat(a.Category) == nil {
			if a.Category == "" && len(p.Cats) > 0 {
				a.Category = p.Cats[0].ID
			} else {
				p.addCategory(Category{ID: slug(a.Category), Name: a.Category})
				a.Category = slug(a.Category)
			}
		}
		if !has(stations, a.Station) {
			a.Station = "write"
		}
		if a.Name == "" {
			used := map[string]bool{}
			for _, x := range p.Agents {
				used[x.Name] = true
			}
			for _, i := range rand.Perm(len(firstNames)) {
				if !used[firstNames[i]] {
					a.Name = firstNames[i]
					break
				}
			}
		}
		if a.Weight == 0 {
			a.Weight = 2
		}
		a.Status = "idle"
		p.Agents = append(p.Agents, a)
	}
	if !has(hats, a.Hat) || (a.Hat != "crown" && p.hatUsed(a)) {
		a.Hat = p.freeHat(a)
	}
	if a.Model != "session" && !a.Pinned {
		a.Model, a.Effort = modelFor(p.Usage, a.Weight)
	}
	return a
}

func (p *Project) hatUsed(a *Agent) bool {
	for _, x := range p.Agents {
		if x != a && x.Hat == a.Hat {
			return true
		}
	}
	return false
}

func (p *Project) freeHat(a *Agent) string {
	want := stationHat[a.Station]
	probe := &Agent{Hat: want}
	if want != "" && !p.hatUsed(probe) {
		return want
	}
	for _, h := range hats {
		if h != "crown" && !p.hatUsed(&Agent{Hat: h}) {
			return h
		}
	}
	if want == "" || want == "crown" {
		return "cap"
	}
	return want
}

func (p *Project) applyUsage() {
	for _, a := range p.Agents {
		if a.Model != "session" && !a.Pinned {
			a.Model, a.Effort = modelFor(p.Usage, a.Weight)
		}
	}
}

// ---------------------------------------------------------------- files for Claude Code

const marker = "<!-- donut-agents: generated, edit it from the app -->"

func skillDoc(s Skill) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "# %s\n\n%s\n", s.Name, s.Description)
	if len(s.How) > 0 {
		b.WriteString("\n")
		for i, h := range s.How {
			fmt.Fprintf(b, "%d. %s\n", i+1, h)
		}
	}
	return b.String()
}

// writeSkills creates the document of each skill once. After that the document belongs to the user and the workshop.
func (l *Live) writeSkills(a *Agent) {
	for i := range a.Skills {
		s := &a.Skills[i]
		if s.File == "" {
			s.File = a.ID + "/" + slug(s.Name) + ".md"
		}
		path := filepath.Join(l.dir(), "skills", filepath.FromSlash(s.File))
		if _, err := os.Stat(path); err != nil {
			_ = writeFile(path, []byte(skillDoc(*s)))
		}
	}
}

// writeAgents mirrors the team as Claude Code subagents: <folder>/.claude/agents/da-<id>.md
func (l *Live) writeAgents() {
	p := l.P
	if p.Folder == "" {
		return
	}
	l.writeSettings()
	dir := filepath.Join(p.Folder, ".claude", "agents")
	keep := map[string]bool{}
	for _, a := range p.Agents {
		l.writeSkills(a)
		if a.Model == "session" {
			continue
		}
		name := "da-" + a.ID + ".md"
		keep[name] = true
		path := filepath.Join(dir, name)
		if old, err := os.ReadFile(path); err == nil && !strings.Contains(string(old), marker) {
			continue // somebody else's file
		}
		_ = writeFile(path, []byte(l.agentDoc(a)))
	}
	if list, err := os.ReadDir(dir); err == nil {
		for _, f := range list {
			if strings.HasPrefix(f.Name(), "da-") && !keep[f.Name()] {
				path := filepath.Join(dir, f.Name())
				if old, err := os.ReadFile(path); err == nil && strings.Contains(string(old), marker) {
					os.Remove(path)
				}
			}
		}
	}
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, `"`, "'")), " ")
}

func (l *Live) agentDoc(a *Agent) string {
	p, d := l.P, donutCmd()
	b := &strings.Builder{}
	fmt.Fprintf(b, "---\nname: da-%s\ndescription: \"%s. %s\"\nmodel: %s\n", a.ID, oneLine(a.Role), oneLine(a.About), a.Model)
	if a.Effort != "" && a.Model != "haiku" {
		fmt.Fprintf(b, "effort: %s\n", a.Effort)
	}
	if tools := l.toolsFor(a); tools != "" { // only what it uses: every MCP tool otherwise costs ~70k tokens per launch
		fmt.Fprintf(b, "tools: %s\n", tools)
	}
	if own, err := os.ReadFile(filepath.Join(l.dir(), "prompts", a.ID+".md")); err == nil { // instructions kept from an import
		fmt.Fprintf(b, "---\n%s\n\n%s", marker, own)
	} else {
		fmt.Fprintf(b, "---\n%s\n\n# %s\n\n%s\n", marker, a.Role, a.About)
	}
	if len(a.Skills) > 0 {
		b.WriteString("\n## Skills\nRead the one you need, when you need it:\n")
		for _, s := range a.Skills {
			fmt.Fprintf(b, "- `.donut/skills/%s`: %s\n", s.File, s.Description)
		}
	}
	lang := tr(p.Lang, "French", "English")
	fmt.Fprintf(b, `
## How you work
You are one agent of a team. You get a task number. Do that task, nothing more.

1. %[1]sstart T<n> --steps "first step|second step|third step"%[1]s prints the task, what to read and when it counts as done.
2. After each step: %[1]sstep T<n>%[1]s.
3. When done: %[1]sdeliver T<n> --to <agent id or you> --title "..." --note "one or two sentences" --file <path> [--file <path>]%[1]s. Add %[1]s--report%[1]s for a report.
4. Stuck on something only the client can settle: %[1]sblock T<n> "why"%[1]s, then stop.

These are sub-commands of %[1]s%[2]s%[1]s (run from the project folder, %[3]s).

## Rules
- Read only the files named in the task, plus what they point to. No exploring for comfort: every token counts.
- If the task needs a tool you do not have, block it at once with the reason "missing tool: <name>". The director gives it to you.
- A long file: list its headings first (grep "^#"), then read only the part you need (offset, limit).
- Everything you read stays in your context and is re-read on each later call. Prefer a text check (console, logs, a value) to a screenshot; take a screenshot only to judge a result, at the smallest size that shows it, and at most 3 per task unless judging the look is the task itself.
- Your final reply is read by the director, whose every call re-reads it: 5 lines at most. The detail goes in the delivered file.
- Put your files in the project folder. Never touch another agent's work without a task that says so.
- "Done" means you saw it work. Say what you could not check.
- No invented figure or source. No key, password or personal detail in a file.
- Publish nothing, spend nothing, send nothing outside unless the task says the client agreed.
- Everything the client reads is in %[4]s: plain words, short sentences.
- Your final answer to the director: three lines at most. The delivery holds the rest.
`, "`", d, p.Folder, lang)
	return b.String()
}
