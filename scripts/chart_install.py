# SPDX-License-Identifier: Elastic-2.0
"""Installs the chart into a throwaway k3s cluster with the image built from the branch.

The cluster is k3s in one container. It is k3s and not kind on purpose: k3s enforces NetworkPolicy
with kube-router, the controller of production, and a new pod waits about two seconds before
kube-router lets it through a policy. The default network of kind (kindnet) enforces no policy at
all, so a start-up that fails in that gap passes on kind and fails in production.

The check loads the image that `task image` built and installs the chart with the NetworkPolicy and
the Ingress on. The policy lets only the pods of the own namespace reach the API. The install runs
with `--wait` and `--rollback-on-failure` (the new name of `--atomic` in Helm 4). The check then
proves the policy: a pod of the same namespace reaches the API and a pod of another namespace does
not. It runs `helm test`, loads the probes and the one operation of the API through the Service
and upgrades twice, with a changed log level and with the container hardening switched off
(`ci/hardening-off.yaml`). `helm test` runs after each upgrade. A test that did not run, or did not
pass, fails the check. The cluster is deleted at the end, also after a failure. A failure prints the
pods, the events and the logs of the API.

Usage:
    python scripts/chart_install.py "<compose command>"

The container engine is the first word of the Compose command.
"""

from __future__ import annotations

import os
import platform
import shlex
import socket
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable, Sequence
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHART = ROOT / "charts" / "alert-board"
NAMESPACE = "alert-board"
RELEASE = "alert-board"
# The cluster image, by tag and digest. The tag is the Kubernetes version of `kubectl` in mise.toml.
K3S_IMAGE = (
    "rancher/k3s:v1.37.4-k3s1@sha256:"
    "df13d70f3ae9f8b4fc60516ef6c78d6f7da7367e41016611ed9a7f2e9b804f9a"
)
# Compose builds this image. The engines name it differently (Podman adds localhost/), so the
# check tags it as localhost/<name>:local and loads that name into the cluster.
BUILT_IMAGE = "alert-board-api:local"
IMAGE = f"localhost/{BUILT_IMAGE}"
IMAGE_REPOSITORY = IMAGE.rsplit(":", 1)[0]

Runner = Callable[[Sequence[str]], int]
Capture = Callable[[Sequence[str]], tuple[int, str]]
Writer = Callable[[str, str], None]


@dataclass(frozen=True)
class Step:
    """One command. With expect the output of the command must equal it, with contains it must
    hold it. With blocked the command must fail. With retries a failing command runs again after
    a pause. With write_to the output goes to that file, after the text of replace (old, new) is
    swapped."""

    label: str
    command: list[str]
    expect: str | None = None
    contains: str | None = None
    blocked: bool = False
    retries: int = 0
    write_to: str | None = None
    replace: tuple[str, str] | None = None


# The path below the Service and the text the answer must hold.
ADDRESSES = (
    ("/healthz", "ok"),
    ("/readyz", "ready"),
    ("/api/v1/hello?name=Ada", "Hello, Ada!"),
)


def engine_of(compose: str) -> str:
    """Returns the container engine, the first word of the Compose command."""
    return shlex.split(compose)[0]


def save_command(engine: str, image: str, archive: str, machine: str) -> list[str]:
    """Saves one image to an archive. Docker saves only the platform of the cluster: an image
    pulled by digest has no content for the other platforms, and the import would fail."""
    command = [engine, "save", "--output", archive]
    if engine == "docker":
        arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(
            machine.lower(), machine
        )
        command += ["--platform", f"linux/{arch}"]
    return [*command, image]


def cluster_name(pid: int) -> str:
    return f"{RELEASE}-chart-{pid}"


def free_port() -> int:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


def install_arguments() -> list[str]:
    """The values that point the chart at the local image, and switch on what production has: the
    NetworkPolicy, which admits the pods of the own namespace only, and the Ingress."""
    values = {
        "imageRepository": IMAGE_REPOSITORY,
        "imageTag": "local",
        "imagePullPolicy": "Never",
        "networkPolicyEnabled": "true",
        "ingressEnabled": "true",
        "ingressHost": "example.test",
    }
    arguments: list[str] = []
    for key, value in values.items():
        arguments += ["--set", f"{key}={value}"]
    # A pod selector without a namespace selector means the namespace of the policy.
    return [*arguments, "--set-json", 'networkPolicyIngressFrom=[{"podSelector":{}}]']


def cluster_command(engine: str, name: str, port: int) -> list[str]:
    """Starts k3s. Traefik, the load balancer and the metrics server are off: the check needs none
    of them. The network policy controller, the storage class and the DNS stay on."""
    return [
        engine, "run", "--detach", "--name", name, "--privileged",
        "--tmpfs", "/run", "--tmpfs", "/var/run",
        "--publish", f"127.0.0.1:{port}:6443",
        K3S_IMAGE, "server",
        "--disable=traefik", "--disable=servicelb", "--disable=metrics-server",
        "--tls-san=127.0.0.1", "--write-kubeconfig-mode=644",
    ]  # fmt: skip


def probe_command(kubeconfig: str, name: str, namespace: str) -> list[str]:
    """A pod that runs the health check of the image against the Service and ends with its exit
    code. It runs in `namespace`, so the policy sees the namespace it comes from."""
    return [
        "kubectl", "--kubeconfig", kubeconfig, "run", name, "--namespace", namespace,
        "--rm", "--stdin", "--restart=Never", "--image", IMAGE, "--image-pull-policy=Never",
        "--env", f"API_LISTEN_ADDR={RELEASE}.{NAMESPACE}:8080",
        # A new pod waits a moment before the policy lets it through, so the check tries again.
        "--env", "API_HEALTHCHECK_WAIT=20s", "--", "healthcheck",
    ]  # fmt: skip


def setup_steps(engine: str, name: str, archive_dir: str, port: int) -> list[Step]:
    """The cluster, the image and the namespace."""
    kubeconfig = str(Path(archive_dir) / "kubeconfig")
    kubectl = ["kubectl", "--kubeconfig", kubeconfig]
    archive = str(Path(archive_dir) / "api.tar")
    return [
        Step("start the cluster", cluster_command(engine, name, port)),
        Step(
            "read the kubeconfig",
            [engine, "exec", name, "cat", "/etc/rancher/k3s/k3s.yaml"],
            retries=60,
            write_to=kubeconfig,
            replace=("https://127.0.0.1:6443", f"https://127.0.0.1:{port}"),
        ),
        Step(
            "wait for the node",
            [*kubectl, "wait", "--for=condition=Ready", "node", "--all", "--timeout=10s"],
            retries=30,
        ),
        Step(f"tag {IMAGE}", [engine, "tag", BUILT_IMAGE, IMAGE]),
        Step(f"save {IMAGE}", save_command(engine, IMAGE, archive, platform.machine())),
        Step(f"copy {IMAGE}", [engine, "cp", archive, f"{name}:/tmp/api.tar"]),
        Step(
            f"import {IMAGE}",
            [
                engine,
                "exec",
                name,
                "ctr",
                "--namespace",
                "k8s.io",
                "images",
                "import",
                "/tmp/api.tar",
            ],
        ),  # fmt: skip
        Step("create the namespace", [*kubectl, "create", "namespace", NAMESPACE]),
    ]


def address_steps(kubeconfig: str) -> list[Step]:
    """Loads the probes and the operation through the Service and looks for text in the answers."""
    steps_: list[Step] = []
    for path, text in ADDRESSES:
        raw = f"/api/v1/namespaces/{NAMESPACE}/services/{RELEASE}:http/proxy{path}"
        steps_.append(
            Step(
                f"load {path}",
                ["kubectl", "--kubeconfig", kubeconfig, "get", "--raw", raw],
                contains=text,
                retries=15,
            )
        )
    return steps_


def policy_steps(kubeconfig: str) -> list[Step]:
    """A pod of the own namespace reaches the API, a pod of another namespace does not. The second
    step alone would pass with a broken image, so the first one is its control."""
    return [
        Step(
            "reach the API from a pod of its namespace",
            probe_command(kubeconfig, "policy-allowed", NAMESPACE),
            retries=10,
        ),
        Step(
            "see the policy block a pod of another namespace",
            probe_command(kubeconfig, "policy-blocked", "default"),
            blocked=True,
        ),
    ]


def helm_steps(kubeconfig: str) -> list[Step]:
    """Install, the policy proof, then two upgrades, each followed by the chart tests and a look
    at their pod."""
    kubectl = ["kubectl", "--kubeconfig", kubeconfig, "--namespace", NAMESPACE]
    base = ["--kubeconfig", kubeconfig, "--namespace", NAMESPACE]
    wait = ["--wait", "--rollback-on-failure", "--timeout", "5m"]
    chart_test = ["helm", "test", RELEASE, *base, "--timeout", "3m", "--logs"]
    # The pod of the test hook stays after a pass, so a test that never ran is noticed.
    test_pod = [
        *kubectl,
        "get",
        "pods",
        "--selector",
        "app.kubernetes.io/component=test",
        "--output",
        "jsonpath={.items[*].status.phase}",
    ]
    upgrade = ["helm", "upgrade", RELEASE, str(CHART), *base, *wait, "--reuse-values"]
    return [
        Step(
            "install the chart",
            ["helm", "install", RELEASE, str(CHART), *base, *wait] + install_arguments(),
        ),
        *policy_steps(kubeconfig),
        Step("run the chart tests", chart_test),
        Step("see the chart test pod pass", test_pod, "Succeeded"),
        *address_steps(kubeconfig),
        Step("upgrade with a changed log level", [*upgrade, "--set", "logLevel=debug"]),
        Step("run the chart tests after the upgrade", chart_test),
        Step("see the chart test pod pass after the upgrade", test_pod, "Succeeded"),
        Step(
            "upgrade with the hardening switched off",
            [*upgrade, "--values", str(CHART / "ci" / "hardening-off.yaml")],
        ),
        Step("run the chart tests with the hardening off", chart_test),
        Step("see the chart test pod pass with the hardening off", test_pod, "Succeeded"),
    ]


def steps(engine: str, name: str, archive_dir: str, port: int) -> list[Step]:
    kubeconfig = str(Path(archive_dir) / "kubeconfig")
    return [*setup_steps(engine, name, archive_dir, port), *helm_steps(kubeconfig)]


def diagnose_commands(engine: str, name: str, archive_dir: str) -> list[list[str]]:
    """What a person needs after a failure: the pods, the events, the description of the pods and
    the logs of the API."""
    kubeconfig = str(Path(archive_dir) / "kubeconfig")
    kubectl = ["kubectl", "--kubeconfig", kubeconfig]
    mine = [*kubectl, "--namespace", NAMESPACE]
    return [
        [*kubectl, "get", "pods,networkpolicies", "--all-namespaces", "--output", "wide"],
        [*mine, "get", "events", "--sort-by", ".lastTimestamp"],
        [*mine, "logs", "--selector", "app.kubernetes.io/component=api", "--prefix",
         "--all-containers", "--ignore-errors", "--tail=50"],
        [*mine, "describe", "pods"],
        ["helm", "history", RELEASE, "--kubeconfig", kubeconfig, "--namespace", NAMESPACE],
        [engine, "logs", "--tail", "40", name],
    ]  # fmt: skip


def run_step(
    step: Step,
    run: Runner,
    capture: Capture,
    write: Writer,
    pause: Callable[[float], None],
) -> bool:
    """Runs one step, again after a pause when it has retries. Returns whether it passed."""
    attempts = step.retries + 1
    ok = False
    for attempt in range(attempts):
        if attempt:
            pause(2)
        last = attempt == attempts - 1
        if step.write_to is not None:
            code, output = capture(step.command)
            ok = code == 0 and output != ""
            if ok:
                text = output
                if step.replace is not None:
                    text = text.replace(*step.replace)
                write(step.write_to, text)
        elif step.blocked:
            ok = run(step.command) != 0
            if ok is False and last:
                print(
                    "chart_install: the command succeeded, it should have failed", file=sys.stderr
                )
        elif step.contains is not None:
            code, output = capture(step.command)
            ok = code == 0 and step.contains in output
            if not ok and last:
                print(f"chart_install: {step.contains!r} is not in the answer", file=sys.stderr)
        elif step.expect is None:
            ok = run(step.command) == 0
        else:
            code, output = capture(step.command)
            ok = code == 0 and output.strip() == step.expect
            if not ok and last:
                print(
                    f"chart_install: expected {step.expect!r}, got {output.strip()!r}",
                    file=sys.stderr,
                )
        if ok:
            break
    return ok


def run_install(
    engine: str,
    name: str,
    archive_dir: str,
    port: int,
    run: Runner,
    capture: Capture,
    write: Writer,
    pause: Callable[[float], None] = time.sleep,
) -> int:
    """Runs the plan and always deletes the cluster. Returns the exit code."""
    try:
        for step in steps(engine, name, archive_dir, port):
            if not run_step(step, run, capture, write, pause):
                print(f"chart_install: failed to {step.label}", file=sys.stderr)
                for diagnose in diagnose_commands(engine, name, archive_dir):
                    print("== diagnosis:", " ".join(diagnose), flush=True)
                    run(diagnose)
                return 1
        print("chart_install: the chart installed, upgraded twice and its tests passed")
        return 0
    finally:
        run([engine, "rm", "--force", "--volumes", name])


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print("usage: chart_install.py <compose command>", file=sys.stderr)
        return 2
    engine = engine_of(argv[1])

    def run(command: Sequence[str]) -> int:
        print("+", " ".join(command), flush=True)
        return subprocess.run(list(command), check=False).returncode  # noqa: S603

    def capture(command: Sequence[str]) -> tuple[int, str]:
        result = subprocess.run(  # noqa: S603
            list(command), check=False, capture_output=True, text=True
        )
        return result.returncode, result.stdout

    def write(path: str, text: str) -> None:
        Path(path).write_text(text, encoding="utf-8")

    with tempfile.TemporaryDirectory() as archive_dir:
        return run_install(
            engine, cluster_name(os.getpid()), archive_dir, free_port(), run, capture, write
        )


if __name__ == "__main__":
    sys.exit(main(sys.argv))
