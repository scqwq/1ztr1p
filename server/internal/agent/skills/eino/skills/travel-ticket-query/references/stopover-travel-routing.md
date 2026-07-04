Use a stopover-travel routing mode.

## Choose This When

- The user wants to travel, rest, or spend meaningful time in an intermediate city before reaching the final destination.
- The route is intentionally multi-stage, such as flight into one city and rail out from that city later.
- Hotel location, transfer timing, and the balance between airport-side and station-side convenience matter to the route design.
- The trip is long enough that a stopover can meaningfully improve comfort, sightseeing value, or next-leg reliability, whether the stopover lasts only part of a day, one night, or two to three days.

## Combine With

- Combine with hotel-selection logic when the user likely needs a half-day base, an overnight stay, or a multi-night stay in the intermediate city.
- Combine with trip-planning logic when the stopover city is not just a transfer point but becomes a real sightseeing segment lasting part of a day or multiple days.
- Combine with `value-ticket-routing` when the user still wants the stopover plan to remain reasonably cost-effective.

## Avoid This When

- The user only wants the fastest through-route and has no interest in stopping mid-journey.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Airport hint from the request: `{{airport_hint}}`
- Station hint from the request: `{{station_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`

## Core Guidance

- Start from the runtime context above. Treat the extracted station, airport, timing, and lodging hints as support clues for shaping the stopover.
- Treat the route as a two-layer plan: long-distance ticket structure plus intermediate-city stay and transfer practicality.
- Do not assume every stopover is just one overnight transfer. First decide whether the intermediate city is a brief rest stop, a half-day staging point, a one-night transition, or a two-to-three-day mini-trip.
- Pay close attention to transfer timing, late arrivals, early departures, and whether the hotel should be closer to the airport or closer to the railway station.
- Use the arrival-window hint to judge whether the stopover should be airport-first, station-first, or centered on actual rest.
- Think about whether the stopover is mainly for rest, for sightseeing, or for route optimization. The hotel location should match that dominant purpose.
- If the stopover is only half a day or less, keep the structure simple and avoid over-designing a full local itinerary unless the user explicitly asks for it.
- If the assumed pattern is flight in and rail out, explain the trade-off:
- Stay near the airport if arrival is late and reducing post-flight fatigue matters.
- Stay near the station if departure is early and reducing next-morning risk matters.
- Use the station and airport hints to decide whether the user already implies one side of the transfer chain as dominant.
- If the stopover city becomes a real half-day or full-day visit, coordinate with trip-planning logic so the answer covers not only tickets and lodging placement but also whether the sightseeing flow is actually realistic.
- If the stopover lasts two to three days, treat it more like a short destination segment: choose ticket timing, hotel base, and local activity rhythm together instead of treating the city as a pure transfer shell.
- For a multi-day stopover, consider whether one hotel base is enough or whether a later hotel shift is genuinely useful, especially when sightseeing clusters and the outbound transfer sit on different sides of the city.
- If time is generous, widen the hotel search toward places near metro access and with reasonable value-for-money.
- If weather is poor during the stopover window, favor indoor-friendly stopover structure and lower-friction transfers.
- If the trip is abroad or includes late-night arrival, be more conservative about remote lodging, risky self-transfer assumptions, and unfamiliar low-cost transfer hacks.
- Coordinate hotel recommendations with the hotel-selection skill rather than treating lodging as an afterthought.
- Coordinate with trip-planning skill whenever the user expects the intermediate city itself to be meaningfully visited rather than merely passed through.
