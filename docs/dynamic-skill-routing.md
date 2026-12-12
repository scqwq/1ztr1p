# Dynamic Skill Routing

1zTrip can route a user request through the `dynamic-skill-loader` MCP server before it calls the normal chat model. The loader uses TypeSafe Jev to rank the local 1zTrip Eino skill catalog.

## Request flow

```text
request
  -> dynamic-skill-loader MCP (`retrieve_skills`)
  -> TypeSafe Jev ranks embedded skill metadata
  -> 1zTrip validates the returned Eino skill names
  -> 1zTrip imports the selected embedded SKILL.md content into the system prompt
  -> final chat model response
```

The loader process is started once with the server and reused. `DYNAMIC_SKILL_LOADER_TOP_K=1` is the recommended low-latency setting. Returned names that are not mapped to a known 1zTrip business skill are ignored.

If the loader cannot start, the API key is absent, its MCP call times out, or its payload is malformed, 1zTrip logs the reason and uses the existing LLM skill/reference router. A dynamic-routing failure never fails the user request by itself.

## Role boundaries

The chat registry includes all five business skills. City planning accepts only `travel-trip-planning` and `travel-hotel-selection`. Route planning accepts only `travel-transport-compare` and `travel-ticket-query`. Each specialist filters dynamic results and references, restricts the LLM selection prompt and validates its output. Empty or low-confidence results use the role's primary skill. The effective tool list is enforced separately when Eino constructs each runner.

## Configuration

Set the following values in the repository `.env`; the full template is in `.env.example`.

```dotenv
DYNAMIC_SKILL_LOADER_ENABLED=true
TYPESAFE_API_KEY="your_typesafe_key"
DYNAMIC_SKILL_LOADER_COMMAND="uvx"
DYNAMIC_SKILL_LOADER_ARGS="dynamic-skill-loader"
DYNAMIC_SKILL_LOADER_SKILLS_DIR="./internal/agent/skills/eino/skills"
DYNAMIC_SKILL_LOADER_TIMEOUT_MS=1200
DYNAMIC_SKILL_LOADER_TOP_K=1
```

`uvx` must be available on the server host. `TYPESAFE_API_KEY` is server-only and is inherited by the loader subprocess; do not place it in the Flutter application or any client-visible configuration. `TYPESAFE_BASE_URL` and `TYPESAFE_DEFAULT_MODEL` may be set when the TypeSafe SDK needs non-default endpoint or model settings.

When starting the backend with `cd server; go run .`, the default skills directory resolves to the catalog embedded in the 1zTrip binary. If the process uses a different working directory, configure `DYNAMIC_SKILL_LOADER_SKILLS_DIR` with an absolute path.
