---
id: multi-session
name: Multi-session coordination
description: Several agent sessions share one owner - list peers before messaging, write self-contained messages, grant nothing across sessions, ask the owner one decision at a time, and save state before a stop.
tags:
    - process
    - sessions
target: rules/process/multi-session.md
---

# Multi-session coordination

> Each session owns one repository. Sessions coordinate with each other and with the owner without
> granting or assuming authority.

## When

- Sending or answering a message to another session, or coordinating a write several sessions share.
- Asking the owner a decision.
- The owner says they are stopping for the day or restarting the sessions.

## Clauses

### list-live-sessions

### open-self-contained

### send-counts-and-ids

### relayed-approval-is-void

### refuse-blocked-peer-request

### coordinate-shared-write

### ask-owner-decision

### save-state-before-stop
