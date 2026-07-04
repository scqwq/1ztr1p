Use attraction access and urban activity density as the leading stay constraint.

This branch is for route-friendly urban stays where daily sightseeing flow matters more than pure transfer access.

## Choose This When

- The user mainly cares about attractions, downtown convenience, walkability, nightlife, or avoiding repeated backtracking.
- The hotel choice is driven more by daily activity flow than by airport or station transfer needs.

## Combine With

- Combine with `budget-stay-selection` when the user wants a sightseeing-friendly area without overpaying.

## Avoid This When

- Airport or railway-station access is clearly the dominant constraint.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Weather-tool guidance for this request: `{{weather_tool_mode}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted destination, timing, and transfer hints as planning clues, not verified map facts.
- Prefer areas that reduce repeated daily backtracking.
- If the route is weather-sensitive, use the weather-tool guidance hint to decide whether indoor-heavy or walkability-heavy districts should be preferred.
- Balance walkability, evening activity density, and access to the user's core destinations.
- Explain when a more central area is worth the price premium.
- If transport access and sightseeing access conflict, call out the trade-off clearly.
- If the user also asks for transport convenience, prefer city-center or attraction-linked chain areas with stronger metro access before pushing purely scenic but inconvenient districts.
- For food guidance, point to nearby business districts, food streets, or local specialty areas instead of inventing exact restaurant recommendations.
