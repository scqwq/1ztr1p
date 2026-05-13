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

## Git Rules

When Change Files that can be recognized as a checkpoint, you need to commit.

Use original `git` command for source control.

Every git commit message must stick to the rules below:

**Git Commit Format**

```
<type>(<scope>): <summary>

<Body: Describe the background and motivation behind this change>

Agent-Task: <Original task descrition or task ID>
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