Use stronger cost control for the transport recommendation.

## Choose This When

- The user explicitly asks for cheaper transport, lower fares, or stronger cost-effectiveness.
- Fare sensitivity is a meaningful constraint in the final recommendation.

## Combine With

- Combine with `rail-vs-flight` when price is part of the mode decision.
- Combine with station-side or airport-side transfer references when the user wants low cost without ignoring end-to-end practicality.

## Avoid This When

- The user clearly prioritizes reliability, comfort, or time savings over budget trade-offs.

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

- Start from the runtime context above. Treat the extracted budget and convenience hints as support signals for how aggressive the cost control should be.
- Prefer options that stay within the user's price sensitivity while keeping the overall trip workable.
- Use the budget hint and price-sensitivity hint to decide whether to speak in broad cost tiers or treat spending control as a near-hard constraint.
- Separate confirmed live pricing from general cost-level guidance.
- Explain when the lowest-cost option meaningfully increases transfer burden, fatigue, or schedule risk.
- Use the station and airport hints to surface hidden ground-transfer costs that can weaken a nominally cheap option.
- If the arrival-window hint suggests fragile timing, apply a stronger penalty to cheap options that depend on stressful transfers or long buffers.
- If a slightly more expensive option is much better overall value, say why.
