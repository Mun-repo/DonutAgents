<p align="center"><img src="web/icon.svg" width="84" alt="Donut Agents"></p>
<h1 align="center">Donut Agents</h1>
<p align="center">A team of Claude agents you can watch work.<br>One command in Claude Code, one app in your browser.</p>
<p align="center"><a href="https://donut-agents.vercel.app">Website</a> · <a href="#install">Install</a> · <a href="#how-it-works">How it works</a> · <a href="docs/commands.md">Commands</a> · <a href="docs/design.md">Design</a> · <a href="#français">Français</a></p>

---

Type `/donut` in a Claude Code conversation and say what you want to build. Donut Agents opens an app in your browser, linked to that conversation. Claude asks what it needs to know, puts together a team of agents for your project, and directs them. You follow the work on a live floor plan, open what they deliver, and decide.

It works for any project: an app, a brand, a book, a game, a study. It is not tied to one kind of work.

## Install

**Windows**: download [DonutAgents-Setup.exe](https://github.com/Mun-repo/DonutAgents/releases/latest/download/DonutAgents-Setup.exe) and open it. Or, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/Mun-repo/DonutAgents/main/scripts/install.ps1 | iex
```

**macOS and Linux**:

```sh
curl -fsSL https://raw.githubusercontent.com/Mun-repo/DonutAgents/main/scripts/install.sh | sh
```

**From Claude Code**: paste this in a conversation.

```
Install Donut Agents: run the install script from https://github.com/Mun-repo/DonutAgents for my system, then tell me to type /donut.
```

The installer is one small file. It copies itself to `~/.donut/bin`, adds the `/donut` command to Claude Code, and needs no admin rights. You need [Claude Code](https://claude.com/claude-code) and nothing else: no Node, no Python, no account.

Then, in Claude Code:

```
/donut an online shop for handmade candles
```

## How it works

| Step | What you do | What happens |
|---|---|---|
| Idea | Say what you want to build | A project is created and named |
| Brief | Answer questions (8 to 200, your choice) or describe everything at once | Claude writes the brief |
| Tools | Pick what you work with | Tools already linked to Claude are pre-checked |
| Power | Move one slider | It sets the model of each agent, from frugal to unlimited |
| Folder | Choose a folder on your computer | The agents work there |
| Team | Pick a size, adjust the list | Agents are written as Claude Code subagents |
| Work | Follow, open deliveries, approve or ask for a redo | Claude hands tasks to the right agents |

### The floor

- Each category of agents has its own area and colour. Click a title to rename it, click its dot to change its colour.
- Each agent has a desk and a machine that fits its job. Agents sit down when they work and carry what they make to whoever needs it.
- Parcels are real deliveries. Click one to open it.
- Click an agent to see what it is doing, its tasks, what it made, its skills, its usage, and who it works with. Hover a curve to read what passes between two agents.
- The roadmap, at the top, shows the phases and the current goal.

### What you can open

Documents (Markdown, text, PDF), images, video, audio, tables (CSV), web pages and code all open inside the app. Reports written by agents are regular deliveries.

### Skills

Every agent has skills: short documents that say how it does a given job in this project. Open one, edit it in place, or leave a comment for the workshop agent, which rewrites it.

### Usage

Token counts are read from the Claude Code logs on your computer, per agent, without spending a token. One agent, the saver, looks for waste when you ask for an audit.

### Notifications

The app tells you when an agent is stuck, when work is waiting for you, and when a phase is done. System notifications are optional.

## Privacy and safety

- The app runs on your computer, on `127.0.0.1`. It has no account and no telemetry.
- `donut serve --lan` lets other computers on your network look, never change anything.
- The only network calls made by the program are the update check and download, from this repository's releases. Each download is checked against its SHA-256.
- Agents work through Claude Code and follow its permission rules.

## Update and remove

The app checks for a new release a few times a day and updates itself; you can turn that off in its settings.

```
donut update
donut uninstall
```

Your projects are plain files in each project's `.donut` folder. Removing the app leaves them in place.

## Build from source

```sh
git clone https://github.com/Mun-repo/DonutAgents
cd DonutAgents
go build -o donut .
./donut install
```

Go 1.23 or later, no dependency. The web app is plain HTML, CSS and JavaScript in `web/`, embedded in the binary. While working on it, set `DONUT_WEB=web` to serve the files from disk.

| Path | What is there |
|---|---|
| `main.go` | The `donut` command |
| `server.go`, `actions.go`, `store.go` | The local server and the project state |
| `team.go`, `prompts.go` | Agents, models, and what Claude is told at each step |
| `usage.go` | Token counts from the Claude Code logs |
| `system.go` | Install, update, folders |
| `web/` | The app |
| `skill/` | The `/donut` command for Claude Code |
| `site/` | The download page |

A release is a tag: `git tag v0.2.0 && git push --tags`. The workflow builds every system and publishes the checksums.

## Français

Donut Agents transforme une conversation Claude Code en équipe d'agents, avec une app pour la suivre et la diriger.

1. Installe : télécharge [DonutAgents-Setup.exe](https://github.com/Mun-repo/DonutAgents/releases/latest/download/DonutAgents-Setup.exe) et ouvre-le (ou utilise une des commandes ci-dessus).
2. Dans Claude Code, tape `/donut` suivi de ce que tu veux construire.
3. L'app s'ouvre dans ton navigateur. Réponds aux questions, choisis tes outils, la puissance, le dossier et la taille de l'équipe.
4. Suis le travail sur le plan, ouvre les livraisons, valide ou demande de refaire.

L'app est en français ou en anglais, selon la langue de ta conversation.

## License

MIT. Tool marks come from [Simple Icons](https://simpleicons.org) (CC0); each brand belongs to its owner.
