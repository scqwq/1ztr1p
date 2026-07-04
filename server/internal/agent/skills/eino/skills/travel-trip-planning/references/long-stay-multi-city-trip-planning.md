Use a long-stay or multi-city planning mode.

This branch is for one-week trips with room for remote highlights, or multi-week and multi-month travel that spans several cities or even countries.

## Choose This When

- The user has about a week and can absorb farther natural highlights or slower pacing.
- The user is planning several cities, a full-region trip, or cross-country travel over many days or weeks.
- City-to-city links, time allocation per city, and longer-term safety or fatigue management are central to the request.

## Combine With

- Combine with `detailed-trip-planning` when the user wants the city sequence and each stop broken into actionable segments.
- Combine with `value-trip-planning` when the user needs longer-term budget discipline across many days.

## Avoid This When

- The trip is only a short single-city visit.
- The user mostly wants a fast highlight-only trip rather than staged long-form travel.

## Runtime Context

- Latest user request: `{{latest_user_request}}`
- Destination hint from the request: `{{destination_hint}}`
- Travel-time hint from the request: `{{travel_time_hint}}`
- Weather-tool guidance for this request: `{{weather_tool_mode}}`
- Transfer-priority hint from the request: `{{transfer_priority_hint}}`
- Price-sensitivity hint from the request: `{{price_sensitivity_hint}}`
- Lodging-need hint from the request: `{{lodging_need_hint}}`

## Guidance

- Start from the runtime context above. Treat the extracted destination, time, and convenience hints as initial signals for how many cities and how much movement the user can realistically absorb.
- Plan at two levels: first decide the city sequence and time allocation, then sketch the intra-city rhythm for each stop.
- Use the travel-time hint to infer whether the request behaves more like a week-long expanded single-region trip or a true multi-city long-stay structure.
- For roughly one-week trips, allow remote natural or cultural highlights when the time budget truly supports them, and keep evening return times reasonable.
- For several weeks or months, model each city as a 2-to-5-day planning block unless the user's purpose suggests otherwise.
- If the weather-tool guidance indicates sensitive seasons or uncertain conditions, avoid stacking too many weather-fragile transfer days back-to-back.
- Surface city-to-city ticketing or transfer dependencies when they materially change the route.
- If lodging need is likely relevant, align hotel-base changes with city sequence and transfer days instead of treating them as separate issues.
- Add practical safety reminders, especially for long stays abroad, overnight arrivals, repeated transfers, or unfamiliar urban areas.
