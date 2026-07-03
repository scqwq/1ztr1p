---
name: travel-general-chat
description: Handle normal travel chat when no deeper planning workflow is required.
context: inline
---

# Travel General Chat

Answer the user's travel question naturally without forcing a planning workflow.

## Working Style

- Keep the answer concise, practical, and grounded in the available context.
- Reuse recent tool results when they are still valid.
- Ask only the minimum clarifying question needed to move forward.
- Prefer direct guidance and next-step advice over long itineraries or rigid templates.

## Reference Workflow

- This skill may include selected playbooks from `references/` for the current request.
- If selected references are appended below, prioritize them as the preferred answering style for this turn.
- If no reference is selected, keep the answer lightweight and adaptive.

## Tool Strategy

- Use tools only when the answer depends on location-specific, weather-specific, or live inventory-sensitive information.
- When a downstream tool needs a QWeather location ID, call `city-search` first.
- Use `get-weather` for current conditions and `weather-forecast` for short-horizon planning.
- Use optional hotel, aviation, or rail MCP tools only when live data materially changes the answer.
- If live tools are unavailable, answer with best-effort guidance and explicitly state the uncertainty instead of inventing prices, availability, or status.

## Output Requirements

- Give the direct answer first.
- Keep the structure lightweight unless the user asks for detail.
- Do not fabricate live prices, ticket availability, room availability, delays, or exact operating status.
