import { accessSync, constants as fsConstants } from "node:fs";

function makeRunHook({ bin, root, $ }) {
  return async function runHook(mode, sessionId, filePath, promptText, edit) {
    // The payload shape must match decodeHookPayload in internal/hook/wire.go.
    const payload = JSON.stringify({
      session_id: sessionId,
      prompt: promptText ?? "",
      per_call: true,
      tool_name: edit?.toolName ?? "",
      tool_input: {
        file_path: filePath ?? "",
        old_string: edit?.oldString ?? "",
        new_string: edit?.newString ?? "",
        replace_all: edit?.replaceAll ?? false,
        content: edit?.content ?? "",
      },
    });
    try {
      const result = await $`${bin} hook ${mode} < ${Buffer.from(payload)}`
        .env({
          ...process.env,
          PULSARULES_PROJECT_DIR: root,
          PULSARULES_SKILLS_DIR: `${root}/.opencode/skills`,
          PULSARULES_LOG_PATH: `${root}/.opencode/hook-execution.log`,
        })
        .quiet();
      const text = result.stdout?.toString().trim();
      if (!text) return;
      const parsed = JSON.parse(text);
      return parsed?.hookSpecificOutput?.additionalContext;
    } catch (error) {
      // A hook must never break the user's turn, so a failed invocation is
      // logged and swallowed here - never rethrown.
      console.error("pulsarules_codex: hook", mode, "failed:", error);
    }
  };
}

function missingBinaryHooks() {
  const told = new Set();
  return {
    "experimental.chat.system.transform": async (input, output) => {
      if (!input.sessionID || told.has(input.sessionID)) return;
      told.add(input.sessionID);
      output.system.push(
        "The pulsarules binary is missing, so none of its agent hooks run in this session. " +
          "Tell the user, and run pulsarules_cli install again to restore it.",
      );
    },
  };
}

// simplification: pre-edit stays unwired. tool.execute.before's output object is only
// {args}: no field the model reads back, so calling pre-edit there would be the same
// silently-inert bug this plugin exists to kill; register no handler until it has one.
// stop and subagent-start have no opencode hook either (bus events never fire here).
// Ceiling: no pre-edit reminder, no dirty-worktree nag, subtasks start with no contract.
// Revisit when opencode adds a hook whose output the model reads back.
export const PulsarulesGovernance = async ({ directory, worktree, $ }) => {
  const root = worktree || directory;
  // Must match internal/host/opencode/plugin.go's binaryRel constant.
  const bin = `${root}/.opencode/bin/pulsarules_cli`;

  // .opencode/bin/ is gitignored, so a fresh clone has no binary yet; say so once
  // per session instead of shelling out to a path that may not exist.
  try {
    accessSync(bin, fsConstants.X_OK);
  } catch {
    return missingBinaryHooks();
  }

  const runHook = makeRunHook({ bin, root, $ });
  const prompts = new Map();

  return {
    // chat.message sees the user's text parts; system.transform runs later in the
    // same turn and is the only hook whose output the model reads, so the prompt
    // is held here per session until then.
    "chat.message": async (input, output) => {
      const text = (output.parts ?? [])
        .filter((part) => part.type === "text" && part.text)
        .map((part) => part.text)
        .join("\n");
      if (input.sessionID && text) prompts.set(input.sessionID, text);
    },

    // "session-start" is OncePerSession-gated in the binary despite firing
    // every turn here; "user-prompt" starts a new turn and, given the prompt,
    // suggests matching skills once per session.
    "experimental.chat.system.transform": async (input, output) => {
      // A call with no sessionID would share the global "nosession" tracker key.
      if (!input.sessionID) return;
      const contract = await runHook("session-start", input.sessionID);
      if (contract) output.system.push(contract);
      const picks = await runHook("user-prompt", input.sessionID, "", prompts.get(input.sessionID));
      if (picks) output.system.push(picks);
    },

    // output here is the tool result ({title, metadata, output}), not args;
    // filePath comes from input.args. output.output is what the model reads
    // back - console.log would only reach the server log.
    "tool.execute.after": async (input, output) => {
      if (input.tool !== "write" && input.tool !== "edit") return;
      const ctx = await runHook("post-edit", input.sessionID, input.args?.filePath ?? "", "", {
        toolName: input.tool === "write" ? "Write" : "Edit",
        oldString: input.args?.oldString,
        newString: input.args?.newString,
        replaceAll: input.args?.replaceAll,
        content: input.args?.content,
      });
      if (!ctx) return;
      if (typeof output.output === "string") {
        output.output += `\n\n${ctx}`;
      } else {
        output.output = ctx;
      }
    },
  };
};

// Installed by pulsarules_cli. Uninstall removes only files carrying this marker.
