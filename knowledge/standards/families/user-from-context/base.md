---
family: user-from-context
languages: [go]
---

# Principal from context family

## Applies to

Reference tools: a JWT middleware that stores claims on context (`jwt.ClaimsFromContext`) and the
caller's grants with `access.NewContext(ctx, set)` for the gate (see [[authorization]]); a
permission engine whose `Set` is rebuilt from the claim.

## Clauses

### principal-factory

Register the principal as `Factory[entities.Principal]` built from context, never returning a nullable principal.

### constructor-arg

Take the principal as a use-case constructor argument, never threading the user through every function argument.

### jwt-confined

Confine JWT types to the factory and middleware, importing none into the domain and never re-parsing the JWT inside a use case.

### per-request-permissions

Unmarshal permissions per request, never caching the principal in the token.
