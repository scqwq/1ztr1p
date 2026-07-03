Use a value-oriented ticket-routing mode.

## Choose This When

- The user asks for better value, stronger cost-effectiveness, or a balance between speed and price.
- The user is open to transfer plans, sleeper options, or non-trivial routing if the total value is better.
- The answer should balance time cost, transfer difficulty, rest quality, and practical schedule usability.
- The user is taking a normal leisure trip and wants the tickets to serve a coherent multi-day route instead of maximizing only one metric.

## Combine With

- Combine with `fastest-city-arrival` or `fastest-place-arrival` when the user still wants the fast options shown but does not want to overpay blindly.
- Combine with `ultra-cheap-practical-routing` only when the user is clearly pushing toward the cheap end but still needs value-based sanity checks.

## Avoid This When

- The user clearly wants the absolute fastest possible arrival and does not care about spending trade-offs.
- The user only wants the absolute cheapest plan regardless of whether it is a strong value.

## Core Guidance

- If needed, ask the user for three key tuning inputs: time window, a value-versus-cheapness level from 0 to 1, and any airport-to-city or airport-rail convenience preference.
- Interpret the 0 to 1 value setting as follows:
- Near 0: bias toward several fast, comfortable, golden-time options such as morning or midday departures.
- Near 1: bias toward cheaper transfer-heavy plans, sleeper options, or more aggressive fare-saving strategies.
- Even when leaning toward cheaper plans, still evaluate transfer difficulty, whether waiting time allows real rest, and whether the overall route is practically tolerable.
- If airport-adjacent rail, metro-direct airport rail, or strong city-access links exist, mention them as bonus routing advice because they can improve value without changing the main ticket.
- Prefer routes that make the first day and last day cleaner, especially when luggage, hotel check-in, or late departure affects the actual travel experience.
- If weather is likely to disrupt comfort or local movement, slightly increase the value of routes with simpler transfers and less outdoor exposure.
- If the trip is long enough to justify shifting the lodging base later, mention that as an optional route-quality improvement, but only when it clearly reduces cross-city backtracking.
- When useful, frame value as two or three route structures, such as “faster and cleaner,” “cheaper but rougher,” and “balanced,” so the user can make a real trade-off.
