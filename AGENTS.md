# 1zTrip (简旅)

## Overview

This is a project about travel. Its name is 1zTrip(while Chinese name is 简旅)

## Technology Stack

- Frontend & Client: Flutter-Android

- Backend & Server: Go-Gin

- Agent Framework: Eino

## Project Structure

Overview

monorepo schema

```
app/        # Frontend & Client: Flutter-Android
server/     # Backend & Server: Go-Gin
scripts/    # Setup Environment
docs/
```

## Quick Start

For Server

```
cd server/
go run .
```

## Database Rules

Instead of using SQL use **gorm** in the server directory

**CRITICAL(NEVER DO THINGS BELOW)**

- DO NOT USE RAW SQL IN HANDLERS
- DO NOT USE `database/sql` DIRECTLY FOR CRUD OPERATIONS

## Git Rules

When Change Files that can be recognized as a checkpoint, you need to commit.

Use original `git` command for source control.

### Inspect and Think Twice Before

Before making a new commit, the AI agent must inspect the existing commit history in two steps:

1. First, view the normal Git history, including both human-written and AI-generated commits:

```bash
git log --oneline --decorate -20
```

2. Then, inspect AI-generated commits through Git trailers:

```bash
git log --all --grep='^AI-Generated: True$' --format='commit %h %ad %an %s%n%(trailers:only)%n---' --date=short
```

You must use the trailer output to understand previous AI tasks, models, decisions, and limitations before creating a new commit.

### Git Commit Format

Every git commit message must stick to the rules below:

```
<type>(<scope>): <summary>

<Body: Describe the background and motivation behind this change>

Agent-Task: <Original task description or task ID>
Agent-Model: <The model used>
Agent-Decision: <Key design decisions and reasons>
Agent-Limitation: <Known limitations or follow-up TODO items>
AI-Generated: True
```

The parts with "Agent" mentioned are for AI, while the rest are for human viewing.

**AI-Generated Must Be True**

---

## Other Rules

- Comments must be written in English
