---
family: domain-modeling
languages: [any]
---

# Domain modeling family

## Applies to

Applies to: any task that changes the domain model, not merely consumes it.

## Clauses

### challenge-against-glossary

Challenge against the glossary. When a term conflicts with `CONTEXT.md`, call it out at once:
"Your glossary defines cancellation as X, but you seem to mean Y - which is it?"

- Check: Every term conflict and code contradiction found was surfaced, not silently resolved.

### sharpen-fuzzy-language

Sharpen fuzzy language. When a term is vague or overloaded, propose a precise canonical term:
"You said account - do you mean the Customer or the User? Those are different types."

- Forbidden: Accepting an overloaded term ("account", "user", "cancel") without pinning its canonical meaning.

### stress-test-with-scenarios

Stress-test with concrete scenarios. Invent edge cases that force precision about the boundaries
between concepts before any code is written.

### cross-reference-code

Cross-reference with code. When someone states how something works, check the code agrees; if it
does not, surface the contradiction rather than papering over it.

### update-context-inline

Update `CONTEXT.md` inline the moment a term resolves - do not batch. Keep it free of
implementation detail: it is a glossary, not a spec or a scratch pad.

- Forbidden: Treating `CONTEXT.md` as a spec, a scratch pad, or a home for implementation decisions.
- Forbidden: Batching glossary updates instead of capturing them the moment a term resolves.
- Check: New or sharpened terms landed in `CONTEXT.md` as they resolved, not in a batch afterward.
- Check: `CONTEXT.md` holds glossary only - no implementation detail, spec, or decisions.

### offer-adr-sparingly

Offer an ADR only when all three hold: hard to reverse, surprising without context, and the
result of a real trade-off. If any is missing, skip it. Record it via the
`architecture-decision-records` workflow.

- Forbidden: Recording an ADR for an easily reversed or self-evident choice.
- Check: An ADR was offered only when hard-to-reverse, surprising, and a real trade-off; recorded
  through the ADR workflow.

## Outputs

- Sharpened, canonical domain terms other skills and code can name seams after.
