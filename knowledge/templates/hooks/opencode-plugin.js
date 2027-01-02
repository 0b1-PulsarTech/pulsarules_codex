import { setTimeout as sleep } from "node:timers/promises";
import { asker, locate, report } from "../pulsarules/host.js";

function lastTurn(messages) {
  const reply = messages.findLast((message) => message.type === "assistant");
  const texts = (reply?.content ?? []).filter((part) => part.type === "text");
  // No transcript reaches the binary, so the last prompt is how it hears "stop".
  const asked = messages.findLast((message) => message.type === "user");
  return { last_assistant_message: texts.at(-1)?.text ?? "", prompt: asked?.text ?? "" };
}

function isFinishedEdit(status, tool) {
  return status === "completed" && ["write", "edit", "patch"].includes(tool);
}

function withNote(result, note) {
  const { content = [] } = result;
  const parts = typeof content === "string" ? [{ type: "text", text: content }] : content;
  return { ...result, content: [...parts, { type: "text", text: note }] };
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

async function listen({ subscribe, handle, signal }) {
  const FIRST_WAIT_MS = 1_000;
  const MAX_WAIT_MS = 30_000;
  let wait = FIRST_WAIT_MS;
  while (!signal.aborted) {
    try {
      for await (const event of subscribe()) {
        wait = FIRST_WAIT_MS;
        await handle(event);
      }
    } catch (cause) {
      if (!signal.aborted) report({ kind: "subscription", cause });
    }
    // Aborting ends the wait at once, and the loop condition then reads it.
    await sleep(wait, undefined, { signal }).catch(() => {});
    wait = Math.min(wait * 2, MAX_WAIT_MS);
  }
}

// An entry is stored by the session: the first one joins the system text, and a later change is
// told as a message, so the system text never moves.
function putEntry(ctx, sessionID, key, value) {
  return ctx.session.instructions.entry.put({ sessionID, key, value });
}

// resume: false adds the message to the end of the history without starting a turn for it.
function say(ctx, sessionID, text, description) {
  return ctx.session.synthetic({ sessionID, text, description, resume: false });
}

async function begin({ ctx, ask }, sessionID, mode, source) {
  const contract = await ask(mode, sessionID, { source });
  if (contract) await putEntry(ctx, sessionID, "pulsarules", contract);
  return contract !== null;
}

async function markMissing({ ctx, missing }, sessionID) {
  const text =
    "The pulsarules binary is missing, so none of its agent hooks run in this session. " +
    "Tell the user, and run pulsarules_cli install again to restore it.";
  missing.add(sessionID);
  await putEntry(ctx, sessionID, "pulsarules-missing", text);
}

async function startSession(host, sessionID, parentID) {
  const { ctx, missing, started } = host;
  // A process that never saw the session cannot know whether an earlier one wrote the entry.
  if (missing.delete(sessionID) || !started.has(sessionID)) {
    await ctx.session.instructions.entry.remove({ sessionID, key: "pulsarules-missing" });
  }
  if (started.has(sessionID)) return;
  const mode = parentID ? "subagent-start" : "session-start";
  if (await begin(host, sessionID, mode, "startup")) started.add(sessionID);
}

function onPrompt(host) {
  const { ctx, ask, findBinary, continued, parents } = host;
  return async ({ sessionID, prompt }) => {
    continued.delete(sessionID);
    if (!findBinary()) return markMissing(host, sessionID);
    const { parentID } = await ctx.session.get({ sessionID });
    if (parentID) parents.set(sessionID, parentID);
    await startSession(host, sessionID, parentID);
    if (parentID) return;
    const picks = await ask("user-prompt", sessionID, { prompt: prompt.text });
    if (picks) await say(ctx, sessionID, picks, "pulsarules skills");
  };
}

function onTool({ ctx, ask, edited, parents }) {
  return async (event) => {
    const { sessionID, tool, status, codemode, input } = event;
    if (!isFinishedEdit(status, tool)) return;
    // A subagent's edit belongs to the turn of the session that asked for it.
    let owner = sessionID;
    while (parents.has(owner)) owner = parents.get(owner);
    edited.add(owner);
    const note = await ask("post-edit", sessionID, { tool_name: tool, tool_input: input });
    if (!note) return;
    // In Code Mode a program may read this result instead of the model, so the note goes beside it.
    if (codemode) return say(ctx, sessionID, note, "pulsarules findings");
    event.result = withNote(event.result, note);
  };
}

function onIdle({ ctx, ask, continued, edited }) {
  return async ({ sessionID, background }) => {
    if (background.length > 0) return;
    if (continued.has(sessionID)) return void edited.delete(sessionID);
    const { parentID } = await ctx.session.get({ sessionID });
    // Only a turn that wrote something is worth another model call.
    if (parentID || !edited.delete(sessionID)) return;
    const turn = lastTurn(await ctx.session.context({ sessionID }));
    const findings = await ask("stop", sessionID, turn);
    if (!findings) return;
    // Marked first: the turn this starts can end before the call returns.
    continued.add(sessionID);
    const message = { sessionID, text: findings, description: "pulsarules findings" };
    await ctx.session.synthetic(message).catch((cause) => {
      continued.delete(sessionID);
      throw cause;
    });
  };
}

// A compaction or a committed revert drops text the binary believes the model has read.
function onHistoryLoss(host) {
  const { ctx, ask, directory, started } = host;
  return async ({ type, data: { sessionID } }) => {
    const { parentID, location } = await ctx.session.get({ sessionID });
    // A session of another directory belongs to the plugin instance opened there.
    if (!started.has(sessionID) && location.directory !== directory) return;
    // Only a compacted main session gets its contract again; a subagent keeps its own.
    if (parentID || type === "session.revert.committed") {
      return ask("session-start", sessionID, { source: "compact" });
    }
    await begin(host, sessionID, "session-start", "compact");
  };
}

async function setup(ctx) {
  const { directory } = ctx.location;
  const { root, findBinary } = locate(ctx.location);
  const host = {
    ctx,
    directory,
    findBinary,
    ask: asker({ root, cwd: directory, findBinary }),
    started: new Set(),
    continued: new Set(),
    missing: new Set(),
    edited: new Set(),
    parents: new Map(),
  };
  await ctx.session.hook("prompt", guarded(onPrompt(host)));
  await ctx.tool.hook("execute.after", guarded(onTool(host)));
  await ctx.session.hook("experimental.idle", guarded(onIdle(host)));

  const events = new AbortController();
  const types = ["session.compaction.ended", "session.revert.committed"];
  const subscribe = () => ctx.event.subscribe({ types, signal: events.signal });
  void listen({ subscribe, handle: guarded(onHistoryLoss(host)), signal: events.signal });
  return () => events.abort();
}

export default { id: "pulsarules-governance", setup };

// Installed by pulsarules_cli. Uninstall removes only files carrying this marker.
