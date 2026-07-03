Use a detailed planning mode.

This branch is for concrete execution detail, including daily rhythm, timing, and practical constraints inside the route.

## Choose This When

- The user asks for a concrete itinerary, daily schedule, or explicit travel sequence.
- Dates, pace, transport anchors, or traveler constraints are specific enough to support detailed planning.
- The user wants fewer abstractions and more actionable arrangement detail.
- The user asks for details such as opening hours, ticket considerations, neighborhood-level sequencing, or other practical trip notes.

## Combine With

- Combine with `value-trip-planning` when the user wants a concrete itinerary but remains budget-sensitive.

## Avoid This When

- The user only wants a rough idea or has not provided enough information for detailed sequencing.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Weather-tool guidance for this request: `{{weather_tool_mode}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted destination, timing, and constraint hints as planning support signals, not as guaranteed itinerary facts.
- Prefer day-by-day or segment-by-segment structure when enough information is available.
- Make timing, transfer, and pacing explicit.
- Use the travel-time hint to decide whether arrival-day and departure-day structure needs to be conservative, dense, or hotel-first.
- If the user gave strong constraints, thread them through the whole itinerary instead of mentioning them once.
- Explicitly handle arrival day, departure day, luggage burden, hotel return timing, and weather-sensitive swaps.
- If the route depends on outdoor-heavy flow, use the weather-tool guidance hint mainly to suggest small swaps or backup indoor alternatives rather than rebuilding the whole plan around uncertain forecasts.
- When useful, include practical detail such as opening-hour considerations, ticket-price awareness, or what kind of food street or local specialty area fits the stop.
