---
name: travel-budget-control
description: Add budget-awareness to recommendations and comparisons.
context: inline
---

# Travel Budget Control

Use budget as a supplemental constraint.

## Workflow

- Treat budget as a hard constraint when the user clearly states it.
- Prefer options that fit the budget while preserving core convenience requirements.
- When the user does not give an exact budget, infer only the price sensitivity level and avoid pretending to know a hard cap.

## Tool Strategy

- Use live prices only when the relevant hotel, rail, or aviation tools are available.
- Otherwise reason in relative cost bands such as budget, mid-range, or premium instead of inventing exact prices.
- Do not let budget silently erase critical convenience constraints; explain the trade-off when the cheapest option increases transfer burden or reduces trip quality.
- If the user asks for the cheapest feasible rail option, align this addon with validated ticket-planning results when available.

## Output Requirements

- Call out whether the recommendation is budget-friendly or a trade-off against convenience.
- Distinguish between confirmed live pricing and general price-level guidance.
