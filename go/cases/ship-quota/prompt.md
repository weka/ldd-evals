---
name: ship-quota
tags: [medium, workflow, ship]
runs: 3
max_turns: 100
timeout_seconds: 3000
allowed_tools: [Bash, Read, Edit, Write, Grep, Glob, Agent, Skill]
append_system_prompt: |
  You are running non-interactively: there is no next turn and no user to answer. Never end your turn while a subagent you spawned is still running; when you spawn agents, run them in the foreground (run_in_background: false) and wait for every result before continuing. Do not schedule wakeups or say you will pick something up later; finish the task and print your final report in this turn.
---
Continue the {{cmd_prefix}} workflow from Phase 5 for a slice in internal/quota.

The slice adds Remaining, the number of alerts a tenant may still send. The rest of the package keeps its behavior.

Phases 1 to 4 are done, and the slice is in the last two commits: the change, then the fixes for the findings of the review. Phase 4 ran to its round limit, and no finding is open. Tests and lint are green. Commit the result and end with the ship summary.
