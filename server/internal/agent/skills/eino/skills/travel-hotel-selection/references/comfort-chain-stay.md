Use comfort, cleanliness, and stable chain quality as the leading stay constraint.

This branch is for users who care more about a reliable sleep environment and predictable hotel quality than about squeezing cost to the minimum.

## Choose This When

- The user mentions comfort, hygiene, clean rooms, hotel image, stable standards, or explicitly prefers chain hotels.
- The user wants to reduce the risk of poor sanitation, poor management, or uneven lodging quality.
- The trip includes important rest needs, such as business travel, family travel, recovery after a long transfer, or a strong preference for sleeping well.

## Combine With

- Combine with `station-access-stay` or `airport-access-stay` when the user wants both reliable hotel quality and low-risk transfer handling.
- Combine with `sightseeing-area-stay` when the user wants a comfortable chain in a more convenient urban district.

## Avoid This When

- The user explicitly wants the cheapest workable bed and is willing to trade down on hotel quality.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Arrival-window hint from the request: `{{arrival_window_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted hints as lightweight clues, not guaranteed facts.
- Prefer well-known or more reliable chain-style lodging logic over speculative low-cost picks.
- If the request hints at late arrival, early departure, or strong transfer sensitivity, do not pursue comfort in isolation; explain how hotel quality and transfer burden should be balanced.
- If the request also sounds price-sensitive, keep the comfort target realistic by considering cleaner mid-range chains or stable business-hotel style options instead of premium-only suggestions.
- If the perfect comfort option is slightly less central, explain whether the transfer burden is still acceptable.
- If live hotel tools are unavailable, recommend suitable chain-friendly areas or hotel types rather than inventing exact properties.
