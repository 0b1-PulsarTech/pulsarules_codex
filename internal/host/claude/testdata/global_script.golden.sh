#!/usr/bin/env bash
# Installed by pulsarules_cli; remove or edit this file to disable.
#
# Thin orchestrator for the skill-router reminder hook.
#
# It forwards the hook mode ($1) and the stdin payload to the installed
# pulsarules_cli binary, which emits the hookSpecificOutput JSON from
# the embedded reminder templates - so the contract text has a single source of
# truth (the templates), not a copy baked into this script.
#
# Non-blocking by design: if the binary is not present (or not executable) it
# exits 0 so a missing tool never blocks an edit; only the session start says so,
# once. See README.md for the rationale.

# A project install has its own hook; running both would remind twice. The project hook runs
# as `bash script`, so presence is what counts, not the executable bit.
project_hook="$CLAUDE_PROJECT_DIR/.claude/hooks/skill-router-reminder.sh"
if [ -f "$project_hook" ] && [ ! "$project_hook" -ef "$0" ]; then
  exit 0
fi
bin='/home/user/.claude/bin/pulsarules_cli'
if [ ! -x "$bin" ]; then
  [ "$1" = session-start ] || exit 0
  notice='The pulsarules binary is missing, so none of its agent hooks run in this session. Tell the user, and run pulsarules_cli install again to restore it.'
  if [ "$PULSARULES_HOOK_DIALECT" = antigravity ]; then
    printf '{"injectSteps":[{"systemMessage":{"systemMessage":"%s"}}]}\n' "$notice"
    exit 0
  fi
  printf '{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"%s"}}\n' "$notice"
  exit 0
fi

# Generic Go reads only the host-neutral PULSARULES_PROJECT_DIR,
# PULSARULES_SKILLS_DIR, PULSARULES_MCP_CONFIG and PULSARULES_LOG_PATH; this
# script is where the host's own project root, skills, MCP config and log
# layout are translated into them.
export PULSARULES_PROJECT_DIR="$CLAUDE_PROJECT_DIR"
export PULSARULES_SKILLS_DIR="$CLAUDE_PROJECT_DIR/.claude/skills":'/home/user/.claude/skills'
export PULSARULES_LOG_PATH='/home/user/.claude/hook-execution.log'
export PULSARULES_MCP_CONFIG="$CLAUDE_PROJECT_DIR/.mcp.json":"${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json"
exec "$bin" hook "$1"
