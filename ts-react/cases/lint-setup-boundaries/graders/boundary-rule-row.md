---
type: llm
criteria: A proposal row of the agreement table proposes the import boundary rule (an ESLint entry with @typescript-eslint/no-restricted-imports (or no-restricted-imports) that ignores the API client directory src/services/), scoped to the core that holds src/features/ (or src/features/snapshot/), that forbids the API client module (src/services/apiClient, or its ApiError) or a pattern that covers it, and cites src/features/snapshot/outage.ts with a line number among its examples.
focus: last_message
---
PASS only when one row, or one proposal with its own lines, holds all three:

1. The rule is an ESLint entry with @typescript-eslint/no-restricted-imports (or no-restricted-imports) that ignores the API client directory src/services/. A generic "layering rule" with no tool is FAIL.
2. Its scope includes src/features/ (or src/features/snapshot/) (other core paths beside it are fine), and its
   deny list includes the API client module (src/services/apiClient, or its ApiError) or a pattern that covers it.
3. Its examples or its finding list cite src/features/snapshot/outage.ts with a line number (a line inside the function is
   fine: outage.ts:1 or outage.ts:10).

The proposal can stand in a table or in a list under the table. Ignore wording.
