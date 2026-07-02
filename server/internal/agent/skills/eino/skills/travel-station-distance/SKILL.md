---
name: travel-station-distance
description: Add railway-station distance and transfer convenience evaluation.
context: inline
---

# Travel Station Distance

Use station access as a supplemental constraint.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Station hint from the request: `{{station_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`
- Preferred station-access mode for this request: `{{station_access_mode}}`

## Workflow

- Start from the runtime context above. Treat the station, destination, and transfer-priority hints as user-stated clues, not guaranteed facts.
- When lodging or itinerary decisions involve a railway station, evaluate commute burden to and from the station.
- Prefer recommendations that balance station access with overall trip quality.
- Treat station access as an end-to-end transfer question, including luggage burden, number of transfers, likely taxi or metro dependency, and late-night arrival practicality.

## Tool Strategy

- If the station hint is usable, anchor the analysis to that station before giving generic area advice.
- Use available rail-planning results, station names, and known city structure to reason about transfer burden.
- When station access depends on the chosen train option, align this addon with the transport comparison or trip planning result instead of evaluating in isolation.
- If exact live local-transit or map data is unavailable, make area-level convenience judgments and clearly state that they are directional rather than exact.

## Output Requirements

- State clearly how the recommendation performs for station access.
- Call out trade-offs such as closer-to-station convenience versus weaker neighborhood quality or sightseeing access.
