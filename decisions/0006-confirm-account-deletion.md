---
status: accepted
date: 2026-12-29
---

# Confirm account deletion and protect other members

## Context

An owner can consent to losing an organization that other members still use. Membership can also change while a person reviews a deletion request.

## Options

- Let the last owner delete the organization with every member's access.
- Keep the organization without an owner. Members would have nobody to manage its settings.
- Require another active owner before the last owner leaves.

## Decision

This replaces the final paragraph under Decision in [0005](0005-shared-accounts-on-the-address-of-the-web-app.md). The rest of that record stands.

An organization goes with an account only if it has no other active member and the person confirmed its ID. A last owner with other active members must arrange for another owner first. In other organizations only the membership ends. An account with an accepted deletion no longer counts as active.

Deletion always needs fresh proof. When the installation sends mail, it also needs a verified address and confirmation through a link. This gives the person a chance to withdraw. Without a relay, fresh proof is enough.

## Consequences

The server checks ownership and the organization list under lock when it saves the request and when it accepts the link. Cleanup checks membership once more. A new member keeps the organization even if the operator has to assign an owner. Operators must finish updating every API pod before allowing deletions.
