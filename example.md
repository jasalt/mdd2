# Live architecture documentation

`src/README.md` and README.md files in sub-directories should provide up-to-date documentation and be changed as changes in code lead to architectural changes.

# Architectural decision records and change documentation

Use two distinct documentation levels:

```text
docs/
├── adr/
└── changes/
```

They serve different purposes.
## `adr/` — Architectural Decision Records

Use `adr/` for durable architectural decisions.

An ADR should answer questions such as:

* Why does this architectural boundary exist?
* Why was this approach selected over alternatives?
* Which responsibilities belong to which component?
* Which dependency direction is intentional?
* Which architectural constraint should future development preserve?

ADRs describe decisions expected to remain relevant beyond the immediate implementation change.

Examples:

```text
adr/
├── 0012-use-ports-and-adapters.md
├── 0013-provider-bundle-contract.md
└── 0014-event-publication-boundary.md
```

Do not create an ADR for every implementation change.

---

## `changes/` — Development Change Records

Use `changes/` for fine-grained visual feedback about concrete implementation work.

A change document may describe:

* one coding-agent task;
* one meaningful commit or small commit series;
* introduction of a new execution path;
* movement of responsibility between components;
* addition of an adapter;
* modification of a transformation pipeline;
* introduction of a new state transition;
* a substantial refactoring whose behavior is worth visualizing.

Example:

```text
changes/
├── 2026-08-27-add-provider-resolution.md
├── 2026-08-27-normalize-product-images.md
└── 2026-08-27-route-command-through-use-case.md
```

Change records should normally be much smaller and more implementation-oriented than ADRs.

Their primary purpose is to answer:

> What changed in the system, and how does the resulting system now behave?

---

## Relationship Between ADRs and Changes

A change document explains an implementation delta.

An ADR explains a lasting decision.

The relationship may be:

```text
ADR
 │
 │ establishes architectural direction
 │
 ├── Change A
 ├── Change B
 └── Change C
```

Several implementation changes may realize one ADR.

A change may also reveal the need for a new ADR.

Do not duplicate the complete contents of an ADR in each change document. Link or refer conceptually to the architectural decision and focus the change document on the concrete delta.

---



# D2 diagrams
## Purpose

Use embedded D2 diagrams as part of the development workflow to communicate architectural and execution-flow changes visually.

The diagrams are not decorative documentation added after implementation. They are part of the feedback loop between the coding agent and the developer.

Use them to make visible:

* what the relevant system structure was before a change;
* what structure or behavior is being introduced;
* how important execution paths behave;
* which boundaries, responsibilities, and dependencies changed;
* how data changes while passing through the system;
* how the implemented behavior compares with the intended design.

Markdown containing embedded D2 is the canonical documentation format.

---

## Core Principle

When a change materially affects architecture, execution flow, component responsibilities, dependency direction, persistence, integration boundaries, or data transformation, accompany the implementation with an appropriate D2 representation.

Prefer:

```text
implementation
+ explanation
+ visual execution model
+ verification
```

over:

```text
implementation
+ prose summary only
```

Do not create diagrams for changes where visualization adds no useful information.

---

# When to Create or Update a Diagram

Create or update visual documentation when a change introduces or materially modifies one or more of the following:

* component or module boundaries;
* ports, adapters, interfaces, or service boundaries;
* dependency direction;
* request or command execution paths;
* asynchronous processing;
* event publication or consumption;
* persistence behavior;
* external API interaction;
* data transformation;
* lifecycle or initialization behavior;
* error handling across boundaries;
* authorization or validation flows;
* concurrency or coordination;
* important runtime state transitions.

Do not automatically diagram:

* formatting changes;
* local renames;
* mechanically equivalent refactoring;
* isolated helpers;
* test-only implementation details;
* internal changes whose architecture and observable execution flow remain unchanged.

---

# Before and After Changes

For architecture-affecting work, make the delta visible.

A change document should normally show the smallest useful representation of:

```text
Before
   ↓
Change
   ↓
After
```

Example structure:

````markdown
# Change — Introduce normalization stage

## Intent

Explain what is changing and why.

## Before

```d2
...
```

## After

```d2
...
```

## Execution flow

```d2
...
```

## Verification

Describe how the behavior was observed or tested.
````

Do not repeatedly redraw the entire application.

Focus on the affected slice of architecture.

---

# Prefer Architectural Meaning Over File Structure

Diagrams should explain responsibilities and boundaries.

Prefer labels such as:

```text
Request Handler
Application Use Case
Product Normalizer
Repository Port
Database Adapter
External Supplier API
```

over:

```text
foo.clj
bar.clj
baz.clj
```

Source names may be included when useful, but they should support architectural understanding rather than replace it.

---

# Execution-Flow Diagrams

Sequence diagrams are particularly useful for showing runtime behavior.

Use them when understanding the order of calls, messages, transformations, or side effects matters.

Example:

```d2
shape: sequence_diagram

caller: Caller
handler: Request handler
service: Application service
repo: Repository
db: Database

caller -> handler: "submit(request)"
handler -> service: "execute(command)"
service -> repo: "find(id)"
repo -> db: "query"
db -> repo: "row"
repo -> service: "entity"
service -> handler: "result"
handler -> caller: "response"
```

Show meaningful architectural boundaries rather than every internal function call.

A useful sequence diagram should make clear:

1. who initiates the operation;
2. which boundaries are crossed;
3. what meaningful data is passed;
4. where data changes representation;
5. where side effects occur;
6. what result returns;
7. where important alternate or error paths exist.

---

# Visualizing Data Transformations

When a flow transforms data, make representative data visible directly in the diagram.

This is especially useful for:

* API ingestion;
* ETL;
* serialization and deserialization;
* normalization;
* validation;
* mapping external schemas into domain models;
* database persistence;
* event production;
* adapter translation.

A sequence diagram should be able to show not only:

```text
Supplier API
    ↓
Normalizer
    ↓
Domain
```

but also how the data changes.

For example:

```d2
shape: sequence_diagram

supplier: "External API"
adapter: "Supplier adapter"
normalizer: "Normalizer"
use_case: "Application use case"
repo: "Repository"

supplier -> adapter: |json
  {
    "sku": "ABC-42",
    "name": "Example Item",
    "price": "19.90"
  }
|

adapter -> normalizer: |md
Parsed supplier data

    {:sku "ABC-42"
     :name "Example Item"
     :price "19.90"}
|

normalizer -> use_case: |md
Domain value

    {:sku "ABC-42"
     :title "Example Item"
     :price 19.90M}

|

use_case -> repo: |md
Persist product

    {:sku "ABC-42"
     :title "Example Item"
     :price 19.90M}
|
```

The exact syntax may vary according to D2 capabilities and repository conventions, but preserve the principle:

> Show representative values at the boundaries where their shape or meaning changes.

---

# Use Realistic but Safe Example Data

Example data should resemble actual system data closely enough to reveal the transformation.

Prefer:

```clojure
{:external-id "prod-1042"
 :sku "ABC-42"
 :price "19.90"}
````

over:

```clojure
{:foo "bar"}
```

The example should expose useful characteristics such as:

* naming differences;
* nested structures;
* optional values;
* identifiers;
* type conversions;
* collection shapes;
* enum-like values;
* normalized fields;
* derived values.

However, never place secrets or sensitive production data in diagrams.

Do not include:

* API keys;
* authentication tokens;
* private customer information;
* production credentials;
* personally identifying data;
* confidential supplier data unless explicitly approved.

Use anonymized or synthetic values while preserving realistic structure.

---

# Show Only the Relevant Data

Do not dump full payloads into diagrams.

Show enough data to explain the transformation.

For example, if a large API object contains fifty fields but the change concerns price normalization, show:

```json
{
  "id": "1042",
  "currency": "EUR",
  "price": "19.90"
}
```

rather than the complete response.

Use ellipses or comments to indicate omitted material when appropriate:

```clojure
{:id "1042"
 :price "19.90"
 :currency "EUR"
 ...}
```

The diagram should remain readable at a glance.

---

# Make Transformation Points Explicit

Where data meaning changes, name the transformation.

Prefer:

```text
External JSON
      │
      ▼
parse supplier representation
      │
      ▼
Supplier data
      │
      ▼
normalize price + identifiers
      │
      ▼
Domain model
      │
      ▼
map persistence fields
      │
      ▼
Database row
```

over an unexplained chain of components.

In a sequence diagram, the arrow label may include the operation:

```text
normalize-product
parse-price
map-category
serialize-event
```

The payload shown alongside it should make the effect visible.

---

# Before/After Data Flows

When the implementation changes where or how data is transformed, show the transformation in both states.

For example:

```text
BEFORE

External API
    │ raw supplier map
    ▼
Controller
    │ normalized map
    ▼
Repository
```

and:

```text
AFTER

External API
    │ raw supplier map
    ▼
Adapter
    │ supplier representation
    ▼
Normalizer
    │ domain product
    ▼
Use Case
    │ persistence command
    ▼
Repository
```

Representative values should make the architectural improvement concrete.

This is often more informative than showing boxes and arrows alone.

---

# Function Calls and Parameters

For fine-grained development feedback, sequence diagrams may include meaningful function or operation names.

Example:

````d2
shape: sequence_diagram

handler: Handler
use_case: Use Case
normalizer: Normalizer
repo: Repository

Import product: {
  handler -> use_case: |clojure
    (import-product!
      {:supplier-id "demo"
      :external-id "1042"})
  |

  Normalize product: {
  use_case -> normalizer: |clojure
  `normalize-product`
      {:sku "ABC-42"
       :price "19.90"
  |

  normalizer -> use_case: |clojure
    {:sku "ABC-42"
     :price 19.90M
     ...}
  |
}

  use_case -> repo: "save-product!"

}


````

Truncate arguments aggressively.

Show only values useful for understanding the architectural behavior.

---

# Return Values

Where useful, show return values as well as calls.

This is particularly valuable when:

- transformation functions return a different representation;
- adapters translate protocol results;
- repositories return domain entities;
- validation returns structured errors;
- state transitions return a new state.

Example:

```text
normalizer -> use_case

input:
{:price "19.90"}

return:
{:price 19.90M}
````

Avoid documenting ordinary returns such as `true`, `nil`, or implementation-specific wrappers unless they matter to the flow.

---

# Error and Alternate Paths

Include alternate paths when they materially affect architecture.

Examples include:

* validation failure;
* missing entity;
* upstream API error;
* retry;
* fallback adapter;
* rejected state transition.

Do not add every possible exception.

Focus on errors that cross architectural boundaries or alter system behavior.

---

# D2 Composition

Use D2 composition features when they make the explanation clearer.

## Layers

Use layers for complementary views of the same change, for example:

```text
Context
Components
Execution
Data
```

Do not create layers simply because the feature exists.

---

## Scenarios

Use scenarios for alternate architectural states or variants.

They are especially suitable for:

```text
before
after
alternative
failure
```

Prefer sharing common structure where practical rather than duplicating complete diagrams.

---

## Steps

Use steps when temporal progression matters.

Examples:

* request execution;
* initialization;
* synchronization;
* transformation stages;
* migration phases;
* state transitions.

A sequence of steps can be useful when an individual static diagram would become too dense.

---

# Change Document Structure

A useful default structure under `changes/` is:

````markdown
# Change — Short description

## Intent

What problem is being addressed.

## Before

```d2
...
```

## After

```d2
...
```

## Execution flow

```d2
...
```

## Data transformation

Optional sequence diagram or focused transformation diagram.

## Verification

How the implemented flow was observed and validated.

## Related decisions

References to relevant ADRs if applicable.
````

Not every section is mandatory.

Use only those that improve understanding.

---

# ADR Structure

A useful ADR structure is:

````markdown
# ADR-NNNN — Decision title

## Status

Proposed / Accepted / Superseded

## Context

Why an architectural decision is required.

## Decision

What was chosen.

## Architecture

```d2
...
```

## Consequences

Benefits, constraints, costs, and implications.

## Related changes

References to implementation change records where useful.
````

An ADR may contain before/after diagrams where historical comparison is important, but it should primarily document the durable decision rather than implementation chronology.

---

# Development Workflow

Treat visual documentation as part of implementation.

Preferred development cycle:

0) understand current behavior
1) identify architectural impact
2) create/update change record
3) represent current or intended flow
4) implement a small increment
5) exercise it in the running system
6) inspect actual calls and data
7) update D2 to match observed behavior
8) add/update tests
9) commit code + change documentation

The diagram may begin as a proposed model.

It should become an observed model as implementation is verified.

---

# REPL and Debugger Driven Feedback

When a REPL, debugger, tracing facility, or equivalent runtime inspection mechanism is available, use it to improve diagram accuracy.

Inspect:

* actual function calls;
* meaningful arguments;
* return values;
* data representations at boundaries;
* side effects;
* adapter invocations;
* persistence operations;
* error paths.

Use these observations to construct or refine sequence diagrams.

For example:

```text
REPL/debugger observation

(normalize-product
 {:sku "ABC-42"
  :price "19.90"})

=>

{:sku "ABC-42"
 :price 19.90M}
```

may become a diagram edge representing that transformation.

Prefer runtime evidence over assumptions derived solely from reading code.

---

# Agent Feedback During Implementation

When useful, the coding agent should expose diagrams during the work rather than only at completion.

Useful checkpoints include:

```text
Current flow

Target flow

Current implementation state

Observed runtime flow

Data transformation

Remaining architectural delta
```

Keep these diagrams focused.

Do not redraw the full system after every small edit.

---

# Architecture Delta First

When presenting a change to the developer, prioritize the architectural delta.

A useful explanation order is:

```text
1. Why the change exists
2. Before
3. After
4. Important execution flow
5. Important data transformation
6. Verification evidence
```

This helps review intent before implementation detail.

---

# Keep Diagrams Close to Code Reality

Diagrams must describe the actual system.

When observed runtime behavior differs from the proposed diagram:

1. investigate the difference;
2. determine whether code or model is wrong;
3. correct the relevant one;
4. verify again;
5. update the documentation.

Do not preserve a diagram known to be inaccurate merely because it represented the original plan.

---

# Handling Uncertainty

Do not invent runtime behavior.

Clearly distinguish between:

```text
Proposed
```

and:

```text
Observed / Verified
```

If a flow has not yet been verified, state this in the change document.

When possible, verify before completing the change.

---

# Keeping Documentation Synchronized

Before completing an architecture-affecting change, inspect relevant documentation.

Ask:

* Does an existing ADR still describe the intended architecture?
* Does an existing change diagram become inaccurate?
* Did a dependency direction change?
* Did responsibility move between components?
* Did a new component enter an execution path?
* Did data begin changing representation at a different boundary?
* Did persistence behavior change?
* Did an external interaction change?
* Did runtime inspection reveal behavior different from the expected model?

Update the relevant documentation when necessary.

---

# Diagram Quality Rules

A diagram should make the system easier to understand than the code alone.

Prefer:

* one clear purpose per diagram;
* architectural roles over incidental implementation details;
* meaningful arrows;
* explicit boundary crossings;
* human readable group titles;
* representative example data;
* visible transformations;
* abbreviated parameters and results;
* stable terminology;
* small focused diagrams.

Avoid:

* diagrams containing every function call;
* diagrams mirroring every source file;
* entire production payloads;
* unexplained abbreviations;
* giant dependency graphs;
* excessive visual decoration;
* animation without semantic value;
* sensitive or secret data;
* diagrams that cannot be reconciled with observed behavior.

---

# Review Checklist

Before completing an architecture-affecting change, verify:

* [ ] The architectural impact has been identified.
* [ ] The change belongs in `changes/`, an ADR, or both.
* [ ] Relevant existing ADRs have been inspected.
* [ ] Before/after state is documented when the delta is significant.
* [ ] Important execution flow is visualized where useful.
* [ ] Data transformations are visible where they are important to understanding the change.
* [ ] Representative example values are realistic but safe.
* [ ] Function parameters and return values are truncated to relevant information.
* [ ] Runtime behavior has been inspected where practical.
* [ ] The diagrams agree with observed behavior.
* [ ] Tests agree with the documented flow.
* [ ] Existing diagrams made inaccurate by the change have been updated.
* [ ] The implementation and visual explanation can be reviewed together.

---

# Guiding Rule

Treat D2 diagrams as executable visual explanations of software behavior.

Use `changes/` to document the concrete evolution of the system.

Use `adr/` to document the architectural decisions that should survive individual implementation changes.

When data moves through the system, visualize not only **where it goes**, but also **what it looks like at the important boundaries and how its meaning or representation changes**.

The objective is for a developer reviewing agent work to be able to understand:

- what changed
- why it changed
- where responsibilities now live
- how execution proceeds
- how data transforms
- how the behavior was verified

without having to reconstruct the entire flow directly from the diff.
