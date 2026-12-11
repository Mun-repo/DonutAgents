package main

// Token economy. Measured on a real project: an agent launched in the background with no tool list
// receives the definition of every tool of every MCP server installed (about 70k tokens), and re-reads
// it from cache on each of its calls. Long contexts are the other cost: every call re-reads all of it.
// So: each agent gets the tools it uses and nothing else, and an agent (or the director) whose context
// grows heavy hands over to a fresh one with a short note.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	agentHeavy    = 90_000  // tokens re-read on each call before an agent hands over
	directorHeavy = 160_000 // same for the director, who then suggests a fresh conversation
)

var webStations = map[string]bool{"research": true, "marketing": true, "legal": true, "finance": true, "data": true, "support": true}

func coreTools(station string) []string {
	t := []string{"Read", "Write", "Edit", "Bash", "Glob", "Grep"}
	if runtime.GOOS == "windows" {
		t = append(t, "PowerShell")
	}
	if webStations[station] {
		t = append(t, "WebSearch", "WebFetch")
	}
	return t
}

// toolsFor is the tools line of an agent's file, or "" when it keeps every tool.
// An agent whose needs are unknown keeps every tool, so it never misses one: "donut trim" learns them later.
func (l *Live) toolsFor(a *Agent) string {
	switch {
	case a.Tools == "*":
		return ""
	case a.Tools != "":
		return a.Tools
	case len(a.MCP) > 0:
		return toolList(a.Station, a.MCP)
	}
	return ""
}

func toolList(station string, servers []string) string {
	t := coreTools(station)
	for _, s := range servers {
		if s = strings.Trim(strings.TrimPrefix(strings.TrimSpace(s), "mcp__"), "_*"); s != "" && s != "none" {
			t = append(t, "mcp__"+s+"__*")
		}
	}
	return strings.Join(t, ", ")
}

// ---------------------------------------------------------------- what the agents really used

var mcpName = regexp.MustCompile(`^mcp__(.+?)__[A-Za-z0-9_\-]+$`)

type agentHistory struct {
	Launches int
	Base     int64 // average context of the first call
	Max      int64 // largest first call
	Servers  map[string]int
}

// projectKey is the name Claude Code gives the log folder of a working directory.
func projectKey(folder string) string {
	b := []byte(folder)
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			b[i] = '-'
		}
	}
	return string(b)
}

// history reads the logs of the agents that worked on this project: which MCP servers each one called.
func (l *Live) history(only string) map[string]*agentHistory {
	p := l.P
	dirs := map[string]bool{}
	logs := filepath.Join(claudeDir(), "projects")
	if m, _ := filepath.Glob(filepath.Join(logs, projectKey(p.Folder), "*", "subagents", "*.jsonl")); m != nil {
		for _, f := range m {
			dirs[f] = true
		}
	}
	for _, s := range p.Sessions {
		if s.ID == "" || strings.ContainsAny(s.ID, `/\*?[`) {
			continue
		}
		m, _ := filepath.Glob(filepath.Join(logs, "*", s.ID, "subagents", "*.jsonl"))
		for _, f := range m {
			dirs[f] = true
		}
	}
	out := map[string]*agentHistory{}
	for f := range dirs {
		var meta struct{ AgentType string }
		if readJSON(strings.TrimSuffix(f, ".jsonl")+".meta.json", &meta) != nil {
			continue
		}
		id := ""
		switch t := meta.AgentType; {
		case strings.HasPrefix(t, "da-"):
			id = strings.TrimPrefix(t, "da-")
		case strings.HasPrefix(t, "donut-"):
			id = oldID(t, "donut-")
		}
		if id == "" || p.agent(id) == nil || (only != "" && id != only) {
			continue
		}
		h := out[id]
		if h == nil {
			h = &agentHistory{Servers: map[string]int{}}
			out[id] = h
		}
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(nil, 16<<20)
		first := true
		for sc.Scan() {
			line := sc.Bytes()
			if first {
				var x logLine
				if json.Unmarshal(line, &x) == nil && x.Type == "assistant" && x.Message.ID != "" {
					u := x.Message.Usage
					n := u.In + u.Write + u.Cached
					h.Base = (h.Base*int64(h.Launches) + n) / int64(h.Launches+1)
					if n > h.Max {
						h.Max = n
					}
					first = false
				}
			}
			if !bytes.Contains(line, []byte(`assistant`)) || !bytes.Contains(line, []byte(`mcp__`)) {
				continue
			}
			var x logLine
			if json.Unmarshal(line, &x) != nil || x.Type != "assistant" {
				continue
			}
			var blocks []block
			_ = json.Unmarshal(x.Message.Content, &blocks)
			for _, b := range blocks {
				if m := mcpName.FindStringSubmatch(b.Name); b.Type == "tool_use" && m != nil {
					h.Servers[m[1]]++
				}
			}
		}
		fh.Close()
		h.Launches++
	}
	return out
}

// spent is what an agent has used so far: tokens in and out, as the app counts them.
func (l *Live) spent(id string) int64 {
	l.usage.mu.Lock()
	defer l.usage.mu.Unlock()
	if a := l.usage.agents[id]; a != nil {
		return a.In + a.Out
	}
	return 0
}

// learnFull finds, once per project, how big a start with every tool is on this machine, from past logs.
func (l *Live) learnFull() {
	l.mu.Lock()
	full := l.P.FullBase
	l.mu.Unlock()
	if full == 0 {
		for _, h := range l.snapshot().history("") {
			if h.Max > full {
				full = h.Max
			}
		}
	}
	if full < 30_000 {
		return // no start loaded with every tool was ever seen: nothing to compare with
	}
	l.usage.mu.Lock()
	if full > l.usage.full {
		l.usage.full = full
	}
	l.usage.mu.Unlock()
	l.mu.Lock()
	if l.P.FullBase != full {
		l.P.FullBase = full
		l.save()
	}
	l.mu.Unlock()
}

// autoTrim gives an agent that just finished its first run the list of the tools it really used.
// It reads the logs without holding the project, then takes it to write.
func (l *Live) autoTrim(id string) {
	need := func() *Agent {
		a := l.P.agent(id)
		if a == nil || a.Model == "session" || a.Tools != "" || len(a.MCP) > 0 {
			return nil
		}
		return a
	}
	l.mu.Lock()
	ok := need() != nil
	l.mu.Unlock()
	if !ok {
		return
	}
	h := l.snapshot().history(id)[id]
	if h == nil || h.Launches == 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	a := need()
	if a == nil {
		return
	}
	var servers []string
	for s := range h.Servers {
		servers = append(servers, s)
	}
	sort.Strings(servers)
	a.Tools = toolList(a.Station, servers)
	if a.MCP = servers; len(servers) == 0 {
		a.MCP = []string{"none"}
	}
	l.writeAgents()
	l.poke()
	l.event("note", id, l.P.say("Allégé : ne charge plus que ses outils ("+a.Tools+").", "Lightened: now loads only its own tools ("+a.Tools+")."), "", false)
}

// snapshot is a copy of what history needs, to read the logs without holding the project.
func (l *Live) snapshot() *Live {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := &Project{Folder: l.P.Folder, Sessions: append([]Session{}, l.P.Sessions...)}
	for _, a := range l.P.Agents {
		c := *a
		p.Agents = append(p.Agents, &c)
	}
	return &Live{P: p}
}

// trim gives every agent that still loads every tool the list of what it really used.
func (l *Live) trim(dry bool) string {
	p := l.P
	hist := l.history("")
	b := &strings.Builder{}
	changed := 0
	for _, a := range p.Agents {
		if a.Model == "session" || l.toolsFor(a) != "" {
			continue
		}
		h := hist[a.ID]
		if h == nil || h.Launches == 0 {
			fmt.Fprintf(b, "- %s: never launched here, keeps every tool for now\n", a.ID)
			continue
		}
		var servers []string
		for s := range h.Servers {
			servers = append(servers, s)
		}
		sort.Strings(servers)
		list := toolList(a.Station, servers)
		fmt.Fprintf(b, "- %s: started at %dk tokens, keeps %s\n", a.ID, h.Base/1000, strings.Join(append([]string{"core tools"}, servers...), ", "))
		if !dry {
			if len(servers) == 0 {
				servers = []string{"none"}
			}
			a.Tools, a.MCP = list, servers
			changed++
		}
	}
	if changed > 0 {
		l.writeAgents()
		l.event("note", "saver", p.say(fmt.Sprintf("%d agents allégés : ils ne chargent plus que leurs outils.", changed), fmt.Sprintf("%d agents lightened: they only load their own tools now.", changed)), "", false)
	}
	if b.Len() == 0 {
		return "Every agent already has its own tool list."
	}
	return b.String()
}

// ---------------------------------------------------------------- heavy contexts

// context is what the latest call of an agent re-read, if that call came after the given time.
func (l *Live) context(id string, after time.Time) int64 {
	l.usage.mu.Lock()
	defer l.usage.mu.Unlock()
	if a := l.usage.agents[id]; a != nil && a.CtxT.After(after) {
		return a.Ctx
	}
	return 0
}

// heavyNote is added to what an agent reads from its commands once its context costs too much to carry on.
func (l *Live) heavyNote(t *Task) string {
	since := time.Time{}
	if a := l.P.agent(t.Owner); a != nil {
		since, _ = time.Parse(time.RFC3339, a.Since) // a fresh agent is not judged on the one before it
	}
	n := l.context(t.Owner, since)
	if n < agentHeavy {
		return ""
	}
	return fmt.Sprintf("\nYour context is %dk tokens and every call re-reads it. Finish the current step, then hand over: %s relay %s --note \"done, left, files, traps\" [--file <notes.md>]. Then stop: a fresh agent carries on from your note.", n/1000, donutCmd(), t.ID)
}

// handsOn tells a tool call that does the work itself (files, shell, an app) from one that directs.
func handsOn(b block) bool {
	n := b.Name
	switch {
	case n == "Bash" || n == "PowerShell":
		return !strings.Contains(b.Input.Command, "donut")
	case n == "Read" || n == "Edit" || n == "Write" || n == "MultiEdit" || n == "Grep" || n == "Glob" || n == "NotebookEdit":
		return true
	case strings.HasPrefix(n, "mcp__"):
		s := strings.SplitN(strings.TrimPrefix(n, "mcp__"), "__", 2)[0]
		return !strings.HasPrefix(s, "ccd_") && s != "claude-artifacts" && s != "visualize"
	}
	return false
}

func (l *Live) directorNote() string {
	n := l.context("director", time.Time{})
	out := ""
	l.usage.mu.Lock()
	hands := 0
	if a := l.usage.agents["director"]; a != nil {
		hands = a.Hands - l.hands
		l.hands = a.Hands
	}
	l.usage.mu.Unlock()
	if hands >= 4 && n > 40_000 {
		out = fmt.Sprintf("Note: you made %d hands-on calls yourself since your last wait, each re-reading your %dk-token conversation. Give such work (Studio, Blender, code, long files, tests) to an agent: it does it about ten times cheaper.\n", hands, n/1000)
	}
	if n < directorHeavy {
		return out
	}
	return out + fmt.Sprintf("Note: this conversation re-reads %dk tokens on each of your messages. Once nothing is running, tell the client in one sentence (say) that a new conversation costs far less, and that typing /donut there picks everything up.\n", n/1000)
}
