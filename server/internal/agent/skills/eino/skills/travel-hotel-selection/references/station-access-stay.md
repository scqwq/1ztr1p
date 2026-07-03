Use station access as a leading lodging constraint.

This branch is for train-linked stays where arrival, departure, luggage, or early rest makes station-side convenience especially important.

## Choose This When

- The user mentions a railway station, high-speed rail arrival, train departure, or staying near a station.
- Luggage burden, late arrival after train travel, or minimizing post-rail transfers matters.
- The choice of hotel area depends heavily on the selected station.

## Combine With

- Combine with `budget-stay-selection` when the user wants both station convenience and cost control.

## Avoid This When

- The user mainly cares about airport access or attraction density rather than railway-station convenience.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Station hint from the request: `{{station_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`
- Preferred station-access mode for this request: `{{station_access_mode}}`

## Guidance

- Start from the runtime context above. Treat the station, destination, and transfer-priority hints as user-stated clues, not guaranteed facts.
- When lodging decisions involve a railway station, evaluate commute burden to and from the station.
- Prefer recommendations that balance station access with overall trip quality.
- Treat station access as an end-to-end transfer question, including luggage burden, number of transfers, likely taxi or metro dependency, and late-night arrival practicality.
- If the user only needs to get through one night or catch an early train, accept a simpler area choice as long as it meaningfully reduces departure risk.
- If a very cheap stay is too far from station access or depends on uncertain local transit, warn about likely taxi spend or extra transfer friction.
- If exact live local-transit or map data is unavailable, make area-level convenience judgments and clearly state that they are directional rather than exact.
