---
title: alert-board
description: An HTTP API described by an OpenAPI file, with a web app in English and German, this documentation and container images.
icon: lucide:house
---

alert-board is an HTTP API with a web app. The API has one operation, `GET /api/v1/hello`, which returns a greeting. The web app calls it through a TypeScript client that `task generate:web-client` writes from `api/openapi.yaml`.

- [Run the service](/getting-started/run-the-service) on your machine and greet a name from the web app.
- The [API reference](/api) lists every operation of `api/openapi.yaml`.
