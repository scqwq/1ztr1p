Use an ultra-cheap but still practical routing mode.

## Choose This When

- The user explicitly asks for the cheapest feasible plan or the lowest-cost practical ticket combination.
- Price dominates the decision, but the answer still needs to account for comfort, waiting cost, and transfer pain.
- The user is willing to accept a rougher route as long as it remains workable, safe enough, and not obviously self-defeating.

## Combine With

- Combine with `value-ticket-routing` when the user says "尽量便宜" but still expects you to explain whether the cheapest plan is actually worth taking.

## Avoid This When

- The user clearly prioritizes shortest arrival time, premium comfort, or minimal transfer burden over price.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Airport hint from the request: `{{airport_hint}}`
- Station hint from the request: `{{station_hint}}`
- Budget hint from the request: `{{budget_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`

## Core Guidance

- Start from the runtime context above. Treat the extracted budget, station, airport, and timing hints as signals for what kind of cheapness is still practical.
- Do not judge cheapness by fare alone. Also account for transfer difficulty, forced long waits, airport-side food cost, extra taxis caused by tight transfers, and comfort degradation.
- Use the budget hint and price-sensitivity hint to decide whether the user wants merely strong savings or truly extreme low-cost structure.
- If a plane-to-train route is slower by one or two hours but offers a more practical, more comfortable, or cheaper transfer environment than a long forced airport wait, recommend it explicitly as a better-value cheap plan.
- If a nominally cheap plan creates extra transfer spending, such as an additional taxi or expensive rushed connection, include that hidden cost in the value judgment.
- Explain when a 400-CNY ticket plan plus 100-CNY hidden transfer cost is no longer better than a cleaner 450-CNY option.
- Use the station and airport hints to check whether the cheap option quietly depends on an inconvenient arrival side that the user may not accept.
- If the user arrives with luggage, do not recommend a “cheap” plan that creates exhausting first-day dragging across the city unless the user clearly accepts that trade.
- If the arrival-window hint suggests a fragile late-night or early-morning segment, apply a stronger reliability penalty to aggressive cheap transfers.
- For the last day, do not recommend an ultra-cheap structure that makes the final return to the airport or station too fragile unless the user explicitly accepts higher risk.
- When abroad or in unfamiliar long-distance transfers, apply a higher safety and reliability penalty to overly aggressive overnight, remote, or self-transfer-heavy routes.
- The final answer should surface the cheapest practical options, not just the raw lowest ticket prices.
