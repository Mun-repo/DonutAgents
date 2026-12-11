# Commands

You rarely type these yourself: `/donut` runs `donut open`, and Claude and the agents run the rest. They are listed here so you can see what happens, and script it if you want.

## For you

| Command | What it does |
|---|---|
| `donut open [idea] [--lang fr\|en] [--new 1]` | Opens the app for the current folder, creating a project if there is none |
| `donut status` | Prints what the team is doing |
| `donut task T12` | Prints the call that launches (or relaunches) the agent of an open task |
| `donut trim [--dry]` | Each agent that still loads every tool gets the list of what it really used in this project (basic tools plus the MCP servers it called). Saves tens of thousands of tokens per launch. `--dry` only shows what would change |
| `donut tools <agent> --mcp A,B` | Sets the MCP servers an agent loads. `--all` gives it every tool again |
| `donut relay <task> --note "..."` | For an agent whose context grew heavy: hands its task to a fresh agent with a short note |
| `donut import <folder> [--lang fr]` | Brings a project made with El Donut Agents into Donut Agents: reads `<folder>/.eldonut` and writes `<folder>/.donut` next to it. The old folder is never changed; reports and images are shown from where they are. Run it again to add what is new. `--agents <dir>` says where the old agent files are (default: `~/.claude/agents`) |
| `donut usage` | Prints tokens per agent |
| `donut serve [--port N] [--lan]` | Runs the app in the foreground. `--lan` lets other computers look, never change anything |
| `donut stop` | Stops the app |
| `donut install` | Copies the program to `~/.donut/bin` and adds `/donut` to Claude Code |
| `donut update` | Installs the latest release |
| `donut uninstall` | Removes `/donut` and the program. Projects stay |

## For the director (the Claude conversation)

| Command | What it does |
|---|---|
| `donut wait [--seconds N]` | Waits for something to happen in the app, prints it with what to do next |
| `donut kickoff <file>` | Sends name ideas, first questions and suggested tools |
| `donut questions <file>` | Sends more questions |
| `donut team <file>` | Adds categories, agents and a roadmap |
| `donut agent <file>` | Adds one agent |
| `donut roadmap <file>` | Sets the phases |
| `donut phase <n> [--focus "..."] [--done]` | Moves to a phase, sets the current goal |
| `donut task <agent> "title" [--detail] [--accept] [--after T1,T2] [--read a,b]` | Creates a task |
| `donut say "text" [--from agent] [--notify]` | Shows a line in the app |
| `donut ask "question" --option A --option B [--from agent]` | Asks the client a question with choices |

Files are JSON. Use `-` to read from standard input.

## For the agents

| Command | What it does |
|---|---|
| `donut start <task> [--steps "a\|b\|c"]` | Takes a task and shows its steps |
| `donut step <task>` | Ticks the next step |
| `donut deliver <task> --to <agent\|you> --title "..." --file path [--file path] [--note "..."] [--report]` | Hands the work over. The parcel appears on the recipient's desk |
| `donut block <task> reason` | Says it is stuck. You are notified |

## Files

| Path | What it holds |
|---|---|
| `<project>/.donut/state.json` | The project: brief, team, tasks, deliveries |
| `<project>/.donut/events.jsonl` | The journal |
| `<project>/.donut/BRIEF.md` | The brief, for the agents |
| `<project>/.donut/skills/<agent>/*.md` | Skills, editable in the app |
| `<project>/.claude/agents/da-*.md` | The agents, as Claude Code subagents. Generated: edit them in the app |
| `~/.donut/` | The program, the list of projects, your preferences |

## Environment

| Variable | Use |
|---|---|
| `DONUT_HOME` | Another place than `~/.donut` (tests) |
| `DONUT_PORT` | Another port than 4720 |
| `DONUT_NO_BROWSER` | Do not open the browser |
| `DONUT_WEB` | Serve the app from this folder instead of the embedded copy (development) |
