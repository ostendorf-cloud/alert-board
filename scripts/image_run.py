# SPDX-License-Identifier: Elastic-2.0
"""Builds the API image and runs it as hardened as a user can.

The check fails when the image has a shell, runs as root, lacks a label, does not start with a
read-only file system and all capabilities dropped, does not answer its health check, or does not
stop with exit code 0 on SIGTERM. The server needs a database, so the check starts a PostgreSQL in
a network of its own, migrates it with the image and then runs the server with its ports published
on the loopback address. It reads real answers: the probes, that the API refuses a request without
a sign-in, the metrics and the request ID header.

The check also starts the documented Compose stack and checks readiness, the web app and sign-in.

Usage:
    python scripts/image_run.py "<compose command>"

The container engine is the first word of the Compose command.
"""

from __future__ import annotations

import json
import os
import shlex
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request
import uuid
from collections.abc import Callable, Mapping, Sequence
from contextlib import ExitStack
from http.client import HTTPConnection, HTTPException
from pathlib import Path
from urllib.parse import urlsplit

from compose_images import postgres_image

ROOT = Path(__file__).resolve().parent.parent
PROGRAM = "alert-board"
IMAGE = f"localhost/{PROGRAM}-api:check"
HTTP_PORT = 8080
METRICS_PORT = 9090
REQUIRED_LABELS = (
    "org.opencontainers.image.title",
    "org.opencontainers.image.source",
    "org.opencontainers.image.licenses",
    "org.opencontainers.image.version",
    "org.opencontainers.image.revision",
)
HEALTH_WAIT_SECONDS = 20
NETWORK = f"{PROGRAM}-check"
DATABASE = f"{PROGRAM}-check-postgres"
# The settings the server needs to start. The values are made up: the check signs nobody in.
SETTINGS = {
    "API_DATABASE_URL": f"postgres://board_runtime:board_runtime@{DATABASE}:5432/alertboard?sslmode=disable",
    "API_PUBLIC_URL": "http://localhost:8080",
    "API_APP_URL": "http://localhost:3000",
    "API_ALLOWED_HOSTS": "127.0.0.1",
    "API_OIDC_ISSUER": "http://localhost:1",
    "API_OIDC_CLIENT_ID": "check",
    "API_OIDC_CLIENT_SECRET": "check",
    "API_ALLOWED_EMAILS": "user@example.com",
    "API_SECRETS_ENCRYPTION_KEY": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
    "API_TOTP_KEY": "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=",
}


def engine_of(compose: str) -> str:
    """Returns the container engine, the first word of the Compose command."""
    return shlex.split(compose)[0]


def build_command(engine: str) -> list[str]:
    """The build of the image, from the root of the repository."""
    return [engine, "build", "--file", "build/api/Containerfile", "--tag", IMAGE, "."]


def hardened_run_command(
    engine: str, container: str, image: str, arguments: Sequence[str] = ()
) -> list[str]:
    """Runs the image detached, read-only and without capabilities, with its ports published."""
    command = [
        engine, "run", "--detach", "--name", container, "--read-only",
        "--cap-drop=ALL", "--security-opt=no-new-privileges", "--network", NETWORK,
    ]  # fmt: skip
    if engine.endswith("podman"):
        # Podman mounts a tmpfs under a read-only root by default. Docker does not.
        command.insert(command.index("--read-only") + 1, "--read-only-tmpfs=false")
    settings = SETTINGS
    if list(arguments) == ["migrate"]:
        settings = {
            "API_DATABASE_URL": f"postgres://alertboard:alertboard@{DATABASE}:5432/alertboard?sslmode=disable",
            "API_DATABASE_RUNTIME_ROLE": "board_runtime",
        }
    for key, value in settings.items():
        command += ["--env", f"{key}={value}"]
    command += [
        "--publish",
        f"127.0.0.1::{HTTP_PORT}",
        "--publish",
        f"127.0.0.1::{METRICS_PORT}",
    ]
    return [*command, image, *arguments]


def database_command(engine: str, database_image: str) -> list[str]:
    return [
        engine, "run", "--detach", "--name", DATABASE, "--network", NETWORK,
        "--env", "POSTGRES_USER=alertboard", "--env", "POSTGRES_PASSWORD=alertboard",
        "--env", "POSTGRES_DB=alertboard", database_image,
    ]  # fmt: skip


def image_findings(config: Mapping[str, object]) -> list[str]:
    """Findings in the configuration of an image, as `podman image inspect` shows it."""
    findings = []
    if config.get("User") != "65532:65532":
        findings.append(f"the image runs as {config.get('User')!r}, want '65532:65532'")
    if config.get("Entrypoint") != [f"/{PROGRAM}"]:
        findings.append(f"the entrypoint is {config.get('Entrypoint')!r}, want ['/{PROGRAM}']")
    labels = config.get("Labels") or {}
    if not isinstance(labels, dict):
        labels = {}
    findings += [f"the label {name} is missing" for name in REQUIRED_LABELS if not labels.get(name)]
    return findings


def container_findings(inspect: Mapping[str, object]) -> list[str]:
    """Findings in the way a container was started. Dropped capabilities leave none in the sets."""
    host = inspect.get("HostConfig")
    if not isinstance(host, dict):
        return ["the container has no HostConfig"]
    findings = []
    if host.get("ReadonlyRootfs") is not True:
        findings.append("the root file system is writable")
    if inspect.get("EffectiveCaps") or inspect.get("BoundingCaps"):
        findings.append("the container holds capabilities")
    if "no-new-privileges" not in [
        str(option).split(":")[0].split("=")[0] for option in host.get("SecurityOpt") or []
    ]:
        findings.append("the container may gain privileges")
    return findings


def answer_findings(
    health: tuple[int, str],
    ready: tuple[int, str],
    anonymous: tuple[int, str],
    post: int,
    metrics: tuple[int, str],
    request_id: str | None,
) -> list[str]:
    """Findings in the answers of a published container."""
    findings = []
    if health[0] != 200 or '"ok"' not in health[1]:
        findings.append(f"/healthz answers {health[0]} {health[1]!r}")
    if ready[0] != 200 or '"ready"' not in ready[1]:
        findings.append(f"/readyz answers {ready[0]} {ready[1]!r}")
    if anonymous[0] != 401 or "unauthenticated" not in anonymous[1]:
        findings.append(f"/v1/me without a sign-in answers {anonymous[0]} {anonymous[1]!r}")
    if post != 405:
        findings.append(f"POST /healthz answers {post}, want 405")
    if metrics[0] != 200 or "http_server_request_duration_seconds_count" not in metrics[1]:
        findings.append(f"/metrics answers {metrics[0]} without the request counter")
    if not request_id:
        findings.append("the answer has no X-Request-ID header")
    return findings


def run(command: Sequence[str], check: bool = True) -> subprocess.CompletedProcess[str]:
    """Runs a command in the repository and returns its output."""
    print("+", " ".join(command), flush=True)
    result = subprocess.run(  # noqa: S603
        list(command), cwd=ROOT, check=False, text=True, capture_output=True
    )
    if check and result.returncode != 0:
        raise RuntimeError(f"{command[0]} failed ({result.returncode}): {result.stderr.strip()}")
    return result


def inspect_json(engine: str, kind: str, name: str) -> dict[str, object]:
    data = json.loads(run([engine, kind, "inspect", name]).stdout)
    if not isinstance(data, list) or not data:
        raise RuntimeError(f"{kind} inspect {name} returned no data")
    return data[0]


def wait_healthy(engine: str, container: str) -> None:
    """Polls the health command of the binary inside the container."""
    deadline = time.monotonic() + HEALTH_WAIT_SECONDS
    while time.monotonic() < deadline:
        if (
            run([engine, "exec", container, f"/{PROGRAM}", "healthcheck"], check=False).returncode
            == 0
        ):
            return
        time.sleep(0.5)
    logs = run([engine, "logs", container], check=False)
    raise RuntimeError(
        f"{container} is not healthy after {HEALTH_WAIT_SECONDS}s\n{logs.stdout}{logs.stderr}"
    )


def fetch(url: str, method: str = "GET") -> tuple[int, dict[str, str], str]:
    request = urllib.request.Request(url, method=method)  # noqa: S310
    try:
        with urllib.request.urlopen(request, timeout=5) as response:  # noqa: S310
            return response.status, dict(response.headers), response.read().decode()
    except urllib.error.HTTPError as error:
        return error.code, dict(error.headers), error.read().decode()


def published_address(engine: str, container: str, port: int) -> str:
    return run([engine, "port", container, f"{port}/tcp"]).stdout.split()[0]


def stop_and_check_exit(engine: str, container: str) -> list[str]:
    run([engine, "stop", "--time", "15", container])
    state = inspect_json(engine, "container", container).get("State")
    code = state.get("ExitCode") if isinstance(state, dict) else None
    return [] if code == 0 else [f"{container} exited with {code} on SIGTERM"]


def check_published(engine: str, container: str) -> list[str]:
    """Reads real answers from an image that publishes its ports."""
    base = f"http://{published_address(engine, container, HTTP_PORT)}"
    metrics_base = f"http://{published_address(engine, container, METRICS_PORT)}"
    health = fetch(base + "/healthz")
    return answer_findings(
        (health[0], health[2]),
        fetch(base + "/readyz")[::2],
        fetch(base + "/v1/me")[::2],
        fetch(base + "/healthz", "POST")[0],
        fetch(metrics_base + "/metrics")[::2],
        {k.lower(): v for k, v in health[1].items()}.get("x-request-id"),
    )


def check_image(engine: str, image: str, database_image: str) -> list[str]:
    """Runs the image against a database of its own."""
    findings = image_findings(_config(inspect_json(engine, "image", image)))
    shell = run(
        [engine, "run", "--rm", "--entrypoint", "/bin/sh", image, "-c", "true"], check=False
    )
    if shell.returncode == 0:
        findings.append("the image has a shell")
    container = f"{PROGRAM}-check-api"
    migration = f"{PROGRAM}-check-migrate"
    cleanup = [
        [engine, "rm", "--force", "--volumes", container, migration, DATABASE],
        [engine, "network", "rm", NETWORK],
    ]
    for command in cleanup:
        run(command, check=False)
    try:
        run([engine, "network", "create", NETWORK])
        run(database_command(engine, database_image))
        deadline = time.monotonic() + HEALTH_WAIT_SECONDS
        while run(
            [engine, "exec", DATABASE, "pg_isready", "-h", "127.0.0.1", "-U", "alertboard"],
            check=False,
        ).returncode:
            if time.monotonic() >= deadline:
                raise RuntimeError("database did not start")
            time.sleep(0.5)
        run(
            [
                engine,
                "exec",
                DATABASE,
                "psql",
                "-U",
                "alertboard",
                "-c",
                "CREATE ROLE board_runtime LOGIN PASSWORD 'board_runtime'",
            ]
        )
        run(hardened_run_command(engine, migration, image, ["migrate"]))
        if run([engine, "wait", migration]).stdout.strip() != "0":
            logs = run([engine, "logs", migration], check=False)
            raise RuntimeError(f"the migration failed\n{logs.stdout}{logs.stderr}")
        run(hardened_run_command(engine, container, image))
        wait_healthy(engine, container)
        findings += container_findings(inspect_json(engine, "container", container))
        findings += check_published(engine, container)
        findings += stop_and_check_exit(engine, container)
    finally:
        for command in cleanup:
            run(command, check=False)
    return findings


def _config(inspected: Mapping[str, object]) -> Mapping[str, object]:
    config = inspected.get("Config")
    return config if isinstance(config, dict) else {}


PORTS = {
    "HTTP_PORT": 8080,
    "WEB_PORT": 3000,
    "STUB_PORT": 8090,
    "POSTGRES_PORT": 5432,
    "METRICS_PORT": 9090,
    "LANDING_PORT": 3200,
    "DOCS_PORT": 3100,
}


# The web app forwards it to the API, so it also proves that both have one address.
SIGN_IN_PATH = "/v1/sessions/oidc/start"


def compose_environment() -> dict[str, str]:
    # Keep local settings and other Compose projects out of this check.
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.startswith(("API_", "COMPOSE_"))
        and k not in PORTS
        and k not in {"STUB_ISSUER", "IMPRINT_URL", "PRIVACY_URL"}
    }
    env["COMPOSE_PROJECT_NAME"] = f"{PROGRAM}-check-{uuid.uuid4().hex}"
    env["COMPOSE_DISABLE_ENV_FILE"] = "1"
    # Hold the sockets together so the OS cannot pick the same port twice.
    with ExitStack() as stack:
        for name in PORTS:
            sock = stack.enter_context(socket.socket())
            sock.bind(("127.0.0.1", 0))
            env[name] = str(sock.getsockname()[1])
    return env


def compose_command(compose: str, action: str) -> list[str]:
    args = shlex.split(compose)
    # A CLI project name would override the disposable project even during cleanup.
    if any(arg.startswith(("-p", "--project-name")) for arg in args):
        raise RuntimeError("Remove the project name from the Compose command")
    return [
        *args,
        "--profile",
        "app",
        action,
        *(["--build", "--detach"] if action == "up" else ["--volumes"]),
    ]


def probe(url: str) -> tuple[int, str]:
    """Reads one address. A sign-in is started like the web app does it, and only the address of
    the provider is returned, never the query with its one-time values."""
    target = urlsplit(url)
    connection = HTTPConnection(target.netloc, timeout=3)
    try:
        if target.path != SIGN_IN_PATH:
            connection.request("GET", target.path)
            with connection.getresponse() as response:
                return response.status, response.read(4096).decode(errors="replace")
        headers = {
            "Content-Type": "application/json",
            "Origin": f"{target.scheme}://{target.netloc}",
        }
        body = json.dumps({"provider": "sso", "redirect": True})
        connection.request("POST", target.path, body, headers)
        with connection.getresponse() as response:
            answer = json.loads(response.read(4096)) if response.status == 200 else {}
            return response.status, str(answer.get("authorization_url", "")).partition("?")[0]
    finally:
        connection.close()


def wait_for_stack(
    env: Mapping[str, str],
    request: Callable[[str], tuple[int, str]] = probe,
    clock: Callable[[], float] = time.monotonic,
    sleep: Callable[[float], None] = time.sleep,
) -> None:
    def origin(key: str) -> str:
        return f"http://localhost:{env.get(key, str(PORTS[key]))}"

    api = origin("HTTP_PORT")
    web = origin("WEB_PORT")
    stub = origin("STUB_PORT")
    checks = [
        ("API readiness", api + "/readyz", 200, '{"status":"ready"}'),
        ("web app", web + "/", 200, None),
        ("local sign-in", web + SIGN_IN_PATH, 200, stub + "/authorize"),
    ]
    deadline = clock() + 90
    for name, url, status, expected in checks:
        while clock() < deadline:
            try:
                code, value = request(url)
                if code == status and (value == expected if expected else "<html" in value):
                    break
            except OSError, HTTPException:
                pass
            sleep(1)
        else:
            raise RuntimeError(f"Compose timed out waiting for {name}")


def check_compose(compose: str) -> None:
    env = compose_environment()

    def invoke(action: str) -> None:
        print(f"Compose {action}", flush=True)
        try:
            subprocess.run(
                compose_command(compose, action),
                cwd=ROOT,
                env=env,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
                check=True,
                timeout=900 if action == "up" else 90,
            )
        except subprocess.CalledProcessError as error:
            raise RuntimeError(f"Compose {action} failed ({error.returncode})") from None
        except OSError, subprocess.TimeoutExpired:
            raise RuntimeError(f"Compose {action} could not finish") from None

    try:
        invoke("up")
        wait_for_stack(env)
        try:
            subprocess.run(
                ["node", "e2e/image-run.ts"],
                cwd=ROOT / "apps/web",
                env=env,
                check=True,
                timeout=120,
            )
        except subprocess.CalledProcessError, subprocess.TimeoutExpired, OSError:
            raise RuntimeError("Browser check failed") from None
    finally:
        invoke("down")


def main(argv: Sequence[str]) -> int:
    if len(argv) != 1:
        print("usage: image_run.py <compose command>", file=sys.stderr)
        return 2
    engine = engine_of(argv[0])
    try:
        postgres_source = postgres_image(ROOT / "compose.yaml")
    except ValueError as error:
        print(error, file=sys.stderr)
        return 1
    run(build_command(engine))
    findings = check_image(engine, IMAGE, postgres_source)
    for finding in findings:
        print(f"image run: {finding}", file=sys.stderr)
    try:
        check_compose(argv[0])
    except RuntimeError as error:
        print(f"image run: {error}", file=sys.stderr)
        return 1
    print("image run:", "failed" if findings else "ok")
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
