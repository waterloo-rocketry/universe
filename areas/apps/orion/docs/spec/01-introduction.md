# 1. Introduction

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

## 1.1 Purpose

Orion is Waterloo Rocketry's ground software. It replaces Omnibus. It carries **telemetry** from the rocket and the pad hardware to operators' screens and recordings, and carries operators' **commands** back to the hardware. Every part talks to the others through one explicit, versioned contract.

This specification is the reference developers build against. It is "final" in the sense that v1 is coherent and complete enough to implement from. It will still be updated.

## 1.2 Scope

**In scope:**

- the Orion processes (server, sources, Logger, replay);
- the wire contract between them and their clients;
- configuration and the command line;
- the shared source runtime;
- what the Launch App, DAQms and Data Studio need from Orion.

**Out of scope:**

- **App screens,** such as the Launch App's modules and layouts. The Launch App requirements cover them; this specification covers only what those apps get from Orion.
- **Hardware design:** firmware, RLCS hardware, the RocketCAN message definitions (owned by `rocketcan.yaml`) and LabJack wiring.
- **RLCS:** Orion doesn't connect to RLCS. There's no RLCS source, so RLCS state isn't shown or recorded by Orion, and ORN-RLCS-01 is Deferred (§12.3). RLCS v4 is out of scope too. Orion's only RLCS-related rules protect it: the RLCS-owned actuators are refused in operations, and Orion's traffic on the shared pad link is kept low priority [ADR-006, ADR-041].
- **Auto-sequencing,** including ground commands for QD301 and ignition. It's completely outside software's scope and ownership; Orion refuses commands for the RLCS-owned actuators in operations [ADR-006].

## 1.3 Conformance

- **An implementation conforms** if every process follows the MUST rules of chapters 5 to 9 that apply to its role.
- **A client conforms** if it calls `Hello` first and follows the rules for the calls it makes.
- **Exceptions:** a rule marked *Provisional (OQ-n)* may change when the open question is answered. Code built on it SHOULD keep the change easy to make.
- **Precedence:** where this specification conflicts with the Orion and Launch App requirements draft, **the requirement wins** and this specification is changed to match [ADR-034]. Numbers the requirements draft marks "proposed" are used as given until the owning subsystem agrees others [ADR-046].

## 1.4 Requirements this specification answers

**The requirements:** this specification answers the full **Orion and Launch App requirements draft** (a draft for stakeholder review, dated 25 November 2026): 48 Orion requirements (`ORN-*`) and 32 Launch App requirements (`LA-*`), grouped by stakeholder.

- **The copy:** the draft is copied in [Appendix C](appendix-c-requirements.md).
- **Where each row is met:** each section of the design doc ([chapter 3](03-design-doc.md)) starts with the requirements it meets.
- **The full trace:** [chapter 11](11-requirements.md) traces every row to the sections and decisions that meet it. That includes the Launch App screen requirements, for which Orion only supplies the data.

**The team lead's five user stories** are examples of what the requirements ask for. They summarise the most important needs, but the requirements draft is the full list. Each story stands for these requirements:

| ID | User story (example) | The requirements behind it | Met in |
| --- | --- | --- | --- |
| US-1 | As an operator, I need to send commands to the rocket during operations. | ORN-SAFE-01 to ORN-SAFE-06, ORN-SAFE-08, ORN-GNC-01, ORN-PAY-01, LA-TEL-01, LA-TEL-02, LA-TEL-05, LA-GNC-02 | Commands ([§3.7](03-design-doc.md#37-commands-and-arming)) |
| US-2 | As an avionics engineer, I need to send arbitrary CAN to my boards over a local link, and see raw CAN output, on the bench. | ORN-AV-01, ORN-AV-02, ORN-AV-03, ORN-AV-04, LA-AV-01, LA-AV-02, LA-AV-03 | Local mode in `test` ([§3.4](03-design-doc.md#34-local-mode)), raw CAN ([§3.7](03-design-doc.md#37-commands-and-arming), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)) |
| US-3 | As an operator, I need reliable logs after operations, even after a network failure. | ORN-DAQ-01, ORN-DAQ-05, ORN-DAQ-06, ORN-AV-02, ORN-PAY-02, ORN-LOG-01, ORN-SW-10 | Recording ([§3.6](03-design-doc.md#36-recording-events-and-replay)), delivery ([§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts)) |
| US-4 | As an operator, I need avionics data through EGSE *and* through LTT at the same time, and the LTT view must not depend on my link to EGSE. | ORN-TEL-01, ORN-TEL-02, ORN-TEL-04, LA-ALL-04, LA-ALL-09 | Placement ([§3.3](03-design-doc.md#33-processes-and-placement)), local mode ([§3.4](03-design-doc.md#34-local-mode)) |
| US-5 | Command output to the rocket must be consistent, testable and repeatable from any surface. | ORN-SAFE-01, ORN-SAFE-04, ORN-SAFE-05, ORN-SAFE-08, ORN-SW-08, ORN-SW-09 | One command path and executor ([§3.7](03-design-doc.md#37-commands-and-arming), [§7.8](07-source-runtime.md#78-command-executor)), shared code ([§3.13](03-design-doc.md#313-shared-code)) |

## 1.5 How to read a rule

*Example:*

> A source MUST send one `HealthReport` about once a second [ADR-015].

- **The rule:** "MUST send … once a second".
- **The citation:** `[ADR-015]` says why the rule exists.
- **Provisional rules:** if the rule depended on an open question, it would read *Provisional (OQ-1)*.
