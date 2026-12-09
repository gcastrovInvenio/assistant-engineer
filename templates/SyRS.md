# System Requirements Specification: {{project name}}

{{date}} · {{author}} · Version {{version}}

> What the whole system must do and how well, in technical language, derived from the stakeholder needs.

## 1. Purpose and scope

{{what the system is and where its boundaries are}}

## 2. System overview

```diagram
title: {{how the system fits together}}
direction: LR
{{user}}: {{User}} | {{what they do}}
{{system}}: {{System}} | {{what it does}}
{{user}} -> {{system}}: {{request}}
```

{{Short explanation for a non-technical reader: what each part does and why it matters.}}

## 3. System requirements

Each requirement is singular, measurable and traces to a stakeholder requirement.

### 3.1 Functions

- **SyR-01** (Must) The system shall {{one capability}}.
  - Trace: StR-01

### 3.2 Performance and capacity

- **SyR-02** (Must) The system shall {{measure}} within {{number and unit}} under {{load}}.
  - Trace: StR-01

### 3.3 Security

- **SyR-03** (Must) The system shall {{protection}}.
  - Trace: StR-01

### 3.4 Privacy and personal data

Write "No personal data" and stop here, or list: what is collected, why, retention, access, deletion.

- **SyR-04** (Must) The system shall {{control}}.
  - Trace: StR-01

### 3.5 Data

- **SyR-05** (Must) The system shall {{store, copy, migrate}}.
  - Trace: StR-01

### 3.6 Real-time and asynchronous behaviour

- **SyR-06** (Should) The system shall {{what happens at once and what happens later}}.
  - Trace: StR-01

### 3.7 Interfaces and integrations

- **SyR-07** (Must) The system shall expose {{kind of API or integration}} to {{consumer}}.
  - Trace: StR-01

## 4. Decisions

Each decision the user had to make, explained by its outcome and recorded with the reason.

| ID | Decision | Options by outcome | Chosen | Why |
| --- | --- | --- | --- | --- |
| D-01 | {{decision}} | {{options}} | {{choice}} | {{reason}} |

## 5. Constraints and assumptions

- {{constraint or assumption carried from earlier documents}}

## 6. Approval

| Phase checklist passed | Approved by the user | Date |
| --- | --- | --- |
| {{yes}} | {{name, in their own words}} | {{date}} |
