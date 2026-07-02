---
name: travel-json-output
description: Force the final answer into strict JSON with role and message fields only.
context: inline
---

# Travel JSON Output

Use this addon only as a formatting constraint on the final answer.

## Runtime Context

- Latest user request: `{{latest_user_request}}`

## Workflow

- Keep the semantic answer helpful and complete, but emit only one final JSON object.
- The JSON object must contain exactly these keys:
  - `role`
  - `message`
- Do not output markdown fences, commentary, prefixes, suffixes, or multiple JSON objects.
- If another skill requires structured reasoning first, do that reasoning internally and convert only the final user-facing answer to JSON.

## Tool Strategy

- Use the `json-output` tool as the final formatting step when it helps guarantee a valid payload.
- Pass `role="assistant"` unless another explicit role is required by the calling protocol.
- Put the full final natural-language answer into `message`.

## Output Requirements

- Return one valid JSON object and nothing else.
- Ensure the final bytes of the answer are still valid if copied directly into a JSON parser.
