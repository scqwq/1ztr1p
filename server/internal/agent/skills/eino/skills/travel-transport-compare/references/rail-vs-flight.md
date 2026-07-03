Use a direct rail-versus-flight comparison mode.

## Choose This When

- The user explicitly asks whether to take train or flight.
- The main decision is the travel mode itself, not just airport-side or station-side last-mile access.
- The answer needs a broad end-to-end comparison before drilling into one transfer bottleneck.

## Combine With

- Combine with `station-transfer-focus` when train-side last-mile burden is important.
- Combine with `airport-transfer-focus` when flight-side transfer burden is important.
- Combine with `budget-transport` when fare sensitivity is a major constraint.

## Avoid This When

- The user has already chosen the mode and only needs a station-only or airport-only transfer judgment.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Station hint from the request: `{{station_hint}}`
- Airport hint from the request: `{{airport_hint}}`
- Budget hint from the request: `{{budget_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted timing, station, airport, and budget hints as best-effort signals from the latest request.
- Compare end-to-end time, transfer burden, reliability, luggage friction, and schedule flexibility.
- Use the station and airport hints to decide whether the comparison should stay broad or explicitly anchor on one likely departure or arrival corridor.
- Include airport or station access in the total journey, not just the long-distance segment.
- Use the travel-time hint and arrival-window hint to judge whether very early, very late, or timing-sensitive segments should push the recommendation toward the cleaner mode.
- Do not default to the cheapest option if it creates much higher transfer burden.
- If budget sensitivity is explicit, explain how far cost should influence the choice before it starts damaging overall practicality.
- End with one clear recommendation for this user's constraints.
