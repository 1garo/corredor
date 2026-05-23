# Corredor Idea

## Goal

Build a simple and reliable Go task runner focused on processing, not on HTTP APIs.

## Core Concepts

- `Registry`: startup-time configuration that stores the available operations and their handlers.
- `Enqueue`: submits a unit of work for later processing.
- `Worker` or `Pool`: reads queued work and executes the matching handler.

## Naming Direction

- The thing you `Register` is best thought of as an `operation`, `task type`, or `job type`.
- The thing you `Enqueue` is an instance of that operation, such as a task or event payload.
- The thing that runs it is the handler or processor.

For now, `operation` feels like the best neutral term.

## Design Choices

- Keep the first version inside the Go ecosystem and expose it as a library.
- Avoid HTTP as the core interface.
- Keep the registry explicit and initialized at startup with `NewRegistry()`.
- Register all operations before workers start.
- Prefer a simple, frozen-after-startup registry for reliability.
- Keep concurrency safety with a lock around registry access.

## What We Deliberately Avoid For Now

- Distributed workflow orchestration
- Plugin systems
- Multiple transport backends
- Exactly-once guarantees
- Complex DAG execution

## Initial Direction

- Define operations at startup.
- Enqueue work by operation name.
- Resolve the operation through the registry.
- Execute the handler in the worker layer.

## Current API Direction

- `NewRegistry()` creates the registry.
- `Register` and `Enqueue` will be added later as part of the core flow.
- The registry stores handlers for named operations.

