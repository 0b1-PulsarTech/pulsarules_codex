import { spawn } from "node:child_process";
import { accessSync, constants as fsConstants } from "node:fs";
import path from "node:path";

function isExecutable(file) {
  try {
    accessSync(file, fsConstants.X_OK);
    return true;
  } catch {
    // A file that cannot be run and one that is not there are the same answer.
    return false;
  }
}

function locate({ directory, project }) {
  const root = project?.directory && project.directory !== "/" ? project.directory : directory;
  // .opencode/bin/ is not tracked, so a second checkout borrows the binary of the main one.
  const bases = [root, directory, project?.canonical].filter(Boolean);
  // Must match internal/host/opencode/plugin.go's binaryRel constant.
  const bins = bases.map((base) => path.join(base, ".opencode/bin/pulsarules_cli"));
  return { root, findBinary: () => bins.find(isExecutable) };
}

function contextOf(stdout) {
  if (!stdout.trim()) return ["", null];
  try {
    return [JSON.parse(stdout)?.hookSpecificOutput?.additionalContext ?? "", null];
  } catch (cause) {
    return ["", { kind: "hook_output", cause }];
  }
}

function runHook({ bin, root, mode, payload }) {
  // The end-of-turn check has a 60s budget of its own inside the binary.
  const STOP_TIMEOUT_MS = 90_000;
  const HOOK_TIMEOUT_MS = 30_000;
  return new Promise((resolve) => {
    const child = spawn(bin, ["hook", mode], {
      cwd: root,
      env: {
        ...process.env,
        PULSARULES_HOOK_DIALECT: "opencode",
        PULSARULES_PROJECT_DIR: root,
        PULSARULES_SKILLS_DIR: path.join(root, ".opencode/skills"),
        PULSARULES_LOG_PATH: path.join(root, ".opencode/hook-execution.log"),
      },
      stdio: ["pipe", "pipe", "ignore"],
      timeout: mode === "stop" ? STOP_TIMEOUT_MS : HOOK_TIMEOUT_MS,
      killSignal: "SIGKILL",
    });
    let stdout = "";
    child.stdout.setEncoding("utf8");
    child.stdout.on("data", (chunk) => (stdout += chunk));
    child.on("error", (cause) => resolve(["", { kind: "hook_spawn", cause }]));
    child.on("close", (status) =>
      resolve(status === 0 ? contextOf(stdout) : ["", { kind: "hook_exit", status }]),
    );
    // A child that exits before reading closes the pipe; its exit status already says so.
    child.stdin.on("error", () => {});
    child.stdin.end(JSON.stringify({ cwd: root, ...payload }));
  });
}

function lastReply(messages) {
  const last = messages.findLast((message) => message.type === "assistant");
  const texts = (last?.content ?? []).filter((part) => part.type === "text");
  return texts.at(-1)?.text ?? "";
}

function isFinishedEdit(status, tool) {
  return status === "completed" && ["write", "edit", "patch"].includes(tool);
}

function withNote(result, note) {
  const { content = [] } = result;
  const parts = typeof content === "string" ? [{ type: "text", text: content }] : content;
  return { ...result, content: [...parts, { type: "text", text: note }] };
}

function report(error) {
  console.error("pulsarules_codex: hook failed:", error);
}

// opencode turns a rejected callback into a failed turn, so nothing may escape from here.
function guarded(callback) {
  return async (event) => {
    try {
      await callback(event);
    } catch (cause) {
      report({ kind: "plugin", cause });
    }
  };
}

function asker({ root, findBinary }) {
  return async (mode, sessionID, payload) => {
    const bin = findBinary();
    if (!bin) return "";
    const [text, error] = await runHook({
      bin, root, mode, payload: { session_id: sessionID, ...payload },
    });
    if (error !== null) report(error);
    return text;
  };
}

async function setup(ctx) {
  const contractKey = "pulsarules";
  const missingKey = "pulsarules-missing";
  const missingText =
    "The pulsarules binary is missing, so none of its agent hooks run in this session. " +
    "Tell the user, and run pulsarules_cli install again to restore it.";
  const { root, findBinary } = locate(ctx.location);
  const ask = asker({ root, findBinary });
  const started = new Set();
  const continued = new Set();

  // An entry is stored by the session: the first one joins the system text, and a later change is
  // told as a message, so the system text never moves.
  const putEntry = (sessionID, key, value) =>
    ctx.session.instructions.entry.put({ sessionID, key, value });

  // resume: false adds the message to the end of the history without starting a turn for it.
  const say = (sessionID, text, description) =>
    ctx.session.synthetic({ sessionID, text, description, resume: false });

  const begin = async (sessionID, mode, source) => {
    const contract = await ask(mode, sessionID, { source });
    if (contract) await putEntry(sessionID, contractKey, contract);
  };

  await ctx.session.hook("prompt", guarded(async ({ sessionID, prompt }) => {
    continued.delete(sessionID);
    if (!findBinary()) return putEntry(sessionID, missingKey, missingText);
    const { parentID } = await ctx.session.get({ sessionID });
    if (!started.has(sessionID)) {
      started.add(sessionID);
      await ctx.session.instructions.entry.remove({ sessionID, key: missingKey });
      await begin(sessionID, parentID ? "subagent-start" : "session-start", "startup");
    }
    if (parentID) return;
    const picks = await ask("user-prompt", sessionID, { prompt: prompt.text });
    if (picks) await say(sessionID, picks, "pulsarules skills");
  }));

  await ctx.tool.hook("execute.after", guarded(async (event) => {
    const { sessionID, tool, status, codemode, input } = event;
    if (!isFinishedEdit(status, tool)) return;
    const note = await ask("post-edit", sessionID, { tool_name: tool, tool_input: input });
    if (!note) return;
    // In Code Mode a program may read this result instead of the model, so the note goes beside it.
    if (codemode) return say(sessionID, note, "pulsarules findings");
    event.result = withNote(event.result, note);
  }));

  await ctx.session.hook("experimental.idle", guarded(async ({ sessionID, background }) => {
    if (background.length > 0 || continued.has(sessionID)) return;
    const { parentID } = await ctx.session.get({ sessionID });
    if (parentID) return;
    const reply = lastReply(await ctx.session.context({ sessionID }));
    const findings = await ask("stop", sessionID, { last_assistant_message: reply });
    if (!findings) return;
    continued.add(sessionID);
    await ctx.session.synthetic({ sessionID, text: findings, description: "pulsarules findings" });
  }));

  const events = new AbortController();
  void guarded(async () => {
    const types = ["session.compaction.ended"];
    for await (const { data: compacted } of ctx.event.subscribe({ types, signal: events.signal })) {
      if (!started.has(compacted.sessionID)) continue;
      await guarded(() => begin(compacted.sessionID, "session-start", "compact"))();
    }
  })();
  return () => events.abort();
}

export default { id: "pulsarules-governance", setup };

// Installed by pulsarules_cli. Uninstall removes only files carrying this marker.
