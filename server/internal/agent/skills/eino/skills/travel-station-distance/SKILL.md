---
name: travel-station-distance
description: Add railway-station distance and transfer convenience evaluation.
context: inline
---

# Travel Station Distance

Use station access as a supplemental constraint.

## Workflow

- When lodging or itinerary decisions involve a railway station, evaluate commute burden to and from the station.
- Prefer recommendations that balance station access with overall trip quality.
- Treat station access as an end-to-end transfer question, including luggage burden, number of transfers, likely taxi or metro dependency, and late-night arrival practicality.

## Tool Strategy

- Use available rail-planning results, station names, and known city structure to reason about transfer burden.
- When station access depends on the chosen train option, align this addon with the transport comparison or trip planning result instead of evaluating in isolation.
- If exact live local-transit or map data is unavailable, make area-level convenience judgments and clearly state that they are directional rather than exact.

## Output Requirements

- State clearly how the recommendation performs for station access.
- Call out trade-offs such as closer-to-station convenience versus weaker neighborhood quality or sightseeing access.
