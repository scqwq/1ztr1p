Use stronger cost control for the stay recommendation.

This branch is for users who want clear value-for-money rather than premium lodging, but still need the stay to remain practical.

## Choose This When

- The user explicitly asks for cheaper lodging, budget hotels, saving money, or better value-for-money.
- Price sensitivity is a hard constraint rather than a mild preference.

## Combine With

- Combine with station or airport access references when the user wants both commute convenience and spending discipline.

## Avoid This When

- The user clearly prioritizes premium convenience, specific neighborhoods, or experience quality over budget.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Budget hint from the request: `{{budget_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`
- Preferred budget mode for this request: `{{budget_mode}}`

## Guidance

- Start from the runtime context above. Treat the extracted budget and sensitivity hints as support signals rather than strict facts unless the user stated them clearly.
- Prefer recommendations that fit the user's price sensitivity while preserving the most important convenience constraint.
- Use the budget-mode hint to decide whether to speak in relative price bands or treat the extracted budget as a likely cap.
- Use relative price bands when live rates are unavailable.
- Explain when the cheaper area increases transfer burden or reduces trip quality.
- If the best-value area is not the absolute cheapest, say why.
- Prefer acceptable-cleanliness smaller inns or slightly less central major chains when they can stay around or below the middle of the local price range.
- If the user mainly wants to survive one night or spend as little as possible, allow simpler lodging near airport, station, or metro access as long as the hidden transfer cost does not wipe out the savings.
- When metro distance is too long or bus frequency may matter and you cannot verify it, warn the user to recheck public transport or expect possible taxi expense.
