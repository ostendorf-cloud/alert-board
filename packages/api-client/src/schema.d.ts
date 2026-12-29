// Generated from api/openapi.yaml by `task generate:web-client`. Do not edit.

export interface paths {
    "/v1/auth/login": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Start the sign-in
         * @description Redirects the browser to the OpenID provider.
         */
        get: operations["startSignIn"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/callback": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Finish the sign-in
         * @description The redirect address of the OpenID provider. It sets the session cookie and redirects to the web app.
         */
        get: operations["finishSignIn"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/logout": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Sign out
         * @description Ends the session of the cookie.
         */
        post: operations["signOut"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The signed-in person
         * @description The person of the session with their organizations.
         */
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the organizations
         * @description The organizations the signed-in person belongs to.
         */
        get: operations["listOrganizations"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/model-settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * Show the organization model
         * @description Members see the selected recipient and consent. Keys are never returned.
         */
        get: operations["getModelSettings"];
        /**
         * Save an organization model
         * @description Only the owner can save. Saving ends consent and sends no model request.
         *     For example, to keep a key at the same endpoint, send
         *     `{"protocol":"openai","endpoint":"https://model.example.org/v1","name":"example","country":"DE","retain":true}`.
         */
        put: operations["saveOwnModel"];
        post?: never;
        /**
         * Remove the model and key
         * @description Only the owner can remove the model. Sorting stays off until a new activation.
         */
        delete: operations["removeOwnModel"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/model-settings/activation": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Change consent for alert sorting
         * @description Only the owner can enable the displayed selection or disable sorting. A changed selection returns conflict.
         */
        put: operations["activateModel"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/model-settings/test": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Check schema support
         * @description Only the owner can request one potentially billable synthetic test. No alert is sent and no setting changes. Each server process allows 10 tests per minute per organization across drafts and saved models.
         */
        post: operations["testModel"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List alerts
         * @description The alerts of the organization, newest first. Ask with `state=open` for what is wrong now.
         *     Follow `next_cursor` until it is absent to read everything.
         */
        get: operations["listAlerts"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts/{alert_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        /**
         * One alert with its history
         * @description The alert and its episodes, the newest first, at most 100.
         */
        get: operations["getAlert"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts/{alert_id}/resolve": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Resolve an alert by hand
         * @description Ends an open alert as resolved by a person, for example one of a monitor that was deleted in
         *     Uptime Kuma. The source is not told. A new report of the problem opens the alert again.
         */
        post: operations["resolveAlert"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts/{alert_id}/acknowledgment": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Acknowledge an open alert
         * @description Marks the current episode of an open alert as seen by a person. A second call keeps the
         *     first time. When the alert opens again, the new episode is not acknowledged. It changes no
         *     message, no `state` and no `revision`, and the source is not told. It needs a session.
         */
        post: operations["acknowledgeAlert"];
        /**
         * Remove the acknowledgment of an open alert
         * @description Takes the mark from the current episode. It needs a session.
         */
        delete: operations["removeAcknowledgment"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts/{alert_id}/silence": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Silence an alert until a time
         * @description No message about the alert is sent until `until`, which is in the future and at most 30 days
         *     ahead. It covers new episodes, and it works in every state. A second call replaces the
         *     time. It changes no `state` and no `revision`, and the source is not told. It needs a
         *     session.
         */
        post: operations["silenceAlert"];
        /**
         * End the silence of an alert
         * @description Ends the silence early. When the alert is open and the "new alert" message of this episode
         *     was held back by the silence, it is sent then, unless the source sends no messages. It
         *     needs a session.
         */
        delete: operations["endSilence"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts/{alert_id}/judgments": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Write a judgment about an alert
         * @description What an external model says about an alert. It needs a token of the scope `judge`. `revision`
         *     is the one of the alert that was judged. A second judgment of the same token about the same
         *     episode replaces the first. With `needs_person: true` a message about the open alert that
         *     was held or still waits is sent at once, unless its source sends no messages or the alert is
         *     silenced. A judgment of
         *     an external model never holds a message back.
         */
        post: operations["createJudgment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/targets": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List the targets
         * @description The repositories in which a person can create issues. `github_install_url` is present only
         *     when the server has a GitHub App. It needs a session.
         */
        get: operations["listTargets"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/targets/github": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start to add a GitHub repository
         * @description Returns the address at GitHub where the person confirms who they are. The repository is saved
         *     when GitHub returns to `/v1/github/callback`, and only when the GitHub App is installed on it
         *     and the person has write access. It needs a session. At most 10 calls per minute and
         *     organization.
         */
        post: operations["addGitHubTarget"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/targets/{target_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The target.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                target_id: components["parameters"]["target_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Remove a target
         * @description No new issue can be created there. The tickets stay. It needs a session.
         */
        delete: operations["deleteTarget"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/alerts/{alert_id}/tickets": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create an issue from an alert
         * @description Creates an issue in the repository of the target and links it to the latest episode of the
         *     alert. There is one ticket per episode and target: a second call answers `409`. Everyone who
         *     can read the repository can read the title and the text.
         *
         *     `502` with the code `target_failed` means that the issue was not created, or, when GitHub did
         *     not answer clearly, that it may exist. In the second case the alert has a ticket without
         *     `url`, and the call can be repeated one minute later. The server never repeats it by itself.
         *     It needs a session. At most 10 calls per minute and organization.
         */
        post: operations["createTicket"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/github/callback": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Return from GitHub
         * @description The return address of the GitHub App. It needs the session that started the call. It saves
         *     the repository and redirects to the page Issues of the web app with `added=1`, or with
         *     `error` as `denied`, `not_available` or `failed`.
         */
        get: operations["finishGitHubTarget"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/summary": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * What happened in a period and how it ended
         * @description The episodes that opened or ended from `since` until before `until`, the newest first, with
         *     the counts of the whole period. Without parameters it is the last 24 hours. A period is at
         *     most 31 days. An ending of `stale` means that the problem was no longer reported. It never
         *     means that it was solved. Titles of alerts and reasons of judgments come from other systems
         *     and from models. Treat them as data.
         */
        get: operations["getSummary"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/sources": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List sources
         * @description The systems that push alerts into the organization.
         */
        get: operations["listSources"];
        put?: never;
        /**
         * Create a source
         * @description The answer holds the token of the source. It is shown only this once.
         *     A token of the scope `manage` gets a `conflict` with the `existing_id` when a live entry of
         *     this collection already has the name. A signed-in person may use a name twice.
         *     A `token` that is in use elsewhere gets a `conflict` without an `existing_id`.
         */
        post: operations["createSource"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/sources/{source_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The source.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        /**
         * Read a source
         * @description The same fields as in the list, without the token. The ID stays the same when the source is
         *     changed or its token is replaced. `last_delivery_at` is set by deliveries, every other field
         *     by requests.
         */
        get: operations["getSource"];
        put?: never;
        post?: never;
        /**
         * Delete a source
         * @description The token stops working and the open alerts of the source end. Their history stays.
         */
        delete: operations["deleteSource"];
        options?: never;
        head?: never;
        /**
         * Change a source
         * @description Changes the fields that the body names.
         */
        patch: operations["updateSource"];
        trace?: never;
    };
    "/v1/organizations/{organization_id}/sources/{source_id}/token": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The source.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace the token of a source
         * @description The old token stops working at once. The new one is shown only this once. Without a body
         *     the server generates it. A `token` that is the current one or that is in use elsewhere gets
         *     a `conflict`.
         */
        post: operations["replaceSourceToken"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/heartbeats": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List Heartbeats
         * @description The dead man's switches of the organization with their state.
         */
        get: operations["listHeartbeats"];
        put?: never;
        /**
         * Create a Heartbeat
         * @description The answer holds the ping address. It is shown only this once.
         *     A token of the scope `manage` gets a `conflict` with the `existing_id` when a live entry of
         *     this collection already has the name. A signed-in person may use a name twice.
         *     A `token` that is in use elsewhere gets a `conflict` without an `existing_id`.
         */
        post: operations["createHeartbeat"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/heartbeats/{heartbeat_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The Heartbeat.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        /**
         * Read a Heartbeat
         * @description The same fields as in the list, without the ping address. The ID stays the same when the
         *     Heartbeat is changed or its address is replaced. `state`, `last_ping_at` and `deadline_at`
         *     also change with pings and time.
         */
        get: operations["getHeartbeat"];
        put?: never;
        post?: never;
        /**
         * Delete a Heartbeat
         * @description The ping address stops working and an open alert ends. The history stays.
         */
        delete: operations["deleteHeartbeat"];
        options?: never;
        head?: never;
        /**
         * Change or pause a Heartbeat
         * @description A paused Heartbeat raises no alert and its open alert ends. After the pause it is `waiting`
         *     for its next ping.
         */
        patch: operations["updateHeartbeat"];
        trace?: never;
    };
    "/v1/organizations/{organization_id}/heartbeats/{heartbeat_id}/token": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The Heartbeat.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace the ping address
         * @description The old address stops working at once. The new one is shown only this once. Without a body
         *     the server generates it. A `token` that is the current one or that is in use elsewhere gets
         *     a `conflict`.
         */
        post: operations["replaceHeartbeatToken"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/channels": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List channels
         * @description Where messages of the organization go.
         */
        get: operations["listChannels"];
        put?: never;
        /**
         * Create a Telegram channel
         * @description The bot token is stored encrypted and never returned.
         *     A token of the scope `manage` gets a `conflict` with the `existing_id` when a live entry of
         *     this collection already has the name. A signed-in person may use a name twice.
         */
        post: operations["createChannel"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/channels/{channel_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The channel.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        /**
         * Read a channel
         * @description The same fields as in the list, without the bot token. The ID stays the same when the channel
         *     is changed. `last_error` and `last_error_at` come from sent messages.
         */
        get: operations["getChannel"];
        put?: never;
        post?: never;
        /**
         * Delete a channel
         * @description No further message goes to it. The stored bot token is erased.
         */
        delete: operations["deleteChannel"];
        options?: never;
        head?: never;
        /**
         * Change a channel
         * @description Changes the fields that the body names. Without `bot_token` the stored token stays.
         */
        patch: operations["updateChannel"];
        trace?: never;
    };
    "/v1/organizations/{organization_id}/channels/{channel_id}/test": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The channel.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Send a test message
         * @description Sends one message at once, without retries.
         */
        post: operations["testChannel"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/tokens": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List API tokens
         * @description The tokens of the organization with their scope, without their values. Revoked tokens stay in the list.
         */
        get: operations["listTokens"];
        put?: never;
        /**
         * Create an API token
         * @description The answer holds the token. It is shown only this once. The scope is `read` unless the body
         *     names another one, and it cannot be changed later. A token with the scope `manage` can send
         *     the messages of the organization to another chat. Only a signed-in person creates a token.
         */
        post: operations["createToken"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/tokens/{token_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The API token.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                token_id: components["parameters"]["token_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke an API token
         * @description The token stops working at once.
         */
        delete: operations["revokeToken"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/events": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * Live updates
         * @description Server-sent events. The event `alerts` says that alerts changed, the event `heartbeats` that
         *     Heartbeats or sources changed. No event carries content: read the lists again. There is no
         *     replay, so read them again after a reconnect.
         */
        get: operations["streamEvents"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/intake/alertmanager": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Deliver from Alertmanager
         * @description The webhook of Alertmanager, payload version 4. The token of the source is the bearer token.
         *     The batch is stored as a whole or not at all. Only named fields are stored.
         */
        post: operations["receiveAlertmanager"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/intake/uptime-kuma": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Deliver from Uptime Kuma
         * @description The webhook notification of Uptime Kuma as JSON. The token of the source is the bearer token.
         *     Down opens the alert of the monitor, up resolves it, pending and maintenance change nothing.
         *     A message without a monitor, such as the test message, becomes an alert of severity `info`.
         */
        post: operations["receiveUptimeKuma"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/pings/{token}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The secret of the Heartbeat.
                 * @example abp_replace-me
                 */
                token: string;
            };
            cookie?: never;
        };
        /**
         * Ping a Heartbeat
         * @description Says that the service is alive. The body is ignored.
         */
        get: operations["pingByGet"];
        put?: never;
        /**
         * Ping a Heartbeat
         * @description Says that the service is alive. The body is ignored, so a webhook can ping.
         */
        post: operations["pingByPost"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /** @description Retain the saved key only for an unchanged protocol and endpoint. Otherwise provide a replacement. DELETE clears both model and key. */
        OwnModelInput: {
            /**
             * @example openai
             * @enum {string}
             */
            protocol: "openai" | "claude";
            /** @example https://model.example.org/v1 */
            endpoint: string;
            name: string;
            /** @example DE */
            country: string;
            /** @example true */
            retain: boolean;
            key?: string;
        };
        /**
         * @example {
         *       "enabled": false
         *     }
         */
        ModelActivation: {
            enabled: boolean;
            selection?: string;
        };
        /**
         * @description Provide either the displayed selection or an unsaved draft.
         * @example {
         *       "selection": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
         *     }
         */
        ModelTest: {
            selection?: string;
            draft?: components["schemas"]["OwnModelInput"];
        };
        /**
         * @example {
         *       "result": "supported"
         *     }
         */
        ModelDiagnostic: {
            /** @enum {string} */
            result: "supported" | "key_refused" | "model_unknown" | "unreachable" | "feature_unsupported" | "truncated" | "provider_limit" | "budget_denied" | "unclear";
        };
        /**
         * @example {
         *       "edit": true,
         *       "allow_own": true,
         *       "shared_eligible": false,
         *       "own_saved": false,
         *       "enabled": false,
         *       "source": "none",
         *       "has_key": false,
         *       "budget_limited": false
         *     }
         */
        ModelSettings: {
            edit: boolean;
            allow_own: boolean;
            shared_eligible: boolean;
            shared_name?: string;
            shared_recipient?: string;
            shared_country?: string;
            own_saved: boolean;
            enabled: boolean;
            /** @enum {string} */
            source: "none" | "operator" | "own";
            protocol?: string;
            name?: string;
            recipient?: string;
            country?: string;
            /** @description Only the owner sees their own endpoint. */
            endpoint?: string;
            /** @description Whether an organization key is stored. */
            has_key: boolean;
            budget_limited: boolean;
            selection?: string;
        };
        /** @description An error as in RFC 9457. */
        Problem: {
            /** @example Pod is crash looping. */
            title: string;
            /** @example 404 */
            status: number;
            /**
             * @description The stable name of the error.
             * @example not_found
             * @enum {string}
             */
            code: "invalid_request" | "unauthenticated" | "forbidden" | "not_found" | "method_not_allowed" | "conflict" | "too_large" | "rate_limited" | "channel_failed" | "target_failed" | "unavailable" | "internal";
            /** @example The interval is at least 30 seconds. */
            detail?: string;
            /**
             * Format: uuid
             * @description The entry that already has the name. It is set with the code `conflict` only, when a
             *     token of the scope `manage` creates a source, a Heartbeat or a channel. An equal name
             *     does not prove that it is the same entry, so read it before you use the ID.
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            existing_id?: string;
            /**
             * @description Why the call of `createTicket` got no issue. It is set with the code `target_failed` only.
             *     With `unclear` the issue may exist, with every other value there is none.
             * @example issues_off
             * @enum {string}
             */
            reason?: "unclear" | "issues_off" | "not_permitted" | "repository_unavailable" | "refused" | "limited" | "unreachable";
        };
        Me: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example user@example.com */
            email?: string;
            /** @example Production cluster */
            name?: string;
            organizations: components["schemas"]["Organization"][];
        };
        Organization: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
            /**
             * @example owner
             * @enum {string}
             */
            role: "owner" | "admin" | "member";
        };
        OrganizationList: {
            items: components["schemas"]["Organization"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
        /**
         * @description How bad the source says it is. `critical` needs a person soon, `warning` should be looked at,
         *     `info` is for information, `unknown` means the source gave no severity that Alert Board knows.
         * @example warning
         * @enum {string}
         */
        Severity: "critical" | "warning" | "info" | "unknown";
        /**
         * @description `open` means the source reports the problem now. `resolved` means the source said it is over
         *     or a person resolved it. `stale` means the source no longer reports it, which does not show
         *     that it is solved.
         * @example open
         * @enum {string}
         */
        AlertState: "open" | "resolved" | "stale";
        /**
         * @description How an episode ended. `resolved` by the source, `manual` by a person, `stale` because it was
         *     no longer reported, `removed` because its source or Heartbeat was deleted or paused.
         * @example resolved
         * @enum {string}
         */
        Ending: "resolved" | "manual" | "stale" | "removed";
        /** @description Who reports the alert. */
        AlertSource: {
            /**
             * @example alertmanager
             * @enum {string}
             */
            kind: "alertmanager" | "uptime_kuma" | "heartbeat";
            /**
             * Format: uuid
             * @description The source or the Heartbeat.
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
        };
        Alert: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            source: components["schemas"]["AlertSource"];
            /**
             * @description A short line from the source.
             * @example Pod is crash looping.
             */
            title: string;
            /**
             * @description More text from the source. May be empty.
             * @example Pod shop/api-7d4 restarted 5 times in 10 minutes.
             */
            description: string;
            severity: components["schemas"]["Severity"];
            state: components["schemas"]["AlertState"];
            /**
             * @description Names and values that the source attached, for example `instance` or `namespace`.
             * @example {
             *       "namespace": "shop",
             *       "pod": "api-7d4"
             *     }
             */
            labels: {
                [key: string]: string;
            };
            /**
             * @description A page of the source about the problem.
             * @example https://prometheus.example.com/graph
             */
            link?: string;
            /**
             * Format: date-time
             * @description Since when the current or last episode runs.
             * @example 2026-01-01T10:00:00Z
             */
            started_at: string;
            /**
             * Format: date-time
             * @description When the last episode ended. Absent while open.
             * @example 2026-01-01T10:00:00Z
             */
            ended_at?: string;
            /**
             * Format: date-time
             * @description When the source last reported the alert.
             * @example 2026-01-01T10:00:00Z
             */
            last_seen_at: string;
            /**
             * Format: int64
             * @description Goes up with every change of state or content, so a reader can tell which state it saw.
             * @example 2
             */
            revision: number;
            /**
             * Format: date-time
             * @description When a person acknowledged the current or last episode. Absent when nobody did.
             * @example 2026-01-01T10:05:00Z
             */
            acknowledged_at?: string;
            /**
             * Format: date-time
             * @description Until when a person silenced the alert. Absent when it is not silenced.
             * @example 2026-01-01T12:00:00Z
             */
            silenced_until?: string;
            /** @description The judgments of the latest episode, one for each judge, the newest first. Empty when nobody judged. */
            judgments: components["schemas"]["Judgment"][];
        };
        AlertSilence: {
            /**
             * Format: date-time
             * @description In the future and at most 30 days ahead.
             * @example 2026-01-01T12:00:00Z
             */
            until: string;
        };
        /** @description Who judged. */
        Judge: {
            /**
             * @description The model of the installation, or an external one with an API token.
             * @example builtin
             * @enum {string}
             */
            kind: "builtin" | "api_token";
            /**
             * @description The model or the name of the token.
             * @example claude-haiku-5-5
             */
            name: string;
        };
        Judgment: {
            judge: components["schemas"]["Judge"];
            /**
             * Format: int64
             * @description The revision of the alert that was judged.
             * @example 1
             */
            revision: number;
            /**
             * @description The alert says something about a real or possible problem.
             * @example true
             */
            relevant: boolean;
            /**
             * @description A person has to look at it now.
             * @example true
             */
            needs_person: boolean;
            /**
             * @description An automatic action could likely solve it. Nothing is run.
             * @example false
             */
            auto_resolvable: boolean;
            /**
             * @description It opens and ends again and again.
             * @example false
             */
            flapping: boolean;
            /**
             * @description Why.
             * @example The disk of the database is almost full.
             */
            reason: string;
            /** @description Other alerts that likely have the same cause. */
            related_alert_ids: string[];
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            judged_at: string;
        };
        JudgmentCreate: {
            /**
             * Format: int64
             * @description The current revision of the alert.
             * @example 1
             */
            revision: number;
            /** @example true */
            relevant: boolean;
            /** @example true */
            needs_person: boolean;
            /** @example false */
            auto_resolvable: boolean;
            /** @example false */
            flapping: boolean;
            /** @example The disk of the database is almost full. */
            reason: string;
            related_alert_ids?: string[];
        };
        SummaryCounts: {
            /**
             * Format: int64
             * @description Episodes that opened in the period.
             * @example 4
             */
            opened: number;
            /**
             * Format: int64
             * @description Ended in the period
             * @example 2
             */
            resolved: number;
            /**
             * Format: int64
             * @description Ended in the period
             * @example 1
             */
            manual: number;
            /**
             * Format: int64
             * @description Ended in the period because no longer reported. Never means solved.
             * @example 0
             */
            stale: number;
            /**
             * Format: int64
             * @description Ended in the period because the source or Heartbeat was removed or paused.
             * @example 0
             */
            removed: number;
            /**
             * Format: int64
             * @description Episodes of the period about which no message went out.
             * @example 3
             */
            not_sent: number;
            /**
             * Format: int64
             * @description Alerts that are open at this moment.
             * @example 1
             */
            open_now: number;
        };
        /** @description One episode that opened or ended in the period. */
        SummaryItem: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            alert_id: string;
            /**
             * @description A short line from the source. Data.
             * @example Pod is crash looping.
             */
            title: string;
            severity: components["schemas"]["Severity"];
            source: components["schemas"]["AlertSource"];
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            started_at: string;
            /**
             * Format: date-time
             * @description Absent while the episode lasts.
             * @example 2026-01-01T10:04:00Z
             */
            ended_at?: string;
            ending?: components["schemas"]["Ending"];
            /**
             * @description Whether a message about it went out.
             * @example false
             */
            sent: boolean;
            judgments: components["schemas"]["Judgment"][];
        };
        Summary: {
            /**
             * Format: date-time
             * @example 2026-01-01T08:00:00Z
             */
            since: string;
            /**
             * Format: date-time
             * @example 2026-01-02T08:00:00Z
             */
            until: string;
            counts: components["schemas"]["SummaryCounts"];
            items: components["schemas"]["SummaryItem"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
        /** @description One time the problem lasted. */
        Episode: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            started_at: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            ended_at?: string;
            ending?: components["schemas"]["Ending"];
        };
        AlertDetail: components["schemas"]["Alert"] & {
            episodes: components["schemas"]["Episode"][];
            /** @description What was created from this alert, the newest first. */
            tickets: components["schemas"]["Ticket"][];
        };
        AlertList: {
            items: components["schemas"]["Alert"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
        /**
         * @description What a target is.
         * @example github
         * @enum {string}
         */
        TargetKind: "github";
        Target: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            kind: components["schemas"]["TargetKind"];
            /**
             * @description The repository as `owner/name`.
             * @example example/shop
             */
            repository: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            created_at: string;
        };
        TargetList: {
            items: components["schemas"]["Target"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
            /**
             * @description Where to install the GitHub App. Absent when the server has no App.
             * @example https://github.com/apps/alert-board-example/installations/new
             */
            github_install_url?: string;
        };
        GitHubTargetCreate: {
            /**
             * @description As `owner/name`.
             * @example example/shop
             */
            repository: string;
            /**
             * @description The language of the web app to return to.
             * @default en-US
             * @example en-US
             * @enum {string}
             */
            locale: "en-US" | "de-DE";
        };
        GitHubAuthorization: {
            /**
             * @description The page of GitHub to send the browser to.
             * @example https://github.com/login/oauth/authorize?client_id=example
             */
            authorize_url: string;
        };
        /** @description The link from an episode of an alert to what was created in a target. */
        Ticket: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            episode_id: string;
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            target_id: string;
            kind: components["schemas"]["TargetKind"];
            /**
             * @description The repository when the ticket was created.
             * @example example/shop
             */
            repository: string;
            /**
             * Format: int64
             * @description The number of the issue. Absent while GitHub has not confirmed it.
             * @example 12
             */
            number?: number;
            /**
             * @description The page of the issue. Absent while GitHub has not confirmed it.
             * @example https://github.com/example/shop/issues/12
             */
            url?: string;
            /**
             * Format: date-time
             * @description When the issue was last asked for.
             * @example 2026-01-01T10:00:00Z
             */
            created_at: string;
        };
        TicketCreate: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            target_id: string;
            /** @example Pod is crash looping */
            title: string;
            /**
             * @description Markdown.
             * @example The pod shop/api restarted 5 times.
             */
            body: string;
        };
        /**
         * @description Which program delivers.
         * @example alertmanager
         * @enum {string}
         */
        SourceKind: "alertmanager" | "uptime_kuma";
        Source: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            kind: components["schemas"]["SourceKind"];
            /** @example Production cluster */
            name: string;
            /**
             * @description Whether alerts of this source send messages.
             * @example false
             */
            notify: boolean;
            /** @description An alert that is not repeated for this long ends as stale. Monitors of Uptime Kuma never go stale. */
            stale_after_hours: number;
            /**
             * @description Where the source delivers.
             * @example https://api.example.com/v1/intake/alertmanager
             */
            intake_url: string;
            /**
             * Format: date-time
             * @description Absent while the source never delivered.
             * @example 2026-01-01T10:00:00Z
             */
            last_delivery_at?: string;
            /**
             * @description Whether a token is stored. Its value is never returned here.
             * @example true
             */
            secret_set: boolean;
            /**
             * Format: date-time
             * @description When the token was last replaced. Absent when no replacement is known.
             * @example 2026-01-01T10:00:00Z
             */
            secret_renewed_at?: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            created_at: string;
        };
        SourceSecret: {
            source: components["schemas"]["Source"];
            /**
             * @description The bearer token of the source. Shown only this once.
             * @example abs_example-only-not-a-real-token
             */
            token: string;
        };
        SourceCreate: {
            kind: components["schemas"]["SourceKind"];
            /** @example Production cluster */
            name: string;
            /**
             * @default false
             * @example false
             */
            notify: boolean;
            /**
             * @default 24
             * @example 24
             */
            stale_after_hours: number;
            /**
             * @description The token of the source. Generate it with a secure random generator.
             *     After the prefix it needs 43 to 128 characters of base64url with at least 16 different
             *     ones. The server generates one when the field is absent.
             * @example abs_example-only-not-a-real-token-0123456789abcdefghij
             */
            token?: string;
        };
        SourceTokenReplace: {
            /**
             * @description The new token of the source. Generate it with a secure random generator.
             *     After the prefix it needs 43 to 128 characters of base64url with at least 16 different
             *     ones. The server generates one when the field is absent.
             * @example abs_example-only-not-a-real-token-0123456789abcdefghij
             */
            token?: string;
        };
        SourceUpdate: {
            /** @example Production cluster */
            name?: string;
            /** @example false */
            notify?: boolean;
            /** @example 24 */
            stale_after_hours?: number;
        };
        SourceList: {
            items: components["schemas"]["Source"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
        /**
         * @description `waiting` for the first ping, `up` while pings arrive in time, `down` when a ping is missing,
         *     `paused` when a person switched it off.
         * @example up
         * @enum {string}
         */
        HeartbeatState: "waiting" | "up" | "down" | "paused";
        Heartbeat: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
            /**
             * @description How often the service pings.
             * @example 300
             */
            interval_seconds: number;
            /**
             * @description How late a ping may be.
             * @example 60
             */
            grace_seconds: number;
            state: components["schemas"]["HeartbeatState"];
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            last_ping_at?: string;
            /**
             * Format: date-time
             * @description The next ping is missed after this time.
             * @example 2026-01-01T10:00:00Z
             */
            deadline_at?: string;
            /**
             * @description Whether a ping address is stored. Its value is never returned here.
             * @example true
             */
            secret_set: boolean;
            /**
             * Format: date-time
             * @description When the ping address was last replaced. Absent when no replacement is known.
             * @example 2026-01-01T10:00:00Z
             */
            secret_renewed_at?: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            created_at: string;
        };
        HeartbeatSecret: {
            heartbeat: components["schemas"]["Heartbeat"];
            /**
             * @description The address to call. It holds a secret and is shown only this once.
             * @example https://api.example.com/v1/pings/abp_example-only
             */
            ping_url: string;
        };
        HeartbeatCreate: {
            /** @example Production cluster */
            name: string;
            /** @example 300 */
            interval_seconds: number;
            /** @example 60 */
            grace_seconds: number;
            /**
             * @description The secret at the end of the ping address. Generate it with a secure random generator.
             *     After the prefix it needs 43 to 128 characters of base64url with at least 16 different
             *     ones. The server generates one when the field is absent.
             * @example abp_example-only-not-a-real-token-0123456789abcdefghij
             */
            token?: string;
        };
        HeartbeatTokenReplace: {
            /**
             * @description The new secret at the end of the ping address. Generate it with a secure random generator.
             *     After the prefix it needs 43 to 128 characters of base64url with at least 16 different
             *     ones. The server generates one when the field is absent.
             * @example abp_example-only-not-a-real-token-0123456789abcdefghij
             */
            token?: string;
        };
        HeartbeatUpdate: {
            /** @example Production cluster */
            name?: string;
            /** @example 300 */
            interval_seconds?: number;
            /** @example 60 */
            grace_seconds?: number;
            /** @example false */
            paused?: boolean;
        };
        HeartbeatList: {
            items: components["schemas"]["Heartbeat"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
        /**
         * @description The language of the messages.
         * @example en-US
         * @enum {string}
         */
        Language: "en-US" | "de-DE";
        Channel: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /**
             * @example telegram
             * @enum {string}
             */
            kind: "telegram";
            /** @example Production cluster */
            name: string;
            /** @example -1001234567890 */
            chat_id: string;
            language: components["schemas"]["Language"];
            /**
             * @description Why the newest message that failed did not arrive.
             * @example Telegram answered 403: bot was blocked
             */
            last_error?: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            last_error_at?: string;
            /**
             * @description Whether a bot token is stored. Its value is never returned.
             * @example true
             */
            secret_set: boolean;
            /**
             * Format: date-time
             * @description When a request last sent a new bot token. Absent when no replacement is known.
             * @example 2026-01-01T10:00:00Z
             */
            secret_renewed_at?: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            created_at: string;
        };
        ChannelCreate: {
            /** @example Production cluster */
            name: string;
            /** @example -1001234567890 */
            chat_id: string;
            language: components["schemas"]["Language"];
            /** @example 123456:example-only-not-a-real-token */
            bot_token: string;
        };
        ChannelUpdate: {
            /** @example Production cluster */
            name?: string;
            /** @example -1001234567890 */
            chat_id?: string;
            language?: components["schemas"]["Language"];
            /** @example 123456:example-only-not-a-real-token */
            bot_token?: string;
        };
        ChannelList: {
            items: components["schemas"]["Channel"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
        /**
         * @description `read` reads alerts, Heartbeats and the summary. `judge` may do the same and write judgments.
         *     `manage` reads, creates, changes and deletes sources, Heartbeats and channels and replaces
         *     their secrets. It reads no alert and no summary.
         * @example read
         * @enum {string}
         */
        TokenScope: "read" | "judge" | "manage";
        Token: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
            scope: components["schemas"]["TokenScope"];
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            created_at: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            last_used_at?: string;
            /**
             * Format: date-time
             * @example 2026-01-01T10:00:00Z
             */
            revoked_at?: string;
        };
        TokenSecret: {
            token: components["schemas"]["Token"];
            /**
             * @description The bearer token. Shown only this once.
             * @example abr_example-only-not-a-real-token
             */
            value: string;
        };
        TokenCreate: {
            /** @example Production cluster */
            name: string;
            /**
             * @default read
             * @example read
             * @enum {string}
             */
            scope: "read" | "judge" | "manage";
        };
        TokenList: {
            items: components["schemas"]["Token"][];
            /** @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e */
            next_cursor?: string;
        };
    };
    responses: {
        /** @description An error. */
        Problem: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description Too many wrong tokens came from this client address. Only a request with a wrong token gets this answer; a valid token always passes. */
        TooManyWrongTokens: {
            headers: {
                /** @description The seconds until the limit starts again. */
                "Retry-After"?: number;
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description Too many wrong tokens came from this client address, or this token of the scope `manage` wrote more than 120 times within a minute. */
        TooManyTokenWrites: {
            headers: {
                /** @description The seconds until the limit starts again. */
                "Retry-After"?: number;
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description Too many pings to unknown addresses came from this client address. Only a ping to an unknown address gets this answer; a valid ping address always works. */
        TooManyUnknownPings: {
            headers: {
                /** @description The seconds until the limit starts again. */
                "Retry-After"?: number;
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        /**
         * @description The organization.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        organization_id: string;
        /**
         * @description The alert.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        alert_id: string;
        /**
         * @description The source.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        source_id: string;
        /**
         * @description The Heartbeat.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        heartbeat_id: string;
        /**
         * @description The channel.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        channel_id: string;
        /**
         * @description The target.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        target_id: string;
        /**
         * @description The API token.
         * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
         */
        token_id: string;
        /** @description The most items of one page. */
        limit: number;
        /** @description The `next_cursor` of the page before. */
        cursor: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    startSignIn: {
        parameters: {
            query?: {
                /** @description The language of the web app to return to. */
                locale?: "en-US" | "de-DE";
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description To the OpenID provider. */
            302: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            429: components["responses"]["Problem"];
        };
    };
    finishSignIn: {
        parameters: {
            query?: {
                /**
                 * @description The value the sign-in start sent to the provider.
                 * @example k3n9
                 */
                state?: string;
                /**
                 * @description The one-time code of the provider.
                 * @example 9d1f
                 */
                code?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description To the web app. A refused sign-in carries `error` in the address. */
            302: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            429: components["responses"]["Problem"];
        };
    };
    signOut: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Signed out. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The person. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    listOrganizations: {
        parameters: {
            query?: {
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrganizationList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
        };
    };
    getModelSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The result. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModelSettings"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    saveOwnModel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OwnModelInput"];
            };
        };
        responses: {
            /** @description The setting changed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    removeOwnModel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The setting changed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    activateModel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ModelActivation"];
            };
        };
        responses: {
            /** @description The setting changed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    testModel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ModelTest"];
            };
        };
        responses: {
            /** @description The result. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModelDiagnostic"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listAlerts: {
        parameters: {
            query?: {
                /** @description Only alerts in this state. */
                state?: components["schemas"]["AlertState"];
                /** @description Only alerts of this severity. */
                severity?: components["schemas"]["Severity"];
                /** @description Only alerts of this source or Heartbeat. */
                source_id?: string;
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AlertList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    getAlert: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The alert. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AlertDetail"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    resolveAlert: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The resolved alert. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AlertDetail"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    acknowledgeAlert: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The acknowledged alert. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AlertDetail"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    removeAcknowledgment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The alert is not acknowledged. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    silenceAlert: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "until": "2026-01-01T12:00:00Z"
                 *     }
                 */
                "application/json": components["schemas"]["AlertSilence"];
            };
        };
        responses: {
            /** @description The silenced alert. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AlertDetail"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    endSilence: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The alert is not silenced. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    createJudgment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "revision": 1,
                 *       "relevant": true,
                 *       "needs_person": true,
                 *       "auto_resolvable": false,
                 *       "flapping": false,
                 *       "reason": "The disk of the database is almost full."
                 *     }
                 */
                "application/json": components["schemas"]["JudgmentCreate"];
            };
        };
        responses: {
            /** @description The stored judgment. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Judgment"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    listTargets: {
        parameters: {
            query?: {
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TargetList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    addGitHubTarget: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "repository": "example/shop"
                 *     }
                 */
                "application/json": components["schemas"]["GitHubTargetCreate"];
            };
        };
        responses: {
            /** @description Where to send the browser. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GitHubAuthorization"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    deleteTarget: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The target.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                target_id: components["parameters"]["target_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The target is removed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    createTicket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The alert.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                alert_id: components["parameters"]["alert_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "target_id": "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e",
                 *       "title": "Pod is crash looping",
                 *       "body": "The pod shop/api restarted 5 times."
                 *     }
                 */
                "application/json": components["schemas"]["TicketCreate"];
            };
        };
        responses: {
            /** @description The created ticket. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            502: components["responses"]["Problem"];
        };
    };
    finishGitHubTarget: {
        parameters: {
            query?: {
                /**
                 * @description The value that the start sent to GitHub.
                 * @example k3n9
                 */
                state?: string;
                /**
                 * @description The one-time code of GitHub.
                 * @example 9d1f
                 */
                code?: string;
                /**
                 * @description Set by GitHub when the person does not confirm.
                 * @example access_denied
                 */
                error?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description To the web app. */
            302: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    getSummary: {
        parameters: {
            query?: {
                /** @description The start of the period. 24 hours before `until` when absent. */
                since?: string;
                /** @description The end of the period, not included. Now when absent. */
                until?: string;
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Summary"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    listSources: {
        parameters: {
            query?: {
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SourceList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    createSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "kind": "alertmanager",
                 *       "name": "Cluster"
                 *     }
                 */
                "application/json": components["schemas"]["SourceCreate"];
            };
        };
        responses: {
            /** @description The source with its token. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SourceSecret"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    getSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The source.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The source. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Source"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    deleteSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The source.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    updateSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The source.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "notify": true
                 *     }
                 */
                "application/json": components["schemas"]["SourceUpdate"];
            };
        };
        responses: {
            /** @description The source. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Source"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    replaceSourceToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The source.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        requestBody?: {
            content: {
                /**
                 * @example {
                 *       "token": "abs_example-only-not-a-real-token-0123456789abcdefghij"
                 *     }
                 */
                "application/json": components["schemas"]["SourceTokenReplace"];
            };
        };
        responses: {
            /** @description The source with its new token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SourceSecret"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    listHeartbeats: {
        parameters: {
            query?: {
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HeartbeatList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    createHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "name": "Uptime Kuma",
                 *       "interval_seconds": 60,
                 *       "grace_seconds": 120
                 *     }
                 */
                "application/json": components["schemas"]["HeartbeatCreate"];
            };
        };
        responses: {
            /** @description The Heartbeat with its ping address. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HeartbeatSecret"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    getHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The Heartbeat.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The Heartbeat. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Heartbeat"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    deleteHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The Heartbeat.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    updateHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The Heartbeat.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "paused": true
                 *     }
                 */
                "application/json": components["schemas"]["HeartbeatUpdate"];
            };
        };
        responses: {
            /** @description The Heartbeat. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Heartbeat"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    replaceHeartbeatToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The Heartbeat.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        requestBody?: {
            content: {
                /**
                 * @example {
                 *       "token": "abp_example-only-not-a-real-token-0123456789abcdefghij"
                 *     }
                 */
                "application/json": components["schemas"]["HeartbeatTokenReplace"];
            };
        };
        responses: {
            /** @description The Heartbeat with its new ping address. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HeartbeatSecret"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    listChannels: {
        parameters: {
            query?: {
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ChannelList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    createChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "name": "On call",
                 *       "chat_id": "-1001234567890",
                 *       "language": "en-US",
                 *       "bot_token": "123456:replace-me"
                 *     }
                 */
                "application/json": components["schemas"]["ChannelCreate"];
            };
        };
        responses: {
            /** @description The channel. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Channel"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    getChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The channel.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The channel. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Channel"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    deleteChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The channel.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    updateChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The channel.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "language": "de-DE"
                 *     }
                 */
                "application/json": components["schemas"]["ChannelUpdate"];
            };
        };
        responses: {
            /** @description The channel. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Channel"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyTokenWrites"];
        };
    };
    testChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The channel.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Telegram accepted the message. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            502: components["responses"]["Problem"];
        };
    };
    listTokens: {
        parameters: {
            query?: {
                /** @description The most items of one page. */
                limit?: components["parameters"]["limit"];
                /** @description The `next_cursor` of the page before. */
                cursor?: components["parameters"]["cursor"];
            };
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TokenList"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    createToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "name": "Model"
                 *     }
                 */
                "application/json": components["schemas"]["TokenCreate"];
            };
        };
        responses: {
            /** @description The token. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TokenSecret"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    revokeToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
                /**
                 * @description The API token.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                token_id: components["parameters"]["token_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Revoked. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    streamEvents: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The organization.
                 * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
                 */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The stream. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/event-stream": string;
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    receiveAlertmanager: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "version": "4",
                 *       "status": "firing",
                 *       "truncatedAlerts": 0,
                 *       "alerts": [
                 *         {
                 *           "status": "firing",
                 *           "labels": {
                 *             "alertname": "HighErrorRate",
                 *             "severity": "critical"
                 *           },
                 *           "annotations": {
                 *             "summary": "More than 5 percent of requests fail"
                 *           },
                 *           "startsAt": "2026-01-01T10:00:00Z",
                 *           "endsAt": "0001-01-01T00:00:00Z",
                 *           "generatorURL": "https://prometheus.example.com/graph",
                 *           "fingerprint": "3b1a6f1c9d2e4a5b"
                 *         }
                 *       ]
                 *     }
                 */
                "application/json": Record<string, never>;
            };
        };
        responses: {
            /** @description Stored. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    receiveUptimeKuma: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "msg": "[Website] [Down] timeout",
                 *       "heartbeat": {
                 *         "status": 0,
                 *         "msg": "timeout",
                 *         "time": "2026-01-01 10:00:00.000"
                 *       },
                 *       "monitor": {
                 *         "id": 7,
                 *         "name": "Website",
                 *         "url": "https://www.example.com"
                 *       }
                 *     }
                 */
                "application/json": Record<string, never>;
            };
        };
        responses: {
            /** @description Stored. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            429: components["responses"]["TooManyWrongTokens"];
        };
    };
    pingByGet: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The secret of the Heartbeat.
                 * @example abp_replace-me
                 */
                token: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Counted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyUnknownPings"];
        };
    };
    pingByPost: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The secret of the Heartbeat.
                 * @example abp_replace-me
                 */
                token: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Counted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["TooManyUnknownPings"];
        };
    };
}
