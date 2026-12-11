// Donut Agents: a team of Claude agents you can watch, talk to and shape.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed web skill
var files embed.FS

var version = "dev" // set by the release build

const help = `Donut Agents %s

  donut open                 open the app for this folder (what /donut does)
  donut status               what the team is doing
  donut import <folder>      bring in a project made with El Donut Agents (its .eldonut folder)
  donut install              put /donut in Claude Code
  donut update               get the latest version
  donut serve [--lan]        run the app here; --lan lets other computers look, never touch
  donut stop                 stop the app
  donut uninstall            remove /donut from Claude Code

  donut trim [--dry]          each agent loads only the tools it really used (saves tokens)

For the agents: start, step, deliver, block, relay
For the director: wait, say, ask, task, phase, roadmap, team, agent, usage, tools
`

// opts holds the words and the --flags of a command. A flag can be repeated.
type opts struct {
	words []string
	flags map[string][]string
}

var switches = map[string]bool{"dry": true, "all": true, "done": true, "report": true, "more": true, "lan": true, "quiet": true, "notify": true, "check": true}

func parseArgs(args []string) opts {
	o := opts{flags: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-p" {
			a = "--project"
		}
		if !strings.HasPrefix(a, "--") {
			o.words = append(o.words, a)
			continue
		}
		k, v, eq := strings.Cut(a[2:], "=")
		if !eq {
			if switches[k] || i+1 >= len(args) {
				v = "1"
			} else {
				i++
				v = args[i]
			}
		}
		o.flags[k] = append(o.flags[k], v)
	}
	return o
}

func (o opts) get(k string) string {
	if v := o.flags[k]; len(v) > 0 {
		return v[len(v)-1]
	}
	return ""
}

func (o opts) word(i int) string {
	if i < len(o.words) {
		return o.words[i]
	}
	return ""
}

func (o opts) list(k, sep string) []string {
	var out []string
	for _, v := range o.flags[k] {
		for _, x := range strings.Split(v, sep) {
			if x = strings.TrimSpace(x); x != "" {
				out = append(out, x)
			}
		}
	}
	return out
}

func main() {
	if len(os.Args) < 2 { // opened by a double click: install, then show the welcome page
		if err := install(true); err != nil {
			fmt.Fprintln(os.Stderr, "donut:", err)
			time.Sleep(8 * time.Second)
			os.Exit(1)
		}
		if exec.Command(binPath(), "welcome").Run() != nil {
			fmt.Println("Donut Agents is installed. In Claude Code, type: /donut")
			time.Sleep(6 * time.Second)
		}
		return
	}
	if err := run(os.Args[1], parseArgs(os.Args[2:])); err != nil {
		fmt.Fprintln(os.Stderr, "donut:", err)
		os.Exit(1)
	}
}

func run(cmd string, o opts) error {
	switch cmd {
	case "help", "--help", "-h":
		fmt.Printf(help, version)
		return nil
	case "version", "--version":
		fmt.Println(version)
		return nil
	case "install":
		return install(o.get("quiet") != "")
	case "uninstall":
		_ = call("POST", "/api/stop", nil, nil)
		return uninstall()
	case "update":
		if checkUpdate(true) == nil {
			fmt.Println("Already up to date:", version)
			return nil
		}
		if err := applyUpdate(); err != nil {
			return err
		}
		_ = call("POST", "/api/stop", nil, nil)
		fmt.Println("Updated to", upd.found.Version)
		return nil
	case "serve":
		if pid := o.get("after"); pid != "" {
			time.Sleep(1200 * time.Millisecond) // the previous server lets go of the port
		}
		port, _ := strconv.Atoi(o.get("port"))
		if port == 0 {
			port = defaultPort
		} else if port < 0 {
			port = 0 // any free port
		}
		return serve(port, o.get("lan") != "")
	case "stop":
		return call("POST", "/api/stop", nil, nil)
	case "welcome":
		if err := ensure(); err != nil {
			return err
		}
		openBrowser(serverURL() + "/welcome.html")
		return nil
	case "open":
		return open(o)
	case "import":
		return importCmd(o)
	}

	id, err := projectID(o)
	if err != nil {
		return err
	}
	if err := ensure(); err != nil {
		return err
	}
	act := func(a Act) error {
		var out struct{ Out string }
		if err := call("POST", "/api/p/"+id, a, &out); err != nil {
			return err
		}
		fmt.Println(out.Out)
		return nil
	}
	body := func() (string, error) {
		f := o.word(0)
		if f == "" {
			return "", errors.New("give a JSON file")
		}
		var b []byte
		if f == "-" {
			b, err = io.ReadAll(os.Stdin)
		} else {
			b, err = os.ReadFile(f)
		}
		return string(b), err
	}

	switch cmd {
	case "wait":
		return waitCmd(id, o)
	case "hook":
		if o.word(0) == "precompact" {
			fmt.Println(compactNote)
		}
		return nil
	case "status", "resume":
		var out struct{ Out string }
		if err := call("GET", "/api/p/"+id+"/resume", nil, &out); err != nil {
			return err
		}
		fmt.Println(out.Out)
		return nil
	case "usage":
		return usageCmd(id)
	case "kickoff", "questions", "team", "agent", "roadmap":
		b, err := body()
		if err != nil {
			return err
		}
		return act(Act{Do: cmd, Body: b})
	case "phase":
		n, _ := strconv.Atoi(o.word(0))
		a := Act{Do: "phase", N: n, Text: o.get("focus"), Title: o.get("title"), Goal: o.get("goal")}
		if o.get("done") != "" {
			a.Status = "done"
		}
		return act(a)
	case "task":
		if strings.HasPrefix(strings.ToUpper(o.word(0)), "T") && len(o.words) == 1 {
			return act(Act{Do: "task.set", ID: o.word(0), To: o.get("to"), Title: o.get("title"), Text: o.get("detail"), Note: o.get("note"), Status: o.get("status")})
		}
		if len(o.words) < 2 {
			return errors.New(`task <agent> "title" --detail "..." --accept "..."`)
		}
		return act(Act{Do: "task.add", To: strings.TrimPrefix(o.word(0), "da-"), Title: o.word(1), Text: o.get("detail"), Accept: o.get("accept"), After: o.list("after", ","), Read: o.list("read", ",")})
	case "start":
		return act(Act{Do: "start", ID: o.word(0), List: o.list("steps", "|")})
	case "step":
		return act(Act{Do: "step", ID: o.word(0), Text: o.get("add")})
	case "deliver":
		return act(Act{Do: "deliver", ID: o.word(0), To: strings.TrimPrefix(o.get("to"), "da-"), Title: o.get("title"), Note: o.get("note"), Files: o.flags["file"], Report: o.get("report") != "", More: o.get("more") != "", Mode: strings.TrimPrefix(o.get("from"), "da-")})
	case "relay":
		return act(Act{Do: "relay", ID: o.word(0), Note: o.get("note"), Files: o.flags["file"]})
	case "trim":
		a := Act{Do: "trim"}
		if o.get("dry") != "" {
			a.Mode = "dry"
		}
		return act(a)
	case "tools":
		a := Act{Do: "agent.tools", ID: strings.TrimPrefix(o.word(0), "da-"), List: o.list("mcp", ",")}
		if o.get("all") != "" {
			a.Mode = "all"
		}
		return act(a)
	case "block":
		return act(Act{Do: "block", ID: o.word(0), Text: strings.Join(o.words[min(1, len(o.words)):], " ")})
	case "say":
		a := Act{Do: "say", Text: strings.Join(o.words, " "), ID: strings.TrimPrefix(o.get("from"), "da-")}
		if o.get("notify") != "" {
			a.Mode = "notify"
		}
		return act(a)
	case "ask":
		a := Act{Do: "ask", Text: strings.Join(o.words, " "), List: o.flags["option"], ID: strings.TrimPrefix(o.get("from"), "da-")}
		if f := o.get("json"); f != "" {
			b, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			a.Body = string(b)
		}
		return act(a)
	}
	return fmt.Errorf("unknown command %q. Try: donut help", cmd)
}

// projectID: -p, or the .donut folder above the current one, or the project of this conversation.
func projectID(o opts) (string, error) {
	if id := o.get("project"); id != "" {
		return id, nil
	}
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		p := &Project{}
		if readJSON(filepath.Join(d, ".donut", "state.json"), p) == nil {
			return p.ID, nil
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	reg.load()
	if s := os.Getenv("CLAUDE_CODE_SESSION_ID"); s != "" {
		best, at := "", ""
		for id, d := range reg.Dirs {
			p := &Project{}
			if readJSON(filepath.Join(d, "state.json"), p) != nil {
				continue
			}
			for _, x := range p.Sessions {
				if x.ID == s && x.Since > at {
					best, at = id, x.Since
				}
			}
		}
		if best != "" {
			return best, nil
		}
	}
	return "", errors.New("no project here. Run: donut open")
}

func serverURL() string {
	i := ServerInfo{Port: defaultPort}
	_ = readJSON(infoPath(), &i)
	return "http://127.0.0.1:" + strconv.Itoa(i.Port)
}

var client = &http.Client{}

func call(method, path string, in, out any) error {
	var r io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		r = bytes.NewReader(b)
	}
	q, err := http.NewRequest(method, serverURL()+path, r)
	if err != nil {
		return err
	}
	q.Header.Set("X-Donut", "1")
	res, err := client.Do(q)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var e struct{ Error string }
		_ = json.NewDecoder(res.Body).Decode(&e)
		if e.Error == "" {
			e.Error = res.Status
		}
		return errors.New(e.Error)
	}
	if out != nil {
		return json.NewDecoder(res.Body).Decode(out)
	}
	return nil
}

func running() (string, bool) {
	var a struct{ Version string }
	c := &http.Client{Timeout: 1500 * time.Millisecond}
	res, err := c.Get(serverURL() + "/api/app")
	if err != nil {
		return "", false
	}
	defer res.Body.Close()
	_ = json.NewDecoder(res.Body).Decode(&a)
	return a.Version, a.Version != ""
}

// ensure starts the app in the background when it is not running, and replaces an older one.
func ensure() error {
	v, up := running()
	if up && v == version {
		return nil
	}
	if up {
		_ = call("POST", "/api/stop", nil, nil)
		time.Sleep(700 * time.Millisecond)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	for _, port := range []int{defaultPort, defaultPort + 1, defaultPort + 2, 0} {
		c := exec.Command(self, "serve", "--port", strconv.Itoa(port))
		if port == 0 {
			c = exec.Command(self, "serve", "--port", "-1")
		}
		if p := os.Getenv("DONUT_PORT"); p != "" {
			c = exec.Command(self, "serve", "--port", p)
		}
		c.Dir = home()
		_ = os.MkdirAll(home(), 0o755)
		detach(c)
		if err := c.Start(); err != nil {
			return err
		}
		gone := make(chan struct{})
		go func() { _ = c.Wait(); close(gone) }()
		for i := 0; i < 40; i++ {
			time.Sleep(100 * time.Millisecond)
			if v, up := running(); up && v == version {
				return nil
			}
			select {
			case <-gone: // the port is taken: try the next one
				i = 40
			default:
			}
		}
	}
	return errors.New("the app did not start")
}

func open(o opts) error {
	if prefs().Auto {
		if _, up := running(); !up && checkUpdate(true) != nil && applyUpdate() == nil {
			c := exec.Command(binPath(), os.Args[1:]...)
			c.Stdout, c.Stderr = os.Stdout, os.Stderr
			return c.Run()
		}
	}
	if err := ensure(); err != nil {
		return err
	}
	session := os.Getenv("CLAUDE_CODE_SESSION_ID")
	if s := o.get("session"); s != "" && !strings.Contains(s, "{") {
		session = s
	}
	var res struct{ ID string }
	id := ""
	if o.get("new") == "" {
		id, _ = projectID(o)
	}
	if id != "" {
		reg.load()
		dir := reg.Dirs[id]
		if dir == "" { // a project folder that comes from another computer
			wd, _ := os.Getwd()
			for d := wd; filepath.Dir(d) != d; d = filepath.Dir(d) {
				if isDir(filepath.Join(d, ".donut")) {
					dir = filepath.Join(d, ".donut")
					break
				}
			}
		}
		if err := call("POST", "/api/open", map[string]string{"folder": filepath.Dir(dir), "session": session}, &res); err != nil {
			res.ID = id // a draft has no folder yet
		}
	} else if err := call("POST", "/api/projects", map[string]string{"lang": lang(o), "session": session}, &res); err != nil {
		return err
	}
	if idea := strings.TrimSpace(strings.Join(o.words, " ")); idea != "" && id == "" {
		if err := call("POST", "/api/p/"+res.ID, Act{Do: "idea", Text: idea}, nil); err != nil {
			return err
		}
	}
	url := serverURL() + "/#" + res.ID
	openBrowser(url)
	fmt.Printf("The app is open: %s\n", url)
	var st struct{ Out string }
	if call("GET", "/api/p/"+res.ID+"/resume", nil, &st) == nil {
		fmt.Println(st.Out)
	}
	fmt.Printf("Now run this in the background and read what it returns:\n%s wait -p %s\n", donutCmd(), res.ID)
	return nil
}

// importCmd brings a project of the previous tool (<folder>/.eldonut) into <folder>/.donut.
func importCmd(o opts) error {
	folder := o.word(0)
	if folder == "" {
		folder = "."
	}
	folder, _ = filepath.Abs(folder)
	if err := ensure(); err != nil {
		return err
	}
	agents := o.get("agents")
	if agents == "" {
		conf := os.Getenv("CLAUDE_CONFIG_DIR")
		if conf == "" {
			h, _ := os.UserHomeDir()
			conf = filepath.Join(h, ".claude")
		}
		agents = filepath.Join(conf, "agents")
	}
	in := ImportIn{Folder: folder, Lang: o.get("lang"), Agents: agents, Team: o.get("team"), Prefix: o.get("prefix"), Session: os.Getenv("CLAUDE_CODE_SESSION_ID")}
	var out struct{ ID, Out string }
	if err := call("POST", "/api/import", in, &out); err != nil {
		return err
	}
	fmt.Println(out.Out)
	fmt.Printf("See it: %s/#%s\n", serverURL(), out.ID)
	return nil
}

func lang(o opts) string {
	if l := o.get("lang"); l != "" {
		return l
	}
	return "en"
}

func waitCmd(id string, o opts) error {
	sec, _ := strconv.Atoi(o.get("seconds"))
	in := map[string]any{"session": os.Getenv("CLAUDE_CODE_SESSION_ID"), "seconds": sec}
	for tries := 0; ; tries++ {
		var out struct {
			IDs []string
			Out string
		}
		err := call("POST", "/api/p/"+id+"/wait", in, &out)
		if err == nil {
			fmt.Println(out.Out)
			if len(out.IDs) == 0 {
				return nil
			}
			return call("POST", "/api/p/"+id+"/ack", map[string]any{"ids": out.IDs}, nil)
		}
		if tries > 20 { // the app restarted, for an update for example
			return err
		}
		time.Sleep(1500 * time.Millisecond)
		_ = ensure()
	}
}

func usageCmd(id string) error {
	var v struct {
		Project Project
		Usage   map[string]AgentUsage
	}
	if err := call("GET", "/api/p/"+id, nil, &v); err != nil {
		return err
	}
	ids := []string{}
	var total int64
	for k, u := range v.Usage {
		ids = append(ids, k)
		total += u.fresh()
	}
	sort.Slice(ids, func(i, j int) bool { return v.Usage[ids[i]].fresh() > v.Usage[ids[j]].fresh() })
	fmt.Println("agent | model set | model used | tokens (in+out) | share | read from cache | calls | deliveries | tasks done")
	for _, k := range ids {
		u, set, del, done := v.Usage[k], "", 0, 0
		if a := v.Project.agent(k); a != nil {
			set = a.Model + " " + a.Effort
		}
		for _, x := range v.Project.Packages {
			if x.From == k {
				del++
			}
		}
		for _, t := range v.Project.Tasks {
			if t.Owner == k && t.Status == "done" {
				done++
			}
		}
		fmt.Printf("%s | %s | %s | %d | %d%% | %d | %d | %d | %d\n", k, set, u.Model, u.fresh(), u.fresh()*100/max(total, 1), u.Cache, u.Calls, del, done)
	}
	fmt.Println("total:", total)
	return nil
}
