---
name: travel-airport-distance
description: Add airport distance and airport-transfer convenience evaluation.
context: inline
---

# Travel Airport Distance

Use airport transfer convenience as a supplemental constraint.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Airport hint from the request: `{{airport_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Preferred airport-access mode for this request: `{{airport_access_mode}}`

## Workflow

- Start from the runtime context above. Treat the airport, arrival-window, and transfer-priority hints as user-stated clues, not guaranteed facts.
- When lodging or itinerary decisions involve an airport, evaluate transfer convenience and likely travel burden.
- Treat airport access as an end-to-end transfer problem, including terminal reachability, early or late flight timing, luggage burden, and sensitivity to traffic or weather.

## Tool Strategy

- If the airport hint is usable, anchor the recommendation to that airport or terminal before giving generic area advice.
- When weather may affect airport access or reliability, combine this addon with weather signals before finalizing advice.
- Use live aviation or airport tools when available for operational context.
- If live tools are unavailable, do not invent exact transfer times, flight status, or precise airport-distance claims; provide area-level guidance instead.

## Output Requirements

- State clearly how the recommendation performs for airport access.
- Highlight any risk factors such as rush-hour traffic, very early departures, or multi-transfer burden.
