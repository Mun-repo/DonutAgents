# Changelog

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
