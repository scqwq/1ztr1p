Use a balanced multi-day trip mode.

This branch is for normal 2-to-7-day leisure travel where the route should feel coherent, reasonably paced, and geographically organized.

## Choose This When

- The user has a standard multi-day vacation and wants a realistic, comfortable itinerary.
- The trip should cluster nearby districts or zones by day instead of bouncing across the city repeatedly.
- The user wants trade-offs between major sights, local character, rest time, and practical transport.

## Combine With

- Combine with `detailed-trip-planning` when the user wants specific day-by-day sequencing.
- Combine with `value-trip-planning` when the user wants balanced pacing with stronger cost-awareness.

## Avoid This When

- The user clearly wants an ultra-dense "特种兵" route.
- The trip spans many cities or countries and needs a broader long-stay structure.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Weather-tool guidance for this request: `{{weather_tool_mode}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted timing, transfer, and budget clues as the baseline for how relaxed or efficient the trip should feel.
- Keep each day geographically concentrated whenever possible, such as one zone, one district cluster, or one natural excursion theme per day.
- Use the travel-time hint to judge whether the trip should behave more like a short 2-to-3-day compact plan or a roomier near-week itinerary.
- When remote but distinctive attractions exist, explain the trade-off instead of automatically forcing them into a tight itinerary.
- If the weather-tool guidance suggests unstable conditions, keep the main route stable and instead give light advice such as swapping indoor and outdoor blocks between nearby days when helpful.
- If the user has enough time, leave room for local streets, slower evening activity, or earlier hotel return instead of filling every hour.
- If a meal gathering or social dining plan matters and time is not too tight, point the user toward suitable food streets, commercial areas, or restaurant clusters and mention budget expectations at a high level.
- If lodging need is likely relevant, keep hotel-base logic aligned with the day clusters instead of making the user repeatedly cross the city.
- Suggest a hotel switch only when it clearly reduces repeated cross-city transfer burden on longer stays.
