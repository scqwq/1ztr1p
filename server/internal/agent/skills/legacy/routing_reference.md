# Legacy Hybrid Skill Routing Reference

The current business skill registry does not use Markdown plus YAML
frontmatter. The skill set is still small, and these definitions are runtime
configuration consumed mainly by backend code, so Go definitions provide better
type safety and compile-time feedback with less parsing and validation overhead.

If maintainability becomes harder later, split each business skill into its own
Go file before moving to Markdown frontmatter.

This document preserves the previous routing strategy that mixed backend rules and LLM fallback. It is kept as a reference for future embedding-based retrieval or local lightweight routing.

## Previous flow

1. Extract the latest non-empty user message.
2. Match primary skills by backend keyword scoring.
3. If no primary skill matched and an LLM router model was available:
   - Ask the LLM to choose exactly one primary skill.
   - Ask the same LLM response for addon skills in the same JSON payload.
4. If the LLM output was empty, invalid, or low-confidence, fall back to `normal_chat_skill`.

## Keyword primary selection

- Candidate set: all non-addon skills except `normal_chat_skill`
- Scoring rule: one point per matched keyword
- Tie-breaker: higher `Priority`
- Output: one primary skill only

Pseudo-code:

```go
bestScore := 0
bestPriority := -1
selected := ""
for _, def := range registry.PrimaryDefinitions() {
    if def.Name == NormalChatSkill {
        continue
    }
    score := keywordScore(normalized, def.Keywords)
    if score == 0 {
        continue
    }
    if score > bestScore || (score == bestScore && def.Priority > bestPriority) {
        bestScore = score
        bestPriority = def.Priority
        selected = def.Name
    }
}
```

## Addon selection in the old flow

- If backend keyword routing picked a primary skill, addons were still selected by keyword scan.
- If backend routing missed, the LLM returned both `primary_skill` and `addons`.
- Invalid addon names were removed and duplicates were deduplicated.

## Old LLM payload

```json
{
  "primary_skill": "trip_planning_skill",
  "addons": ["weather_check_addon", "budget_control_addon"],
  "confidence": 0.82,
  "need_followup": false,
  "reason": "the user asked for a trip plan and mentioned weather and budget"
}
```

## Why this is still useful

- Backend keyword scoring can be replaced by embeddings similarity later.
- The single-payload JSON shape is suitable for a smaller local router model.
- The low-confidence fallback logic is still useful when introducing a cheaper classifier.
