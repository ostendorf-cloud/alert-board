# SPDX-License-Identifier: Elastic-2.0
"""Builds the API image and runs it as hardened as a user can.

The check fails when the image has a shell, runs as root, lacks a label, does not start with a
read-only file system, all capabilities dropped and no network, does not answer its health check,
or does not stop with exit code 0 on SIGTERM. A second run publishes the ports on the loopback
address and reads real answers: the probes, the operation of the API, the metrics and the
request ID header.

The image is built from the root of the repository with the Containerfile that ships.

Usage:
    python scripts/image_run.py "<compose command>"

The container engine is the first word of the Compose command.
"""

from __future__ import annotations

import json
import shlex
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections.abc import Mapping, Sequence
from pathlib import Path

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


def engine_of(compose: str) -> str:
    """Returns the container engine, the first word of the Compose command."""
    return shlex.split(compose)[0]


def build_command(engine: str) -> list[str]:
    """The build of the image, from the root of the repository."""
    return [engine, "build", "--file", "build/api/Containerfile", "--tag", IMAGE, "."]


def hardened_run_command(engine: str, container: str, image: str, publish: bool) -> list[str]:
    """Runs an image detached, read-only, without capabilities; without network unless published."""
    command = [
        engine, "run", "--detach", "--name", container, "--read-only",
        "--cap-drop=ALL", "--security-opt=no-new-privileges",
    ]  # fmt: skip
    if engine.endswith("podman"):
        # Podman mounts a tmpfs under a read-only root by default. Docker does not.
        command.insert(command.index("--read-only") + 1, "--read-only-tmpfs=false")
    if publish:
        command += [
            "--publish",
            f"127.0.0.1::{HTTP_PORT}",
            "--publish",
            f"127.0.0.1::{METRICS_PORT}",
        ]
    else:
        command += ["--network=none"]
    return [*command, image]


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


def container_findings(inspect: Mapping[str, object], isolated: bool) -> list[str]:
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
    if isolated and host.get("NetworkMode") != "none":
        findings.append(f"the network mode is {host.get('NetworkMode')!r}, want 'none'")
    return findings


def answer_findings(
    health: tuple[int, str],
    ready: tuple[int, str],
    hello: tuple[int, str],
    bad_hello: tuple[int, str],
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
    if hello[0] != 200 or "Hello, Ada!" not in hello[1]:
        findings.append(f"/api/v1/hello answers {hello[0]} {hello[1]!r}")
    if bad_hello[0] != 400:
        findings.append(f"/api/v1/hello with an empty name answers {bad_hello[0]}, want 400")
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
        fetch(base + "/api/v1/hello?name=Ada")[::2],
        fetch(base + "/api/v1/hello?name=")[::2],
        fetch(base + "/healthz", "POST")[0],
        fetch(metrics_base + "/metrics")[::2],
        {k.lower(): v for k, v in health[1].items()}.get("x-request-id"),
    )


def check_image(engine: str, image: str) -> list[str]:
    """Runs the image without network and then with published ports."""
    findings = image_findings(_config(inspect_json(engine, "image", image)))
    shell = run(
        [engine, "run", "--rm", "--entrypoint", "/bin/sh", image, "-c", "true"], check=False
    )
    if shell.returncode == 0:
        findings.append("the image has a shell")
    for publish in (False, True):
        container = f"{PROGRAM}-check-api-{'published' if publish else 'isolated'}"
        run([engine, "rm", "--force", container], check=False)
        try:
            run(hardened_run_command(engine, container, image, publish))
            wait_healthy(engine, container)
            findings += container_findings(
                inspect_json(engine, "container", container), not publish
            )
            if publish:
                findings += check_published(engine, container)
            findings += stop_and_check_exit(engine, container)
        finally:
            run([engine, "rm", "--force", container], check=False)
    return findings


def _config(inspected: Mapping[str, object]) -> Mapping[str, object]:
    config = inspected.get("Config")
    return config if isinstance(config, dict) else {}


def main(argv: Sequence[str]) -> int:
    if len(argv) != 1:
        print("usage: image_run.py <compose command>", file=sys.stderr)
        return 2
    engine = engine_of(argv[0])
    run(build_command(engine))
    findings = check_image(engine, IMAGE)
    for finding in findings:
        print(f"image run: {finding}", file=sys.stderr)
    print("image run:", "failed" if findings else "ok")
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
