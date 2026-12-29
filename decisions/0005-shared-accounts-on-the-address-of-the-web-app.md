---
status: accepted
date: 2026-12-29
---

# Take accounts from accounts-go and serve them on the address of the web app

## Context

The board had a sign-in of its own, with one provider and nothing else. People need a second way to sign in, a profile, an export and a deletion. The web app and the API had two addresses, so the session cookie crossed an origin.

## Options

- Extend the own sign-in. Each security fix then has to be written again here.
- Take the library accounts-go and keep two addresses. The cookies and the CSRF check then depend on both addresses being on one site.
- Take the library and serve `/v1/` on the address of the web app too.

## Decision

The board uses accounts-go with its tables in the schema `accounts_go`. A person keeps the ID of the table `users`, which stays the anchor of the memberships. The browser reaches the API only on the address of the web app. The address of the API stays for sources, tokens and MCP.

The provider part is code of the board. It refuses an address that the provider does not report as verified, and it allows a provider on plain HTTP for a local start.

The move of existing users is a separate step, `alert-board migrate --activate-accounts`, which refuses to run while a server is connected. A server never starts on accounts that were not moved.

A deletion takes every organization without another owner with it. The person has to name exactly these organizations, and the server checks them again when it deletes.

## Consequences

Whoever runs the web app behind an own proxy has to forward `/v1/`. An upgrade from a version before 0.7.0 has a short downtime, and everybody signs in again. After the first sign-in on the new version, a problem is fixed forward and not by going back.

A deletion can remove whole organizations. So a session alone never starts one, and the person proves who they are again.
