# Twotto v2

A modular Discord bot built with Go and [discordgo](https://github.com/bwmarrin/discordgo), featuring a custom module-based architecture for commands, events, and scheduled tasks.

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Modules](#modules)
  - [Core](#core)
  - [Ledger (Message Logging)](#ledger--message-logging-)
  - [Permissions](#permissions)
  - [Reaction Roles](#reaction-roles)
  - [Whitelist](#whitelist)
  - [Yiff](#yiff)
  - [Extras](#extras)
  - [AutoKick](#autokick)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [Development](#development)

## Features

- **Modular design** — Each feature is a self-contained module implementing the `Module` interface (Commands, Events, Tasks).
- **Slash commands** via Discord's new application command system.
- **Message ledger** — Per-guild logging channel that captures message creates, edits, and deletes.
- **Permission middleware** — Role-based command access control with a `CommandWithPermissions` interface.
- **Event-driven architecture** — Compile-time event stacks with middlewares and handlers.
- **Scheduled tasks** — Cron-like background jobs per module.
- **SQLite persistence** — GORM + SQLite for all data storage, with auto-migration on startup.
- **Structured logging** — Zero-log with timestamped console output.
- **Docker support** — Single Dockerfile to build and run the bot.

## Architecture

The bot follows a layered module architecture:

```
cmd/bot/main.go              # Entry point — loads config, boots everything
internal/api/                # Bot API layer
├── module.go                # Module interface & ModuleManager
├── commands.go              # CommandManager, slash command registration
├── events.go                # EventManager, event dispatch
└── tasks.go                 # TaskManager, background job scheduling

internal/config/             # JSON-based config provider
internal/modules/            # Feature modules
├── core/                    # Core utilities (ping, restart, error test, middlewares)
├── extras/                  # Miscellaneous utility commands (say)
├── ledger/                  # Message logging / audit trail
├── permissions/             # Role-based permission system
├── reaction_roles/          # Reaction-role assignment
├── whitelist/               # Server/member whitelisting
├── yiff/                    # E621 integration (art retrieval + popular posts task)
└── autokick/                # Voice channel timeout management
```

Each module implements `api.Module`:

```go
type Module interface {
    Events()  ([]EventStack,  error)
    Tasks()   ([]TaskStack,   error)
    Commands()([]CommandStack, error)
}
```

This allows any new feature to simply plug into the module manager without touching core logic.

## Modules

### Core

Provides foundational functionality shared across the bot.

| Command        | Description                            |
| -------------- | -------------------------------------- |
| `/ping`        | Pong response — checks bot health.     |
| `/restart`     | Gracefully shuts down and restarts.    |
| `/error-test`  | Simulates an error for debugging.      |

Also includes a `RecoverMiddleware` that catches panics in command execution and returns a user-friendly message.

### Ledger (Message Logging)

Manages an audit trail of message activity within each guild. Logs are sent to a designated channel.

| Subcommand         | Description                                        |
| ------------------ | -------------------------------------------------- |
| `enable <channel>` | Enables logging, pointing to a specified channel.  |
| `disable`          | Disables logging for this guild.                   |
| `status`           | Shows current logging state (enabled/disabled + channel). |

Requires the `ledger.command` permission.

Events handled:

- `on_message_create` — Log when messages are posted.
- `on_message_edit`   — Log when existing messages are edited.
- `on_message_delete` — Log when messages are deleted.

### Permissions

Role-based access control for commands. Administrators can grant or revoke specific command-level permissions from users.

Uses the `CommandWithPermissions` interface to declare which permissions a command requires. Applied as middleware before command execution.

### Reaction Roles

Allows assigning roles to members by reacting to messages with specific emoji. Supports full CRUD operations and listens for reaction add/remove events.

Database models:

- `ReactionRole` — Maps a message ID + emoji to a role ID.
- `ReactionRoles` — Aggregate model for a guild's configuration.

### Whitelist

Controls whether a server or individual members can interact with the bot at all. Configurable through settings and per-user overrides.

Events handled:

- Message creation, edit, delete — checks whitelist status before passing to other modules.

### Yiff

Integrates with [E621](https://e621.net), an anime-style art board website. Includes a command for fetching random/art content and a periodic "popular posts" background task that publishes trending artwork.

Dependencies:

- Custom `IE621Service` abstracting the E621 API.
- Scheduled task via `robfig/cron`.

### Extras

A home for miscellaneous utility commands.

| Command     | Description                              | Permission                  |
| ----------- | ---------------------------------------- | --------------------------- |
| `/say`      | Send a message as the bot into any channel. | `extras.say.command` (admin) |

Requires `extras.say.command` permission. Administrators can grant this to specific users via the `/permission` command.

### AutoKick

Manages voice channel timeouts — automatically kicks users from VC after a set duration and provides manual control commands.

| Subcommand            | Description                                                      | Permission                |
| --------------------- | ---------------------------------------------------------------- | ------------------------- |
| `schedule [duration]` | Schedule a kick for yourself when in a VC. Defaults to 60m.     | Open (anyone)             |
| `cancel`              | Cancel your pending scheduled kick.                              | Open (anyone)             |
| `kick <user>`         | Instantly kick another user from their voice channel.           | `autokick.kick.command`   |

Additionally, joining any voice channel **auto-schedules** a kick after 15 minutes. Moving between channels resets the timer. Leaving cancels it. This behavior applies to all non-bot users by default.

Requires the `IntentsGuildVoiceStates` intent to be enabled. See [Configuration](#configuration) below.

## Getting Started

### Prerequisites

- Go 1.26+
- SQLite (bundled via CGO in `mattn/go-sqlite3`)
- A Discord bot token ([Discord Developer Portal](https://discord.com/developers/applications))
  - Required intents: **Server Members**, **Message Content** (for permissions), **Voice States** (for autokick)

### Local Setup

```bash
# Clone the repo
git clone https://github.com/DownloadableFox/twotto-v2.git
cd twotto-v2

# Download dependencies
go mod download

# Create config file
mkdir -p config
cat > config/config.json <<EOF
{
  "bot_token": "YOUR_BOT_TOKEN_HERE",
  "db": "data/twotto.db"
}
EOF

# Start the bot
go run ./...
```

### Docker

```bash
docker build -t twotto-v2 .
docker run --name twotto-bot twotto-v2
```

## Configuration

Settings are read from `config/config.json`:

```json
{
  "bot_token": "ODAxMjMu...",
  "db": "data/twotto.db",
  "colors": {
    "info":    34,
    "result":  46,
    "success": 30,
    "warning": 33,
    "error":   31
  }
}
```

| Field       | Type   | Default           | Description                       |
| ----------- | ------ | ----------------- | --------------------------------- |
| `bot_token` | string | _(required)_      | Discord bot authentication token. |
| `db`        | string | `data/twotto.db`  | Path to the SQLite database file. |
| `colors`    | object | _(see above)_     | ANSI color codes for embeds.      |

## Development

### Tooling

The project uses [Taskfile](https://taskfile.dev/) for common commands:

```yaml
version: '3'

tasks:
  start:
    desc: Starts the bot in development mode
    cmds:
      - go run ./...
```

Run it with:

```bash
task start
```

### Adding a New Module

1. Create a package under `internal/modules/your-module/`.
2. Implement the `api.Module` interface.
3. Register it in `cmd/bot/main.go` inside the `RegisterModules` call.

That's it — commands, events, and tasks will automatically register.
