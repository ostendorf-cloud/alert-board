---
status: accepted
date: 2026-12-24
---

# Create issues through a GitHub App

## Context

A person wants to turn an alert into a GitHub issue. The server needs a credential that writes to repositories, and alert text comes from other systems.

## Options

- A token that each organization enters: no App to register, but it is stored, it expires, and issues appear under its owner's name.
- One GitHub App that the operator registers: no stored secret per organization, short tokens for one repository, but the operator has to register it.

## Decision

Each installation has one GitHub App with `issues: write` and `metadata: read`. No personal token is accepted. A repository is added only after the person signed in at GitHub and has write access to it, because the App alone does not say who may use it. Only a signed-in person creates an issue, after they could edit the text. No API token and no judgment creates one, and the server never repeats a call whose answer was unclear.

## Consequences

- Without the App on the server nothing changes on the board.
- Write access is checked when a repository is added, not for each issue. A person who loses it can create issues from the board until the repository is removed there or the App is uninstalled.
- Everyone who can read the repository reads what was sent.
- After an unclear answer a person looks in the repository before trying again.
