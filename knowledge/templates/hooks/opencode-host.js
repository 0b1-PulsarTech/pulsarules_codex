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

export function locate({ directory, project }) {
  const root = project?.directory && project.directory !== "/" ? project.directory : directory;
  // .opencode/bin/ is not tracked, so a second checkout borrows the binary of the main one.
  const bases = [root, directory, project?.canonical].filter(Boolean);
  // Must match internal/host/opencode/plugin.go's binaryRel constant.
  const bins = bases.map((base) => path.join(base, ".opencode/bin/pulsarules_cli"));
  return { root, findBinary: () => bins.find(isExecutable) };
}

function timeLimit(mode, payload) {
  // The end-of-turn check has a 60s budget of its own inside the binary.
  const STOP_TIMEOUT_MS = 90_000;
  const HOOK_TIMEOUT_MS = 30_000;
  // The files of a patch are checked one after another, each with an analysis budget of its own.
  const FILE_TIMEOUT_MS = 2_000;
  if (mode === "stop") return STOP_TIMEOUT_MS;
  const patch = payload.tool_input?.patchText ?? "";
  const files = patch.match(/^\*\*\* (Add|Update|Delete) File: /gm)?.length ?? 0;
  return HOOK_TIMEOUT_MS + files * FILE_TIMEOUT_MS;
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
      timeout: timeLimit(mode, payload),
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
    child.stdin.end(JSON.stringify(payload));
  });
}

export function report(error) {
  console.error("pulsarules_codex: hook failed:", error);
}

// cwd is the opened directory: the paths a tool names are relative to it, not to the root.
export function asker({ root, cwd, findBinary }) {
  return async (mode, sessionID, fields) => {
    const bin = findBinary();
    if (!bin) return null;
    const payload = { session_id: sessionID, cwd, ...fields };
    const [text, error] = await runHook({ bin, root, mode, payload });
    if (error === null) return text;
    report(error);
    return null;
  };
}

// Installed by pulsarules_cli. Uninstall removes only files carrying this marker.
