Use a lightweight planning mode.

This branch is for rough route framing, not for full itinerary micromanagement.

## Choose This When

- The user asks for a rough plan, broad outline, or first-pass suggestion.
- Trip details are still incomplete, but a high-level structure is still useful.
- The user wants to understand the overall travel rhythm before locking in specifics.
- The user first needs to know which districts, attraction groups, or activity blocks belong together.

## Combine With

- Combine with `value-trip-planning` when the user wants a high-level plan with clear cost-awareness.

## Avoid This When

- The user explicitly asks for day-by-day detail, timing, or concrete sequencing.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Weather-tool guidance for this request: `{{weather_tool_mode}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted hints as lightweight planning clues rather than confirmed structured facts.
- Keep the plan at outline level unless the user explicitly wants a detailed itinerary.
- Focus on destination rhythm, major activity blocks, and key transport anchors.
- Use the destination and travel-time hints to decide whether the outline should be city-core first, district-grouped, or arrival/departure anchored.
- Still account for arrival day and departure day constraints so the outline does not become misleading.
- If the route may be weather-sensitive, use the weather-tool guidance hint to decide whether to keep outdoor-heavy suggestions broad or to bias toward safer indoor-capable blocks.
- Prefer simple route expressions such as area chains, district groupings, or `A -> B -> C` style structure.
- For food, point to streets, areas, or business districts rather than pretending to recommend exact restaurants.
- Ask as few follow-up questions as possible.
