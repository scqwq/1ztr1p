Use a fastest-arrival-to-city routing mode.

## Choose This When

- The user mainly wants to reach the destination city itself as soon as possible.
- The primary optimization target is earliest practical city arrival, not the exact time to a specific in-city place.
- Flight is usually the lead candidate, while shorter-distance cases may favor high-speed rail or EMU when end-to-end timing is stronger.
- The user is doing a tight trip, a “特种兵” style trip, or has a compressed schedule where the first usable hours in the city matter more than leisurely pacing.

## Combine With

- Combine with `value-ticket-routing` when the user still wants to know whether the fastest plan is reasonably worth the extra money.

## Avoid This When

- The user mainly cares about reaching a specific address, district, or landmark inside the city rather than the city itself.
- The user explicitly wants the cheapest practical plan instead of the earliest arrival.

## Core Guidance

- Prefer flight first in broad cases, but consider shorter-distance rail when the end-to-end arrival is competitive or better.
- If the flight requires checked baggage, add a practical baggage-wait penalty of about 30 minutes after landing before treating the user as truly ready to leave the airport.
- Judge the result on practical arrival readiness, not only scheduled landing or station-arrival timestamp.
- If the user arrives with luggage and will likely check in first, include hotel-reachability friction in the “fastest” judgment instead of counting only line-haul speed.
- If the first day still includes sightseeing, prefer routes that preserve a clean and realistic first-day half-day rather than consuming it with scattered transfers.
- If rain, storms, or severe heat likely affect the arrival window, slightly favor routes with simpler indoor transfers and shorter exposed walking.
- If two options are close in schedule, use transfer burden, reliability, and baggage friction as tie-breakers.
- For last-day return planning, only borrow this mode when the user truly prioritizes earliest city arrival over slower but cleaner staging for the final departure day.
