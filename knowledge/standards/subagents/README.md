# Subagents

Host-neutral subagent definitions live here, one `<id>.md` per agent. This file keeps the directory
present and records which past owner correction each agent or clause codifies.

Every agent declares `mcp:`, the managed language servers it may use (`[]` for none, `*` for all).
The tracker server is not listed and is always allowed. On Claude the renderer denies the managed
servers an agent does not name, and no native tool is cut.

Every agent composes `subagent-contract`. A reviewer composes `review-findings` and is read-only.

## Correction coverage map

| Correction | Where it lands |
|---|---|
| Execute, do not just read, to verify | subagent-contract 2; reviewer 2 and 3, reproducer 2, structure-reviewer 6; review-findings 2 (read the whole diff, build into scratch) |
| Check the branch before a reset or commit | subagent-contract 7; implementer, fixer, planner, history-planner |
| Never bypass a hook | subagent-contract 7 and forbidden |
| Verify the base yourself | subagent-contract 8; implementer, fixer, reviewer, re-reviewer step 1 |
| Fold only own unpublished commits against the given merge base, never `--fixup` | subagent-contract 7; implementer 7; fixer 6; history-planner 1 |
| Agent brief must list the governance gate | implementer 2; fixer 5 |
| Stop a review loop when no High or Medium remains, cap 3 rounds, last-round line | review-findings 4 and 5; agent-orchestration 15 and recipe 4; reviewer 6; re-reviewer 4 |
| Report a measurement without implying a fix | subagent-contract 4 and examples; review-findings 6 |
| Scratch never in /tmp; delete only the own scratch dir | subagent-contract 6 |
| Cap the memory of probes and mutants | subagent-contract 5; reproducer step 4 |
| Do not override HOME | subagent-contract 12 |
| Patterns need code examples | patterns-reviewer return contract; rules carry bad and good examples |
| Snapshot before a reset | history-planner 7 |
| Quick check per commit, full gate once | implementer 5 |
| Prefer the language server to text search where it can see (the hooks block a symbol search, a rename edit and a signature edit once and name the server's tool); load its tools with ToolSearch; Read and Edit, never sed | subagent-contract 15; every agent preloads its language's navigation skill (preload_roles); scout 1; implementer 3; fixer 2; reviewer 2; re-reviewer 2; structure-reviewer 1; patterns-reviewer 1 |
| One reviewer misses things, a fresh one re-checks | re-reviewer; agent-orchestration 8 |
| No nested agents, one stage per agent | subagent-contract 1; every agent |
| Open questions come back as data | subagent-contract 13; planner, plan-fixer, reproducer |
| Private names stay out of the repository | subagent-contract 11; implementer step 8; history-planner 5 |
| History operations on shared refs stay with the orchestrator | history-planner 8; agent-orchestration 4; git-history forbidden |
| No Node or JS toolchain; import pinned libraries, never copy code | implementer 3; planner 6 |
| Per-language rules; shared code never forces one language, Go standard wins | implementer 3; planner 6; reviewer 6; structure-reviewer 7; patterns-reviewer 5 |
| A long test function is not a finding | reviewer 6; structure-reviewer 7 |
| Ignore inapplicable commit and hook reminders | subagent-contract 14 and forbidden |
| A plan-file agent returns the plan when the write is denied | planner; plan-fixer 4; history-planner 9 |
| A typed agent reads its contract first; a missing brief is BLOCKED | subagent-contract 17; every agent step 1 |
| Every return opens with PASS, ISSUES or BLOCKED; a gap is never PASS | subagent-contract 18; agent-orchestration 19; the agentcheck status check |
| A finding is rerun or dropped, with the dropped count | review-findings 9; auditor 3 |
| Claims judged VERIFIED, NOT VERIFIED or INCONCLUSIVE | subagent-contract 19; ablation-grader |
| Audits, research, design, grading and second opinions have typed agents, not a general-purpose fallback | auditor, researcher, designer, ablation-grader, advisor; agent-orchestration 17 and 18 |

The auditor, designer and advisor shapes are adapted in our own words from the MIT-licensed pstack
and advisor plugins in the public cursor/plugins repository, with thanks.

Corrections that need a new analyzer are not claimed here; they belong to a later phase.
