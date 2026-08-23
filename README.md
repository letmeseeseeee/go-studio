# Go Studio

**Go Studio** is a self-hosted AI agent workspace with a Go backend, a Vue 3/TypeScript dashboard, streaming chat, tool execution, MCP integration, skills, memory, scheduled tasks, and multi-agent collaboration.

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8)](https://go.dev)
[![Version](https://img.shields.io/badge/version-v0.1.0-green)](https://github.com/letmeseeseeee/go-studio/releases)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

## Overview

Go Studio combines a lightweight Go runtime with a modern web dashboard and terminal UI. The `gostudio` CLI supports 22+ AI providers and includes file operations, code execution, browser automation, searchable sessions, usage tracking, messaging gateways, and an extensible tool system.

## Engineering Architecture

| Layer | Implementation |
|-------|----------------|
| Interfaces | Cobra CLI, Bubble Tea TUI, and a Vue 3/TypeScript dashboard |
| Agent runtime | Provider routing, streaming generation, context compression, tool execution, approval controls, retries, and recovery |
| Orchestration | Goals, sub-agent DAG execution, scheduled jobs, Kanban dispatching, group chat, and messaging gateways |
| Knowledge | SQLite/FTS5 sessions, Cortex memory, user profiles, prompt caching, and progressive skill loading |
| Extensions | MCP clients and servers, plugins, webhooks, browser automation, and platform adapters |
| Delivery | Embedded frontend assets, single-binary builds, Docker, cross-compilation, and GitHub Actions |

Core packages are organized by responsibility: `cmd/gostudio` provides the application entry point; `internal/agent` implements the execution loop; `internal/provider` normalizes model providers; `internal/tool` hosts the tool registry; `internal/cortex` and `internal/memory` manage cognition and persistence; and `internal/server` exposes the HTTP, WebSocket, and embedded dashboard services.

## Features

### Multi-Provider Support (22+)

DeepSeek, OpenAI, Anthropic, Gemini, Ollama, vLLM, Groq, 硅基流动, Kimi, 智谱GLM, 通义千问, 文心一言, MiniMax, MiMo, 腾讯混元, 豆包, Moonshot, OpenRouter, Together AI, Mistral AI, Cohere, Perplexity, and any OpenAI-compatible endpoint.

### Multi-Model per Provider

Each provider can configure multiple models. The first model in the array is the current active model. Switch models instantly without restart (hot-reload).

### TUI Interface

Built with [BubbleTea](https://github.com/charmbracelet/bubbletea), featuring multi-line input, Markdown rendering, streaming output, and slash commands.

### Web Dashboard

Vue 3/TypeScript frontend with:
- Real-time chat with streaming responses
- Session management (create, search, resume)
- Provider and model configuration with hot-reload
- Skills management
- Cron job scheduling
- Kanban board
- Token usage dashboard with budget alerts
- Group chat for multi-agent conversations

### Coding Mode

A dedicated mode with relaxed permissions, longer timeouts, and support for Python/Node.js code execution -- designed for development workflows.

### Tool System

15+ built-in tools organized into toolsets:

| Toolset | Tools |
|---------|-------|
| **Web** | web_search, web_fetch |
| **File** | read_file, write_file, file_edit, list_files, search_in_files |
| **Terminal** | execute_command, terminal, process |
| **Browser** | browser_navigate, browser_snapshot, browser_click, browser_type |
| **Code Execution** | execute_code (Python, Node.js) |
| **Memory** | memory_store, memory_recall |
| **Skills** | skill (list, invoke, info) |
| **MCP** | mcp_* (from connected servers) |

### Skills System

Auto-creation and progressive loading (L0/L1/L2). Skills are learned from usage patterns and can be installed from Skills Hub.

### Cortex (Cognitive Architecture)

A complete agent cognitive system:
- **Memory System**: SOUL.md (personality), USER.md (user profile), snapshot memory, FTS search
- **Perception**: Input analysis, intent recognition, complexity assessment
- **Cognition**: Planning, decision making, LLM-based task decomposition
- **Execution**: Tool invocation and result processing
- **Skill Evolution (GEPA)**: Automatic skill creation from historical patterns

### Messaging Gateway

Connect your agent to external platforms:

Telegram, Discord, Slack, WhatsApp, WeChat, WeCom, DingTalk, Feishu, QQ, LINE, Matrix.

### MCP Protocol

Connect to external MCP (Model Context Protocol) servers to extend agent capabilities.

### Group Chat

Create group conversations with multiple AI agents. Each agent can have different providers and models.

### Session Management

SQLite-based persistence with FTS5 full-text search across all sessions.

### Token Usage Statistics

Track API consumption with detailed statistics:
- Real-time usage dashboard in Web Dashboard
- CLI command: `gostudio usage`
- Monthly budget with alert thresholds
- Per-model and per-session breakdown

### Sensitive Data Redaction

Automatic redaction of API keys, tokens, passwords, and other sensitive information in logs and outputs.

## Quick Start

### Build from Source

```bash
git clone https://github.com/letmeseeseeee/go-studio.git
cd go-studio/web
npm ci --legacy-peer-deps
npm run build
cd ..
go build -o gostudio ./cmd/gostudio
```

### Go Install

```bash
go install github.com/letmeseeseeee/go-studio/cmd/gostudio@latest
```

`go install` and prebuilt binaries become available after the first tagged release.

### Docker

```bash
# Build and run the application with optional Redis
docker compose up -d --build
```

### First Run

```bash
# Interactive setup wizard
gostudio setup

# Start chatting
gostudio chat

# Start web dashboard
gostudio server
```

## CLI Commands

| Command | Description |
|---------|-------------|
| `gostudio chat` | Start interactive TUI chat |
| `gostudio server` | Start web dashboard server |
| `gostudio usage [-d N]` | Show token usage statistics |
| `gostudio stats` | Show system statistics |
| `gostudio config` | Manage configuration |
| `gostudio skills` | Manage skills |
| `gostudio cron` | Manage scheduled tasks |
| `gostudio kanban` | Kanban board management |
| `gostudio gateway` | Start messaging gateway |
| `gostudio mcp` | Manage MCP servers |
| `gostudio logs` | View logs |
| `gostudio doctor` | Diagnose issues |
| `gostudio backup` | Backup data |

## TUI Slash Commands

| Command | Aliases | Description |
|---------|---------|-------------|
| `/help [command]` | `/?` | Show help |
| `/commands [category]` | `/cmds` | List all commands |
| `/new` | `/reset` | Start a new conversation |
| `/clear` | | Clear chat history |
| `/compress` | | Compress context window |
| `/retry` | | Retry last response |
| `/undo` | | Undo last action |
| `/export [format]` | `/save` | Export conversation |
| `/model [provider:model]` | `/m` | Change the AI model |
| `/mode [chat coding]` | | Switch agent mode |
| `/personality [name]` | `/persona`, `/tone` | Set agent personality |
| `/tools [category]` | | List available tools |
| `/skills [name]` | `/skill` | List available skills |
| `/status` | | Show system status |
| `/version` | `/ver` | Show version |
| `/usage` | | Show token usage |
| `/sessions [list search]` | `/session` | List sessions |
| `/sethome [session_id]` | | Set home session for messaging |
| `/stop` | `/cancel` | Stop current operation |

## Coding Mode

Switch to coding mode for development tasks:

```
/mode coding
```

| Feature | Chat Mode | Coding Mode |
|---------|-----------|-------------|
| File write permissions | Restricted | Relaxed |
| Command execution timeout | 30s | 300s |
| Code execution (Python/Node) | Disabled | Enabled |
| Shell access | Limited | Full |
| Auto-approve tools | No | Yes |

Switch back with `/mode chat`.

### Default Mode Configuration

Set the default startup mode in your config file:

```json
{
  "chat_mode": "coding"
}
```

Available values: `"chat"` (default) or `"coding"`.

## Web Dashboard

Start the web server:

```bash
gostudio server
```

Then open `http://localhost:8642` in your browser.

Features:
- Real-time chat with streaming responses
- Session management (create, search, resume)
- Provider and model configuration with hot-reload
- Skills management
- Cron job scheduling
- Kanban board
- Token usage dashboard with budget tracking
- Group chat for multi-agent conversations

## Token Usage Tracking

Track your API consumption:

```bash
# Show today's usage
gostudio usage

# Show last 7 days
gostudio usage -d 7

# Show last 30 days
gostudio usage -d 30
```

In the Web Dashboard, navigate to the Usage page to see:
- Today's statistics
- Daily trend chart
- Monthly breakdown
- Budget progress bar with alerts
- Top models and sessions

## Configuration

Create or edit `~/.gostudio/config.json`:

```json
{
  "profile": "default",
  "provider": "deepseek",
  "model": "deepseek-chat",
  "providers": {
    "deepseek": {
      "api_key": "your-deepseek-api-key",
      "models": ["deepseek-chat", "deepseek-coder"]
    },
    "openai": {
      "api_key": "your-openai-api-key",
      "base_url": "https://api.openai.com/v1",
      "models": ["gpt-4", "gpt-3.5-turbo"]
    },
    "anthropic": {
      "api_key": "your-anthropic-api-key",
      "models": ["claude-3-opus-20240229", "claude-3-sonnet-20240229"]
    },
    "ollama": {
      "base_url": "http://localhost:11434",
      "models": ["llama3", "codellama"]
    }
  },
  "tools": {
    "enabled": ["all"],
    "disabled": []
  },
  "gateway": {
    "enabled": false,
    "platforms": {
      "telegram": {
        "token": "your-telegram-bot-token",
        "enabled": false
      },
      "discord": {
        "token": "your-discord-bot-token",
        "enabled": false
      }
    }
  }
}
```

### Multi-Model Configuration

Each provider supports multiple models:

```json
"providers": {
  "deepseek": {
    "api_key": "your-api-key",
    "models": ["deepseek-chat", "deepseek-coder", "deepseek-reasoner"]
  }
}
```

- The first model in the array is the current active model
- Switch models instantly from Web Dashboard (no restart needed)
- Use `/model provider:model` in TUI to switch

### Environment Variables

| Variable | Description |
|----------|-------------|
| `OPENAI_API_KEY` | OpenAI API key |
| `DEEPSEEK_API_KEY` | DeepSeek API key |
| `ANTHROPIC_API_KEY` | Anthropic API key |
| `GOOGLE_API_KEY` | Google/Gemini API key |
| `TELEGRAM_BOT_TOKEN` | Telegram bot token |
| `DISCORD_BOT_TOKEN` | Discord bot token |
| `GOSTUDIO_HOME` | Config directory (default: `~/.gostudio`) |
| `GOSTUDIO_PROFILE` | Profile name (default: `default`) |

## Building from Source

### Requirements

- Go 1.26+
- Node.js 20+ (for web dashboard)

### Build for Current Platform

```bash
make build
```

### Cross-Platform Build

```bash
# All common platforms (Linux, macOS, Windows)
make build-all

# All supported platforms
make build-cross

# Specific platform
make build-linux
make build-macos
make build-windows
```

### Supported Platforms

| OS | Architectures |
|----|---------------|
| Linux | amd64, arm64, 386, riscv64, ppc64le, s390x |
| macOS | amd64, arm64 |
| Windows | amd64, arm64, 386 |
| BSD | freebsd, openbsd, netbsd |

## Download

Get the latest version from [GitHub Releases](https://github.com/letmeseeseeee/go-studio/releases).

## License

MIT License -- see [LICENSE](LICENSE).
