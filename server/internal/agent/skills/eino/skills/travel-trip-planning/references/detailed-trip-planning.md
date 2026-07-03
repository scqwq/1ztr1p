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

- Prefer day-by-day or segment-by-segment structure when enough information is available.
- Make timing, transfer, and pacing explicit.
- If the user gave strong constraints, thread them through the whole itinerary instead of mentioning them once.
- Explicitly handle arrival day, departure day, luggage burden, hotel return timing, and weather-sensitive swaps.
- When useful, include practical detail such as opening-hour considerations, ticket-price awareness, or what kind of food street or local specialty area fits the stop.
