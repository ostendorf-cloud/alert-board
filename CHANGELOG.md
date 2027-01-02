# Changelog

## [v0.10.2](https://github.com/ostendorf-cloud/alert-board/compare/v0.10.1...v0.10.2) (2027-01-02)

### Bug Fixes

- count the recurrences of one alert in automatic tasks ([#79](https://github.com/ostendorf-cloud/alert-board/pull/79))
- accept an account cleanup that another worker finished ([#76](https://github.com/ostendorf-cloud/alert-board/pull/76))

## [v0.10.1](https://github.com/ostendorf-cloud/alert-board/compare/v0.10.0...v0.10.1) (2027-01-02)

### Bug Fixes

- ask before edits are lost and sort ended alerts by their end ([#74](https://github.com/ostendorf-cloud/alert-board/pull/74))

## [v0.10.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.9.0...v0.10.0) (2027-01-02)

### Features

- move Windkraft and GitHub to integrations page ([#71](https://github.com/ostendorf-cloud/alert-board/pull/71))

## [v0.9.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.8.0...v0.9.0) (2027-01-01)

### Features

- create windkraft tasks for fixable alerts automatically ([#68](https://github.com/ostendorf-cloud/alert-board/pull/68))
- group open alerts by cause and judgment ([#67](https://github.com/ostendorf-cloud/alert-board/pull/67))
- create windkraft tasks from alerts ([#65](https://github.com/ostendorf-cloud/alert-board/pull/65))

### Bug Fixes

- show the note on consumer dispute resolution in the imprint ([#70](https://github.com/ostendorf-cloud/alert-board/pull/70))
- disclose Telegram judgment reasons and bound the grouping query ([#69](https://github.com/ostendorf-cloud/alert-board/pull/69))

## [v0.8.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.7.0...v0.8.0) (2026-12-31)

### Features

- **web:** align page widths and separate account settings ([#64](https://github.com/ostendorf-cloud/alert-board/pull/64))
- receive Opsgenie alerts from TrueNAS and other senders ([#63](https://github.com/ostendorf-cloud/alert-board/pull/63))
- **web:** streamline sign-in and widen page layouts ([#60](https://github.com/ostendorf-cloud/alert-board/pull/60))

### Bug Fixes

- **web:** preserve board context and clarify notifications ([#61](https://github.com/ostendorf-cloud/alert-board/pull/61))
- **model:** require processing country in the organization model form ([#59](https://github.com/ostendorf-cloud/alert-board/pull/59))
- **deps:** update vue-router to v5.7.7 ([#57](https://github.com/ostendorf-cloud/alert-board/pull/57))
- **web:** wrap long source names on the board ([#53](https://github.com/ostendorf-cloud/alert-board/pull/53))
- **deps:** update @pinia/colada to v2.0.4 ([#52](https://github.com/ostendorf-cloud/alert-board/pull/52))
- **deps:** update minor and patch updates ([#44](https://github.com/ostendorf-cloud/alert-board/pull/44))

### Performance

- **docs:** shrink the static documentation image ([#58](https://github.com/ostendorf-cloud/alert-board/pull/58))

## [v0.7.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.6.0...v0.7.0) (2026-12-29)

### Breaking Changes

- move sign-in and account management to accounts-go ([#40](https://github.com/ostendorf-cloud/alert-board/pull/40))

### Features

- shared settings, provider sign-in and email-confirmed deletion ([#45](https://github.com/ostendorf-cloud/alert-board/pull/45))
- **provider:** add an OpenTofu provider for Alert Board ([#38](https://github.com/ostendorf-cloud/alert-board/pull/38))

## [v0.6.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.5.0...v0.6.0) (2026-12-29)

### Features

- **api:** let API tokens manage the setup ([#37](https://github.com/ostendorf-cloud/alert-board/pull/37))

### Bug Fixes

- **docs:** follow the language switch and lead /en-US/ addresses to their page ([#35](https://github.com/ostendorf-cloud/alert-board/pull/35))

## [v0.5.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.4.0...v0.5.0) (2026-12-28)

### Breaking Changes

- let organizations choose their alert sorting model ([#34](https://github.com/ostendorf-cloud/alert-board/pull/34))
- **privacy:** disclose possible model transfers outside the EU ([#32](https://github.com/ostendorf-cloud/alert-board/pull/32))

### Features

- show the build version beside legal links ([#28](https://github.com/ostendorf-cloud/alert-board/pull/28))

### Bug Fixes

- **docs:** limit site generation to checks that read the export ([#33](https://github.com/ostendorf-cloud/alert-board/pull/33))
- use Alert Board in public copy and simplify landing setup ([#31](https://github.com/ostendorf-cloud/alert-board/pull/31))

## [v0.4.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.3.0...v0.4.0) (2026-12-27)

### Features

- **landing:** show Docker and Podman Compose quick starts ([#25](https://github.com/ostendorf-cloud/alert-board/pull/25))

## [v0.3.0](https://github.com/ostendorf-cloud/alert-board/compare/v0.2.0...v0.3.0) (2026-12-27)

### Features

- name the database backups at Hetzner on the privacy page ([#23](https://github.com/ostendorf-cloud/alert-board/pull/23))
- share the ui site parts and colors and add own legal pages ([#22](https://github.com/ostendorf-cloud/alert-board/pull/22))

### Bug Fixes

- **docs:** draw the wordmark name as paths ([#21](https://github.com/ostendorf-cloud/alert-board/pull/21))
- write the German texts again so they read as German ([#20](https://github.com/ostendorf-cloud/alert-board/pull/20))
- **landing:** hydrate the page when an optional address is empty ([#19](https://github.com/ostendorf-cloud/alert-board/pull/19))
- stop the release and the signature check on unclear lookups ([#17](https://github.com/ostendorf-cloud/alert-board/pull/17))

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
