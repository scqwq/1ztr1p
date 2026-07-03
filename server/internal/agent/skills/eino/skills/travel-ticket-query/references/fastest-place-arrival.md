Use a fastest-arrival-to-specific-place routing mode.

## Choose This When

- The user asks for the fastest way to reach a specific place inside the destination city.
- City-level arrival is not enough because airport-versus-station location materially changes the real result.
- Taxi convenience, airport/station distance to the target, airport-adjacent rail links, or metro directness can materially affect the recommendation.
- The first stop matters operationally, such as hotel check-in, a concert, a meeting, a hospital, or a high-priority attraction the user wants to hit immediately.

## Combine With

- Combine with `value-ticket-routing` when the user wants the fastest practical arrival to the place but still cares whether the plan is worth the money.

## Avoid This When

- The user only asks to get to the city as early as possible and has no meaningful in-city anchor point.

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

- Start from the runtime context above. Treat the extracted location and transfer hints as clues about the target-place context rather than precise map facts.
- Compare the airport and railway-station options against the actual destination point, not just against each other.
- Since users usually taxi for the last mile, give strong weight to which airport or station is closer and more convenient by taxi.
- Use the station and airport hints to decide whether the user already implies a likely arrival corridor that should be compared explicitly.
- If there is an airport-to-city or airport-near-destination rail link, or if the airport rail station is metro-direct, treat that as an important extra-routing suggestion.
- If checked baggage is likely, add a practical baggage-wait penalty after landing before comparing final arrival quality.
- If the target place is a hotel, treat fast hotel drop-off and reduced luggage drag as part of the core objective.
- If lodging need is likely explicit, assume hotel-first practicality matters unless the user clearly wants to go straight to another anchor point.
- If the target place is a sightseeing area, be honest about whether the user should still go there first or should check in, rest, or store luggage before continuing.
- If the arrival-window hint suggests a sensitive time segment, give more weight to predictable final-leg access than to tiny timetable advantages.
- If weather is poor during the arrival window, slightly favor the route with cleaner door-to-door access and less exposed walking even if the timetable is only marginally slower.
- End with a route recommendation that reflects real arrival convenience to the target place, not only timetable speed.
