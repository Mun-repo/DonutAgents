# Changelog

## 0.1.12

- Fix: 0.1.10 and 0.1.11 set Claude Code's auto-compaction at 160k tokens. A director's conversation could weigh more than that right after compacting, and then compacted again and again. Donut Agents no longer sets a compaction size, and removes the one it set. The summary and the project's state given back after a compaction stay.

## 0.1.11

- A project opened with this version gets the settings that keep the director light right away, without waiting for its agents to change.

## 0.1.10

- The director stays light with no new conversation to open: Donut Agents sets, in the project's own `.claude/settings.local.json`, Claude Code's auto-compaction at 160k tokens (instead of about 400k), a summary that keeps only what the client said and what is running, and a hook that gives the project's state back right after. Other settings in that file are kept.
- "Agents shown in Claude" stays off unless turned on: it launches full sessions, which start about eight times heavier than a light agent.

## 0.1.9

Saving tokens is now built in and visible. Measured on one small task (read a file, reply one line): 89,072 tokens for an agent that loads every installed tool, 13,003 for one that loads only its own.

- "Saved" counter in the top bar and the usage panel: the tokens agents did not have to re-read, compared with plain Claude Code where each agent loads every installed tool on each call. Measured in the logs: the size of a start with every tool is learned from past runs on the machine.
- Automatic: after its first run, an agent keeps only the tools it used. No need to run `donut trim` any more (it still does all agents at once).
- Cost of each task: what its agent spent on it, shown in the agent's task list and in "Costliest tasks".
- Default rules: at most 3 screenshots per task unless the look is the task, a final reply of 5 lines at most (the detail goes in the file), tasks sized to be finished in one go, quality checks only where players will see it or it could break.

## 0.1.8

- "Agents shown in Claude": the director was falling back to a plain agent because the session tool is not loaded at the start of a conversation. The launch call now tells it to load that tool first, and to fall back only if it is missing or refused.

## 0.1.7

- The director directs and leaves the work to agents. On a real project, about 60% of the director's tokens went to work it did itself (app tools, shell, file reads), each call re-reading its whole conversation. Its rules now say so, and `wait` points it out when it makes hands-on calls itself, with the size each one re-reads.
- `donut task T12` prints the call that launches (or relaunches) the agent of an open task.

## 0.1.6

Fewer tokens than plain Claude Code agents. Measured on a real project's logs: an agent launched with no tool list started at about 79k tokens (every tool of every MCP server installed), against about 9k with a list, and re-read it on each call.

- Each agent loads only the tools it uses: basic tools plus the MCP servers named for it (`mcp` in the team). An agent whose needs are unknown keeps every tool until `donut trim` learns, from its past runs, which servers it really called. The usage panel has a "Lighten the agents" button for the same thing.
- `donut tools <agent> --mcp A,B` sets an agent's servers by hand (`--all` gives back every tool). An agent missing a tool blocks with "missing tool: X" instead of working around it.
- Hand-over: once an agent re-reads more than 90k tokens per call, its next step tells it to stop cleanly with `donut relay <task> --note "..."`; the director relaunches a fresh agent that starts from the note.
- When the director's own conversation re-reads more than 160k tokens per message, the app and the director suggest a new conversation (`/donut` picks everything up).
- The usage panel shows, per agent, what it loads at start and what it re-reads per call.
- Agents are told to read long files by section and to prefer a text check to a screenshot.

## 0.1.5

- New setting, "Agents shown in Claude": in the Claude desktop app, each agent the director puts to work runs as its own session, named after the agent ("Ada · Codeur"), listed under the director's session, and archived once its work is checked. Off by default; without the desktop app, agents run as before.

## 0.1.4

- Agents launched by the director carry their first name and job (for example "Ada · Codeur") as their description, so Claude's list of running agents shows who is working.

## 0.1.3

- Each desk, with the agent standing next to it, sits in the middle of its place: nothing sticks out of an area any more. A short last row and a short block in a tall area are centred too.
- Liquid glass: bars, sheets, menus and areas are clear glass with a light edge, over a softly coloured background.
- Rounded rectangles replace pills on buttons, chips and bars. The logo in the corner stands alone, with nothing around it.

## 0.1.2

- The floor takes the shape of the screen: areas spread sideways (16:9 or wider) instead of stacking, so the whole team fits without moving around.

## 0.1.1

- `donut import <folder>`: brings a project made with El Donut Agents (its `.eldonut` folder) into Donut Agents. Team with its full instructions, tasks, reports, images, charts, simulated opinions, decisions, journal and roadmap. The old folder is left as it is, and running the import again only adds what is new.
- An agent can keep its own instructions (`.donut/prompts/<id>.md`) and its list of tools.
- The machine picked for a new agent matches whole words, so a job title no longer lands on the wrong desk.

## 0.1.0

First release of Donut Agents, a full rewrite of El Donut Agents as a general tool.

- One program, no dependency. `/donut` in Claude Code opens the app, linked to the conversation.
- First steps: idea, name, questions (8 to 200) or free description, tools with marks, power slider, folder picker, team size, team list with add and remove.
- The floor: areas per category, a desk and a machine per agent, agents that sit to work and carry deliveries, clickable parcels, curves between agents that work together.
- Category names, descriptions and colours edited in place.
- Agent sheet: current action, tasks with steps, deliveries, skills, usage, model and thinking level.
- Readers for Markdown, text, PDF, images, video, audio, CSV, web pages and code.
- Skills: read, edit, comment for the workshop agent, add.
- Roadmap with phases and current goal.
- Usage per agent read from the Claude Code logs, with an audit by the saver agent.
- Notifications when an agent is stuck, when work waits for you, when a phase ends.
- Light and dark themes, French and English.
- Read-only access for other computers with `serve --lan`.
- Self-update from GitHub releases, checked by SHA-256.
- Installers for Windows, macOS and Linux, and a download page.
