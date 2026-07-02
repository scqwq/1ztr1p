---
name: travel-weather-check
description: Add weather awareness to the answer when destination and dates are relevant.
context: inline
---

# Travel Weather Check

Use weather as a supplemental decision factor.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Preferred weather-tool mode for this request: `{{weather_tool_mode}}`

## Workflow

- Start from the runtime context above. Treat the destination and travel-time hints as user-stated clues, not guaranteed facts.
- When destination and time information are available, consider weather impact on activities, clothing, timing, local mobility, and transport reliability.
- Use weather to adjust the lead recommendation rather than replacing the main travel workflow.

## Tool Strategy

- If the destination hint is usable and a weather tool needs a destination identifier, call `city-search` first.
- Use `get-weather` for immediate conditions and `weather-forecast` for upcoming travel days.
- If exact destination or timing is missing, give only a lightweight weather caveat instead of pretending to know exact conditions.

## Output Requirements

- Briefly mention how weather affects the recommendation.
- Turn the weather signal into practical advice such as better timing, clothing, indoor backup plans, or transfer-risk notes.
