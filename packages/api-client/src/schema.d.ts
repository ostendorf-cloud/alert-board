// Generated from api/openapi.yaml by `task generate:web-client`. Do not edit.

export interface paths {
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
    "/v1/me/export": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Export the account
         * @description Everything that is stored about the signed-in person. It holds no password, key, code or hash of one, and nothing about other people.
         */
        get: operations["exportMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/me/deletion-impact": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * What the deletion of the account removes
         * @description Confirm exactly the IDs marked `deleted`. These organizations have no other active member. A last owner with other active members must arrange another active owner before deletion.
         */
        get: operations["getDeletionImpact"];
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
    "/v1/organizations/{organization_id}/windkraft-automation": {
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
         * Read automatic task settings
         * @description Owners and admins use a session. A source that is neither in overrides nor in excluded_source_ids inherits the default project.
         */
        get: operations["getWindkraftAutomation"];
        /**
         * Replace automatic task settings
         * @description Owners and admins use a session. A source that is neither in overrides nor in excluded_source_ids inherits the default project.
         */
        put: operations["putWindkraftAutomation"];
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
    "/v1/organizations/{organization_id}/model-settings/language": {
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
         * Choose the language for future judgment reasons
         * @description Only the owner can change the language. Stored judgments and external judges are unaffected.
         */
        put: operations["setJudgmentLanguage"];
        post?: never;
        delete?: never;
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
         * @description The repositories and projects for tickets. `github_install_url` is present only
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
    "/v1/organizations/{organization_id}/targets/windkraft/projects": {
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
         * List windkraft projects
         * @description Checks for Create tasks access and lists up to 1000 projects without saving the token.
         *     Requires a session. Shares 10 calls per minute per organization with ticket creation.
         */
        post: operations["listWindkraftProjects"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/organizations/{organization_id}/targets/windkraft": {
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
         * Save a windkraft project
         * @description Checks for Create tasks access and saves or replaces the encrypted token for the selected project.
         *     Requires a session. Shares 10 calls per minute per organization with ticket creation.
         */
        post: operations["addWindkraftTarget"];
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
         * @description No new ticket can be created there. The tickets stay. It needs a session.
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
         * Create a GitHub issue or windkraft task from an alert
         * @description Links the latest episode to one ticket per target. A second call returns 409.
         *     People with access to the project or repository can read the title and text.
         *     After an unclear answer (502), check the destination before trying again.
         *     A ticket without a number can be retried after one minute. The server never retries.
         *     Requires a session. At most 10 calls per minute per organization.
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
    "/v1/intake/opsgenie/v2/alerts": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Open or update an Opsgenie alert
         * @description Send a nonblank message and case-sensitive, nonblank alias. P1 and P2 mean critical,
         *     P3 warning, P4 and P5 info. Without priority the source default applies.
         */
        post: operations["receiveOpsgenie"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/intake/opsgenie/v2/alerts/{alias}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Resolve an Opsgenie alert
         * @description Send an empty body and the exact alias encoded as one path segment.
         */
        delete: operations["resolveOpsgenie"];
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
    "/v1/accounts/current/profile": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read your profile
         * @description Use the full email when unnamed and render initials locally when there is no picture.
         */
        get: operations["getProfile"];
        /**
         * Set or clear your name
         * @description Supply display_name. Null clears it. Reject controls and trim outer whitespace before counting 1 to 100 code points.
         */
        put: operations["setDisplayName"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/profile/picture": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Replace your picture
         * @description Send raw JPEG, PNG or static WebP up to 5 MiB, 8192 per side and 16 million pixels. JPEG files may contain up to 32 scans. Store a centered 256 by 256 JPEG up to 256 KiB.
         */
        put: operations["putPicture"];
        post?: never;
        /**
         * Remove your picture
         * @description Clear the picture and retire its URL.
         */
        delete: operations["deletePicture"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/{account_id}/pictures/{picture_version}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read a profile picture
         * @description Use this mount-relative URL with the current version. Check permission even for cached pictures. Return 404 for denied, absent or stale pictures.
         */
        get: operations["getPicture"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sign-in-methods": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Show available sign-in methods
         * @description Ignore credentials. List usable providers by ID. Password signup requires both password and signup.
         */
        get: operations["signInMethods"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/sign-in-methods": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Inspect your sign-in methods
         * @description Page through linked identities in attachment order. Removal still requires fresh authentication.
         */
        get: operations["accountSignInMethods"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/deletion": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read the deletion state
         * @description Tells before a request whether deletion needs an email link and whether a live link is waiting.
         */
        get: operations["getDeletion"];
        put?: never;
        /**
         * Request account deletion
         * @description Supply the current password or a deletion challenge, any required second factor and the ID of every organization that is deleted with the account, as `getDeletionImpact` lists them. Any other set gets 409 and deletes nothing.
         */
        post: operations["deleteAccount"];
        /**
         * Withdraw a deletion request
         * @description Invalidate the emailed link. Repeating the call or calling it without a live link also returns 204. An accepted deletion cannot be withdrawn.
         */
        delete: operations["withdrawDeletion"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/account-deletions/preview": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Check a deletion link
         * @description Name the account behind the link without spending it. Needs no session. Wrong, expired, withdrawn, replaced and spent links all return 400.
         */
        post: operations["previewDeletion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/account-deletions/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm account deletion
         * @description Post after an explicit click and never on page load. Disables the account behind the link, whatever session the browser holds. Unusable links return 400. After 409 the link stays valid until it expires.
         */
        post: operations["confirmDeletion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/email-confirmation": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Request address confirmation
         * @description Use only the current session address. Send an empty body.
         */
        post: operations["requestEmailConfirmation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/email-confirmations/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm a mailbox
         * @description Consume a confirmation link without a session. Invalid links return 400.
         */
        post: operations["confirmEmail"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/deletion/passkeys/begin": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start a passkey assertion for deletion
         * @description Pass publicKey to navigator.credentials.get.
         */
        post: operations["beginDeletionPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/deletion/passkeys/finish": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Verify a passkey for deletion
         * @description Send the browser assertion JSON. Enrolled accounts need verified enrollment and current verification to skip the second factor.
         */
        post: operations["finishDeletionPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/deletion/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reauthenticate for deletion
         * @description Choose a linked provider and navigate to the returned authorization URL.
         *     Set `provider` to `sso` and `redirect` to true. The callback returns 303. POST /v1/oidc/results returns 202 with the challenge.
         */
        post: operations["startDeletionOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/credential-changes/passkeys/begin": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start a passkey assertion for a credential change
         * @description Pass publicKey to navigator.credentials.get.
         */
        post: operations["beginCredentialPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/credential-changes/passkeys/finish": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Verify a passkey for a credential change
         * @description Send the browser assertion JSON. Enrolled accounts need verified enrollment and current verification to skip the second factor.
         */
        post: operations["finishCredentialPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/credential-changes/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reauthenticate for a credential change
         * @description Choose a linked provider and navigate to the returned authorization URL.
         *     Set `provider` to `sso` and `redirect` to true. The callback returns 303. POST /v1/oidc/results returns 202 with the challenge.
         */
        post: operations["startCredentialOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp/recovery-codes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace recovery codes
         * @description Replace all codes for an active enrollment.
         */
        post: operations["regenerateRecoveryCodes"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/oidc/unlink": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unlink a provider identity
         * @description Keep at least one usable sign-in method. Missing or invalid tenant selectors return 400.
         */
        post: operations["unlinkOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/api-keys": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List your API keys
         * @description Return unrevoked keys in UUID order, including expired keys. Omit cursor for the first page.
         */
        get: operations["listAPIKeys"];
        put?: never;
        /**
         * Create an API key
         * @description Supply a nonblank name and scope without control characters and an optional future expiry.
         *     Policy refusal returns 403. The account limit counts all unrevoked keys and returns 409 when full.
         *     Supply the trusted Origin and session CSRF proof. Copy the secret once.
         */
        post: operations["createAPIKey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/api-keys/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke an API key
         * @description Supply the trusted Origin and session CSRF proof. Ignore absent, revoked and foreign IDs.
         */
        delete: operations["revokeAPIKey"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create an account
         * @description Alert Board disables password signup (403). First sign in through the configured provider with a verified address on the allow list.
         */
        post: operations["signup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Sign in
         * @description Enrolled accounts must complete a challenge before receiving cookies. Return 403 if password login is disabled.
         */
        post: operations["login"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/current": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read the current account
         * @description Return only ID and email.
         */
        get: operations["currentAccount"];
        put?: never;
        post?: never;
        /**
         * Sign out
         * @description Revoke this session and clear both cookies. A successful response is empty.
         */
        delete: operations["logout"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/password": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace the password
         * @description Set or change the password and revoke every session. Success has no body.
         */
        post: operations["changePassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/complete": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Complete sign-in
         * @description Spend one proof and the challenge together. A disabled password login returns 403 even for a pending challenge.
         */
        post: operations["completeLogin"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp-enrollments": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start TOTP setup
         * @description Replace pending setup. Keep any active factor until confirmation.
         */
        post: operations["beginTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp-enrollments/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm TOTP setup
         * @description Spend the first step and revoke other sessions.
         */
        post: operations["confirmTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp/disable": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Turn off TOTP
         * @description Retire the current factor.
         */
        post: operations["disableTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/passkeys/registration/begin": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start passkey registration
         * @description Require a resident key and user verification. Pass publicKey to navigator.credentials.create.
         */
        post: operations["beginRegistration"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/passkeys/registration/finish": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Register a passkey
         * @description Send the browser credential JSON in the same session. Duplicate IDs return 409.
         */
        post: operations["finishRegistration"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/passkeys/begin": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start discoverable sign-in
         * @description Pass publicKey to navigator.credentials.get without choosing an account.
         */
        post: operations["beginPasskeyLogin"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/passkeys/finish": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Sign in with a passkey
         * @description Send the browser assertion JSON. Enrolled accounts need verified enrollment and current verification to skip the second factor.
         */
        post: operations["finishPasskeyLogin"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/passkeys": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List your passkeys
         * @description Return IDs and creation times in raw credential ID order. Omit cursor for the first page.
         */
        get: operations["listPasskeys"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/passkeys/{credentialId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Remove a passkey
         * @description Keep at least one sign-in method. Removing the last returns 409.
         */
        delete: operations["removePasskey"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start provider sign-in
         * @description Set `provider` to `sso` and `redirect` to true. Keep the attempt ID in this tab and navigate to the returned authorization URL.
         */
        post: operations["startOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Link a provider to this session
         * @description Set `provider` to `sso` and `redirect` to true. Keep the attempt ID in this tab and navigate to the returned authorization URL.
         */
        post: operations["startOIDCLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/oidc/results": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Redeem a provider result once
         * @description Send the attempt ID only in JSON (8192 bytes maximum) with the exact app Origin
         *     and current browser proof. Link and confirmation require the original session
         *     and CSRF cookie and header. Redeem before the earlier of five minutes from
         *     start and one minute from verification. A 403 oidc_refused means access denied,
         *     502 oidc_failed means provider failure and 410 oidc_stale means unavailable or spent.
         */
        post: operations["takeOIDCResult"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/oidc/{provider}/callback": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Provider selected at start. */
                provider: "sso";
            };
            cookie?: never;
        };
        /**
         * Receive a provider redirect
         * @description The sso callback checks the browser proof and state, then redirects to /account/return even on failure. Redeem the result once at POST /v1/oidc/results.
         */
        get: operations["oidcCallback"];
        put?: never;
        post?: never;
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
         * @description Language for future built-in judgments. Defaults to English (en-US).
         * @enum {string}
         */
        JudgmentLanguage: "en-US" | "de-DE";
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
            judgment_language: components["schemas"]["JudgmentLanguage"];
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
             * @description Why a target request failed. It is set with the code `target_failed` only.
             *     With `unclear` or `windkraft_unclear` the ticket may exist.
             * @example issues_off
             * @enum {string}
             */
            reason?: "unclear" | "issues_off" | "not_permitted" | "repository_unavailable" | "refused" | "limited" | "unreachable" | "windkraft_access" | "windkraft_old" | "windkraft_invalid" | "windkraft_forbidden" | "windkraft_limited" | "windkraft_refused" | "windkraft_unreachable" | "windkraft_unclear" | "windkraft_renew" | "windkraft_project";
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
        /** @description What happens to each organization of a person who deletes the account. */
        DeletionImpact: {
            /**
             * @description Confirm the address before requesting deletion.
             * @example false
             */
            address_confirmation_required: boolean;
            /** @description Every organization of the person, in the order of the ID. */
            organizations: components["schemas"]["AffectedOrganization"][];
        };
        AffectedOrganization: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
            /**
             * @description It has no other active member, so it is deleted with its monitoring, alerts, messages, integrations and tokens. Otherwise the person only leaves it.
             * @example true
             */
            deleted: boolean;
            /**
             * @description Other members need another owner before the account can be deleted.
             * @example false
             */
            blocking: boolean;
            /**
             * Format: int64
             * @description Number of other active members.
             * @example 0
             */
            other_members: number;
        };
        /** @description The proof of the person and the organizations that are deleted with the account. */
        ConfirmedDeletion: {
            /** @description The ID of every organization with `deleted` in the answer of `getDeletionImpact`. Empty when there is none. */
            organization_ids: string[];
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /** @example abcde-23456 */
            recovery_code?: string;
        };
        AccountExport: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example user@example.com */
            email: string;
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            created_at: string;
            /** @example Ada */
            display_name?: string;
            picture?: components["schemas"]["ExportedPicture"];
            /** @description The linked sign-ins. */
            identities: components["schemas"]["ExportedIdentity"][];
            /** @description The personal keys, also the revoked ones. */
            personal_keys: components["schemas"]["ExportedKey"][];
            /** @description The organizations of the person. */
            memberships: components["schemas"]["ExportedMembership"][];
        };
        /** @description The profile picture as it is stored. */
        ExportedPicture: {
            /** @example image/jpeg */
            media_type: string;
            /**
             * Format: byte
             * @description The bytes in base64.
             * @example /9j/4AAQ
             */
            data: string;
        };
        ExportedIdentity: {
            /** @example https://login.example.com */
            issuer: string;
            /** @example person */
            subject: string;
            /** @example user@example.com */
            email?: string;
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            linked_at: string;
        };
        ExportedKey: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Laptop */
            name: string;
            /** @example read */
            scope: string;
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            created_at: string;
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            last_used_at?: string;
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            expires_at?: string;
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            revoked_at?: string;
        };
        ExportedMembership: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            organization_id: string;
            /** @example Production cluster */
            organization_name: string;
            role: components["schemas"]["OrganizationRole"];
            /**
             * Format: date-time
             * @example 2026-12-24T08:00:00Z
             */
            since: string;
        };
        Organization: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
            role: components["schemas"]["OrganizationRole"];
        };
        /**
         * @example owner
         * @enum {string}
         */
        OrganizationRole: "owner" | "admin" | "member";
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
            kind: "alertmanager" | "uptime_kuma" | "opsgenie" | "heartbeat";
            /**
             * Format: uuid
             * @description The source or the Heartbeat.
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Production cluster */
            name: string;
        };
        /** @description Combined judgments for the open episode and current revision. Absent without a current judgment. */
        AlertGrouping: {
            needs_person: boolean;
            relevant: boolean;
            disputed: boolean;
            external: boolean;
            related_alert_ids: string[];
        };
        Alert: {
            grouping?: components["schemas"]["AlertGrouping"];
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
            /**
             * @description The built-in model suspects a code or configuration fix.
             * @example true
             */
            fixable?: boolean;
            /** @example The deployment uses the wrong port. */
            fix_reason?: string;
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
        WindkraftCredentials: {
            /** @example https://api.windkraft.dev */
            server_url: string;
            /** @example wkp_example */
            token: string;
        };
        WindkraftTargetCreate: {
            /** @example https://api.windkraft.dev */
            server_url: string;
            /** @example wkp_example */
            token: string;
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            project_id: string;
        };
        WindkraftProjects: {
            items: components["schemas"]["WindkraftProject"][];
        };
        WindkraftProject: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            /** @example Shop */
            name: string;
        };
        /**
         * @description What a target is.
         * @example github
         * @enum {string}
         */
        TargetKind: "github" | "windkraft";
        Target: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            id: string;
            kind: components["schemas"]["TargetKind"];
            /** @example https://api.windkraft.dev */
            server_url?: string;
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            project_id?: string;
            /** @example Shop */
            project_name?: string;
            /**
             * @description The GitHub repository as `owner/name`.
             * @example example/shop
             */
            repository?: string;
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
        WindkraftAutomation: {
            /** @example false */
            enabled: boolean;
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            default_target_id?: string;
            /**
             * @example new
             * @enum {string}
             */
            state: "new" | "backlog";
            /**
             * Format: int32
             * @example 5
             */
            daily_limit: number;
            /** @example false */
            readonly limit_reached?: boolean;
            /**
             * @description The lowest severity that creates a task. info lets every alert through, also one of unknown severity. Always returned. Omit on PUT to keep the stored value.
             * @example info
             * @enum {string}
             */
            minimum_severity?: "critical" | "warning" | "info";
            /**
             * Format: int64
             * @description Automatic attempts since midnight UTC in all projects together.
             * @example 2
             */
            readonly tasks_today?: number;
            /** @example [] */
            overrides: components["schemas"]["WindkraftRoute"][];
            /**
             * @description Sources that create no automatic tasks. Always returned. Omit on PUT to keep the stored list. A source cannot be here and in overrides.
             * @example []
             */
            excluded_source_ids?: string[];
        };
        WindkraftRoute: {
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            source_id: string;
            /**
             * Format: uuid
             * @example 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
             */
            target_id: string;
            /**
             * @description The project was removed. Send true with the same project to keep the source blocked while automatic tasks are off.
             * @example false
             */
            blocked?: boolean;
        };
        /** @description The link from an episode of an alert to what was created in a target. */
        Ticket: {
            /** @example true */
            automatic?: boolean;
            /** @example false */
            shared?: boolean;
            /** @example false */
            uncertain?: boolean;
            /** @example false */
            refused?: boolean;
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
            /** @example Shop */
            project_name?: string;
            /**
             * @description The repository when the ticket was created.
             * @example example/shop
             */
            repository?: string;
            /**
             * Format: int64
             * @description The issue or task number. Absent until confirmed.
             * @example 12
             */
            number?: number;
            /**
             * @description The issue or task link when available.
             * @example https://github.com/example/shop/issues/12
             */
            url?: string;
            /**
             * Format: date-time
             * @description When the issue or task was last requested.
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
            /**
             * @description Required only for windkraft. Omit for GitHub.
             * @example new
             * @enum {string}
             */
            state?: "new" | "backlog";
            /**
             * @description Up to 200 characters for windkraft.
             * @example Pod is crash looping
             */
            title: string;
            /**
             * @description Markdown.
             * @example The pod shop/api restarted 5 times.
             */
            body: string;
        };
        /**
         * @description Only for Opsgenie sources. Defaults to warning on creation. Omit on update to keep the current value.
         * @example warning
         * @enum {string}
         */
        DefaultSeverity: "critical" | "warning" | "info";
        /**
         * @description Which program delivers.
         * @example alertmanager
         * @enum {string}
         */
        SourceKind: "alertmanager" | "uptime_kuma" | "opsgenie";
        Source: {
            default_severity?: components["schemas"]["DefaultSeverity"];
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
            /** @description An alert that is not repeated for this long ends as stale. Uptime Kuma monitors and Opsgenie alerts never time out. */
            stale_after_hours: number;
            /**
             * @description For Opsgenie use this API URL as supplied. The sender appends /v2/alerts.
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
             * @description The source token. Use GenieKey for Opsgenie and Bearer for other sources. Shown only this once.
             * @example abs_example-only-not-a-real-token
             */
            token: string;
        };
        SourceCreate: {
            default_severity?: components["schemas"]["DefaultSeverity"];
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
            default_severity?: components["schemas"]["DefaultSeverity"];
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
        /**
         * @description Use one first factor and at most one code.
         * @example {
         *       "current_password": "synthetic example"
         *     }
         */
        SharedDeletionProof: {
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        /**
         * @description Six decimal digits from an authenticator.
         * @example 123456
         */
        SharedAuthenticatorCode: string;
        /**
         * @description Opaque proof bound to the first credential and operation.
         * @example AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
         */
        SharedChallengeValue: string;
        SharedDeletionStatus: {
            /**
             * @description False when mail is off or the address is unconfirmed. With mail enabled, confirm the address before requesting deletion.
             * @example true
             */
            email_confirmation_required: boolean;
            /**
             * @description True while an emailed link can still confirm.
             * @example false
             */
            pending: boolean;
        };
        SharedDeletionResult: {
            /**
             * @description The account stays usable while confirmation_pending. It is disabled once accepted.
             * @example confirmation_pending
             * @enum {string}
             */
            status: "confirmation_pending" | "accepted";
        };
        SharedDeletionPreview: {
            /** @example reader@example.org */
            email: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:30:00Z
             */
            expires_at: string;
        };
        SharedConfirmEmailInput: {
            /** @example AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA */
            token: string;
        };
        /** @description Clients branch on code. Detail is for display. */
        SharedProblem: {
            /** @example 401 */
            status: number;
            /**
             * @example unauthorized
             * @enum {string}
             */
            code: "invalid" | "unauthorized" | "forbidden" | "fresh_authentication_required" | "missing" | "method" | "conflict" | "large" | "media" | "limited" | "internal" | "oidc_stale" | "oidc_failed" | "oidc_refused" | "deletion_refused" | "invitation_invalid" | "invitation_expired" | "invitation_revoked" | "invitation_exhausted" | "invitation_mismatch" | "invitation_confirmation";
            /** @example Authentication required. */
            detail: string;
        };
        SharedReturnChallenge: {
            /**
             * @example credential
             * @enum {string}
             */
            kind: "login" | "credential" | "deletion";
            operation?: components["schemas"]["SharedCredentialOperation"];
            challenge: components["schemas"]["SharedChallengeValue"];
            /**
             * Format: date-time
             * @example 2026-01-01T12:05:00Z
             */
            expires_at: string;
        };
        /**
         * @example register_passkey
         * @enum {string}
         */
        SharedCredentialOperation: "register_passkey" | "remove_passkey" | "link_oidc" | "unlink_oidc" | "change_password" | "setup_totp" | "disable_totp" | "regenerate_codes" | "create_api_key";
        /** @description Public account fields. The email may be unverified. */
        SharedAccount: {
            /**
             * Format: uuid
             * @example 01942af0-2450-7011-8802-818191919191
             */
            id: string;
            /** @example reader@example.org */
            email: string;
        };
        SharedAuthorization: {
            /**
             * Format: uuid
             * @description Nonsecret UUIDv7 returned only for redirect mode. Keep in this tab until redemption.
             * @example 01942ae0-65ad-7111-8111-123456789abc
             */
            attempt_id?: string;
            /**
             * Format: uri
             * @example https://accounts.google.com/o/oauth2/v2/auth
             */
            authorization_url: string;
        };
        SharedLinkInput: {
            /**
             * @description Alert Board requires true. Redeem the result from /account/return.
             * @default false
             * @example true
             */
            redirect: boolean;
            /** @example sso */
            provider: string;
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        SharedProviderLogin: {
            invited_signup?: components["schemas"]["SharedInvitedSignup"];
            /**
             * @description Alert Board requires true. Redeem the result from /account/return.
             * @default false
             * @example true
             */
            redirect: boolean;
            /** @example sso */
            provider: string;
        };
        /** @description After preview and an explicit click, submit the fragment token and any independent confirmation. For existing identities finish login and any challenge, then preview and accept with an empty object in the new session. */
        SharedInvitedSignup: {
            /** @example AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA */
            token: string;
            confirmation?: string;
        };
        SharedCredentialProof: {
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        /**
         * @description Unpadded base64url credential ID.
         * @example AQID
         */
        SharedCredentialID: string;
        /** @description One page of credentials for the current account. */
        SharedPasskeys: {
            /**
             * @description The last returned credential ID if more items remain. Empty on the final page.
             * @example AQID
             */
            next_cursor: string;
            items: components["schemas"]["SharedPasskey"][];
        };
        /** @description Public credential metadata for the current account. */
        SharedPasskey: {
            id: components["schemas"]["SharedCredentialID"];
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            created_at: string;
        };
        /** @description First factor accepted. Complete sign-in or submit the credential or deletion proof for the initiating session. */
        SharedChallenge: {
            challenge: components["schemas"]["SharedChallengeValue"];
            /**
             * Format: date-time
             * @example 2027-01-01T10:05:00Z
             */
            expires_at: string;
        };
        /**
         * @description Browser assertion with a 16-byte account UUID handle.
         * @example {
         *       "id": "AQID",
         *       "rawId": "AQID",
         *       "type": "public-key",
         *       "response": {
         *         "clientDataJSON": "e30",
         *         "authenticatorData": "AQID",
         *         "signature": "AQID",
         *         "userHandle": "AAAAAAAAAAAAAAAAAAAAAA"
         *       }
         *     }
         */
        SharedAssertion: {
            id: components["schemas"]["SharedCredentialID"];
            rawId: components["schemas"]["SharedCredentialID"];
            /** @enum {string} */
            type: "public-key";
            /** @description Authenticator response with unpadded base64url binary fields. */
            response: {
                clientDataJSON: string;
                authenticatorData: string;
                signature: string;
                userHandle: string;
            };
        };
        /**
         * @description Discoverable sign-in has no allowCredentials list.
         * @example {
         *       "publicKey": {
         *         "challenge": "AQID",
         *         "rpId": "example.org",
         *         "userVerification": "preferred"
         *       }
         *     }
         */
        SharedRequestOptions: {
            /** @description WebAuthn options with binary fields encoded as unpadded base64url. */
            publicKey: {
                challenge: string;
                rpId: string;
                userVerification: string;
            };
        };
        /**
         * @description Browser response to credential creation.
         * @example {
         *       "id": "AQID",
         *       "rawId": "AQID",
         *       "type": "public-key",
         *       "response": {
         *         "clientDataJSON": "e30",
         *         "attestationObject": "AQID",
         *         "transports": [
         *           "internal"
         *         ]
         *       }
         *     }
         */
        SharedAttestation: {
            id: components["schemas"]["SharedCredentialID"];
            rawId: components["schemas"]["SharedCredentialID"];
            /** @enum {string} */
            type: "public-key";
            /** @description Authenticator response with unpadded base64url binary fields. */
            response: {
                clientDataJSON: string;
                transports?: string[];
                attestationObject: string;
            };
        };
        /**
         * @description Pass the decoded options to navigator.credentials.create.
         * @example {
         *       "publicKey": {
         *         "challenge": "AQID",
         *         "rp": {
         *           "id": "example.org",
         *           "name": "Example"
         *         },
         *         "user": {
         *           "id": "AAAAAAAAAAAAAAAAAAAAAA",
         *           "name": "reader@example.org",
         *           "displayName": "Reader"
         *         },
         *         "pubKeyCredParams": [
         *           {
         *             "type": "public-key",
         *             "alg": -7
         *           }
         *         ],
         *         "authenticatorSelection": {
         *           "residentKey": "required",
         *           "userVerification": "required"
         *         },
         *         "attestation": "none"
         *       }
         *     }
         */
        SharedCreationOptions: {
            /** @description WebAuthn options with binary fields encoded as unpadded base64url. */
            publicKey: {
                challenge: string;
                rp: Record<string, never>;
                user: Record<string, never>;
                pubKeyCredParams: Record<string, never>[];
                authenticatorSelection: Record<string, never>;
                attestation: string;
            };
        };
        /** @description Single-use codes shown once on confirmation. */
        SharedRecoveryCodes: {
            /**
             * @example [
             *       "abcde-23456-789ab-cdef0",
             *       "abcde-23456-789ab-cdef1",
             *       "abcde-23456-789ab-cdef2",
             *       "abcde-23456-789ab-cdef3",
             *       "abcde-23456-789ab-cdef4",
             *       "abcde-23456-789ab-cdef5",
             *       "abcde-23456-789ab-cdef6",
             *       "abcde-23456-789ab-cdef7",
             *       "abcde-23456-789ab-cdef8",
             *       "abcde-23456-789ab-cdef9"
             *     ]
             */
            recovery_codes: string[];
        };
        /** @description First proof for the pending secret. */
        SharedConfirmation: {
            totp_code: components["schemas"]["SharedAuthenticatorCode"];
        };
        /** @description Private setup material for the authenticator. */
        SharedProvisioning: {
            /**
             * Format: uri
             * @example otpauth://totp/Example:reader?secret=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
             */
            provisioning_uri: string;
            /**
             * Format: date-time
             * @example 2027-01-01T10:05:00Z
             */
            expires_at: string;
        };
        /** @description Supply exactly one authenticator or recovery code. */
        SharedCompletion: {
            challenge: components["schemas"]["SharedChallengeValue"];
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        SharedReplacement: {
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
            /** @example different example */
            new_password: string;
        };
        /** @description Password login input. */
        SharedCredentials: {
            email: components["schemas"]["SharedEmail"];
            /** @example synthetic example */
            password: string;
        };
        /**
         * @description At most 254 UTF-8 bytes before trimming whitespace.
         * @example reader@example.org
         */
        SharedEmail: string;
        /** @description Password signup input. */
        SharedRegistration: {
            invited_signup?: components["schemas"]["SharedInvitedSignup"];
            email: components["schemas"]["SharedEmail"];
            /** @example synthetic example */
            password: string;
        };
        SharedAPIKeyGrant: {
            key: components["schemas"]["SharedAPIKey"];
            /**
             * @description Copy once. Never log this value.
             * @example redacted
             */
            secret: string;
        };
        SharedAPIKey: {
            /** @example Reports */
            name: string;
            /** @example reports */
            scope: string;
            /**
             * Format: date-time
             * @example 2031-01-01T00:00:00Z
             */
            expires_at?: string;
            /**
             * Format: uuid
             * @example 54e54171-64ac-4739-a5b1-bb88ee9a78a3
             */
            id: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            created_at: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            updated_at: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            last_used_at?: string;
        };
        SharedAPIKeyInput: {
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
            /** @example Reports */
            name: string;
            /** @example reports */
            scope: string;
            /**
             * Format: date-time
             * @example 2031-01-01T00:00:00Z
             */
            expires_at?: string;
        };
        SharedAPIKeys: {
            items: components["schemas"]["SharedAPIKey"][];
            /**
             * @description Empty on the final page.
             * @example
             */
            next_cursor: string;
        };
        SharedUnlinkInput: {
            /** @example sso */
            provider: string;
            /**
             * @description Concrete issuer for Microsoft aliases. Required with the exact subject when unlinking an alias.
             * @example https://login.microsoftonline.com/aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa/v2.0
             */
            issuer?: string;
            /** @example member */
            subject: string;
            challenge?: components["schemas"]["SharedChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        SharedCredentialProvider: {
            /**
             * @description Alert Board requires true. Redeem the result from /account/return.
             * @default false
             * @example true
             */
            redirect: boolean;
            operation: components["schemas"]["SharedCredentialOperation"];
            /** @example sso */
            provider: string;
        };
        SharedCredentialIntent: {
            operation: components["schemas"]["SharedCredentialOperation"];
        };
        SharedProviderChoice: {
            /**
             * @description Alert Board requires true. Redeem the result from /account/return.
             * @default false
             * @example true
             */
            redirect: boolean;
            /** @example sso */
            provider: string;
        };
        SharedAccountMethods: {
            /** @example true */
            password_set: boolean;
            /** @example false */
            totp_enabled: boolean;
            /**
             * Format: int64
             * @example 0
             */
            recovery_codes_remaining: number;
            identities: {
                items: components["schemas"]["SharedLinkedIdentity"][];
                /** @example  */
                next_cursor: string;
            };
        };
        SharedLinkedIdentity: {
            provider: components["schemas"]["SharedSignInProvider"] | null;
            /**
             * @description Concrete issuer for Microsoft aliases. Required with the exact subject when unlinking an alias.
             * @example https://login.microsoftonline.com/aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa/v2.0
             */
            issuer?: string;
            /**
             * @description Supply this exact value and the configured provider ID to unlink.
             * @example person
             */
            subject: string;
            /** @example person@example.com */
            email: string | null;
            /**
             * Format: date-time
             * @example 2026-01-01T00:00:00Z
             */
            linked_at: string;
            /** @example true */
            removable: boolean;
        };
        SharedSignInProvider: {
            /**
             * @example oidc
             * @enum {string}
             */
            kind: "oidc" | "google" | "apple" | "microsoft" | "keycloak";
            /** @example work */
            id: string;
            /** @example Work */
            display_name: string;
        };
        SharedOfferedMethods: {
            /** @example true */
            password: boolean;
            /** @example true */
            passkey: boolean;
            /**
             * @example open
             * @enum {string}
             */
            signup_mode: "open" | "invitation_only" | "closed";
            /** @example false */
            signup: boolean;
            /** @example false */
            email_sign_in: boolean;
            /** @example false */
            password_reset: boolean;
            providers: components["schemas"]["SharedSignInProvider"][];
        };
        SharedProfile: {
            /** Format: uuid */
            account_id: string;
            email: string;
            display_name: string | null;
            /** Format: uuid */
            picture_version: string | null;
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
        /** @description Check the address and organization list again before retrying. */
        DeletionRefused: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["SharedProblem"] & {
                    /**
                     * @example deletion_refused
                     * @enum {string}
                     */
                    code: "deletion_refused";
                    /**
                     * @example last_owner
                     * @enum {string}
                     */
                    reason: "last_owner" | "organizations_changed" | "address_unconfirmed";
                };
            };
        };
        /**
         * @description 400 invalid input, 401 invalid credentials or session, 403 forbidden,
         *     404 unknown route, 405 wrong method, 409 duplicate, enrollment or last sign-in method conflict, 413 too large,
         *     410 stale provider result, 415 wrong content type, 429 throttled,
         *     500 internal failure, 502 provider failure.
         */
        SharedError: {
            headers: {
                /**
                 * @description A direct OIDC callback clears the proof with Max-Age=0 and past Expires
                 *     only if it consumed the matching attempt. A passkey finish clears
                 *     the ceremony cookie after the Origin check succeeds.
                 */
                "Set-Cookie"?: string;
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["SharedProblem"];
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
        /** @description Exact trusted HTTPS origin without a trailing slash. */
        SharedOrigin: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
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
    exportMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The export. No cache may keep it. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AccountExport"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    getDeletionImpact: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The organizations. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeletionImpact"];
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
    getWindkraftAutomation: {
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
            /** @description The current settings. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WindkraftAutomation"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
        };
    };
    putWindkraftAutomation: {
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
                "application/json": components["schemas"]["WindkraftAutomation"];
            };
        };
        responses: {
            /** @description The settings changed. */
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
            413: components["responses"]["Problem"];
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
    setJudgmentLanguage: {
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
                 *       "judgment_language": "de-DE"
                 *     }
                 */
                "application/json": {
                    judgment_language: components["schemas"]["JudgmentLanguage"];
                };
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
    listWindkraftProjects: {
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
                "application/json": components["schemas"]["WindkraftCredentials"];
            };
        };
        responses: {
            /** @description The available projects. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WindkraftProjects"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            502: components["responses"]["Problem"];
        };
    };
    addWindkraftTarget: {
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
                "application/json": components["schemas"]["WindkraftTargetCreate"];
            };
        };
        responses: {
            /** @description The saved target. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Target"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            502: components["responses"]["Problem"];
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
    receiveOpsgenie: {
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
                 *       "alias": "quota",
                 *       "message": "Quota exceeded"
                 *     }
                 */
                "application/json": {
                    message: string;
                    alias: string;
                    description?: string;
                    source?: string;
                    /** @enum {string} */
                    priority?: "P1" | "P2" | "P3" | "P4" | "P5";
                    tags?: string[];
                    /** @description Keys and values together can have up to 8000 characters. */
                    details?: {
                        [key: string]: string;
                    };
                };
            };
        };
        responses: {
            /** @description Accepted. Deleting an unknown or resolved alias also succeeds. */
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
            500: components["responses"]["Problem"];
        };
    };
    resolveOpsgenie: {
        parameters: {
            query: {
                /** @example alias */
                identifierType: "alias";
            };
            header?: never;
            path: {
                /** @example quota */
                alias: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Accepted. Deleting an unknown or resolved alias also succeeds. */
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
            500: components["responses"]["Problem"];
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
    getProfile: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "display_name": "Ada",
                     *       "picture_version": null
                     *     }
                     */
                    "application/json": components["schemas"]["SharedProfile"];
                };
            };
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    setDisplayName: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "display_name": "Ada"
                 *     }
                 */
                "application/json": {
                    display_name: string | null;
                };
            };
        };
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "display_name": "Ada",
                     *       "picture_version": null
                     *     }
                     */
                    "application/json": components["schemas"]["SharedProfile"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    putPicture: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "image/jpeg": string;
                "image/png": string;
                "image/webp": string;
            };
        };
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "display_name": "Ada",
                     *       "picture_version": "01945000-1234-7001-8000-012345678902"
                     *     }
                     */
                    "application/json": components["schemas"]["SharedProfile"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    deletePicture: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "display_name": "Ada",
                     *       "picture_version": null
                     *     }
                     */
                    "application/json": components["schemas"]["SharedProfile"];
                };
            };
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    getPicture: {
        parameters: {
            query?: never;
            header?: {
                /**
                 * @description Revalidate a cached version.
                 * @example "01945000-1234-7000-8000-012345678901"
                 */
                "If-None-Match"?: string;
            };
            path: {
                /**
                 * @description Value returned by the profile.
                 * @example 01945000-1234-7000-8000-012345678901
                 */
                account_id: string;
                /**
                 * @description Value returned by the profile.
                 * @example 01945000-1234-7000-8000-012345678901
                 */
                picture_version: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current JPEG with nosniff. */
            200: {
                headers: {
                    "X-Content-Type-Options"?: string;
                    /** @description Quoted picture version */
                    ETag?: string;
                    "Cache-Control"?: string;
                    Vary?: string;
                    [name: string]: unknown;
                };
                content: {
                    "image/jpeg": string;
                };
            };
            /** @description Authorized cached version still current. */
            304: {
                headers: {
                    "X-Content-Type-Options"?: string;
                    /** @description Quoted picture version */
                    ETag?: string;
                    "Cache-Control"?: string;
                    Vary?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    signInMethods: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Show available sign-in methods. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "password": false,
                     *       "passkey": false,
                     *       "signup": false,
                     *       "signup_mode": "closed",
                     *       "password_reset": false,
                     *       "email_sign_in": false,
                     *       "providers": [
                     *         {
                     *           "id": "work",
                     *           "display_name": "Work",
                     *           "kind": "oidc"
                     *         }
                     *       ]
                     *     }
                     */
                    "application/json": components["schemas"]["SharedOfferedMethods"];
                };
            };
            500: components["responses"]["SharedError"];
        };
    };
    accountSignInMethods: {
        parameters: {
            query?: {
                /**
                 * @description Maximum number of identities to return.
                 * @example 10
                 */
                limit?: number;
                /**
                 * @description Use the nonempty next_cursor from the previous page.
                 * @example aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
                 */
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Inspect your sign-in methods. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "password_set": false,
                     *       "totp_enabled": true,
                     *       "recovery_codes_remaining": 8,
                     *       "identities": {
                     *         "items": [
                     *           {
                     *             "provider": {
                     *               "id": "work",
                     *               "display_name": "Work",
                     *               "kind": "oidc"
                     *             },
                     *             "subject": "person",
                     *             "email": "person@example.com",
                     *             "linked_at": "2026-01-01T00:00:00Z",
                     *             "removable": false
                     *           }
                     *         ],
                     *         "next_cursor": ""
                     *       }
                     *     }
                     */
                    "application/json": components["schemas"]["SharedAccountMethods"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    getDeletion: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current deletion state. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedDeletionStatus"];
                };
            };
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    deleteAccount: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply the current password or a deletion challenge, any required second factor and the ID of every organization that is deleted with the account, as `getDeletionImpact` lists them. Any other set gets 409 and deletes nothing. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["ConfirmedDeletion"];
            };
        };
        responses: {
            /** @description Read status. The link is queued or the account is disabled and cleanup is pending. */
            202: {
                headers: {
                    /** @description Only for accepted. Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedDeletionResult"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            409: components["responses"]["DeletionRefused"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    withdrawDeletion: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description No link is live. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    previewDeletion: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "token": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
                 *     }
                 */
                "application/json": components["schemas"]["SharedConfirmEmailInput"];
            };
        };
        responses: {
            /** @description The link is live. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedDeletionPreview"];
                };
            };
            400: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    confirmDeletion: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "token": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
                 *     }
                 */
                "application/json": components["schemas"]["SharedConfirmEmailInput"];
            };
        };
        responses: {
            /** @description Account disabled and cleanup pending. No cookies change. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedDeletionResult"];
                };
            };
            400: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            409: components["responses"]["DeletionRefused"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    requestEmailConfirmation: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Request accepted. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    confirmEmail: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedConfirmEmailInput"];
            };
        };
        responses: {
            /** @description Link consumed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    beginDeletionPasskey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Start a passkey assertion for deletion. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly SameSite=Strict path / ceremony cookie. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedRequestOptions"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    finishDeletionPasskey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description PublicKeyCredential.toJSON() up to 65536 bytes. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAssertion"];
            };
        };
        responses: {
            /** @description Submit the challenge to DeleteAccount before expiry. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedChallenge"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    startDeletionOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedProviderChoice"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute HttpOnly browser proof at / with SameSite=Lax and Secure on HTTPS. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAuthorization"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    beginCredentialPasskey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply proof for this operation. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedCredentialIntent"];
            };
        };
        responses: {
            /** @description Start a passkey assertion for a credential change. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly SameSite=Strict path / ceremony cookie. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedRequestOptions"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    finishCredentialPasskey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description PublicKeyCredential.toJSON() up to 65536 bytes. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAssertion"];
            };
        };
        responses: {
            /** @description Submit the challenge with the intended change before expiry. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedChallenge"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    startCredentialOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedCredentialProvider"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute HttpOnly browser proof at / with SameSite=Lax and Secure on HTTPS. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAuthorization"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    regenerateRecoveryCodes: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Replace all codes for an active enrollment. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedCredentialProof"];
            };
        };
        responses: {
            /** @description Save these codes now. They appear once. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedRecoveryCodes"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    unlinkOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Keep at least one usable sign-in method. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedUnlinkInput"];
            };
        };
        responses: {
            /** @description Identity removed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    listAPIKeys: {
        parameters: {
            query?: {
                /**
                 * @description Maximum number of keys to return.
                 * @example 10
                 */
                limit?: number;
                /**
                 * @description The nonempty next_cursor from the previous page.
                 * @example 54e54171-64ac-4739-a5b1-bb88ee9a78a3
                 */
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page of public metadata. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAPIKeys"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    createAPIKey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAPIKeyInput"];
            };
        };
        responses: {
            /** @description Public metadata and the one-time bearer. */
            201: {
                headers: {
                    /** @description Prevent storage of the secret. */
                    "Cache-Control"?: "no-store";
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAPIKeyGrant"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    revokeAPIKey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path: {
                /**
                 * @description Key UUID.
                 * @example 54e54171-64ac-4739-a5b1-bb88ee9a78a3
                 */
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description No matching active key remains for this account. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    signup: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Email and a new password. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedRegistration"];
            };
        };
        responses: {
            /** @description Account created with its first session. */
            201: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccount"];
                };
            };
            400: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            410: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    login: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Registered email and password. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedCredentials"];
            };
        };
        responses: {
            /** @description Signed in with fresh cookies. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccount"];
                };
            };
            /** @description Complete within five minutes. No cookies are set. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedChallenge"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    currentAccount: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current public identity. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccount"];
                };
            };
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Session revoked. */
            204: {
                headers: {
                    /** @description Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    changePassword: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description New password and optional proof. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedReplacement"];
            };
        };
        responses: {
            /** @description Password replaced and sessions revoked. */
            204: {
                headers: {
                    /** @description Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    completeLogin: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Spend one proof and the challenge together. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedCompletion"];
            };
        };
        responses: {
            /** @description Signed in with fresh cookies. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccount"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    beginTOTP: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply proof for this operation. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedCredentialProof"];
            };
        };
        responses: {
            /** @description Confirm in this session within ten minutes. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedProvisioning"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    confirmTOTP: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Spend the first step and revoke other sessions. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedConfirmation"];
            };
        };
        responses: {
            /** @description Save these codes now. They appear once. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedRecoveryCodes"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    disableTOTP: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Retire the current factor. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedCredentialProof"];
            };
        };
        responses: {
            /** @description Enrollment retired. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    beginRegistration: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply proof for this operation. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedCredentialProof"];
            };
        };
        responses: {
            /** @description Start passkey registration. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly SameSite=Strict path / ceremony cookie. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedCreationOptions"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    finishRegistration: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description PublicKeyCredential.toJSON() up to 65536 bytes. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAttestation"];
            };
        };
        responses: {
            /** @description Register a passkey. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedPasskey"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    beginPasskeyLogin: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Start discoverable sign-in. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly SameSite=Strict path / ceremony cookie. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedRequestOptions"];
                };
            };
            400: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    finishPasskeyLogin: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description PublicKeyCredential.toJSON() up to 65536 bytes. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAssertion"];
            };
        };
        responses: {
            /** @description Sign in with a passkey. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccount"];
                };
            };
            /** @description Complete the challenge within five minutes. No session cookies. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedChallenge"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    listPasskeys: {
        parameters: {
            query?: {
                /**
                 * @description Maximum number of passkeys to return.
                 * @example 10
                 */
                limit?: number;
                /**
                 * @description Use the nonempty next_cursor from the previous page.
                 * @example AQID
                 */
                cursor?: components["schemas"]["SharedCredentialID"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description List your passkeys. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedPasskeys"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    removePasskey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path: {
                /** @description Unpadded base64url credential ID. */
                credentialId: components["schemas"]["SharedCredentialID"];
            };
            cookie?: never;
        };
        /** @description Supply proof for this operation. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedCredentialProof"];
            };
        };
        responses: {
            /** @description Remove a passkey. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            404: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    startOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedProviderLogin"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute HttpOnly browser proof at / with SameSite=Lax and Secure on HTTPS. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAuthorization"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            410: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    startOIDCLink: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedLinkInput"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute HttpOnly browser proof at / with SameSite=Lax and Secure on HTTPS. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAuthorization"];
                };
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
        };
    };
    takeOIDCResult: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["SharedOrigin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description ID from this tab's start. */
        requestBody: {
            content: {
                "application/json": {
                    /**
                     * Format: uuid
                     * @example 01942ae0-65ad-7111-8111-123456789abc
                     */
                    attempt_id: string;
                };
            };
        };
        responses: {
            /** @description Signed in or signed up. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccount"];
                };
            };
            /** @description Second factor required for login or proof for a pending action. Only credential includes operation. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedReturnChallenge"];
                };
            };
            /** @description Linked identity. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["SharedError"];
            401: components["responses"]["SharedError"];
            403: components["responses"]["SharedError"];
            409: components["responses"]["SharedError"];
            410: components["responses"]["SharedError"];
            413: components["responses"]["SharedError"];
            415: components["responses"]["SharedError"];
            429: components["responses"]["SharedError"];
            500: components["responses"]["SharedError"];
            502: components["responses"]["SharedError"];
        };
    };
    oidcCallback: {
        parameters: {
            query: {
                /** @description Authorization response state. */
                state: string;
                /** @description Authorization response code from the configured provider. */
                code?: string;
                /** @description Authorization response error. */
                error?: string;
            };
            header?: never;
            path: {
                /** @description Provider selected at start. */
                provider: "sso";
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Follow with GET and redeem from the landing page. */
            303: {
                headers: {
                    /** @description The page of the web app, without query or fragment. */
                    Location?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            500: components["responses"]["SharedError"];
        };
    };
}
