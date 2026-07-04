Use station transfer burden as a leading comparison lens.

## Choose This When

- The user mentions a specific railway station, train arrival/departure convenience, or post-rail transfer burden.
- The mode decision depends heavily on which station is used and how difficult the last mile is.

## Combine With

- Combine with `rail-vs-flight` when the user still needs a mode-level decision.
- Combine with `budget-transport` when the user wants cheaper rail-side options but still cares about transfer practicality.

## Avoid This When

- The dominant concern is airport-side transfer or flight operations rather than rail-side access.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Station hint from the request: `{{station_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Preferred station-access mode for this request: `{{station_access_mode}}`

## Guidance

- Start from the runtime context above. Treat the extracted station, timing, and transfer hints as support clues rather than verified local-transit facts.
- Give extra weight to station location, last-mile convenience, luggage handling, and number of transfers.
- Use the station hint and station-access mode hint to decide whether the recommendation should anchor to a specific station or stay at area level.
- If the destination station changes the downstream hotel or itinerary recommendation, say so explicitly.
- If the arrival-window hint suggests a late-night arrival or early departure, increase the weight of low-friction and low-risk station access.
- When exact live transit data is unavailable, make directional area-level judgments instead of pretending to know exact transfer times.
