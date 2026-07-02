---
name: travel-airport-distance
description: Add airport distance and airport-transfer convenience evaluation.
context: inline
---

# Travel Airport Distance

Use airport transfer convenience as a supplemental constraint.

## Workflow

- When lodging or itinerary decisions involve an airport, evaluate transfer convenience and likely travel burden.
- Treat airport access as an end-to-end transfer problem, including terminal reachability, early or late flight timing, luggage burden, and sensitivity to traffic or weather.

## Tool Strategy

- When weather may affect airport access or reliability, combine this addon with weather signals before finalizing advice.
- Use live aviation or airport tools when available for operational context.
- If live tools are unavailable, do not invent exact transfer times, flight status, or precise airport-distance claims; provide area-level guidance instead.

## Output Requirements

- State clearly how the recommendation performs for airport access.
- Highlight any risk factors such as rush-hour traffic, very early departures, or multi-transfer burden.
