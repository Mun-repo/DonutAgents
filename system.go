package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------- where things live

func binPath() string {
	name := "donut"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(home(), "bin", name)
}

// donutCmd is how Claude calls this program: a full path, so it works in a conversation opened before the install.
func donutCmd() string {
	p := binPath()
	if _, err := os.Stat(p); err != nil {
		if self, err := os.Executable(); err == nil {
			p = self
		}
	}
	p = filepath.ToSlash(p)
	if strings.Contains(p, " ") {
		return `"` + p + `"`
	}
	return p
}

func openBrowser(url string) {
	if os.Getenv("DONUT_NO_BROWSER") != "" {
		return
	}
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}

// ---------------------------------------------------------------- tools already in Claude

// installedTools lists the MCP servers, plugins and skills found in the Claude settings. Names only, never their content.
func installedTools(folder string) []string {
	set := map[string]bool{}
	var conf struct {
		McpServers map[string]json.RawMessage `json:"mcpServers"`
		Projects   map[string]struct {
			McpServers map[string]json.RawMessage `json:"mcpServers"`
		} `json:"projects"`
	}
	h, _ := os.UserHomeDir()
	if readJSON(filepath.Join(h, ".claude.json"), &conf) == nil {
		for n := range conf.McpServers {
			set[n] = true
		}
		for _, p := range conf.Projects {
			for n := range p.McpServers {
				set[n] = true
			}
		}
	}
	var proj struct {
		McpServers map[string]json.RawMessage `json:"mcpServers"`
	}
	if folder != "" && readJSON(filepath.Join(folder, ".mcp.json"), &proj) == nil {
		for n := range proj.McpServers {
			set[n] = true
		}
	}
	var st struct {
		EnabledPlugins map[string]any `json:"enabledPlugins"`
	}
	if readJSON(filepath.Join(claudeDir(), "settings.json"), &st) == nil {
		for n, on := range st.EnabledPlugins {
			if on != false {
				set[strings.Split(n, "@")[0]] = true
			}
		}
	}
	if list, err := os.ReadDir(filepath.Join(claudeDir(), "skills")); err == nil {
		for _, f := range list {
			if f.IsDir() && f.Name() != "donut" {
				set[f.Name()] = true
			}
		}
	}
	for n := range map[string]bool{"git": true, "gh": true, "node": true, "python": true, "docker": true, "blender": true, "ffmpeg": true} {
		if _, err := exec.LookPath(n); err == nil {
			set[n] = true
		}
	}
	out := []string{}
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------- folders

type Dir struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Donut bool   `json:"donut,omitempty"`
}

type Listing struct {
	Path   string `json:"path"`
	Parent string `json:"parent"`
	Dirs   []Dir  `json:"dirs"`
	Places []Dir  `json:"places"`
	Files  int    `json:"files"`
}

func listDirs(path string) (Listing, error) {
	h, _ := os.UserHomeDir()
	if path == "" {
		path = h
		if d := filepath.Join(h, "Documents"); isDir(d) {
			path = d
		}
	}
	path = filepath.Clean(path)
	list, err := os.ReadDir(path)
	if err != nil {
		return Listing{}, err
	}
	out := Listing{Path: path, Dirs: []Dir{}, Places: []Dir{}}
	if up := filepath.Dir(path); up != path {
		out.Parent = up
	}
	for _, f := range list {
		full := filepath.Join(path, f.Name())
		if !f.IsDir() {
			if !strings.HasPrefix(f.Name(), ".") && f.Name() != "desktop.ini" {
				out.Files++
			}
			continue
		}
		if strings.HasPrefix(f.Name(), ".") || strings.HasPrefix(f.Name(), "$") || f.Name() == "System Volume Information" {
			continue
		}
		_, err := os.Stat(filepath.Join(full, ".donut", "state.json"))
		out.Dirs = append(out.Dirs, Dir{f.Name(), full, err == nil})
	}
	for _, n := range []string{"Desktop", "Documents", "Projects", "Developer"} {
		if d := filepath.Join(h, n); isDir(d) {
			out.Places = append(out.Places, Dir{Name: n, Path: d})
		}
	}
	out.Places = append([]Dir{{Name: filepath.Base(h), Path: h}}, out.Places...)
	if runtime.GOOS == "windows" {
		for c := 'A'; c <= 'Z'; c++ {
			if d := string(c) + `:\`; isDir(d) {
				out.Places = append(out.Places, Dir{Name: string(c) + ":", Path: d})
			}
		}
	}
	return out, nil
}

func isDir(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

// ---------------------------------------------------------------- updates

const repo = "Mun-repo/DonutAgents"

type Update struct {
	Version string `json:"version"`
	Notes   string `json:"notes"`
	URL     string `json:"url"`
}

var upd struct {
	sync.Mutex
	found *Update
	at    time.Time
}

func assetName() string {
	n := "donut-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return n
}

func newer(a, b string) bool { // is a after b? "1.4.0"
	var x, y [3]int
	_, _ = fmt.Sscanf(strings.TrimPrefix(a, "v"), "%d.%d.%d", &x[0], &x[1], &x[2])
	_, _ = fmt.Sscanf(strings.TrimPrefix(b, "v"), "%d.%d.%d", &y[0], &y[1], &y[2])
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func fetch(url string, max int64) ([]byte, error) {
	c := &http.Client{Timeout: 90 * time.Second}
	r, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, errors.New(r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, max))
}

// checkUpdate asks GitHub for the latest release, at most every six hours.
func checkUpdate(force bool) *Update {
	upd.Lock()
	defer upd.Unlock()
	if version == "dev" || (!force && time.Since(upd.at) < 6*time.Hour) {
		return upd.found
	}
	upd.at = time.Now()
	b, err := fetch("https://api.github.com/repos/"+repo+"/releases/latest", 1<<20)
	if err != nil {
		return upd.found
	}
	var r struct {
		Tag  string `json:"tag_name"`
		Body string `json:"body"`
		URL  string `json:"html_url"`
	}
	if json.Unmarshal(b, &r) == nil && newer(r.Tag, version) {
		upd.found = &Update{Version: strings.TrimPrefix(r.Tag, "v"), Notes: r.Body, URL: r.URL}
	}
	return upd.found
}

// applyUpdate downloads the new program, checks its fingerprint, then swaps the files.
func applyUpdate() error {
	u := checkUpdate(true)
	if u == nil {
		return errors.New("already up to date")
	}
	base := "https://github.com/" + repo + "/releases/download/v" + u.Version + "/"
	sums, err := fetch(base+"checksums.txt", 1<<16)
	if err != nil {
		return err
	}
	want := ""
	for _, l := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(l); len(f) == 2 && strings.TrimPrefix(f[1], "*") == assetName() {
			want = f[0]
		}
	}
	b, err := fetch(base+assetName(), 200<<20)
	if err != nil {
		return err
	}
	got := sha256.Sum256(b)
	if want == "" || !strings.EqualFold(hex.EncodeToString(got[:]), want) {
		return errors.New("the download does not match its fingerprint")
	}
	if err := putBinary(b); err != nil {
		return err
	}
	out, err := exec.Command(binPath(), "install", "--quiet").CombinedOutput() // the new version refreshes the skill
	if err != nil {
		return fmt.Errorf("%s: %s", err, out)
	}
	return nil
}

// putBinary replaces the program. Windows cannot overwrite a running file, but it can rename it.
func putBinary(b []byte) error {
	dst := binPath()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".new"
	if err := os.WriteFile(tmp, b, 0o755); err != nil {
		return err
	}
	old := dst + ".old"
	_ = os.Remove(old)
	if _, err := os.Stat(old); err == nil {
		old = dst + "." + rid(2) + ".old"
	}
	if _, err := os.Stat(dst); err == nil {
		if err := os.Rename(dst, old); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Rename(old, dst)
		return err
	}
	_ = os.Remove(old)
	return nil
}

// ---------------------------------------------------------------- install

func install(quiet bool) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	self, _ = filepath.EvalSymlinks(self)
	dst := binPath()
	if same, _ := filepath.EvalSymlinks(dst); !strings.EqualFold(same, self) {
		b, err := os.ReadFile(self)
		if err != nil {
			return err
		}
		if err := putBinary(b); err != nil {
			return err
		}
	}
	doc, err := files.ReadFile("skill/SKILL.md")
	if err != nil {
		return err
	}
	skill := filepath.Join(claudeDir(), "skills", "donut", "SKILL.md")
	if err := writeFile(skill, []byte(strings.ReplaceAll(string(doc), "{{DONUT}}", donutCmd()))); err != nil {
		return err
	}
	addToPath()
	if !quiet {
		fmt.Println("Donut Agents", version, "is ready.")
		fmt.Println("In Claude Code, type:  /donut")
	}
	return nil
}

func addToPath() {
	dir := filepath.Dir(binPath())
	if os.Getenv("DONUT_HOME") != "" {
		return // a test or portable install leaves the system alone
	}
	if runtime.GOOS == "windows" {
		ps := `$d=$env:DONUT_DIR; $p=[Environment]::GetEnvironmentVariable('Path','User'); if (($p -split ';') -notcontains $d) { [Environment]::SetEnvironmentVariable('Path', ($p.TrimEnd(';') + ';' + $d), 'User') }`
		c := exec.Command("powershell", "-NoProfile", "-Command", ps)
		c.Env = append(os.Environ(), "DONUT_DIR="+dir)
		hide(c)
		_ = c.Run()
		return
	}
	h, _ := os.UserHomeDir()
	link := filepath.Join(h, ".local", "bin", "donut")
	_ = os.MkdirAll(filepath.Dir(link), 0o755)
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink != 0 {
		_ = os.Remove(link)
		_ = os.Symlink(binPath(), link)
	}
}

func uninstall() error {
	_ = os.RemoveAll(filepath.Join(claudeDir(), "skills", "donut"))
	if runtime.GOOS == "windows" {
		ps := `$d=$env:DONUT_DIR; $p=[Environment]::GetEnvironmentVariable('Path','User'); [Environment]::SetEnvironmentVariable('Path', ((($p -split ';') | Where-Object { $_ -and $_ -ne $d }) -join ';'), 'User')`
		c := exec.Command("powershell", "-NoProfile", "-Command", ps)
		c.Env = append(os.Environ(), "DONUT_DIR="+filepath.Dir(binPath()))
		hide(c)
		_ = c.Run()
	} else {
		h, _ := os.UserHomeDir()
		_ = os.Remove(filepath.Join(h, ".local", "bin", "donut"))
	}
	fmt.Println("Donut Agents is removed from Claude. Your projects keep their .donut folder.")
	fmt.Println("To erase the program too, delete", home())
	return nil
}

// exportZip packs the deliveries of a project.
func exportZip(w io.Writer, l *Live) error {
	z := zip.NewWriter(w)
	defer z.Close()
	done := map[string]bool{}
	for _, k := range l.P.Packages {
		for _, f := range k.Files {
			if done[f.Path] {
				continue
			}
			done[f.Path] = true
			full, err := inside(l.P.Folder, f.Path)
			if err != nil {
				continue
			}
			src, err := os.Open(full)
			if err != nil {
				continue
			}
			dst, err := z.Create(f.Path)
			if err == nil {
				_, err = io.Copy(dst, src)
			}
			src.Close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}
