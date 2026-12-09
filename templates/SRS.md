# Software Requirements Specification: {{project name}}

{{date}} · {{author}} · Version {{version}}

> What the software must do, precisely enough to build it and to test it.

## 1. Purpose and scope

{{what the software is and what it is not}}

## 2. Glossary

| Term | Meaning |
| --- | --- |
| {{term}} | {{meaning used everywhere in these documents}} |

## 3. Software requirements

One capability per requirement. Each traces to a system requirement and has acceptance criteria that an automated test or an observable result can check.

### 3.1 {{Feature name}}

- **SwR-01** (Must) The software shall {{one capability}}.
  - Trace: SyR-01
  - Acceptance:
    - Given {{situation}}, when {{action}}, then {{observable result}}.
    - Given {{error situation}}, when {{action}}, then {{observable safe result}}.

### 3.2 Security and privacy

- **SwR-02** (Must) The software shall {{control}}.
  - Trace: SyR-03
  - Acceptance:
    - Given {{situation}}, when {{action}}, then {{observable result}}.

## 4. Data and interfaces

{{Data structures, screens or endpoints, error behaviour: enough to build from.}}

## 5. Test plan

Every software requirement has at least one test. The product is finished only when all of them pass.

| Test | Covers | Kind |
| --- | --- | --- |
| T-01 | SwR-01 | {{automated / observed}} |

## 6. Context for the building agent

{{Decisions, assumptions, priorities and anything the building agent must know that is not in the requirements.}}

## 7. Approval

| Phase checklist passed | Approved by the user | Date |
| --- | --- | --- |
| {{yes}} | {{name, in their own words}} | {{date}} |
