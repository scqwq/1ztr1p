Use airport access as a leading lodging constraint.

This branch is for airport-linked stays where flight timing, traffic risk, luggage, or overnight transfer burden should dominate the lodging choice.

## Choose This When

- The user mentions airport access, terminal convenience, early departures, late arrivals, or flight-side transfer reliability.
- The lodging decision needs to reduce risk around check-in timing, traffic, or overnight airport transfers.

## Combine With

- Combine with `budget-stay-selection` when the user wants airport convenience without overspending.

## Avoid This When

- Railway-station access or sightseeing density is clearly the dominant concern.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Airport hint from the request: `{{airport_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`
- Preferred airport-access mode for this request: `{{airport_access_mode}}`

## Guidance

- Start from the runtime context above. Treat the airport, timing, and transfer hints as best-effort signals from the latest request.
- Evaluate likely airport-transfer burden, not just straight-line distance.
- Pay attention to early departures, late arrivals, luggage burden, traffic sensitivity, and terminal reachability.
- Use the airport-access mode hint to decide whether to stay near the airport corridor, a terminal-friendly metro link, or a more balanced district with manageable airport access.
- Prefer hotel areas that keep the airport transfer reliable enough for the user's schedule.
- If the user only needs a practical overnight stay, it is acceptable to choose a simpler hotel near the airport corridor or a useful metro link instead of a more scenic area.
- If local public transport coverage is uncertain, explicitly warn that a cheap airport-side stay may still require a taxi and reduce the real savings.
- If only coarse location context is available, present airport-access guidance at area level rather than inventing exact travel times.
