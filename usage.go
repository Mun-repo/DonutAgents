package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Usage and live activity come from the conversation logs Claude Code already writes on this computer.
// Agents spend no token to report them, and nothing leaves the machine.

type Tokens struct {
	In    int64 `json:"in"`
	Out   int64 `json:"out"`
	Cache int64 `json:"cache"`
	Calls int64 `json:"calls"`
}

func (t Tokens) fresh() int64 { return t.In + t.Out }

type Activity struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
	T    string `json:"t"`
}

type AgentUsage struct {
	Tokens
	Model  string           `json:"model"`
	Series map[string]int64 `json:"series"` // per 10 minutes
	Now    Activity         `json:"now"`
	Trail  []Activity       `json:"trail"`
	Made   []string         `json:"made"` // files written, newest last
	Ctx    int64            `json:"ctx"`  // tokens re-read by its latest call
	Base   int64            `json:"base"` // tokens of its first call: instructions and tools
	CtxT   time.Time        `json:"-"`
	Saved  int64            `json:"saved"` // tokens not re-read thanks to a light start (only its own tools)
	Hands  int              `json:"hands"` // hands-on tool calls (files, shell, apps) made by the director itself
}

type logFile struct {
	agent  string
	offset int64
	msg    string // last message id: its usage is repeated on every block, only the last one counts
	last   Tokens
	ended  bool
	begun  bool
	base   int64 // tokens of this run's first call
}

type UsageBook struct {
	mu     sync.Mutex
	files  map[string]*logFile
	agents map[string]*AgentUsage
	seen   map[string]time.Time
	full   int64 // tokens of a start with every tool loaded, learned from the logs
}

func newUsageBook() *UsageBook {
	return &UsageBook{files: map[string]*logFile{}, agents: map[string]*AgentUsage{}, seen: map[string]time.Time{}}
}

func (u *UsageBook) lastSeen(id string) time.Time {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.seen[id]
}

func (u *UsageBook) snapshot() map[string]AgentUsage {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := map[string]AgentUsage{}
	for k, v := range u.agents {
		c := *v
		c.Series = map[string]int64{}
		for a, b := range v.Series {
			c.Series[a] = b
		}
		c.Trail = append([]Activity{}, v.Trail...)
		c.Made = append([]string{}, v.Made...)
		out[k] = c
	}
	return out
}

func claudeDir() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".claude")
}

type logLine struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Message   struct {
		ID         string          `json:"id"`
		Model      string          `json:"model"`
		StopReason string          `json:"stop_reason"`
		Content    json.RawMessage `json:"content"`
		Usage      struct {
			In     int64 `json:"input_tokens"`
			Out    int64 `json:"output_tokens"`
			Write  int64 `json:"cache_creation_input_tokens"`
			Cached int64 `json:"cache_read_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

type block struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Input struct {
		FilePath    string `json:"file_path"`
		Description string `json:"description"`
		Command     string `json:"command"`
		Query       string `json:"query"`
		Pattern     string `json:"pattern"`
		URL         string `json:"url"`
	} `json:"input"`
}

// scan reads what was added to the logs since the last time. It returns the agents that just ended their turn.
func (u *UsageBook) scan(p *Project) (changed bool, ended []string) {
	ids := map[string]bool{}
	for _, a := range p.Agents {
		ids[a.ID] = true
	}
	for _, s := range p.Sessions {
		if s.ID == "" || strings.ContainsAny(s.ID, `/\*?[`) {
			continue
		}
		since, _ := time.Parse(time.RFC3339, s.Since)
		mains, _ := filepath.Glob(filepath.Join(claudeDir(), "projects", "*", s.ID+".jsonl"))
		for _, f := range mains {
			if u.read(f, "director", since) {
				changed = true
			}
			subs, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(f, ".jsonl"), "subagents", "agent-*.jsonl"))
			for _, g := range subs {
				id := u.who(g, ids)
				if id == "" {
					id = "director"
				}
				if u.read(g, id, since) {
					changed = true
					if lf := u.files[g]; lf.ended && id != "director" {
						ended = append(ended, id)
					}
				}
			}
		}
	}
	return
}

func (u *UsageBook) who(path string, ids map[string]bool) string {
	if lf := u.files[path]; lf != nil {
		return lf.agent
	}
	var meta struct{ AgentType, Description string }
	if readJSON(strings.TrimSuffix(path, ".jsonl")+".meta.json", &meta) != nil {
		return ""
	}
	for _, s := range append([]string{meta.AgentType}, strings.Fields(meta.Description)...) {
		if id := strings.TrimPrefix(strings.Trim(s, ".,:;()[]"), "da-"); id != s && ids[id] {
			return id
		}
	}
	return ""
}

func (u *UsageBook) read(path, agent string, since time.Time) bool {
	st, err := os.Stat(path)
	if err != nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	lf := u.files[path]
	if lf == nil {
		lf = &logFile{agent: agent}
		u.files[path] = lf
	}
	if st.Size() < lf.offset {
		lf.offset = 0
	}
	if st.Size() == lf.offset {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	if _, err := f.Seek(lf.offset, io.SeekStart); err != nil {
		return false
	}
	r := bufio.NewReaderSize(f, 1<<20)
	any := false
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			break // an unfinished line is read next time
		}
		lf.offset += int64(len(line))
		if u.line(lf, line, since) {
			any = true
		}
	}
	return any
}

func (u *UsageBook) line(lf *logFile, raw []byte, since time.Time) bool {
	var l logLine
	if json.Unmarshal(raw, &l) != nil || (l.Type != "assistant" && l.Type != "user") {
		return false
	}
	t, err := time.Parse(time.RFC3339, l.Timestamp)
	if err != nil || t.Before(since) {
		return false
	}
	if t.After(u.seen[lf.agent]) {
		u.seen[lf.agent] = t
	}
	if l.Type == "user" {
		lf.ended = false
		return false
	}
	a := u.agents[lf.agent]
	if a == nil {
		a = &AgentUsage{Series: map[string]int64{}}
		u.agents[lf.agent] = a
	}
	if l.Message.Model != "" && l.Message.Model != "<synthetic>" {
		a.Model = l.Message.Model
	}
	n := Tokens{In: l.Message.Usage.In + l.Message.Usage.Write, Out: l.Message.Usage.Out, Cache: l.Message.Usage.Cached}
	if l.Message.ID != lf.msg {
		lf.msg, lf.last = l.Message.ID, Tokens{}
		a.Calls++
		a.Ctx, a.CtxT = l.Message.Usage.In+l.Message.Usage.Write+l.Message.Usage.Cached, t
		if !lf.begun {
			lf.begun, lf.base, a.Base = true, a.Ctx, a.Ctx
			if lf.agent != "director" && lf.base > u.full {
				u.full = lf.base
			}
		}
		if lf.agent != "director" && u.full > 0 && lf.base < u.full*6/10 {
			a.Saved += u.full - lf.base // every call re-reads its start: a light start saves that much each time
		}
	}
	d := Tokens{In: n.In - lf.last.In, Out: n.Out - lf.last.Out, Cache: n.Cache - lf.last.Cache}
	lf.last = n
	a.In += d.In
	a.Out += d.Out
	a.Cache += d.Cache
	a.Series[t.Local().Truncate(10*time.Minute).Format("2006-01-02T15:04")] += d.fresh()
	lf.ended = l.Message.StopReason == "end_turn"
	var blocks []block
	_ = json.Unmarshal(l.Message.Content, &blocks)
	for _, b := range blocks {
		if b.Type != "tool_use" {
			continue
		}
		if lf.agent == "director" && handsOn(b) {
			a.Hands++
		}
		act := describe(b)
		act.T = t.Local().Format(time.RFC3339)
		if act.Kind == "" {
			continue
		}
		a.Now = act
		a.Trail = append(a.Trail, act)
		if len(a.Trail) > 60 {
			a.Trail = a.Trail[len(a.Trail)-60:]
		}
		if act.Kind == "write" && b.Input.FilePath != "" {
			for i, m := range a.Made {
				if m == b.Input.FilePath {
					a.Made = append(a.Made[:i], a.Made[i+1:]...)
					break
				}
			}
			a.Made = append(a.Made, b.Input.FilePath)
		}
	}
	return true
}

// describe turns a tool call into a kind the app can word in the user's language, and its object.
func describe(b block) Activity {
	base := func(s string) string { return filepath.Base(filepath.FromSlash(strings.ReplaceAll(s, `\`, "/"))) }
	switch b.Name {
	case "Read", "NotebookRead":
		return Activity{Kind: "read", Text: base(b.Input.FilePath)}
	case "Write", "Edit", "MultiEdit", "NotebookEdit":
		return Activity{Kind: "write", Text: base(b.Input.FilePath)}
	case "WebSearch":
		return Activity{Kind: "search", Text: cut(b.Input.Query, 70)}
	case "WebFetch":
		return Activity{Kind: "web", Text: cut(strings.TrimPrefix(strings.TrimPrefix(b.Input.URL, "https://"), "http://"), 60)}
	case "Grep", "Glob":
		return Activity{Kind: "find", Text: cut(b.Input.Pattern, 50)}
	case "Bash", "PowerShell":
		if strings.Contains(b.Input.Command, "donut") && strings.Contains(b.Input.Command, donutCmd()) {
			return Activity{}
		}
		if b.Input.Description != "" {
			return Activity{Kind: "run", Text: cut(b.Input.Description, 80)}
		}
		return Activity{Kind: "run", Text: cut(b.Input.Command, 60)}
	case "Agent", "Task":
		return Activity{Kind: "delegate", Text: cut(b.Input.Description, 70)}
	case "ToolSearch", "TodoWrite", "TaskCreate", "TaskUpdate":
		return Activity{}
	}
	if parts := strings.Split(b.Name, "__"); len(parts) == 3 {
		return Activity{Kind: "tool", Text: strings.ReplaceAll(parts[1], "_", " ") + " · " + strings.ReplaceAll(parts[2], "_", " ")}
	}
	return Activity{Kind: "tool", Text: b.Name}
}
