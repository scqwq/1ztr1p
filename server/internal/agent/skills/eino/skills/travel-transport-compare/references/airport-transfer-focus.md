Use airport transfer burden as a leading comparison lens.

## Choose This When

- The user mentions airport access, terminal reachability, check-in timing, or flight-side ground transfer risk.
- The transport decision depends strongly on how hard it is to get to or from the airport.

## Combine With

- Combine with `rail-vs-flight` when the user still needs a mode-level train-versus-flight recommendation.
- Combine with `budget-transport` when the user wants cheaper choices but airport-side practicality still matters.

## Avoid This When

- The dominant concern is rail-side station access rather than airport-side transfer burden.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Airport hint from the request: `{{airport_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Preferred airport-access mode for this request: `{{airport_access_mode}}`

## Guidance

- Start from the runtime context above. Treat the extracted airport, timing, and transfer hints as best-effort signals from the user's request.
- Give extra weight to terminal access, check-in buffer, traffic risk, and sensitivity to delays or weather.
- Use the airport hint and airport-access mode hint to decide whether the comparison should anchor to a specific airport or terminal corridor or stay at area level.
- Explain when an airport option looks fast on paper but is weaker in end-to-end convenience.
- If the arrival-window hint suggests a red-eye, very early departure, or other fragile timing segment, increase the value of simpler airport-side handling.
- Highlight risks around very early departures, late arrivals, and long airport commutes.
