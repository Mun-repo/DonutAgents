package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Act is one change asked by the web app or by the command line.
type Act struct {
	Do     string   `json:"do"`
	ID     string   `json:"id"`
	To     string   `json:"to"`
	Text   string   `json:"text"`
	Name   string   `json:"name"`
	Color  string   `json:"color"`
	Blurb  *string  `json:"blurb"`
	Role   string   `json:"role"`
	About  string   `json:"about"`
	Cat    string   `json:"category"`
	Hat    string   `json:"hat"`
	Model  string   `json:"model"`
	Effort string   `json:"effort"`
	Title  string   `json:"title"`
	Note   string   `json:"note"`
	Accept string   `json:"accept"`
	Status string   `json:"status"`
	Goal   string   `json:"goal"`
	File   string   `json:"file"`
	Mode   string   `json:"mode"`
	N      int      `json:"n"`
	Report bool     `json:"report"`
	More   bool     `json:"more"`
	List   []string `json:"list"`
	Files  []string `json:"files"`
	After  []string `json:"after"`
	Read   []string `json:"read"`
	Body   string   `json:"body"` // raw JSON sent by Claude
}

func (p *Project) say(fr, en string) string { return tr(p.Lang, fr, en) }

func cut(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		return strings.TrimSpace(string(r[:n-1])) + "…"
	}
	return string(r)
}

func parse(body string, v any) error {
	body = strings.TrimSpace(strings.TrimPrefix(body, "\xef\xbb\xbf"))
	if err := json.Unmarshal([]byte(body), v); err != nil {
		return fmt.Errorf("this JSON cannot be read: %w", err)
	}
	return nil
}

// do applies an action and returns a short text for the command line.
func (l *Live) do(a Act) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out, err := l.apply(a)
	if err != nil {
		return "", err
	}
	l.save()
	return out, nil
}

const again = "Now run `wait` again."

func (l *Live) apply(a Act) (string, error) {
	p := l.P
	switch a.Do {

	// ---- first steps, from the web app
	case "lang":
		if a.Text == "fr" || a.Text == "en" {
			p.Lang = a.Text
		}
	case "idea":
		if strings.TrimSpace(a.Text) == "" {
			return "", errors.New("empty idea")
		}
		changed := p.Idea != strings.TrimSpace(a.Text)
		p.Idea, p.Stage = strings.TrimSpace(a.Text), "name"
		if changed {
			p.Q, p.Names, p.Tools = nil, nil, nil
			l.tell("idea", "", p.Idea, nil)
		}
	case "name":
		if p.Name = cut(a.Text, 60); p.Name == "" {
			return "", errors.New("empty name")
		}
		if p.Stage == "name" {
			p.Stage = "depth"
		}
	case "depth":
		if a.Mode == "describe" {
			p.Brief = strings.TrimSpace(a.Text)
			p.Depth, p.Stage = 0, "tools"
			l.tell("described", "", "", nil)
			break
		}
		p.Depth, p.Stage = clamp(a.N, 8, 200), "questions"
		if len(p.Q) > 0 && len(p.Q) < p.Depth {
			l.tell("questions", "", "", nil)
		}
	case "answer":
		for i := range p.Q {
			if p.Q[i].ID != a.ID {
				continue
			}
			q := &p.Q[i]
			q.Answer, q.Free, q.Skipped = a.List, strings.TrimSpace(a.Text), a.Mode == "skip"
			if len(p.Q)-i-1 == 5 && len(p.Q) < p.Depth {
				l.tell("questions", "", "", nil)
			}
		}
	case "answers.done":
		p.Stage = "tools"
		l.tell("answered", "", "", nil)
	case "tools":
		l.pickTools(a)
		if p.Stage == "tools" {
			p.Stage = "usage"
		}
	case "usage":
		p.Usage = clamp(a.N, 0, 4)
		p.applyUsage()
		if p.Stage == "usage" {
			p.Stage = "folder"
		} else if p.Stage == "ready" {
			l.writeAgents()
		}
	case "folder":
		return "", l.moveTo(a.Text)
	case "size":
		p.Size, p.Stage = a.Text, "team"
		cats, ag := coreTeam(p)
		for _, c := range cats {
			p.addCategory(c)
		}
		for _, x := range ag {
			p.addAgent(x)
		}
		l.tell("team", "", "", nil)
	case "stage":
		order := []string{"idea", "name", "depth", "questions", "tools", "usage", "folder", "size", "team"}
		if p.Stage != "ready" && has(order, a.Text) {
			p.Stage = a.Text
		}
	case "launch":
		p.Stage = "ready"
		l.writeAgents()
		l.allowCommand()
		l.event("phase", "director", p.say("Le projet démarre.", "The project starts."), "", false)
		l.tell("launch", "", "", nil)

	// ---- what Claude prepares
	case "kickoff":
		var k struct {
			Names     []string
			Questions []Question
			Tools     []Tool
		}
		if err := parse(a.Body, &k); err != nil {
			return "", err
		}
		p.Names, p.Tools = k.Names, nil
		for _, t := range k.Tools {
			t.Suggested, t.Picked = true, false
			p.Tools = append(p.Tools, t)
		}
		n := l.addQuestions(k.Questions)
		if p.Stage == "questions" && len(p.Q) < p.Depth {
			l.tell("questions", "", "", nil)
		}
		return fmt.Sprintf("ok, %d questions. %s", n, again), nil
	case "questions":
		var q []Question
		if err := parse(a.Body, &q); err != nil {
			return "", err
		}
		n := l.addQuestions(q)
		return fmt.Sprintf("ok, %d added, %d in total of %d wanted. %s", n, len(p.Q), p.Depth, again), nil
	case "team":
		return l.teamUp(a.Body)
	case "agent":
		x := &Agent{}
		if err := parse(a.Body, x); err != nil {
			return "", err
		}
		x.Model, x.Effort, x.Core, x.Status = "", "", false, ""
		x = p.addAgent(x)
		if x.Status == "hiring" {
			x.Status = "idle"
		}
		if p.Stage == "ready" {
			l.writeAgents()
		}
		l.event("team", x.ID, p.say("rejoint l'équipe.", "joins the team."), "", false)
		return "ok: da-" + x.ID + ". " + again, nil
	case "roadmap":
		var r []Phase
		if err := parse(a.Body, &r); err != nil {
			return "", err
		}
		l.setRoadmap(r)
	case "phase":
		return l.phase(a)

	// ---- work
	case "task.add":
		if p.agent(a.To) == nil {
			return "", fmt.Errorf("no agent %q. Team: %s", a.To, strings.Join(p.ids(), ", "))
		}
		p.Seq++
		t := &Task{ID: "T" + itoa(p.Seq), Title: cut(a.Title, 120), Detail: a.Text, Accept: a.Accept, Owner: a.To, Status: "todo", After: a.After, Read: a.Read, Created: now()}
		p.Tasks = append(p.Tasks, t)
		l.event("task", t.Owner, t.Title, t.ID, false)
		if t.Owner == "director" {
			return t.ID, nil
		}
		return t.ID + " → " + l.launch(t), nil
	case "task.set":
		t := p.task(a.ID)
		if t == nil {
			return "", errors.New("no task " + a.ID)
		}
		if a.Title != "" {
			t.Title = a.Title
		}
		if a.Text != "" {
			t.Detail = a.Text
		}
		if a.Note != "" {
			t.Note = a.Note
		}
		if a.To != "" && p.agent(a.To) != nil {
			t.Owner = a.To
		}
		if a.Status != "" {
			l.setTask(t, a.Status)
		}
		if t.Status != "done" && t.Status != "cancelled" {
			return t.ID + " → " + l.launch(t), nil // the call to (re)launch its agent
		}
	case "start":
		return l.start(a)
	case "step":
		out, err := l.step(a)
		if t := p.task(a.ID); err == nil && t != nil {
			out += l.heavyNote(t)
		}
		return out, err
	case "relay":
		t := p.task(a.ID)
		if t == nil {
			return "", errors.New("no task " + a.ID)
		}
		k := Act{ID: t.ID, To: t.Owner, Title: p.say("Relais : ", "Hand-over: ") + t.Title, Note: a.Note, Files: a.Files, More: true}
		if _, err := l.deliver(k); err != nil {
			return "", err
		}
		l.setAgent(t.Owner, "waiting", "")
		l.event("relay", t.Owner, p.say("Passe le relais à un agent neuf, pour économiser.", "Hands over to a fresh agent, to save tokens."), t.ID, false)
		l.tell("relay", t.Owner, a.Note, map[string]any{"task": t.ID, "launch": l.launch(t)})
		return "ok. Stop now: the director relaunches a fresh agent with your note.", nil
	case "trim":
		return l.trim(a.Mode == "dry"), nil
	case "agent.tools":
		x := p.agent(a.ID)
		if x == nil {
			return "", errors.New("no agent " + a.ID)
		}
		if a.Mode == "all" {
			x.Tools, x.MCP = "*", nil
		} else {
			x.MCP = a.List
			x.Tools = toolList(x.Station, a.List)
		}
		l.writeAgents()
		if s := l.toolsFor(x); s != "" {
			return x.ID + " tools: " + s, nil
		}
		return x.ID + " keeps every tool", nil
	case "deliver":
		return l.deliver(a)
	case "block":
		t := p.task(a.ID)
		if t == nil {
			return "", errors.New("no task " + a.ID)
		}
		t.Note = a.Text
		l.setTask(t, "blocked")
		return "ok. Stop here and tell the director why.", nil
	case "say":
		who := a.ID
		if who == "" {
			who = "director"
		}
		l.event("say", who, a.Text, "", a.Mode == "notify")
	case "ask":
		return l.ask(a)

	// ---- from the workspace
	case "message":
		if strings.TrimSpace(a.Text) == "" {
			return "", errors.New("empty message")
		}
		l.event("you", a.To, a.Text, "", false)
		l.tell("message", a.To, a.Text, nil)
	case "verdict":
		for _, k := range p.Packages {
			if k.ID == a.ID {
				k.Verdict, k.Feedback, k.Open = a.Mode, a.Text, false
				word := p.say("Validé : ", "Approved: ")
				if a.Mode == "redo" {
					word = p.say("À refaire : ", "Redo: ")
				}
				l.event("verdict", k.From, word+k.Title, k.ID, false)
				l.tell("verdict", k.From, a.Text, map[string]any{"package": k.ID, "title": k.Title, "verdict": a.Mode, "task": k.Task})
			}
		}
	case "opened":
		for _, k := range p.Packages {
			if k.ID == a.ID && k.To == "you" {
				k.Open = false
			}
		}
	case "ask.answer":
		for _, k := range p.Asks {
			if k.ID == a.ID && k.Answer == "" {
				k.Answer = a.Text
				l.event("you", k.From, a.Text, k.ID, false)
				l.tell("answer", k.From, a.Text, map[string]any{"question": k.Q})
			}
		}
	case "cat":
		if a.ID == "" {
			p.addCategory(Category{Name: cut(a.Name, 40), Color: a.Color})
			break
		}
		c := p.cat(a.ID)
		if c == nil {
			return "", errors.New("no category " + a.ID)
		}
		if strings.TrimSpace(a.Name) != "" {
			c.Name = cut(a.Name, 40)
		}
		if validColor(a.Color) {
			c.Color = a.Color
		}
		if a.Blurb != nil {
			c.Blurb = cut(*a.Blurb, 90)
		}
	case "agent.edit":
		return l.editAgent(a)
	case "agent.new":
		x := &Agent{Name: cut(a.Name, 30), Role: cut(a.Role, 60), About: strings.TrimSpace(a.About), Category: a.Cat, Station: guessStation(a.Role + " " + a.About)}
		if x.Role == "" {
			return "", errors.New("the role is missing")
		}
		if x.About == "" {
			x.About = x.Role
		}
		if p.agent(slug(x.Role)) != nil {
			x.ID = slug(x.Role) + "-" + rid(1)
		}
		x = p.addAgent(x)
		x.Status, x.Since = "hiring", now()
		if p.Stage == "ready" {
			l.writeAgents()
		}
		l.tell("hire", x.ID, "", map[string]any{"role": x.Role, "about": x.About, "category": x.Category})
	case "agent.remove":
		for i, x := range p.Agents {
			if x.ID != a.ID || x.Core {
				continue
			}
			p.Agents = append(p.Agents[:i], p.Agents[i+1:]...)
			for _, t := range p.Tasks {
				if t.Owner == a.ID && t.Status != "done" {
					t.Owner, t.Status = "director", "todo"
				}
			}
			if p.Stage == "ready" {
				l.writeAgents()
			}
			break
		}
	case "skill.save":
		path, err := l.skillPath(a.ID, a.File)
		if err != nil {
			return "", err
		}
		if err := writeFile(path, []byte(a.Text)); err != nil {
			return "", err
		}
		l.event("skill", a.ID, p.say("Savoir-faire modifié : ", "Skill edited: ")+strings.TrimSuffix(filepath.Base(a.File), ".md"), "", false)
	case "skill.comment":
		if _, err := l.skillPath(a.ID, a.File); err != nil {
			return "", err
		}
		l.event("you", "workshop", a.Text, "", false)
		l.tell("skill", a.ID, a.Text, map[string]any{"file": ".donut/skills/" + a.File})
	case "skill.add":
		x := p.agent(a.ID)
		if x == nil || strings.TrimSpace(a.Name) == "" {
			return "", errors.New("no agent, or no name")
		}
		x.Skills = append(x.Skills, Skill{Name: cut(a.Name, 60), Description: cut(a.Text, 200)})
		l.writeSkills(x)
		l.writeAgents()
		s := x.Skills[len(x.Skills)-1]
		l.tell("skill.new", a.ID, a.Text, map[string]any{"file": ".donut/skills/" + s.File, "name": s.Name})
	case "pause":
		p.Paused = a.Mode != "off"
		if p.Paused {
			l.event("phase", "director", p.say("Projet en pause.", "Project paused."), "", false)
			l.tell("pause", "", "", nil)
		} else {
			l.event("phase", "director", p.say("Le projet reprend.", "The project resumes."), "", false)
			l.tell("resume", "", "", nil)
		}
	case "seen":
		p.Seen = now()
	default:
		return "", errors.New("unknown action: " + a.Do)
	}
	return "ok", nil
}

// launch is the call the director makes to put an agent on a task.
func (l *Live) launch(t *Task) string {
	p := l.P
	agent := "Agent(subagent_type=\"da-" + t.Owner + "\", description=\"" + p.label(t.Owner) + "\", prompt=\"" + t.ID + "\", run_in_background=true)"
	if !prefs().Sessions {
		return "launch: " + agent
	}
	a, extra := p.agent(t.Owner), ""
	if a != nil && has([]string{"opus", "sonnet", "haiku"}, a.Model) {
		extra += ", model=<the latest " + a.Model + " model id>"
	}
	if a != nil && a.Effort != "" {
		extra += ", effort=\"" + a.Effort + "\""
	}
	folder := strings.ReplaceAll(p.Folder, "\\", "/")
	return fmt.Sprintf(`launch it as its own session, so the client sees it by name in Claude's list (the client turned this on in the app).
start_session is usually a deferred tool: if it is not loaded, first call ToolSearch(query="select:mcp__ccd_session__start_session"), alone. Then:
start_session(initiation="user_asked", context="fresh", title=%q, name=%q, use_worktree=false, wake_when_done=true%s,
  prompt="You are the agent da-%s of this project. Read %s/.claude/agents/da-%s.md and follow it exactly. Your task is %s: begin with %s start %s",
  background="Project %s, run with Donut Agents in %s. The director, the session that started you, splits the work; the client follows it in the Donut Agents app. Do only your task, deliver it, then stop.")
When it reports back and its delivery is checked: archive_session it, so it leaves the list.
Use this instead only if ToolSearch does not find start_session, or if start_session refuses: %s`,
		p.label(t.Owner), slug(t.Owner+"-"+t.ID), extra, t.Owner, folder, t.Owner, t.ID, donutCmd(), t.ID, oneLine(p.Name), folder, agent)
}

// label is how an agent shows in Claude's list of running agents: its first name, then its job.
func (p *Project) label(id string) string {
	a := p.agent(id)
	if a == nil {
		return id
	}
	role, _, _ := strings.Cut(a.Role, " (")
	if a.Name == "" {
		return cut(oneLine(role), 40)
	}
	return cut(oneLine(a.Name+" · "+role), 40)
}

func (p *Project) ids() []string {
	var out []string
	for _, a := range p.Agents {
		out = append(out, a.ID)
	}
	return out
}

func (l *Live) pickTools(a Act) {
	p := l.P
	known := map[string]Tool{}
	for _, t := range p.Tools {
		known[strings.ToLower(t.Name)] = t
	}
	for i := range p.Tools {
		p.Tools[i].Picked = false
	}
	names := append([]string{}, a.List...)
	for _, n := range strings.Split(a.Text, ",") {
		if n = cut(n, 50); n != "" {
			names = append(names, n)
		}
	}
	for _, n := range names {
		if _, ok := known[strings.ToLower(n)]; !ok {
			p.Tools = append(p.Tools, Tool{Name: n})
			known[strings.ToLower(n)] = Tool{Name: n}
		}
		for i := range p.Tools {
			if strings.EqualFold(p.Tools[i].Name, n) {
				p.Tools[i].Picked = true
			}
		}
	}
}

func (l *Live) teamUp(body string) (string, error) {
	p := l.P
	var t struct {
		Categories []Category
		Agents     []*Agent
		Roadmap    []Phase
	}
	if err := parse(body, &t); err != nil {
		return "", err
	}
	for _, c := range t.Categories {
		p.addCategory(c)
	}
	for _, x := range t.Agents {
		x.Model, x.Effort, x.Core, x.Status = "", "", false, ""
		p.addAgent(x)
	}
	if len(t.Roadmap) > 0 {
		l.setRoadmap(t.Roadmap)
	}
	if p.Stage == "ready" {
		l.writeAgents()
	}
	return fmt.Sprintf("ok, %d agents in the team. %s", len(p.Agents), again), nil
}

func (l *Live) editAgent(a Act) (string, error) {
	p := l.P
	x := p.agent(a.ID)
	if x == nil {
		return "", errors.New("no agent " + a.ID)
	}
	if v := cut(a.Name, 30); v != "" {
		x.Name = v
	}
	if v := cut(a.Role, 60); v != "" {
		x.Role = v
	}
	if v := strings.TrimSpace(a.About); v != "" {
		x.About = v
	}
	if has(hats, a.Hat) {
		x.Hat = a.Hat
	}
	if p.cat(a.Cat) != nil {
		x.Category = a.Cat
	}
	if x.Model != "session" {
		if has([]string{"haiku", "sonnet", "opus", "fable", "inherit"}, a.Model) {
			x.Model, x.Pinned = a.Model, true
		} else if a.Model == "auto" {
			x.Pinned = false
			x.Model, x.Effort = modelFor(p.Usage, x.Weight)
		}
		if has([]string{"low", "medium", "high", "xhigh", "max"}, a.Effort) {
			x.Effort, x.Pinned = a.Effort, true
		}
	}
	if p.Stage == "ready" {
		l.writeAgents()
	}
	return "ok", nil
}

func (l *Live) ask(a Act) (string, error) {
	p := l.P
	k := &Ask{}
	if a.Body != "" {
		if err := parse(a.Body, k); err != nil {
			return "", err
		}
	} else {
		k.Q = a.Text
		for _, o := range a.List {
			k.Options = append(k.Options, Option{Label: o})
		}
	}
	if k.Q == "" {
		return "", errors.New("empty question")
	}
	if k.From = a.ID; p.agent(k.From) == nil {
		k.From = "director"
	}
	for i := range k.Options {
		if im := k.Options[i].Image; im != "" {
			f, err := l.file(im)
			if err != nil {
				return "", err
			}
			k.Options[i].Image = f.Path
		}
	}
	p.Seq++
	k.ID, k.Answer, k.T = "A"+itoa(p.Seq), "", now()
	p.Asks = append(p.Asks, k)
	l.event("ask", k.From, k.Q, k.ID, true)
	return k.ID + ": the answer comes through `wait`.", nil
}

func (l *Live) addQuestions(qs []Question) int {
	n := 0
	for _, q := range qs {
		dup := strings.TrimSpace(q.Q) == ""
		for _, o := range l.P.Q {
			dup = dup || strings.EqualFold(o.Q, q.Q)
		}
		if dup {
			continue
		}
		l.P.Seq++
		l.P.Q = append(l.P.Q, Question{ID: "Q" + itoa(l.P.Seq), Q: q.Q, Why: q.Why, Options: q.Options, Multi: q.Multi})
		n++
	}
	return n
}

func (l *Live) setRoadmap(r []Phase) {
	for i := range r {
		if r[i].Status == "" {
			r[i].Status = "todo"
		}
	}
	l.P.Roadmap = r
}

func (l *Live) phase(a Act) (string, error) {
	p := l.P
	if a.N < 1 || a.N > len(p.Roadmap)+1 {
		return "", fmt.Errorf("phase %d does not exist (there are %d). Add the next one with --title", a.N, len(p.Roadmap))
	}
	if a.N == len(p.Roadmap)+1 {
		if a.Title == "" {
			return "", errors.New("a new phase needs --title")
		}
		p.Roadmap = append(p.Roadmap, Phase{Title: a.Title, Goal: a.Goal})
	}
	for i := range p.Roadmap {
		switch {
		case i < a.N-1 || (i == a.N-1 && a.Status == "done"):
			p.Roadmap[i].Status = "done"
			for j := range p.Roadmap[i].Steps {
				p.Roadmap[i].Steps[j].Done = true
			}
		case i == a.N-1:
			p.Roadmap[i].Status = "doing"
		default:
			p.Roadmap[i].Status = "todo"
		}
	}
	if a.Text != "" {
		p.Focus = cut(a.Text, 120)
	}
	ph := p.Roadmap[a.N-1]
	if ph.Status == "done" {
		l.event("phase", "director", p.say("Phase terminée : ", "Phase finished: ")+ph.Title, "", true)
	} else {
		l.event("phase", "director", p.say("Nouvelle phase : ", "New phase: ")+ph.Title, "", false)
	}
	return "ok", nil
}

func (l *Live) setAgent(id, status, note string) {
	if x := l.P.agent(id); x != nil && (x.Status != status || x.Note != note) {
		x.Status, x.Note, x.Since = status, note, now()
	}
}

func (l *Live) setTask(t *Task, status string) {
	if !has([]string{"todo", "doing", "review", "done", "blocked"}, status) {
		return
	}
	was := t.Status
	t.Status = status
	if status == "doing" && was != "doing" {
		t.Spent0 = l.spent(t.Owner) - t.Tokens // a task picked up again adds to what it already cost
	} else if was == "doing" && status != "doing" {
		if n := l.spent(t.Owner) - t.Spent0; n > 0 {
			t.Tokens = n
		}
	}
	switch status {
	case "doing":
		if t.Started == "" {
			t.Started = now()
		}
		t.Finished = ""
		l.setAgent(t.Owner, "working", "")
	case "done", "review":
		t.Finished = now()
		for i := range t.Steps {
			t.Steps[i].Done = true
		}
		busy := false
		for _, o := range l.P.Tasks {
			busy = busy || (o.Owner == t.Owner && o.Status == "doing")
		}
		if !busy {
			l.setAgent(t.Owner, "done", "")
		}
		if status == "done" && was != "done" {
			l.event("done", t.Owner, t.Title, t.ID, true)
		}
	case "blocked":
		l.setAgent(t.Owner, "blocked", t.Note)
		l.event("blocked", t.Owner, t.Note, t.ID, true)
	}
}

func (l *Live) step(a Act) (string, error) {
	t := l.P.task(a.ID)
	if t == nil {
		return "", errors.New("no task " + a.ID)
	}
	if a.Text != "" {
		t.Steps = append(t.Steps, Step{T: cut(a.Text, 120)})
		return "added", nil
	}
	for i := range t.Steps {
		if t.Steps[i].Done {
			continue
		}
		t.Steps[i].Done = true
		l.event("step", t.Owner, t.Steps[i].T, t.ID, false)
		if i+1 < len(t.Steps) {
			return "next: " + t.Steps[i+1].T, nil
		}
		break
	}
	return "all steps done: deliver", nil
}

func (l *Live) start(a Act) (string, error) {
	p := l.P
	t := p.task(a.ID)
	if t == nil {
		return "", errors.New("no task " + a.ID)
	}
	if len(a.List) > 0 {
		t.Steps = nil
		for _, s := range a.List {
			if s = strings.TrimSpace(s); s != "" {
				t.Steps = append(t.Steps, Step{T: cut(s, 120)})
			}
		}
	}
	l.setTask(t, "doing")
	b := &strings.Builder{}
	fmt.Fprintf(b, "%s: %s\n", t.ID, t.Title)
	if t.Detail != "" {
		fmt.Fprintf(b, "%s\n", t.Detail)
	}
	if t.Accept != "" {
		fmt.Fprintf(b, "Counts as done when: %s\n", t.Accept)
	}
	if p.Focus != "" {
		fmt.Fprintf(b, "Current goal of the team: %s\n", p.Focus)
	}
	fmt.Fprintf(b, "Project: %s. Brief: .donut/BRIEF.md (read it if you need context)\n", p.Name)
	for _, f := range t.Read {
		fmt.Fprintf(b, "Read: %s\n", f)
	}
	for _, k := range p.Packages { // what other agents left on this desk
		fresh := k.To == t.Owner && k.Open
		for _, id := range t.After {
			fresh = fresh || strings.EqualFold(k.Task, id)
		}
		if !fresh {
			continue
		}
		fmt.Fprintf(b, "Received from %s: %s. %s\n", k.From, k.Title, k.Note)
		for _, f := range k.Files {
			fmt.Fprintf(b, "  - %s\n", f.Path)
		}
		if k.To == t.Owner {
			k.Open = false
		}
	}
	if t.Note != "" {
		fmt.Fprintf(b, "Note: %s\n", t.Note)
	}
	if len(t.Steps) == 0 {
		fmt.Fprintf(b, "Now give your steps: start %s --steps \"a|b|c\"\n", t.ID)
	}
	return b.String(), nil
}

// file records a file; one that lives outside the project is copied into .donut/files.
func (l *Live) file(path string) (File, error) {
	p := l.P
	full, err := inside(p.Folder, path)
	if err != nil {
		if !filepath.IsAbs(path) {
			return File{}, fmt.Errorf("file not found: %s", path)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return File{}, err
		}
		copied := filepath.Join(l.dir(), "files", rid(2)+"-"+filepath.Base(path))
		if err := writeFile(copied, b); err != nil {
			return File{}, err
		}
		if full, err = inside(p.Folder, copied); err != nil {
			return File{}, err
		}
	}
	st, err := os.Stat(full)
	if err != nil {
		return File{}, err
	}
	if st.IsDir() {
		return File{}, errors.New("this is a folder, give files: " + path)
	}
	root, _ := filepath.EvalSymlinks(p.Folder)
	rel, _ := filepath.Rel(root, full)
	return File{Path: filepath.ToSlash(rel), Kind: kindOf(full), Size: st.Size()}, nil
}

func (l *Live) deliver(a Act) (string, error) {
	p := l.P
	from := a.Mode
	t := p.task(a.ID)
	if t != nil {
		from = t.Owner
	}
	if p.agent(from) == nil {
		return "", errors.New("give the task number, or --from <agent>")
	}
	if a.To == "" || a.To == "client" || a.To == "user" {
		a.To = "you"
	}
	if a.To != "you" && p.agent(a.To) == nil {
		return "", fmt.Errorf("no agent %q. Team: you, %s", a.To, strings.Join(p.ids(), ", "))
	}
	k := &Package{From: from, To: a.To, Title: cut(a.Title, 120), Note: a.Note, T: now(), Report: a.Report, Open: true, Files: []File{}}
	for _, f := range a.Files {
		x, err := l.file(f)
		if err != nil {
			return "", err
		}
		k.Files = append(k.Files, x)
	}
	if t != nil {
		k.Task = t.ID
		if k.Title == "" {
			k.Title = t.Title
		}
	}
	if k.Title == "" {
		return "", errors.New("give a --title")
	}
	p.Seq++
	k.ID = "P" + itoa(p.Seq)
	p.Packages = append(p.Packages, k)
	l.event("package", from, k.Title, k.ID, a.To == "you")
	if t != nil && !a.More {
		st := "done"
		if a.To == "quality" && from != "quality" {
			st = "review"
		}
		l.setTask(t, st)
	}
	return k.ID + " delivered to " + a.To, nil
}

func (l *Live) skillPath(agent, file string) (string, error) {
	x := l.P.agent(agent)
	if x == nil {
		return "", errors.New("no agent " + agent)
	}
	l.writeSkills(x)
	for _, s := range x.Skills {
		if s.File == file && file != "" {
			return filepath.Join(l.dir(), "skills", filepath.FromSlash(file)), nil
		}
	}
	return "", errors.New("no such skill")
}

// moveTo settles the project in the folder the user picked.
func (l *Live) moveTo(folder string) error {
	p := l.P
	folder = filepath.Clean(folder)
	st, err := os.Stat(folder)
	if err != nil || !st.IsDir() {
		return errors.New("notfound")
	}
	h, _ := os.UserHomeDir()
	if filepath.Dir(folder) == folder || strings.EqualFold(folder, h) {
		return errors.New("toowide")
	}
	dst, src := filepath.Join(folder, ".donut"), l.dir()
	if dst != src {
		old := &Project{}
		if readJSON(filepath.Join(dst, "state.json"), old) == nil && old.ID != p.ID {
			_, _ = reg.register(folder)
			return errors.New("exists:" + old.ID)
		}
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return errors.New("readonly")
		}
		if b, err := os.ReadFile(filepath.Join(src, "events.jsonl")); err == nil {
			_ = writeFile(filepath.Join(dst, "events.jsonl"), b)
		}
		reg.mu.Lock()
		reg.Dirs[p.ID] = dst
		reg.save()
		reg.mu.Unlock()
		if strings.HasPrefix(src, filepath.Join(home(), "drafts")+string(filepath.Separator)) {
			_ = os.RemoveAll(src)
		}
	}
	p.Folder = folder
	_ = writeFile(filepath.Join(dst, "BRIEF.md"), []byte(l.briefDoc()))
	if p.Stage == "folder" {
		p.Stage = "size"
	}
	return nil
}

// briefDoc is what every agent can read: the idea, the description, the answers, the tools.
func (l *Live) briefDoc() string {
	p := l.P
	b := &strings.Builder{}
	fmt.Fprintf(b, "# %s\n\n%s\n", p.Name, p.Idea)
	if p.Brief != "" {
		fmt.Fprintf(b, "\n%s\n", p.Brief)
	}
	first := true
	for _, q := range p.Q {
		if s := q.said(); s != "" {
			if first {
				fmt.Fprintf(b, "\n## %s\n\n", p.say("Réponses", "Answers"))
				first = false
			}
			fmt.Fprintf(b, "- **%s** %s\n", q.Q, s)
		}
	}
	first = true
	for _, t := range p.Tools {
		if t.Picked {
			if first {
				fmt.Fprintf(b, "\n## %s\n\n", p.say("Outils", "Tools"))
				first = false
			}
			fmt.Fprintf(b, "- %s\n", t.Name)
		}
	}
	return b.String()
}

func (q Question) said() string {
	s := strings.Join(q.Answer, ", ")
	if q.Free != "" {
		if s != "" {
			s += ". "
		}
		s += q.Free
	}
	return s
}

// allowCommand lets the agents of this project run the donut command without asking each time. Nothing else is allowed.
func (l *Live) allowCommand() {
	path := filepath.Join(l.P.Folder, ".claude", "settings.local.json")
	conf := map[string]any{}
	if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, &conf) != nil {
		return // a file we cannot read is a file we do not touch
	}
	perm, _ := conf["permissions"].(map[string]any)
	if perm == nil {
		perm = map[string]any{}
	}
	allow, _ := perm["allow"].([]any)
	for _, tool := range []string{"Bash", "PowerShell"} {
		rule := tool + "(" + donutCmd() + " *)"
		found := false
		for _, r := range allow {
			found = found || r == rule
		}
		if !found {
			allow = append(allow, rule)
		}
	}
	perm["allow"] = allow
	conf["permissions"] = perm
	_ = writeJSON(path, conf)
}

var stationWords = map[string]string{
	"code": "dev code logiciel software front back api app web mobile program", "design": "design ui ux interface maquette logo graphi brand marque", "paint": "illustr dessin image artist peint photo",
	"model3d": "3d model blender sculpt impression print", "write": "redac writ texte copy content contenu article blog scenar story traduc transl", "research": "recherche research veille etude study source concurr",
	"data": "data donnee analy statist chiffre metric", "finance": "financ budget compta prix pricing econom argent money", "audio": "audio son sound musi voix voice podcast",
	"video": "video film montage animation motion", "marketing": "market pub advert social reseaux communi campagne launch lancement seo growth", "qa": "qualit test controle review verif check",
	"servers": "serveur server infra devops deplo cloud securit security base database", "legal": "legal juri law droit contrat rgpd gdpr conform", "lab": "scien lab experi chimi physi bio machine learning",
	"people": "joueur client user utilisat persona panel avis feedback", "planning": "plan organis calend projet project logisti event evenement", "support": "support service aide help faq", "shop": "boutique shop vente sale commerce store produit product",
}

func guessStation(s string) string {
	words := strings.FieldsFunc(accents.Replace(strings.ToLower(s)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	best, score := "write", 0
	for _, st := range stations {
		n := 0
		for _, w := range strings.Fields(stationWords[st]) {
			for _, x := range words { // a word that starts like the keyword: "codeur" is code, "jeux" is not ux
				if strings.HasPrefix(x, w) {
					n++
					break
				}
			}
		}
		if n > score {
			best, score = st, n
		}
	}
	return best
}

// tick keeps the clocks and notices agents that went silent.
func (l *Live) tick(every time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.P
	working, changed := false, false
	for _, a := range p.Agents {
		since, _ := time.Parse(time.RFC3339, a.Since)
		age := time.Since(since)
		switch {
		case a.Status == "working":
			working = true
			last := l.usage.lastSeen(a.ID)
			if last.Before(since) {
				last = since
			}
			if a.Model != "session" && time.Since(last) > 12*time.Minute && a.Note != "silent" {
				a.Note, changed = "silent", true
				l.event("stuck", a.ID, p.say("Plus de nouvelles depuis 12 minutes.", "No sign of life for 12 minutes."), "", true)
				l.tell("stuck", a.ID, "", nil)
			}
		case a.Status == "hiring" && age > 2*time.Minute, a.Status == "done" && age > 10*time.Minute:
			a.Status, changed = "idle", true
		}
	}
	if working {
		step := int64(every / time.Second)
		p.Active += step
		changed = changed || p.Active%60 < step
	}
	if changed {
		l.save()
	}
}
