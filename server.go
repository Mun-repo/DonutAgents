package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const defaultPort = 4720

type ServerInfo struct {
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Version string `json:"version"`
}

type Prefs struct {
	Auto     bool `json:"autoUpdate"`
	Sessions bool `json:"agentSessions"` // in the Claude desktop app, each agent runs as its own session, listed by name
}

func infoPath() string  { return filepath.Join(home(), "server.json") }
func prefsPath() string { return filepath.Join(home(), "prefs.json") }

func prefs() Prefs {
	p := Prefs{Auto: true}
	_ = readJSON(prefsPath(), &p)
	return p
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, err error) {
	reply(w, code, map[string]string{"error": err.Error()})
}

type Link struct {
	State string `json:"state"` // listening, busy, away
}

func (l *Live) link() Link {
	last := l.usage.lastSeen("director")
	switch {
	case l.waiting > 0:
		return Link{"listening"}
	case time.Since(l.lastWait) < 4*time.Minute, time.Since(last) < 4*time.Minute:
		return Link{"busy"}
	}
	return Link{"away"}
}

func (l *Live) view(remote bool) map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	ev := l.Events
	if len(ev) > 400 {
		ev = ev[len(ev)-400:]
	}
	out := map[string]any{"project": l.P, "events": ev, "usage": l.usage.snapshot(), "link": l.link(), "rev": l.rev, "readonly": remote, "version": version, "now": now()}
	b, _ := json.Marshal(out) // a copy made under the lock: handlers write it after releasing it
	var safe map[string]any
	_ = json.Unmarshal(b, &safe)
	return safe
}

type Server struct {
	hosts map[string]bool
	port  int
	stop  func()
}

func isLocal(r *http.Request) bool {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// guard: only known host names (a website cannot pose as this page), writes only from this computer and with our header.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Host
		if x, _, err := net.SplitHostPort(h); err == nil {
			h = x
		}
		if !s.hosts[h] {
			fail(w, 403, errors.New("refused"))
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			if !isLocal(r) || r.Header.Get("X-Donut") != "1" {
				fail(w, 403, errors.New("read only"))
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() http.Handler {
	m := http.NewServeMux()
	web, _ := fs.Sub(files, "web")
	static := http.FileServer(http.FS(web))
	if d := os.Getenv("DONUT_WEB"); d != "" { // while developing: read the page from the disk
		static = http.FileServer(http.Dir(d))
	}
	m.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		static.ServeHTTP(w, r)
	}))

	local := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !isLocal(r) {
				fail(w, 403, errors.New("read only"))
				return
			}
			h(w, r)
		}
	}
	with := func(h func(http.ResponseWriter, *http.Request, *Live)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			l, err := reg.get(r.PathValue("id"))
			if err != nil {
				fail(w, 404, err)
				return
			}
			h(w, r, l)
		}
	}

	m.HandleFunc("GET /api/app", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{"version": version, "prefs": prefs(), "update": upd.found, "readonly": !isLocal(r)}
		out["projects"] = reg.list()
		if !isLocal(r) { // other computers see names, not where the files are
			list := reg.list()
			for i := range list {
				list[i].Folder = ""
			}
			out["projects"] = list
		}
		reply(w, 200, out)
	})
	m.HandleFunc("POST /api/prefs", func(w http.ResponseWriter, r *http.Request) {
		p := prefs()
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			fail(w, 400, err)
			return
		}
		_ = writeJSON(prefsPath(), p)
		reply(w, 200, p)
	})
	m.HandleFunc("POST /api/projects", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Lang, Session, Folder string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Lang != "fr" {
			in.Lang = "en"
		}
		l := reg.create(in.Lang)
		if in.Session == "" { // started from the app: the conversation that is listening takes it
			in.Session = reg.lastSession()
		}
		l.attach(in.Session)
		reply(w, 200, map[string]string{"id": l.P.ID})
	})
	m.HandleFunc("POST /api/open", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Folder, Session string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		id, err := reg.register(in.Folder)
		if err != nil {
			fail(w, 404, err)
			return
		}
		if l, err := reg.get(id); err == nil {
			l.attach(in.Session)
		}
		reply(w, 200, map[string]string{"id": id})
	})
	m.HandleFunc("POST /api/import", local(func(w http.ResponseWriter, r *http.Request) {
		var in ImportIn
		_ = json.NewDecoder(r.Body).Decode(&in)
		id, out, err := reg.importOld(in)
		if err != nil {
			fail(w, 422, err)
			return
		}
		reply(w, 200, map[string]string{"id": id, "out": out})
	}))
	m.HandleFunc("DELETE /api/p/{id}", with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		reg.forget(l.P.ID) // the folder and its files stay where they are
		reply(w, 200, map[string]bool{"ok": true})
	}))
	m.HandleFunc("GET /api/p/{id}", with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		reply(w, 200, l.view(!isLocal(r)))
	}))
	m.HandleFunc("POST /api/p/{id}", with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		var a Act
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			fail(w, 400, err)
			return
		}
		out, err := l.do(a)
		if err != nil {
			fail(w, 422, err)
			return
		}
		reply(w, 200, map[string]string{"out": out})
	}))
	m.HandleFunc("GET /api/p/{id}/stream", with(stream))
	m.HandleFunc("GET /api/p/{id}/resume", with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		l.mu.Lock()
		defer l.mu.Unlock()
		reply(w, 200, map[string]string{"out": l.resume()})
	}))
	m.HandleFunc("POST /api/p/{id}/wait", with(wait))
	m.HandleFunc("POST /api/p/{id}/ack", with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		var in struct{ IDs []string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		l.mu.Lock()
		for i := range l.P.Inbox {
			if has(in.IDs, l.P.Inbox[i].ID) {
				l.P.Inbox[i].Delivered = true
			}
		}
		l.save()
		l.mu.Unlock()
		reply(w, 200, map[string]bool{"ok": true})
	}))
	m.HandleFunc("GET /api/p/{id}/skill", with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		l.mu.Lock()
		path, err := l.skillPath(r.URL.Query().Get("agent"), r.URL.Query().Get("file"))
		l.mu.Unlock()
		if err != nil {
			fail(w, 404, err)
			return
		}
		b, _ := os.ReadFile(path)
		reply(w, 200, map[string]string{"text": string(b)})
	}))
	m.HandleFunc("GET /api/p/{id}/export", local(with(func(w http.ResponseWriter, r *http.Request, l *Live) {
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+slug(l.P.Name)+`.zip"`)
		_ = exportZip(w, l)
	})))
	m.HandleFunc("GET /files/{id}/{path...}", with(serveFile))
	m.HandleFunc("GET /api/tools", local(func(w http.ResponseWriter, r *http.Request) { reply(w, 200, installedTools("")) }))
	m.HandleFunc("GET /api/dirs", local(func(w http.ResponseWriter, r *http.Request) {
		out, err := listDirs(r.URL.Query().Get("path"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		reply(w, 200, out)
	}))
	m.HandleFunc("POST /api/dirs", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Path, Name string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		name := strings.TrimSpace(in.Name)
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\:*?"<>|`) || !isDir(in.Path) {
			fail(w, 422, errors.New("badname"))
			return
		}
		full := filepath.Join(in.Path, name)
		if err := os.Mkdir(full, 0o755); err != nil {
			fail(w, 422, errors.New("exists"))
			return
		}
		reply(w, 200, map[string]string{"path": full})
	})
	m.HandleFunc("POST /api/update", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("check") != "" {
			reply(w, 200, map[string]any{"update": checkUpdate(true)})
			return
		}
		if err := applyUpdate(); err != nil {
			fail(w, 500, err)
			return
		}
		reply(w, 200, map[string]bool{"ok": true})
		s.restart()
	})
	m.HandleFunc("POST /api/stop", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]bool{"ok": true})
		go func() { time.Sleep(150 * time.Millisecond); s.stop() }()
	})
	return s.guard(m)
}

func (s *Server) restart() {
	go func() {
		time.Sleep(300 * time.Millisecond)
		c := exec.Command(binPath(), "serve", "--port", strconv.Itoa(s.port), "--after", strconv.Itoa(os.Getpid()))
		detach(c)
		_ = c.Start()
		s.stop()
	}()
}

func (r *Registry) lastSession() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	best, at := "", time.Time{}
	for _, l := range r.live {
		if n := len(l.P.Sessions); n > 0 && (l.waiting > 0 || l.lastWait.After(at)) {
			best, at = l.P.Sessions[n-1].ID, l.lastWait
		}
	}
	return best
}

func (r *Registry) forget(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if dir := r.Dirs[id]; strings.HasPrefix(dir, filepath.Join(home(), "drafts")+string(filepath.Separator)) {
		_ = os.RemoveAll(dir)
	}
	delete(r.Dirs, id)
	delete(r.live, id)
	r.save()
}

func (l *Live) attach(session string) {
	if session == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, s := range l.P.Sessions {
		if s.ID == session { // keep the date, put it last: the current conversation
			l.P.Sessions = append(append(l.P.Sessions[:i:i], l.P.Sessions[i+1:]...), s)
			l.save()
			return
		}
	}
	l.P.Sessions = append(l.P.Sessions, Session{ID: session, Since: now()})
	l.save()
}

// stream sends the whole state each time it changes, at most every 250 ms.
func stream(w http.ResponseWriter, r *http.Request, l *Live) {
	fl, ok := w.(http.Flusher)
	if !ok {
		fail(w, 500, errors.New("no stream"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	ch := make(chan struct{}, 1)
	l.mu.Lock()
	l.subs[ch] = true
	l.mu.Unlock()
	defer func() { l.mu.Lock(); delete(l.subs, ch); l.mu.Unlock() }()
	send := func() bool {
		b, _ := json.Marshal(l.view(!isLocal(r)))
		_, err := fmt.Fprintf(w, "data: %s\n\n", b)
		fl.Flush()
		return err == nil
	}
	send()
	beat := time.NewTicker(20 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			if !send() {
				return
			}
			time.Sleep(250 * time.Millisecond)
		case <-beat.C:
			if !send() {
				return
			}
		}
	}
}

// wait holds the call of the Claude conversation until the client does something. It costs no token meanwhile.
func wait(w http.ResponseWriter, r *http.Request, l *Live) {
	var in struct {
		Session string
		Seconds int
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	l.attach(in.Session)
	if in.Seconds <= 0 {
		in.Seconds = 6 * 3600
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(in.Seconds)*time.Second)
	defer cancel()
	l.mu.Lock()
	l.waiting++
	l.poke()
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		l.waiting--
		l.lastWait = time.Now()
		l.poke()
		l.mu.Unlock()
	}()
	for {
		l.mu.Lock()
		var ids []string
		var out []string
		for _, m := range l.P.Inbox {
			if !m.Delivered {
				ids = append(ids, m.ID)
				out = append(out, l.brief(m))
			}
		}
		l.mu.Unlock()
		if len(ids) > 0 {
			l.mu.Lock()
			note := l.directorNote()
			l.mu.Unlock()
			reply(w, 200, map[string]any{"ids": ids, "out": note + strings.Join(out, "\n")})
			return
		}
		select {
		case <-ctx.Done():
			l.mu.Lock()
			note := l.directorNote()
			l.mu.Unlock()
			reply(w, 200, map[string]any{"ids": []string{}, "out": note + "Nothing new. " + again})
			return
		case <-l.wake:
		case <-time.After(3 * time.Second): // a second waiter may have taken the signal
		}
	}
}

// serveFile gives a project file to the viewers. Pages and drawings are locked in a sandbox.
func serveFile(w http.ResponseWriter, r *http.Request, l *Live) {
	rel := r.PathValue("path")
	if !isLocal(r) { // from another computer: only what was delivered
		l.mu.Lock()
		ok := false
		for _, k := range l.P.Packages {
			for _, f := range k.Files {
				ok = ok || f.Path == rel
			}
		}
		l.mu.Unlock()
		if !ok {
			fail(w, 403, errors.New("read only"))
			return
		}
	}
	full, err := inside(l.P.Folder, rel)
	if err != nil || isDir(full) {
		fail(w, 404, errors.New("file not found"))
		return
	}
	if base := strings.ToLower(filepath.Base(full)); base == ".env" || strings.HasPrefix(base, ".env.") {
		fail(w, 403, errors.New("secret file"))
		return
	}
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-pointer-lock; frame-ancestors 'self'")
	w.Header().Set("Cache-Control", "no-cache")
	if k := kindOf(full); (k == "code" || k == "doc" || k == "table") && !strings.HasSuffix(full, ".css") && !strings.HasSuffix(full, ".js") {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}
	if r.URL.Query().Get("download") != "" {
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filepath.Base(full)))
	}
	http.ServeFile(w, r, full)
}

func lanIP() string {
	c, err := net.Dial("udp", "192.0.2.1:9") // no packet is sent: it only tells which address would be used
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

func serve(port int, lan bool) error {
	reg.load()
	s := &Server{hosts: map[string]bool{"127.0.0.1": true, "localhost": true}, port: port}
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return err
	}
	s.port = ln.Addr().(*net.TCPAddr).Port
	srv := &http.Server{Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	done := make(chan struct{})
	s.stop = func() {
		ctx, c := context.WithTimeout(context.Background(), time.Second)
		defer c()
		_ = srv.Shutdown(ctx)
		_ = srv.Close()
		select {
		case <-done:
		default:
			close(done)
		}
	}
	_ = writeJSON(infoPath(), ServerInfo{Port: s.port, PID: os.Getpid(), Version: version})
	fmt.Printf("Donut Agents %s: http://127.0.0.1:%d\n", version, s.port)
	if lan {
		if ip := lanIP(); ip != "" {
			if l2, err := net.Listen("tcp", net.JoinHostPort(ip, strconv.Itoa(s.port))); err == nil {
				s.hosts[ip] = true
				fmt.Printf("On your network, read only: http://%s:%d\n", ip, s.port)
				go func() { _ = srv.Serve(l2) }()
			}
		}
	}
	go loop()
	go func() {
		time.Sleep(3 * time.Second)
		for {
			checkUpdate(false)
			time.Sleep(time.Hour)
		}
	}()
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		<-done
		return nil
	}
	return err
}

// loop follows the logs and the clocks of the open projects.
func loop() {
	const every = 2 * time.Second
	links := map[string]string{}
	for range time.Tick(every) {
		reg.mu.Lock()
		var all []*Live
		for _, l := range reg.live {
			all = append(all, l)
		}
		reg.mu.Unlock()
		for _, l := range all {
			l.mu.Lock()
			p := &Project{Agents: append([]*Agent{}, l.P.Agents...), Sessions: append([]Session{}, l.P.Sessions...)}
			l.mu.Unlock()
			changed, ended := l.usage.scan(p)
			l.mu.Lock()
			for _, id := range ended {
				go l.autoTrim(id)
				if a := l.P.agent(id); a != nil && a.Status == "working" && a.Model != "session" {
					l.setAgent(id, "waiting", "")
					changed = true
				}
			}
			if k := l.link().State; links[l.P.ID] != k {
				links[l.P.ID] = k
				if d := l.P.agent("director"); d != nil {
					st := map[string]string{"listening": "idle", "busy": "working", "away": "away"}[k]
					l.setAgent("director", st, "")
				}
				changed = true
			}
			if n := l.context("director", time.Time{}); n >= directorHeavy && !l.heavy {
				l.heavy = true // once per conversation that grows heavy
				l.event("heavy", "director", l.P.say(
					fmt.Sprintf("La conversation du directeur relit %d k jetons à chaque message. Une nouvelle conversation avec /donut reprend tout, pour bien moins cher.", n/1000),
					fmt.Sprintf("The director's conversation re-reads %dk tokens on each message. A new conversation with /donut picks everything up, for far less.", n/1000)), "", true)
				changed = true
			} else if n > 0 && n < directorHeavy/2 {
				l.heavy = false
			}
			if changed {
				l.poke()
			}
			l.mu.Unlock()
			l.tick(every)
		}
	}
}
