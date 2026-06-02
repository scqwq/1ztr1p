# 1zTrip (简旅)

## Overview

1zTrip, Chinese name 简旅, is a travel project.

## Technology Stack

- Frontend & Client: Flutter-Android
- Backend & Server: Go-Gin
- Agent Framework: Eino

## Project Structure

This repository uses a monorepo schema:

```text
app/        # Frontend & Client: Flutter-Android
server/     # Backend & Server: Go-Gin
scripts/    # Setup environment
docs/       # Project documentation
```

## Quick Start

For the server:

```bash
cd server/
go run .
```

## Backend Rules

- Use Go-Gin for HTTP APIs in `server/`.
- Use GORM for database CRUD in `server/`.
- Do not use raw SQL in handlers.
- Do not use `database/sql` directly for CRUD operations.
- Keep newly written code comments in English. Existing Chinese comments may remain.

## API Response Envelope

Default JSON APIs must respond with this envelope:

```json
{
  "errcode": 0,
  "errmsg": "success",
  "data": {}
}
```

Error responses must use the same envelope and set `data` to `null`:

```json
{
  "errcode": 10000,
  "errmsg": "unknown error",
  "data": null
}
```

OpenAI-compatible chat success responses are the exception. Successful responses from `/v1/chat/completions` and `/agent/v1/chat/completions`, including successful SSE streams, must keep the OpenAI-compatible shape. Chat errors still use the custom `errcode` envelope; stream errors are sent as SSE JSON payloads containing `errcode`, `errmsg`, and `data`.

## API Custom ErrCode

Current version: `1.0.0`, updated at `2026-05-21T10:30:00+08:00`.

| ErrCode | ErrMsg | Description | HTTP Status |
| --- | --- | --- | --- |
| 0 | success | 请求成功 | 200 |
| 10000 | unknown error | 未知错误 | 500 |
| 10001 | request failed | 请求失败 | 400 |
| 10002 | resource not found | 资源不存在 | 404 |
| 10003 | method not allowed | 请求方法不允许 | 405 |
| 10004 | content type not supported | Content-Type 不支持 | 415 |
| 10005 | too many requests | 请求过于频繁 | 429 |
| 10006 | operation timeout | 操作超时 | 504 |
| 20000 | unauthorized | 未登录或未认证 | 401 |
| 20001 | invalid token | Token 无效 | 401 |
| 20002 | token expired | Token 已过期 | 401 |
| 20003 | permission denied | 没有访问权限 | 403 |
| 20004 | invalid username or password | 用户名或密码错误 | 401 |
| 20005 | account disabled | 账号已被禁用 | 403 |
| 20006 | user not found | 用户不存在 | 404 |
| 30000 | invalid request parameter | 请求参数错误 | 400 |
| 30001 | missing required parameter | 缺少必要参数 | 400 |
| 30002 | invalid parameter format | 参数格式错误 | 400 |
| 30003 | invalid json body | JSON 请求体格式错误 | 400 |
| 30004 | invalid uuid | UUID 格式错误 | 400 |
| 30005 | invalid pagination parameter | 分页参数错误 | 400 |
| 30006 | invalid time range | 时间范围错误 | 400 |
| 40000 | business error | 通用业务错误 | 400 |
| 40001 | conversation not found | 对话不存在 | 404 |
| 40002 | conversation access denied | 无权访问该对话 | 403 |
| 40003 | message not found | 消息不存在 | 404 |
| 40004 | message content is empty | 消息内容为空 | 400 |
| 40005 | conversation already deleted | 对话已被删除 | 410 |
| 40006 | conversation title too long | 对话标题过长 | 400 |
| 40007 | unsupported message type | 不支持的消息类型 | 400 |
| 40008 | tool call not found | 工具调用记录不存在 | 404 |
| 40009 | agent response failed | Agent 响应失败 | 500 |
| 40010 | agent is busy | Agent 当前正忙 | 409 |
| 50000 | internal server error | 服务端内部错误 | 500 |
| 50001 | database error | 数据库错误 | 500 |
| 50002 | database query failed | 数据库查询失败 | 500 |
| 50003 | database insert failed | 数据库插入失败 | 500 |
| 50004 | database update failed | 数据库更新失败 | 500 |
| 60000 | third party service error | 第三方服务错误 | 502 |
| 60001 | llm service error | 大模型服务错误 | 502 |
| 60002 | llm service timeout | 大模型服务超时 | 504 |

## Git Rules

When changes can be recognized as a checkpoint, create a commit.

Use original `git` commands for source control.

### Inspect and Think Twice Before Commit

Before making a new commit, inspect the existing commit history in two steps.

First, view normal Git history, including both human-written and AI-generated commits:

```bash
git log --oneline --decorate -20
```

Then inspect AI-generated commits through Git trailers:

```bash
git log --all --grep='^AI-Generated: True$' --format='commit %h %ad %an %s%n%(trailers:only)%n---' --date=short
```

Use the trailer output to understand previous AI tasks, models, decisions, and limitations before creating a new commit.

### Git Commit Format

Every git commit message must follow this format:

```text
<type>(<scope>): <summary>

<Body: Describe the background and motivation behind this change>

Agent-Task: <Original task description or task ID>
Agent-Model: <The model used>
Agent-Decision: <Key design decisions and reasons>
Agent-Limitation: <Known limitations or follow-up TODO items>
AI-Generated: True
```

The fields prefixed with `Agent-` are for AI-generated change tracking. The rest is for human reading.

`AI-Generated` must be `True`.
