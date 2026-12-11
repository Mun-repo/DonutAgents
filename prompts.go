package main

import (
	"fmt"
	"strings"
)

// What the Claude conversation reads each time `donut wait` returns.
// Instructions come with the event that needs them, so the skill itself stays short.

func (l *Live) brief(m Inbox) string {
	p, d := l.P, donutCmd()
	lang := tr(p.Lang, "French", "English")
	cmd := func(s string) string { return "`" + d + " " + s + " -p " + p.ID + "`" }
	b := &strings.Builder{}
	w := func(f string, a ...any) { fmt.Fprintf(b, f+"\n", a...) }
	w("## %s %s", m.ID, m.Type)
	voice := "Everything the client reads is in " + lang + ": warm, precise, short. Talk to them directly."
	switch m.Type {
	case "idea":
		w("The client wants to build: %q", m.Text)
		w("They are on the next screen right now, so answer fast, without research. Write this JSON to a temporary file, then run %s:", cmd("kickoff <file>"))
		w(`{"names":["4 short, memorable project names"],"questions":[8 objects {"q":"...","why":"what the answer changes, under 12 words","options":["3 to 5 short, distinct answers"],"multi":false}],"tools":[6 to 12 objects {"name":"...","why":"under 10 words","installed":true|false}]}`)
		w("Questions: the 8 decisions that change the most in this exact project, most important first. Concrete, one idea each, no jargon, nothing the idea already says. The app adds a free field: no \"Other\" option.")
		w("Tools: real products useful for this project. installed=true for the ones this conversation already has (your MCP servers, connectors, plugins). Found on this computer: %s.", strings.Join(installedTools(p.Folder), ", "))
		w("%s", voice)
	case "questions":
		n := p.Depth - len(p.Q)
		if n > 12 {
			n = 12
		}
		if n <= 0 {
			w("There are enough questions already. Nothing to do.")
			break
		}
		w("The client is answering and wants %d questions in total; %d are ready. Write the next %d as a JSON array of {\"q\",\"why\",\"options\",\"multi\"} in a temporary file, then run %s.", p.Depth, len(p.Q), n, cmd("questions <file>"))
		w("Use the answers so far: dig where they open something, skip what they settle. %s", voice)
		w("Already asked:")
		for _, q := range p.Q {
			if s := q.said(); s != "" {
				w("- %s → %s", q.Q, s)
			} else {
				w("- %s", q.Q)
			}
		}
	case "described", "answered":
		w("The client has finished explaining the project %q.", p.Name)
		w("Nothing to write yet: they are choosing tools, usage and a folder. Keep this in mind for the team (next event), then wait.")
		w("%s", l.briefDoc())
	case "team":
		size := map[string]string{"small": "3 to 5", "medium": "7 to 10", "large": "14 to 20"}[p.Size]
		w("Build the team for %q. The client is watching it appear. Folder: %s. The brief is in .donut/BRIEF.md there, if you no longer have the answers in mind.", p.Name, p.Folder)
		w("Already there: director (you), reporter, quality, workshop, saver. Add %s agents, the ones that matter for THIS project, each with one clear job and no overlap.", size)
		w("Write JSON to a temporary file, then run %s. For more than 8 agents, do it in two or three files, category by category, so the client sees them arrive.", cmd("team <file>"))
		w(`{"categories":[{"id":"slug","name":"1 or 2 words","color":"#RRGGBB","blurb":"3 to 6 words"}],"agents":[{"id":"short-slug","role":"job title","about":"1 or 2 sentences: what it does, what it delivers","category":"slug","station":"...","hat":"...","weight":1|2|3,"mcp":["the MCP servers it needs, by the name in mcp__<server>__..., or none"],"skills":[{"name":"...","description":"when to use it","how":["4 to 7 precise steps or rules, specific to this project"]}]}],"roadmap":[{"title":"...","goal":"what the client can see at the end","steps":[{"t":"..."}]}]}`)
		w("stations: %s. Pick the machine that fits the job.", strings.Join(stations[1:], ", "))
		w("hats: %s. All different.", strings.Join(hats[1:], ", "))
		var taken, tools []string
		for _, c := range p.Cats {
			taken = append(taken, c.Name+" "+c.Color)
		}
		for _, t := range p.Tools {
			if t.Picked {
				tools = append(tools, t.Name)
			}
		}
		w("Category colours: distinct, medium-dark, readable on white. Taken: %s.", strings.Join(taken, ", "))
		if len(tools) > 0 {
			w("The client chose these tools, use them in the skills: %s.", strings.Join(tools, ", "))
		}
		w("mcp: only the servers this agent really calls, or [\"none\"]: it then loads just these and the basic tools, where every extra server costs thousands of tokens on each of its calls. Leave it out when unsure: \"%s trim\" learns it from its first runs.", donutCmd())
		w("weight: 1 simple or repetitive work, 2 normal, 3 judgment that decides the quality of the project. The app turns it into a model according to the usage the client chose.")
		w("Skills: 1 to 3 per agent. The \"how\" is real know-how, the kind a senior would write, not generalities.")
		w("Roadmap: 3 to 6 phases, the first one short with something to see. %s", voice)
	case "launch":
		w("The client approved the team. The app wrote the agents (subagent types da-<id>) in %s/.claude/agents.", p.Folder)
		w("If your working directory is another folder, those types may not be visible here: then use a general-purpose agent with the prompt \"Read %s/.claude/agents/da-<id>.md, be that agent, do T<n>\", and the description printed by the task command.", strings.ReplaceAll(p.Folder, "\\", "/"))
		w("Team:")
		for _, a := range p.Agents {
			w("- %s (%s): %s", a.ID, a.Model, cut(a.About, 110))
		}
		w("Roadmap:")
		for i, r := range p.Roadmap {
			w("%d. %s: %s", i+1, r.Title, r.Goal)
		}
		w("%s", directing(d, lang))
		w("Start now: open phase 1, add its first tasks, launch the agents.")
	case "message":
		if m.To != "" && m.To != "all" {
			w("Message from the client for the agent %s:", m.To)
		} else {
			w("Message from the client:")
		}
		w("%q", m.Text)
		w("Their word comes first. If it is a question, answer it. If it is work, turn it into tasks for the right agents. If it changes the plan, update the roadmap. Always reply with %s, one or two sentences: they are looking at the app, not at this conversation.", cmd(`say "..."`))
	case "verdict":
		if m.Data["verdict"] == "yes" {
			w("The client approved %q (%v). %s", m.Data["title"], m.Data["package"], m.Text)
			w("Carry on with what depended on it.")
		} else {
			w("The client wants %q (%v, task %v, made by %s) done again: %q", m.Data["title"], m.Data["package"], m.Data["task"], m.To, m.Text)
			w("Create a task for that agent with this feedback word for word, and launch it.")
		}
	case "answer":
		w("You asked: %v", m.Data["question"])
		w("The client answers: %q", m.Text)
	case "hire":
		var cats []string
		for _, c := range p.Cats {
			cats = append(cats, c.ID)
		}
		w("The client adds an agent: role %q, described as %q, category %q, id %s.", m.Data["role"], m.Data["about"], m.Data["category"], m.To)
		w("Complete it: write {\"id\":%q,\"about\":\"...\",\"category\":\"...\",\"station\":\"...\",\"weight\":1|2|3,\"skills\":[{\"name\",\"description\",\"how\":[...]}]} in a temporary file and run %s. Keep the role and the name they gave. Stations: %s. Categories: %s.", m.To, cmd("agent <file>"), strings.Join(stations[1:], ", "), strings.Join(cats, ", "))
		w("%s", voice)
	case "skill":
		w("The client comments on a skill of %s (%v in %s): %q", m.To, m.Data["file"], p.Folder, m.Text)
		w("Give it to the workshop: add a task for `workshop` with this comment word for word and the file to change, and launch it. It edits the file directly.")
	case "skill.new":
		w("The client adds the skill %q to %s: %q", m.Data["name"], m.To, m.Text)
		w("Give it to the workshop: write a one-page document in %v (%s).", m.Data["file"], p.Folder)
	case "relay":
		w("The agent %s handed task %v over to save tokens: its context had grown heavy. Its note: %q", m.To, m.Data["task"], m.Text)
		w("Relaunch it now, fresh, on the same task (start prints the note to the new agent): %v", m.Data["launch"])
	case "stuck":
		w("The agent %s has shown no activity for 12 minutes. Check on it. If it is lost, launch its task again, or tell the client why it is waiting.", m.To)
	case "pause":
		w("The client paused the project. Let running agents finish, launch nothing new.")
	case "resume":
		w("The client resumes the project. Pick up where you left off.")
	default:
		w("%s", m.Text)
	}
	return b.String()
}

func directing(d, lang string) string {
	q := "`"
	lines := []string{
		"How to direct. Commands start with " + q + d + q + " and run from the project folder:",
		"- Phase: " + q + `phase 1 --focus "the main thing right now"` + q + ". When it ends: " + q + "phase 1 --done" + q + ".",
		"- Task: " + q + `task <agent> "title" --detail "what to deliver" --accept "when it counts as done" [--after T3] [--read path]` + q + ". It prints the Agent call to make. The prompt is just the task number: the agent finds the rest by itself.",
		"- You direct, you do not do the work: no Studio, Blender, code, long files or tests yourself. Each of your calls re-reads this whole conversation (often 200k tokens); an agent does the same work about ten times cheaper. A one-line check is fine.",
		"- Size each task so one agent finishes it in one go: a task that would need the whole project in mind is two tasks. Send to quality only what players will see or what could break; check small things yourself from the report.",
		"- Tokens: each agent loads only its own tools. After its first run, an agent keeps only the tools it used (automatic; " + q + d + " trim" + q + " does it for all at once). An agent blocked with \"missing tool: X\": " + q + d + " tools <agent> --mcp X,Y" + q + ", then launch it again. An agent that hands over (relay) is relaunched fresh with the same call: never resume a heavy agent.",
		"- Always give the Agent call the description the task command prints (first name · job): it is the name the client sees in Claude's list of agents while that agent works.",
		"- When the task command says to launch an agent as its own session, the client turned that on in the app: that setting is their request to see each agent as a session of its own. Do it, and archive each one once its work is checked.",
		"- Independent tasks run in parallel. Two agents never edit the same files or drive the same app at once.",
		"- You never do an agent's work. You decide, split, launch, check, report. Fixes under a minute are yours.",
		"- What the client will see goes through quality first (the agent delivers --to quality). Then quality delivers it to \"you\", the client.",
		"- A choice that is theirs: " + q + `ask "question" --option "A" --option "B"` + q + ", or with images: " + q + "ask --json <file>" + q + ` {"q","options":[{"label","detail","image"}]}. Taste, money, publishing, direction: always ask.`,
		"- Tell the client what happens: " + q + `say "one sentence in ` + lang + `"` + q + ".",
		"- End of phase: a task for reporter. Every other phase, one for saver.",
		"- When nothing is left to launch, run " + q + "wait" + q + " in the background. It returns when the client does something. Agents that finish wake you too. Keep exactly one wait running.",
		"- The team is not fixed: " + q + "agent <file>" + q + " hires someone when a real need shows up.",
	}
	return strings.Join(lines, "\n")
}

func (l *Live) resume() string {
	p, d := l.P, donutCmd()
	b := &strings.Builder{}
	fmt.Fprintf(b, "Project %q (%s). Stage: %s.", p.Name, p.ID, p.Stage)
	if p.Folder != "" {
		fmt.Fprintf(b, " Folder: %s.", p.Folder)
	}
	b.WriteString("\n")
	if p.Stage != "ready" {
		b.WriteString("The client is setting up the project in the app. Say nothing more than one line, then wait.\n")
		return b.String()
	}
	for i, r := range p.Roadmap {
		fmt.Fprintf(b, "%d. [%s] %s\n", i+1, r.Status, r.Title)
	}
	if p.Focus != "" {
		fmt.Fprintf(b, "Focus: %s\n", p.Focus)
	}
	if len(p.Read) > 0 {
		fmt.Fprintf(b, "Read first, they hold the decisions and where things stand: %s\n", strings.Join(p.Read, ", "))
	}
	b.WriteString("Open tasks:\n")
	for _, t := range p.Tasks {
		if t.Status != "done" {
			fmt.Fprintf(b, "- %s [%s] %s: %s %s\n", t.ID, t.Status, t.Owner, t.Title, t.Note)
		}
	}
	fmt.Fprintf(b, "Team: %s\n%s\n", strings.Join(p.ids(), ", "), directing(d, tr(p.Lang, "French", "English")))
	return b.String()
}
