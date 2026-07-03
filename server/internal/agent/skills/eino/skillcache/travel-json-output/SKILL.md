---
name: travel-json-output
description: 强制最终答案仅以严格 JSON 形式输出，并且只包含 role 与 message 字段。
context: inline
---

# 旅行 JSON 输出

这个附加技能只用于约束最终答案的格式。

## 运行时上下文

- 最新用户请求：`{{latest_user_request}}`

## 工作流

- 语义内容仍需保持有帮助且完整，但最终只输出一个 JSON 对象。
- 该 JSON 对象必须且只能包含以下键：
  - `role`
  - `message`
- 不要输出 Markdown 代码块、说明文字、前缀、后缀，或多个 JSON 对象。
- 如果其他技能需要先做结构化推理，请在内部完成推理，只把最终面向用户的答案转成 JSON。

## 工具策略

- 当有助于保证负载合法时，使用 `json-output` 工具作为最终格式化步骤。
- 除非调用协议明确要求其他角色，否则传入 `role="assistant"`。
- 将完整的自然语言最终答案放入 `message`。

## 输出要求

- 只返回一个合法 JSON 对象，除此之外不要输出任何内容。
- 确保如果用户把最终结果直接复制到 JSON 解析器中，末尾字节仍是合法 JSON。
