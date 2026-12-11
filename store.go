package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

func now() string { return time.Now().Format("2006-01-02T15:04:05.000Z07:00") }

func rid(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func home() string {
	if h := os.Getenv("DONUT_HOME"); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".donut")
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\xef\xbb\xbf")), v)
}

// writeFile replaces a file in one move, so a reader never sees half of it.
func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + "." + rid(3) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	var err error
	for i := 0; i < 8; i++ { // Windows refuses the move while an antivirus or an editor reads the file
		if err = os.Rename(tmp, path); err == nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	os.Remove(tmp)
	return err
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return writeFile(path, b)
}

var accents = strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ã", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u", "ñ", "n", "œ", "oe", "æ", "ae", "ß", "ss")
var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	s = strings.Trim(nonSlug.ReplaceAllString(accents.Replace(strings.ToLower(s)), "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" {
		s = "x" + rid(2)
	}
	return s
}

// Live is a loaded project and everything that only matters while the server runs.
type Live struct {
	mu       sync.Mutex
	P        *Project
	Events   []Event
	usage    *UsageBook
	subs     map[chan struct{}]bool
	wake     chan struct{}
	waiting  int
	lastWait time.Time
	rev      int64
	heavy    bool // the director was told its conversation got heavy
	hands    int  // director's hands-on calls already pointed out
}

type Registry struct {
	mu   sync.Mutex
	live map[string]*Live
	Dirs map[string]string // project id -> folder holding state.json
}

var reg = &Registry{live: map[string]*Live{}, Dirs: map[string]string{}}

func (r *Registry) load() { _ = readJSON(filepath.Join(home(), "projects.json"), &r.Dirs) }
func (r *Registry) save() { _ = writeJSON(filepath.Join(home(), "projects.json"), r.Dirs) }

func (r *Registry) get(id string) (*Live, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if l := r.live[id]; l != nil {
		return l, nil
	}
	dir, ok := r.Dirs[id]
	if !ok {
		return nil, errors.New("unknown project: " + id)
	}
	p := &Project{}
	if err := readJSON(filepath.Join(dir, "state.json"), p); err != nil {
		return nil, err
	}
	l := newLive(p)
	if f, err := os.Open(filepath.Join(dir, "events.jsonl")); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			var e Event
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				l.Events = append(l.Events, e)
			}
		}
		f.Close()
		if n := len(l.Events); n > 600 {
			l.Events = l.Events[n-600:]
		}
	}
	r.live[id] = l
	go l.learnFull()
	go func() { // a project made with an older version gets the settings that keep the director light
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.P.Folder != "" && len(l.P.Agents) > 0 {
			l.writeSettings()
		}
	}()
	return l, nil
}

func newLive(p *Project) *Live {
	return &Live{P: p, subs: map[chan struct{}]bool{}, wake: make(chan struct{}, 1), usage: newUsageBook()}
}

func (r *Registry) create(lang string) *Live {
	p := &Project{ID: rid(4), Lang: lang, Stage: "idea", Created: now(), Usage: 2, Size: "medium", Seen: now()}
	l := newLive(p)
	r.mu.Lock()
	r.live[p.ID] = l
	r.Dirs[p.ID] = filepath.Join(home(), "drafts", p.ID)
	r.save()
	r.mu.Unlock()
	l.save()
	return l
}

// register makes an existing <folder>/.donut known on this machine.
func (r *Registry) register(folder string) (string, error) {
	dir := filepath.Join(folder, ".donut")
	p := &Project{}
	if err := readJSON(filepath.Join(dir, "state.json"), p); err != nil {
		return "", err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Dirs[p.ID] != dir {
		r.Dirs[p.ID] = dir
		r.save()
	}
	if p.Folder != folder { // the folder was moved or copied
		p.Folder = folder
		if l := r.live[p.ID]; l != nil {
			l.P.Folder = folder
		} else {
			_ = writeJSON(filepath.Join(dir, "state.json"), p)
		}
	}
	return p.ID, nil
}

type ProjectCard struct {
	ID, Name, Idea, Folder, Stage, T string
	Agents                           int
}

func (r *Registry) list() []ProjectCard {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []ProjectCard{}
	for id, dir := range r.Dirs {
		st, err := os.Stat(filepath.Join(dir, "state.json"))
		if err != nil {
			continue
		}
		p := &Project{}
		if l := r.live[id]; l != nil {
			p = l.P
		} else if readJSON(filepath.Join(dir, "state.json"), p) != nil {
			continue
		}
		if p.Idea == "" && p.Name == "" {
			continue
		}
		out = append(out, ProjectCard{id, p.Name, p.Idea, p.Folder, p.Stage, st.ModTime().Format(time.RFC3339), len(p.Agents)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].T > out[j].T })
	return out
}

func (l *Live) dir() string {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	return reg.Dirs[l.P.ID]
}

// save writes the state and tells every open page. Call with l.mu held (or before sharing l).
func (l *Live) save() {
	_ = writeJSON(filepath.Join(l.dir(), "state.json"), l.P)
	l.poke()
}

func (l *Live) poke() {
	l.rev++
	for ch := range l.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (l *Live) event(kind, agent, text, ref string, notify bool) {
	e := Event{T: now(), Kind: kind, Agent: agent, Text: text, Ref: ref, Notify: notify}
	l.Events = append(l.Events, e)
	if len(l.Events) > 800 {
		l.Events = l.Events[len(l.Events)-600:]
	}
	b, _ := json.Marshal(e)
	p := filepath.Join(l.dir(), "events.jsonl")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.Write(append(b, '\n'))
		f.Close()
	}
}

// tell queues something for the Claude conversation.
func (l *Live) tell(typ, to, text string, data map[string]any) {
	l.P.Seq++
	l.P.Inbox = append(l.P.Inbox, Inbox{ID: "M" + itoa(l.P.Seq), T: now(), Type: typ, To: to, Text: text, Data: data})
	if n := len(l.P.Inbox); n > 200 {
		l.P.Inbox = l.P.Inbox[n-200:]
	}
	select {
	case l.wake <- struct{}{}:
	default:
	}
}

func (p *Project) agent(id string) *Agent {
	for _, a := range p.Agents {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (p *Project) task(id string) *Task {
	for _, t := range p.Tasks {
		if strings.EqualFold(t.ID, id) {
			return t
		}
	}
	return nil
}

func (p *Project) cat(id string) *Category {
	for i := range p.Cats {
		if p.Cats[i].ID == id {
			return &p.Cats[i]
		}
	}
	return nil
}

var kinds = map[string]string{
	".md": "doc", ".txt": "doc", ".pdf": "pdf", ".html": "html", ".htm": "html",
	".png": "image", ".jpg": "image", ".jpeg": "image", ".webp": "image", ".gif": "image", ".svg": "image", ".avif": "image",
	".mp4": "video", ".webm": "video", ".mov": "video", ".mp3": "audio", ".wav": "audio", ".ogg": "audio", ".m4a": "audio", ".flac": "audio",
	".csv": "table", ".tsv": "table", ".glb": "model", ".gltf": "model", ".fbx": "model", ".blend": "model", ".obj": "model",
	".zip": "archive", ".docx": "office", ".xlsx": "office", ".pptx": "office",
}

func kindOf(path string) string {
	if k := kinds[strings.ToLower(filepath.Ext(path))]; k != "" {
		return k
	}
	return "code"
}

// inside resolves a project path and refuses anything outside the folder, links included.
func inside(folder, rel string) (string, error) {
	if folder == "" {
		return "", errors.New("no folder yet")
	}
	root, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", err
	}
	full := rel
	if !filepath.IsAbs(rel) {
		full = filepath.Join(root, filepath.FromSlash(rel))
	}
	full, err = filepath.EvalSymlinks(full)
	if err != nil {
		return "", err
	}
	r, err := filepath.Rel(root, full)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", errors.New("outside the project folder")
	}
	return full, nil
}
