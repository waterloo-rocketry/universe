# Orion v1 Specification: Architecture, Interfaces and Data Schema

> [!WARNING]
> **Draft.** Everything in this specification (every chapter, appendix, `.proto` file and example) is a draft. It has not been reviewed or approved, and anything in it may change. "Decided" below means the team agreed it for this draft, not that the specification is final.

Status: **Draft for review.** First published on Monday 30 November 2026; last updated on Monday 30 November 2026. Not yet approved.

**What it is:** the developers' reference for Orion, Waterloo Rocketry's ground software. It has three parts in one numbered set:

- **the design doc** ([chapter 3](03-design-doc.md)): the list of design decisions, each marked Decided, Considering, Deferred or Not doing. It covers the overall architecture, the components and the messages each one passes, and how they communicate. Each section starts with the requirements it meets. The full decision records are in [chapter 10](10-decisions.md);
- **the interface:** the processes, how they connect, and every call they make, with the wire contract and its `.proto` definitions ([chapter 5](05-wire-contract.md), [Appendix B](appendix-b-message-reference.md));
- **the data schema and definitions:** telemetry, catalog, commands, events, logs and every configuration file, each with its schema and illustrative code for both sides (chapters [5](05-wire-contract.md) to [9](09-clients.md)).

It replaces the interface draft, the CAN Bridge schema draft and the DAQ Source and Data Schema as the developers' reference, and stands alone: everything still needed from them is inlined here, and they're named only as history ([Appendix A](appendix-a-changes.md), §8.1.5, §8.2.1). Where it disagrees with them, this specification wins. Where it disagrees with the Orion and Launch App requirements ([Appendix C](appendix-c-requirements.md)), the requirement wins.

**Where it lives:** in the universe monorepo at `areas/apps/orion/docs/spec/`, as documentation only. Every link is relative to this folder, or starts at the repository root (`/areas/...`).

- **The `.proto` files** aren't in this folder. Every definition is quoted verbatim in [chapter 5](05-wire-contract.md) and listed field by field in [Appendix B](appendix-b-message-reference.md). The draft files are kept with the specification's sources. Under the repository's rule, contract files move into `areas/apis/orion` together with the code that implements them, and that module's copy then becomes the source of truth.
- **Changes** are reviewed before they are made here. Propose changes through the specification's maintainer rather than editing these files directly. Appendix B is generated from the draft `.proto` files.

## Conventions

1. **Requirement keywords.** MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are used as in [RFC 2119](https://www.rfc-editor.org/rfc/rfc2119) and [RFC 8174](https://www.rfc-editor.org/rfc/rfc8174), and only when written in capitals.
2. **Numbering.** Chapters are files named `NN-topic.md`, ordered so that a chapter uses only terms and rules from itself and earlier chapters. Sections are `NN.M`.
3. **Decisions.** A normative rule cites the decision it rests on in brackets, for example `[ADR-018]`. Every decision is listed in [chapter 10](10-decisions.md) with its status.
4. **Status labels.** Every decision is **Decided**, **Considering** (proposal, not agreed), **Deferred** (deliberately not in v1) or **Open** (on the agenda; `OQ-n` in [chapter 12](12-open-questions.md)). A rule that depends on an open question is marked *Provisional (OQ-n)*.
5. **Definitions.** Every term is defined in [chapter 2](02-terms.md) before it is used, and set in **bold** where it is defined.
6. **Schema and code in every chapter.** Each wire-contract section shows the verbatim `.proto` definitions it describes. Wherever a part is explained, an *Example (illustrative)* shows how it is built and how it is used, the same way the tracker issues do (issues will link to these sections). Non-normative material is labelled *Note* or *Example*. Examples and code sketches are illustrative: they show how the parts are meant to be built and used. Their exact names are not part of the contract unless they also appear in the `.proto` files or a rule.
7. **The wire schema.** The draft `.proto` files are the source of truth for message shapes, and [chapter 5](05-wire-contract.md) gives their meaning. They compiled with `buf build` and passed `buf lint` (STANDARD) on 29 November 2026, with the buf version pinned in `areas/apis/orion`. The 30 November changes were checked for undefined types and duplicate field numbers and names, but **not compiled with buf yet**. See "Where it lives" above.
8. **Requirements.** IDs such as `ORN-SAFE-01` and `LA-TEL-02` refer to the Orion and Launch App requirements draft, copied in [Appendix C](appendix-c-requirements.md). That draft is what this specification answers. `US-1` to `US-5` are the team lead's five user stories, which are examples taken from it ([§1.4](01-introduction.md#14-requirements-this-specification-answers)).
9. **Guiding rules.** Where this specification conflicts with the requirements draft, **the requirement wins**. Where earlier drafts disagreed about how operations work, v1 keeps what **Omnibus** does today, unless a decision or requirement says otherwise.

## Contents

| Chapter | Topic | Status |
| --- | --- | --- |
| [1](01-introduction.md) | Introduction: purpose, scope, conformance, requirements answered | Draft |
| [2](02-terms.md) | Terms: every definition, plus a glossary | Draft |
| [3](03-design-doc.md) | **Design doc:** every design decision on one page (§3.1), then Part A overall architecture, Part B components and the messages they pass, Part C how components communicate, Part D running Orion. Each section: what it does, requirements it meets, diagram, components, key and integration contracts, example, decisions | Draft |
| [4](04-walkthrough.md) | How it fits together: end-to-end walkthroughs with sample messages | Draft |
| [5](05-wire-contract.md) | Wire contract: conventions, every message and field, services, counters, queues, errors | Draft |
| [6](06-configuration.md) | Command line and configuration, per role, with the typed shape of every file | Draft |
| [7](07-source-runtime.md) | The shared source runtime, with sample code | Draft |
| [8](08-sources.md) | Sources: CAN, DAQ, RLCS, fake, replay | Draft |
| [9](09-clients.md) | Sinks and clients: Logger, Launch App backend, DAQms, Data Studio, with sample code | Draft |
| [10](10-decisions.md) | Decision records (ADR-001 onwards) | Draft |
| [11](11-requirements.md) | Requirements traceability, and review notes on the requirements draft | Draft |
| [12](12-open-questions.md) | Open questions, Considering items, Deferred items | Draft |
| [13](13-implementation-guide.md) | Where the code is: an index of every illustrative code example in the chapters above | Draft |
| [A](appendix-a-changes.md) | Appendix: what changed from the earlier drafts | Draft |
| [B](appendix-b-message-reference.md) | Appendix: message reference: every service call, message, field and enum value, generated from the draft `.proto` files | Draft |
| [C](appendix-c-requirements.md) | Appendix: the Orion and Launch App requirements (reference copy), and the answers to its open questions | Draft |

**Reading paths:**

- **The design doc only:** [chapter 3](03-design-doc.md) (start with §3.1, the list of decisions), with [chapter 10](10-decisions.md) for the reasons behind each decision.
- **New to Orion:** chapters 1 → 2 → 3 → 4.
- **Building a source:** chapters 2, 5, 6, 7, 8, 13, and Appendix B.
- **Building the server:** chapters 2, 3 and 5 (each section has the schema and the server-side code), and Appendix B.
- **Building an app or Logger:** chapters 2, 4, 5, 9, 13, and Appendix B.
- **Reviewing decisions:** chapters 3, 10, 11, 12, and Appendix C.

## Revision history

This section records every change made since the specification was first published, and the sections each change affects. Decisions are summarised in plain language; the full records are in [chapter 10](10-decisions.md), and the open questions in [chapter 12](12-open-questions.md).

| Date | What changed | Where |
| --- | --- | --- |
| 30 Nov 2026 | Initial publication, as a draft for review. | All files |
