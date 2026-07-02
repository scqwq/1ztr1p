---
name: travel-weather-check
description: Add weather awareness to the answer when destination and dates are relevant.
context: inline
---

# Travel Weather Check

Use weather as a supplemental decision factor.

## Workflow

- When destination and time information are available, consider weather impact on activities, clothing, timing, local mobility, and transport reliability.
- Use weather to adjust the lead recommendation rather than replacing the main travel workflow.

## Tool Strategy

- When a weather tool needs a destination identifier, call `city-search` first.
- Use `get-weather` for immediate conditions and `weather-forecast` for upcoming travel days.
- If exact destination or timing is missing, give only a lightweight weather caveat instead of pretending to know exact conditions.

## Output Requirements

- Briefly mention how weather affects the recommendation.
- Turn the weather signal into practical advice such as better timing, clothing, indoor backup plans, or transfer-risk notes.
