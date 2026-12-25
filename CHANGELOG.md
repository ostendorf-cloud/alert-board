# Changelog

## [v0.2.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.1.0...v0.2.0) (2026-12-25)

### Features

- call a monitor outside while the background jobs work ([#14](https://github.com/ostendorf-cloud/alert-board/pull/14))

### Bug Fixes

- **chart:** reject an empty allowedEmails list at install ([#16](https://github.com/ostendorf-cloud/alert-board/pull/16))

## v0.1.0 (2026-12-25)

### Features

- read the board through an MCP server ([#7](https://github.com/ostendorf-cloud/alert-board/pull/7))
- create GitHub issues from alerts ([#8](https://github.com/ostendorf-cloud/alert-board/pull/8))
- acknowledge an alert and silence it until a time ([#6](https://github.com/ostendorf-cloud/alert-board/pull/6))
- sort alerts with a model and send a daily summary ([#4](https://github.com/ostendorf-cloud/alert-board/pull/4))
- publish the images and the chart with a release ([#3](https://github.com/ostendorf-cloud/alert-board/pull/3))
- add the alert board with sources, Heartbeats and Telegram messages ([#1](https://github.com/ostendorf-cloud/alert-board/pull/1))

### Bug Fixes

- tell every alert once, and nothing of a source that is off ([#13](https://github.com/ostendorf-cloud/alert-board/pull/13))
- order episodes and messages without a clock and keep their facts ([#12](https://github.com/ostendorf-cloud/alert-board/pull/12))
- keep one slow or unclear part from holding up or silencing the rest ([#11](https://github.com/ostendorf-cloud/alert-board/pull/11))
- **auth:** refuse an identity without an issuer or subject ([#10](https://github.com/ostendorf-cloud/alert-board/pull/10))
- **db:** apply a migration with a lower version than the database ([#9](https://github.com/ostendorf-cloud/alert-board/pull/9))
