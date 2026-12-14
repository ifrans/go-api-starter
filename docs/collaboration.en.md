# Working across modules

[简体中文](collaboration.md) · **English**

## Dependency direction

- Define a small interface in the caller’s `service` package with only the methods it needs. The provider implements the queries without importing the caller.
- Separate basic queries from higher-level services. Each query reads its own module’s data and avoids calling back into services that depend on it.
- In `internal/router/modules.go`, create the query objects first, inject them into service constructors, then register routes.
- Keep HTTP handlers and DTOs local to their modules. If types differ, add an adapter where you wire the dependencies together.
- Avoid circular dependencies through `init`, global variables, or service locators.

## When two modules need each other’s data

A user overview needs a count of completed payments. A payment eligibility check needs the user’s account status. Give the overview a payment statistics query and the eligibility check an account status query. Each call ends at a data lookup, so neither triggers the other module’s full workflow.

For an operation that spans several modules, consider a separate use case in `internal/application` to coordinate steps, transactions, and failure handling. Design asynchronous notifications to handle retries and duplicate deliveries.

## Testing

Use test doubles for the small interfaces to verify call counts, error propagation, and context cancellation. Check that failed prerequisites skip later calls and downstream failures stop the workflow. Interfaces can still hide runtime recursion. During review, trace each call to the query where it ends.
