package main

// The data model of a project. One JSON file per project: <folder>/.donut/state.json.

type Question struct {
	ID      string   `json:"id"`
	Q       string   `json:"q"`
	Why     string   `json:"why,omitempty"`
	Options []string `json:"options"`
	Multi   bool     `json:"multi,omitempty"`
	Answer  []string `json:"answer,omitempty"`
	Free    string   `json:"free,omitempty"`
	Skipped bool     `json:"skipped,omitempty"`
	Sent    bool     `json:"sent,omitempty"`
}

type Tool struct {
	Name      string `json:"name"`
	Why       string `json:"why,omitempty"`
	Installed bool   `json:"installed,omitempty"`
	Picked    bool   `json:"picked,omitempty"`
	Suggested bool   `json:"suggested,omitempty"`
}

type Category struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Blurb string `json:"blurb,omitempty"`
}

type Skill struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	How         []string `json:"how,omitempty"`
	File        string   `json:"file"` // relative to .donut/skills
}

type Agent struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Role     string   `json:"role"`
	About    string   `json:"about"`
	Category string   `json:"category"`
	Station  string   `json:"station"`
	Hat      string   `json:"hat"`
	Weight   int      `json:"weight"` // 1 light, 2 standard, 3 critical
	Model    string   `json:"model"`
	Effort   string   `json:"effort,omitempty"`
	Pinned   bool     `json:"pinned,omitempty"` // model chosen by hand: the usage slider leaves it alone
	Core     bool     `json:"core,omitempty"`
	Tools    string   `json:"tools,omitempty"` // explicit tool list (imported, or learned by trim)
	MCP      []string `json:"mcp,omitempty"`   // MCP servers this agent needs, by name
	Skills   []Skill  `json:"skills"`
	Status   string   `json:"status"` // idle, working, waiting, blocked, done
	Note     string   `json:"note,omitempty"`
	Since    string   `json:"since,omitempty"`
}

type Step struct {
	T    string `json:"t"`
	Done bool   `json:"done"`
}

type File struct {
	Path string `json:"path"` // relative to the project folder, forward slashes
	Kind string `json:"kind"`
	Size int64  `json:"size"`
}

type Task struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail,omitempty"`
	Accept   string   `json:"accept,omitempty"`
	Owner    string   `json:"owner"`
	Status   string   `json:"status"` // todo, doing, review, done, blocked
	After    []string `json:"after,omitempty"`
	Read     []string `json:"read,omitempty"`
	Steps    []Step   `json:"steps,omitempty"`
	Note     string   `json:"note,omitempty"`
	Created  string   `json:"created"`
	Started  string   `json:"started,omitempty"`
	Finished string   `json:"finished,omitempty"`
	Tokens   int64    `json:"tokens,omitempty"` // what its agent spent on it (tokens in and out)
	Spent0   int64    `json:"spent0,omitempty"` // the agent's count when the task (re)started
}

type Package struct {
	ID       string `json:"id"`
	From     string `json:"from"`
	To       string `json:"to"` // agent id or "you"
	Task     string `json:"task,omitempty"`
	Title    string `json:"title"`
	Note     string `json:"note,omitempty"`
	Files    []File `json:"files"`
	T        string `json:"t"`
	Report   bool   `json:"report,omitempty"`
	Open     bool   `json:"open"`              // still on the recipient's desk
	Verdict  string `json:"verdict,omitempty"` // yes, redo
	Feedback string `json:"feedback,omitempty"`
	Src      string `json:"src,omitempty"` // where an imported package comes from
}

type Option struct {
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Image  string `json:"image,omitempty"`
}

type Ask struct {
	ID      string   `json:"id"`
	From    string   `json:"from"`
	Q       string   `json:"q"`
	Options []Option `json:"options"`
	Answer  string   `json:"answer,omitempty"`
	T       string   `json:"t"`
}

type Phase struct {
	Title  string `json:"title"`
	Goal   string `json:"goal,omitempty"`
	Status string `json:"status"` // todo, doing, done
	Steps  []Step `json:"steps,omitempty"`
}

type Event struct {
	T      string `json:"t"`
	Kind   string `json:"kind"`
	Agent  string `json:"agent,omitempty"`
	Text   string `json:"text"`
	Ref    string `json:"ref,omitempty"`
	Notify bool   `json:"notify,omitempty"`
}

// Inbox holds what the web app sends to the Claude conversation.
type Inbox struct {
	ID        string         `json:"id"`
	T         string         `json:"t"`
	Type      string         `json:"type"`
	To        string         `json:"to,omitempty"`
	Text      string         `json:"text,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
	Delivered bool           `json:"delivered"`
}

type Session struct {
	ID    string `json:"id"`
	Since string `json:"since"`
}

type Project struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	FullBase int64      `json:"fullBase,omitempty"` // tokens an agent starts with when it loads every tool, learned from the logs
	Idea     string     `json:"idea"`
	Brief    string     `json:"brief"`
	Lang     string     `json:"lang"`
	Folder   string     `json:"folder"`
	Stage    string     `json:"stage"`
	Created  string     `json:"created"`
	Names    []string   `json:"names,omitempty"`
	Depth    int        `json:"depth"`
	Q        []Question `json:"questions"`
	Tools    []Tool     `json:"tools"`
	Usage    int        `json:"usage"`
	Size     string     `json:"size"`
	Cats     []Category `json:"categories"`
	Agents   []*Agent   `json:"agents"`
	Tasks    []*Task    `json:"tasks"`
	Packages []*Package `json:"packages"`
	Asks     []*Ask     `json:"asks"`
	Roadmap  []Phase    `json:"roadmap"`
	Focus    string     `json:"focus"`
	Read     []string   `json:"read,omitempty"` // notes the director reads when it resumes
	Paused   bool       `json:"paused"`
	Inbox    []Inbox    `json:"inbox"`
	Sessions []Session  `json:"sessions"`
	Seen     string     `json:"seen"`
	Active   int64      `json:"activeSeconds"`
	Seq      int        `json:"seq"`
}
