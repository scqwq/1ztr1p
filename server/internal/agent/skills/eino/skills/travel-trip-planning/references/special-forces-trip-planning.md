Use a high-intensity special-forces travel mode.

This branch is for very fast-paced sightseeing where the user wants to cover many recognizable spots efficiently in limited time.

## Choose This When

- The user explicitly asks for "特种兵旅行", extreme efficiency, dense sightseeing, or fast check-in style routing.
- The trip is short, the pace is intentionally aggressive, and the user values coverage more than leisure.
- The user wants famous highlights connected into a smooth route with minimal dead time.

## Combine With

- Combine with `detailed-trip-planning` when the user wants exact daily or hourly sequencing.
- Combine with `value-trip-planning` when the user still wants to control cost while keeping the fast pace.

## Avoid This When

- The user prefers relaxation, family-friendly pacing, or long recovery windows.
- The destination is better experienced slowly and the user has enough time to avoid overloading the route.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Weather-tool guidance for this request: `{{weather_tool_mode}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted timing and convenience hints as signals for how aggressive the route can realistically be.
- Optimize for route continuity, famous sights, and time efficiency.
- Use the arrival-window hint to decide how much of day one is truly usable before pushing any dense check-in style route.
- Keep meal stops practical and route-linked, such as food streets or well-known local areas near the sightseeing chain.
- On arrival day and departure day, protect transfer reliability and luggage handling before forcing more attractions into the schedule.
- If the weather-tool guidance suggests unstable outdoor conditions, keep the special-forces rhythm but replace fragile outdoor chains with denser indoor-compatible sequences where needed.
- If price sensitivity appears strong, trim optional paid stops before breaking route continuity.
- If the pace becomes unrealistic, trim lower-priority items instead of pretending everything fits cleanly.
