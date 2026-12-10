---
id: correct
name: Correct repeated mistakes
---

Fix a mistake that happened more than once at the highest level that holds: design first, then a
type, then a lint that names the replacement, then a test, and prose last. Use it when a review, a
fixer log or an owner correction shows a class of mistake for the second time, or when you are about
to add a sentence of prose to stop one.

Keep one commit per class, show each new check failing on a real past mistake, and keep a table of
rule to enforcement so a repeated rule never stays prose-only. Pair it with `skill-authoring` when
the new enforcement is an analyzer or a rule, and credit the idea to the MIT-licensed pstack plugin
in the public cursor/plugins repository, which this adapts in our own words.

The ladder, the failing-first proof, the exception terms and the table are the composed correct rule.
