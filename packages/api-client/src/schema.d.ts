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
    "/v1/organizations/{organization_id}/alerts": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
    "/v1/organizations/{organization_id}/sources": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        get?: never;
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace the token of a source
         * @description The old token stops working at once. The new one is shown only this once.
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
                /** @description The organization. */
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        get?: never;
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace the ping address
         * @description The old address stops working at once. The new one is shown only this once.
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
                /** @description The organization. */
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                channel_id: components["parameters"]["channel_id"];
            };
            cookie?: never;
        };
        get?: never;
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
            };
            cookie?: never;
        };
        /**
         * List API tokens
         * @description The tokens that may read the organization, without their values. Revoked tokens stay in the list.
         */
        get: operations["listTokens"];
        put?: never;
        /**
         * Create an API token
         * @description The answer holds the token. It is shown only this once.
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
                /** @description The organization. */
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
        /** @description An error as in RFC 9457. */
        Problem: {
            title: string;
            status: number;
            /**
             * @description The stable name of the error.
             * @enum {string}
             */
            code: "invalid_request" | "unauthenticated" | "forbidden" | "not_found" | "method_not_allowed" | "conflict" | "too_large" | "rate_limited" | "channel_failed" | "unavailable" | "internal";
            detail?: string;
        };
        Me: {
            /** Format: uuid */
            id: string;
            email?: string;
            name?: string;
            organizations: components["schemas"]["Organization"][];
        };
        Organization: {
            /** Format: uuid */
            id: string;
            name: string;
            /** @enum {string} */
            role: "owner" | "admin" | "member";
        };
        OrganizationList: {
            items: components["schemas"]["Organization"][];
            next_cursor?: string;
        };
        /**
         * @description How bad the source says it is. `critical` needs a person soon, `warning` should be looked at,
         *     `info` is for information, `unknown` means the source gave no severity that alert-board knows.
         * @enum {string}
         */
        Severity: "critical" | "warning" | "info" | "unknown";
        /**
         * @description `open` means the source reports the problem now. `resolved` means the source said it is over
         *     or a person resolved it. `stale` means the source no longer reports it, which does not show
         *     that it is solved.
         * @enum {string}
         */
        AlertState: "open" | "resolved" | "stale";
        /**
         * @description How an episode ended. `resolved` by the source, `manual` by a person, `stale` because it was
         *     no longer reported, `removed` because its source or Heartbeat was deleted or paused.
         * @enum {string}
         */
        Ending: "resolved" | "manual" | "stale" | "removed";
        /** @description Who reports the alert. */
        AlertSource: {
            /** @enum {string} */
            kind: "alertmanager" | "uptime_kuma" | "heartbeat";
            /**
             * Format: uuid
             * @description The source or the Heartbeat.
             */
            id: string;
            name: string;
        };
        Alert: {
            /** Format: uuid */
            id: string;
            source: components["schemas"]["AlertSource"];
            /** @description A short line from the source. */
            title: string;
            /** @description More text from the source. May be empty. */
            description: string;
            severity: components["schemas"]["Severity"];
            state: components["schemas"]["AlertState"];
            /** @description Names and values that the source attached, for example `instance` or `namespace`. */
            labels: {
                [key: string]: string;
            };
            /** @description A page of the source about the problem. */
            link?: string;
            /**
             * Format: date-time
             * @description Since when the current or last episode runs.
             */
            started_at: string;
            /**
             * Format: date-time
             * @description When the last episode ended. Absent while open.
             */
            ended_at?: string;
            /**
             * Format: date-time
             * @description When the source last reported the alert.
             */
            last_seen_at: string;
            /**
             * Format: int64
             * @description Goes up with every change of state or content, so a reader can tell which state it saw.
             */
            revision: number;
        };
        /** @description One time the problem lasted. */
        Episode: {
            /** Format: uuid */
            id: string;
            /** Format: date-time */
            started_at: string;
            /** Format: date-time */
            ended_at?: string;
            ending?: components["schemas"]["Ending"];
        };
        AlertDetail: components["schemas"]["Alert"] & {
            episodes: components["schemas"]["Episode"][];
        };
        AlertList: {
            items: components["schemas"]["Alert"][];
            next_cursor?: string;
        };
        /** @enum {string} */
        SourceKind: "alertmanager" | "uptime_kuma";
        Source: {
            /** Format: uuid */
            id: string;
            kind: components["schemas"]["SourceKind"];
            name: string;
            /** @description Whether alerts of this source send messages. */
            notify: boolean;
            /** @description An alert that is not repeated for this long ends as stale. Monitors of Uptime Kuma never go stale. */
            stale_after_hours: number;
            /** @description Where the source delivers. */
            intake_url: string;
            /**
             * Format: date-time
             * @description Absent while the source never delivered.
             */
            last_delivery_at?: string;
            /** Format: date-time */
            created_at: string;
        };
        SourceSecret: {
            source: components["schemas"]["Source"];
            /** @description The bearer token of the source. Shown only this once. */
            token: string;
        };
        SourceCreate: {
            kind: components["schemas"]["SourceKind"];
            name: string;
            /** @default false */
            notify: boolean;
            /** @default 24 */
            stale_after_hours: number;
        };
        SourceUpdate: {
            name?: string;
            notify?: boolean;
            stale_after_hours?: number;
        };
        SourceList: {
            items: components["schemas"]["Source"][];
            next_cursor?: string;
        };
        /**
         * @description `waiting` for the first ping, `up` while pings arrive in time, `down` when a ping is missing,
         *     `paused` when a person switched it off.
         * @enum {string}
         */
        HeartbeatState: "waiting" | "up" | "down" | "paused";
        Heartbeat: {
            /** Format: uuid */
            id: string;
            name: string;
            /** @description How often the service pings. */
            interval_seconds: number;
            /** @description How late a ping may be. */
            grace_seconds: number;
            state: components["schemas"]["HeartbeatState"];
            /** Format: date-time */
            last_ping_at?: string;
            /**
             * Format: date-time
             * @description The next ping is missed after this time.
             */
            deadline_at?: string;
            /** Format: date-time */
            created_at: string;
        };
        HeartbeatSecret: {
            heartbeat: components["schemas"]["Heartbeat"];
            /** @description The address to call. It holds a secret and is shown only this once. */
            ping_url: string;
        };
        HeartbeatCreate: {
            name: string;
            interval_seconds: number;
            grace_seconds: number;
        };
        HeartbeatUpdate: {
            name?: string;
            interval_seconds?: number;
            grace_seconds?: number;
            paused?: boolean;
        };
        HeartbeatList: {
            items: components["schemas"]["Heartbeat"][];
            next_cursor?: string;
        };
        /** @enum {string} */
        Language: "en-US" | "de-DE";
        Channel: {
            /** Format: uuid */
            id: string;
            /** @enum {string} */
            kind: "telegram";
            name: string;
            chat_id: string;
            language: components["schemas"]["Language"];
            /** @description Why the newest message that failed did not arrive. */
            last_error?: string;
            /** Format: date-time */
            last_error_at?: string;
            /** Format: date-time */
            created_at: string;
        };
        ChannelCreate: {
            name: string;
            chat_id: string;
            language: components["schemas"]["Language"];
            bot_token: string;
        };
        ChannelUpdate: {
            name?: string;
            chat_id?: string;
            language?: components["schemas"]["Language"];
            bot_token?: string;
        };
        ChannelList: {
            items: components["schemas"]["Channel"][];
            next_cursor?: string;
        };
        Token: {
            /** Format: uuid */
            id: string;
            name: string;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            last_used_at?: string;
            /** Format: date-time */
            revoked_at?: string;
        };
        TokenSecret: {
            token: components["schemas"]["Token"];
            /** @description The bearer token. Shown only this once. */
            value: string;
        };
        TokenCreate: {
            name: string;
        };
        TokenList: {
            items: components["schemas"]["Token"][];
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
    };
    parameters: {
        /** @description The organization. */
        organization_id: string;
        alert_id: string;
        source_id: string;
        heartbeat_id: string;
        channel_id: string;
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
                /** @example k3n9 */
                state?: string;
                /** @example 9d1f */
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
                /** @description The organization. */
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
        };
    };
    getAlert: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    resolveAlert: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
                /** @description The organization. */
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
            404: components["responses"]["Problem"];
        };
    };
    createSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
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
        };
    };
    deleteSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    updateSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    replaceSourceToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                source_id: components["parameters"]["source_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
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
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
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
                /** @description The organization. */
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
            404: components["responses"]["Problem"];
        };
    };
    createHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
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
        };
    };
    deleteHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    updateHeartbeat: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    replaceHeartbeatToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
                heartbeat_id: components["parameters"]["heartbeat_id"];
            };
            cookie?: never;
        };
        requestBody?: never;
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
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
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
                /** @description The organization. */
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
            404: components["responses"]["Problem"];
        };
    };
    createChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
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
        };
    };
    deleteChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    updateChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
        };
    };
    testChannel: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
                /** @description The organization. */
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
                /** @description The organization. */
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
                /** @description The organization. */
                organization_id: components["parameters"]["organization_id"];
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
                /** @description The organization. */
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
        };
    };
}
