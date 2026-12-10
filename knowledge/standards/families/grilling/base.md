---
family: grilling
languages: [any]
---

# Grilling family

## Applies to

Applies to: planning or stress-testing a decision before implementation.

## Clauses

### one-question-at-a-time

Ask one question at a time and wait for the answer before the next. Several at once collapses the
decision tree and bewilders.

- Forbidden: Asking multiple questions in one turn.

### recommend-an-answer

For every question give your recommended answer and a one-line reason. Never present an open
question with no default.

- Check: Questions asked one at a time, each with a recommended answer.

- Forbidden: Presenting a question with no recommendation.

### separate-facts-decisions

Separate facts from decisions: if a fact can be found by exploring the environment (filesystem,
git history, tools, running code), look it up - do not ask. Only genuine decisions go to the user.

- Forbidden: Asking the user a fact a tool could have answered.

- Check: Every fact was resolved with a tool, not asked.

### walk-in-dependency-order

Walk the tree in dependency order - resolve the decisions that unblock others first, so later
answers do not invalidate earlier ones.

- Check: Decisions resolved in dependency order down the tree.

### no-action-before-confirmation

Do not act, write code, or finalize a plan until the user confirms a shared understanding.

- Check: No implementation or final plan before the user confirmed shared understanding.

- Forbidden: Starting to build before shared understanding is explicitly confirmed.

### ask-through-host-tool

Ask through the host's structured question tool (for example `AskUserQuestion`), never as a
question buried in trailing prose. Offer 2-4 options with the recommended one first.

- Forbidden: A question put as trailing prose when the host offers a structured question tool.

- Check: Each question went through the structured question tool, with 2-4 options and the recommended
  one first, explained in plain words.

### open-in-plain-words

Open each question by saying, in plain words, what the thing is and what each option changes. Use
no internal code name, ticket label or abbreviation the user has not already seen.

- Forbidden: A question that names an internal code the user has not seen, or lists options without saying what
  each one changes.
