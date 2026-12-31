---
status: accepted
date: 2026-12-31
---

# Call only public addresses that a person enters

## Context

An organization member chooses the windkraft server. The board may have access to internal services that the member cannot reach.

## Options

- Check the host name before the call. DNS can give a different answer when the client connects.
- Check the IP address of each connection.
- Ask the operator to maintain a list of allowed servers.

## Decision

Check the resolved address of each socket before connecting. Allow only public addresses over HTTPS. Use no proxy and follow no redirect.

## Consequences

Members cannot connect a private server, a VPN address in `100.64.0.0/10` or a server reachable only through a proxy or NAT64. The operator sets the model provider address, so this decision leaves it unchanged.
