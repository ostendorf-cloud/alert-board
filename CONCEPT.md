# Concept of Alert Board

## Purpose

Alerts arrive in several places: Alertmanager, Uptime Kuma, Opsgenie and the scripts that report nothing when they stop. Alert Board collects them in one place that a person can read at a glance and that an AI model can read through an API.

## Users

People who run their own systems and want one overview of what is wrong. Anyone can host Alert Board. An allow list of e-mail addresses decides who signs in, and each account has an organization of its own. The first sign-in goes through an OpenID Connect provider.

## What it does

- Takes alerts from Alertmanager, Uptime Kuma and Opsgenie, which push them with a token of their own.
- Keeps one alert per problem of a source, with the history of each time it lasted.
- Watches services through Heartbeats: a service calls an address, and an alert opens when the calls stop.
- Sends a Telegram message when an alert opens and when it is resolved.
- When the owner confirms the recipient and turns on sorting, holds source alerts that the model says need no person now for a daily summary. Heartbeats and alerts without a timely judgment still send messages. The rules are in [decision 0008](decisions/0008-automatic-windkraft-tasks.md).
- Shows the open alerts on a board in English and German, and resolves an alert by hand.
- Lets a person acknowledge an open alert and silence an alert until a time, which holds back its messages. Both stay on the board, and only a person sets them.
- A signed-in person reviews an alert and creates a [GitHub issue](decisions/0003-create-issues-through-a-github-app.md) or a [Windkraft task](decisions/0007-call-only-public-addresses-that-a-person-enters.md), new or for the backlog. The alert keeps the number and any link. GitHub needs an App. The board encrypts a limited Windkraft token per project. API tokens cannot create tickets. An owner or admin can enable [automatic Windkraft tasks](decisions/0008-automatic-windkraft-tasks.md) for problems the built-in model considers fixable in code or configuration, and sets the lowest severity and the sources that create none.
- Lets a token read alerts, Heartbeats and the summary through the API, so that a model reads the same data as the person. A token of the scope `judge` also writes judgments.
- Lets a token of the scope `manage` set up sources, Heartbeats and channels, so that a tool can keep them as code. Such a token reads no alert, but it can send the messages to another chat.
- Has an OpenTofu provider that manages sources, Heartbeats and channels with such a token and keeps their secrets out of the state.
- Lets a token read the same through an MCP server, which only reads.
- Lets a person manage the account: name and picture, provider, password, passkeys and authenticator app, all from the shared library accounts-go. A personal key reads every organization of its person and writes nothing.
- Lets a person download their data and delete the account. Deletion requires fresh proof and, where mail is configured, a link sent to a verified address. Only confirmed organizations without other active members go with the account. A last owner with other members must arrange another owner first.

## What it does not do

- Mail only confirms addresses and account deletions. Alerts go to Telegram.
- It does not poll sources or write anything back to a source, so it needs no access into a private network. The reason is in [decision 0001](decisions/0001-sources-push-to-the-board.md).
- It has no routing trees, receivers or inhibition, because Alertmanager does that before it sends.
- It has no on-call plans and no escalation, so that it does not become a second Alertmanager.
- It does not evaluate metrics. That is the job of Prometheus.
- It runs no repairs. A judgment that says an alert could be resolved automatically is only shown.
- A model writes no message and no summary.
- It has no status page. The board is for the people who run the systems, not for their users.
- It has no open registration, because the allow list is how a host controls who gets in.
- It does not notify while it is down. Another monitor has to watch it, and Alert Board can call that monitor while its background jobs work.

## Basics

- A source pushes. Silence says nothing about health, so the board shows when each source last delivered and Heartbeats raise the alarm.
- One alert per source and source key. An episode is one time the problem lasted.
- `resolved` means the source said the problem is over or a person resolved it. `stale` means the source no longer reports it, which does not show that it is solved.
- Data belongs to an organization.
- The API is defined in `api/openapi.yaml` first. A person and a model read the same data.
