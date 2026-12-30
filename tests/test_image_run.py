# SPDX-License-Identifier: Elastic-2.0
"""Tests of the image run check, with the container engine replaced."""

import subprocess
import sys
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from io import StringIO
from pathlib import Path
from unittest.mock import Mock, call, patch

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import image_run  # noqa: E402

GOOD_CONFIG = {
    "User": "65532:65532",
    "Entrypoint": ["/alert-board"],
    "Labels": {name: "x" for name in image_run.REQUIRED_LABELS},
}
GOOD_ANSWERS = {
    "health": (200, '{"status":"ok"}'),
    "ready": (200, '{"status":"ready"}'),
    "anonymous": (401, '{"code":"unauthenticated"}'),
    "post": 405,
    "metrics": (200, "http_server_request_duration_seconds_count 1"),
    "request_id": "abc",
}


class EngineTest(unittest.TestCase):
    def test_docker_gets_no_podman_flag(self):
        command = image_run.hardened_run_command("docker", "c", "img")
        self.assertNotIn("--read-only-tmpfs=false", command)
        self.assertIn("--read-only", command)

    def test_the_engine_is_the_first_word(self) -> None:
        self.assertEqual(image_run.engine_of("podman compose"), "podman")
        self.assertEqual(image_run.engine_of("docker compose"), "docker")

    def test_the_build_uses_the_containerfile_of_the_repository(self) -> None:
        command = image_run.build_command("podman")
        self.assertIn("build/api/Containerfile", command)
        self.assertTrue((ROOT / "build" / "api" / "Containerfile").is_file())
        self.assertEqual(command[-1], ".")


class RunCommandTest(unittest.TestCase):
    def test_the_run_is_hardened_and_binds_both_ports_to_the_loopback_address(self) -> None:
        command = image_run.hardened_run_command("podman", "c", "img", ["migrate"])
        for flag in ("--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges"):
            self.assertIn(flag, command)
        self.assertEqual(command.count("--publish"), 2)
        self.assertIn("127.0.0.1::8080", command)
        self.assertIn("127.0.0.1::9090", command)
        self.assertEqual(command[-2:], ["img", "migrate"])
        self.assertIn("API_DATABASE_RUNTIME_ROLE=board_runtime", command)
        serve = image_run.hardened_run_command("podman", "c", "img")
        self.assertNotIn("API_DATABASE_RUNTIME_ROLE=board_runtime", serve)
        self.assertIn(f"API_DATABASE_URL={image_run.SETTINGS['API_DATABASE_URL']}", serve)
        self.assertNotIn(f"API_DATABASE_URL={image_run.SETTINGS['API_DATABASE_URL']}", command)

    def test_compose_pin_reaches_the_database_commands(self) -> None:
        with (
            tempfile.TemporaryDirectory() as directory,
            patch.object(image_run, "ROOT", Path(directory)),
        ):
            compose = Path(directory) / "compose.yaml"
            for engine in ("docker", "podman"):
                for name, prefix, tag, digit in (
                    ("postgres", "docker.io/library/", "17", "a"),
                    ("postgres", "docker.io/library/", "17", "b"),
                    ("postgres", "docker.io/library/", "18", "b"),
                    ("team/postgres", "docker.io/", "18", "b"),
                    ("registry.test:5000/team/postgres", "", "18", "b"),
                ):
                    pin = f"{name}:{tag}@sha256:{digit * 64}"
                    compose.write_text(
                        f"services:\n  postgres:\n    image: {pin}\n", encoding="utf-8"
                    )
                    source = prefix + pin
                    with (
                        self.subTest(engine=engine, pin=pin),
                        redirect_stdout(StringIO()),
                        patch("image_run.run") as run,
                        patch("image_run.inspect_json", return_value={"Config": GOOD_CONFIG}),
                        patch("image_run.wait_healthy"),
                        patch("image_run.container_findings", return_value=[]),
                        patch("image_run.check_published", return_value=[]),
                        patch("image_run.stop_and_check_exit", return_value=[]),
                        patch("image_run.check_compose"),
                    ):
                        run.side_effect = lambda command, **kwargs: Mock(
                            returncode=int("/bin/sh" in command), stdout="0"
                        )
                        self.assertEqual(image_run.main([engine + " compose"]), 0)
                        run.assert_any_call(
                            [
                                engine,
                                "run",
                                "--detach",
                                "--name",
                                image_run.DATABASE,
                                "--network",
                                image_run.NETWORK,
                                "--env",
                                "POSTGRES_USER=alertboard",
                                "--env",
                                "POSTGRES_PASSWORD=alertboard",
                                "--env",
                                "POSTGRES_DB=alertboard",
                                source,
                            ]
                        )

    def test_invalid_compose_stops_before_any_command(self) -> None:
        mapping = "services:\n  postgres:\n    image: "
        with (
            tempfile.TemporaryDirectory() as directory,
            patch.object(image_run, "ROOT", Path(directory)),
            patch.object(image_run.subprocess, "run") as run,
        ):
            compose = Path(directory) / "compose.yaml"
            for content, diagnostic in (
                (None, "services.postgres.image"),
                ("services:\n  other:\n    image: private", ":1: missing postgres"),
                ("services:\n  postgres:\n    build:\n      image: private", ":2: missing image"),
                (mapping + "private@sha256:" + "a" * 64, ":3: expected image name, tag"),
                (mapping + "private:17@sha256:" + "a" * 63, ":3: expected image name, tag"),
                (mapping + "private:17@sha256:" + "A" * 64, ":3: expected image name, tag"),
            ):
                if content is not None:
                    compose.write_text(content, encoding="utf-8")
                error = StringIO()
                with self.subTest(content=content), redirect_stderr(error):
                    self.assertEqual(image_run.main(["docker compose"]), 1)
                    self.assertIn(str(compose), error.getvalue())
                    self.assertIn(diagnostic, error.getvalue())
                    self.assertNotIn("private", error.getvalue())
                    self.assertEqual(len(error.getvalue().splitlines()), 1)
                    run.assert_not_called()


class ImageFindingsTest(unittest.TestCase):
    def test_a_good_image_has_none(self) -> None:
        self.assertEqual(image_run.image_findings(GOOD_CONFIG), [])

    def test_root_a_wrong_entrypoint_and_a_missing_label_are_found(self) -> None:
        config = {"User": "", "Entrypoint": ["/bin/sh"], "Labels": {}}
        findings = image_run.image_findings(config)
        self.assertEqual(len(findings), 2 + len(image_run.REQUIRED_LABELS))
        self.assertTrue(any("runs as" in f for f in findings))
        self.assertTrue(any("entrypoint" in f for f in findings))

    def test_labels_that_are_no_mapping_are_missing_labels(self) -> None:
        config = {**GOOD_CONFIG, "Labels": None}
        self.assertEqual(len(image_run.image_findings(config)), len(image_run.REQUIRED_LABELS))


class ContainerFindingsTest(unittest.TestCase):
    GOOD = {"HostConfig": {"ReadonlyRootfs": True, "SecurityOpt": ["no-new-privileges"]}}

    def test_a_hardened_container_has_none(self) -> None:
        self.assertEqual(image_run.container_findings(self.GOOD), [])

    def test_the_docker_spelling_of_the_option_counts(self) -> None:
        inspect = {
            "HostConfig": {"ReadonlyRootfs": True, "SecurityOpt": ["no-new-privileges=true"]}
        }
        self.assertEqual(image_run.container_findings(inspect), [])

    def test_a_writable_root_capabilities_and_privileges_are_found(self) -> None:
        inspect = {
            "HostConfig": {"ReadonlyRootfs": False, "SecurityOpt": []},
            "EffectiveCaps": ["x"],
        }
        self.assertEqual(len(image_run.container_findings(inspect)), 3)

    def test_a_container_without_host_config_is_a_finding(self) -> None:
        self.assertEqual(len(image_run.container_findings({})), 1)


class AnswerFindingsTest(unittest.TestCase):
    def findings(self, **changes: object) -> list[str]:
        answers = {**GOOD_ANSWERS, **changes}
        return image_run.answer_findings(**answers)  # type: ignore[arg-type]

    def test_good_answers_have_none(self) -> None:
        self.assertEqual(self.findings(), [])

    def test_every_wrong_answer_is_found(self) -> None:
        cases = {
            "health": (500, ""),
            "ready": (503, ""),
            "anonymous": (200, "{}"),
            "post": 200,
            "metrics": (200, "nothing"),
            "request_id": None,
        }
        for name, value in cases.items():
            with self.subTest(name):
                self.assertEqual(len(self.findings(**{name: value})), 1)


class ComposeTest(unittest.TestCase):
    def test_published_commands(self) -> None:
        for engine in ("docker", "podman"):
            cmd = image_run.compose_command(f"{engine} compose", "up")
            self.assertEqual(
                cmd, [engine, "compose", "--profile", "app", "up", "--build", "--detach"]
            )
            for path in (
                "README.md",
                "docs/01.getting-started/1.run-alert-board.md",
                "docs/de/01.getting-started/1.run-alert-board.md",
            ):
                lines = (ROOT / path).read_text(encoding="utf-8").splitlines()
                self.assertIn(" ".join(cmd), [line.strip() for line in lines])

    def test_environment(self) -> None:
        with patch.dict(
            "os.environ",
            {"CI": "true", "HTTP_PORT": "1", "COMPOSE_PROJECT_NAME": "dev"},
            clear=True,
        ):
            ci = image_run.compose_environment()
            self.assertEqual(len({ci[k] for k in image_run.PORTS}), 7)
            self.assertNotEqual(ci["COMPOSE_PROJECT_NAME"], "dev")
        with patch.dict("os.environ", {}, clear=True):
            local = image_run.compose_environment()
            self.assertNotEqual(local["COMPOSE_PROJECT_NAME"], ci["COMPOSE_PROJECT_NAME"])
            self.assertEqual(len({local[k] for k in image_run.PORTS}), 7)

    def test_wait(self) -> None:
        request = Mock(
            side_effect=[
                ConnectionRefusedError(),
                (503, ""),
                (200, '{"status":"ready"}'),
                (200, "<html>"),
                (200, "http://localhost:8090/authorize"),
            ]
        )
        image_run.wait_for_stack({}, request, lambda: 0, Mock())
        self.assertEqual(
            request.call_args_list,
            [call("http://localhost:8080/readyz")] * 3
            + [
                call("http://localhost:3000/"),
                call("http://localhost:3000/v1/sessions/oidc/start"),
            ],
        )

    def test_wrong_redirect_times_out_without_details(self) -> None:
        request = Mock(side_effect=[(200, '{"status":"ready"}'), (200, "<html>"), (200, "private")])
        with self.assertRaisesRegex(RuntimeError, "^Compose timed out waiting for local sign-in$"):
            image_run.wait_for_stack(
                {"HTTP_PORT": "10001", "WEB_PORT": "10002", "STUB_PORT": "10003"},
                request,
                Mock(side_effect=[0, 1, 2, 3, 100]),
                Mock(),
            )
        self.assertEqual(
            request.call_args_list,
            [
                call("http://localhost:10001/readyz"),
                call("http://localhost:10002/"),
                call("http://localhost:10002/v1/sessions/oidc/start"),
            ],
        )

    def test_project_override_never_runs(self) -> None:
        with patch("image_run.subprocess.run") as run:
            for option in ("-p dev", "--project-name=dev"):
                with self.assertRaisesRegex(RuntimeError, "project name"):
                    image_run.check_compose(f"docker compose {option}")
            run.assert_not_called()

    def test_probe_starts_a_sign_in(self) -> None:
        with patch("image_run.HTTPConnection") as connect:
            response = connect.return_value.getresponse.return_value.__enter__.return_value
            response.status = 200
            response.read.return_value = (
                b'{"authorization_url":"http://localhost:8090/authorize?state=example"}'
            )
            self.assertEqual(
                image_run.probe("http://localhost:3000/v1/sessions/oidc/start"),
                (200, "http://localhost:8090/authorize"),
            )
            connect.return_value.request.assert_called_once_with(
                "POST",
                "/v1/sessions/oidc/start",
                '{"provider": "sso", "redirect": true}',
                {"Content-Type": "application/json", "Origin": "http://localhost:3000"},
            )
            connect.return_value.close.assert_called_once()

    def test_project_cleanup(self) -> None:
        for failure in ("none", "up", "wait", "Browser check", "down"):
            with (
                self.subTest(failure=failure),
                patch("image_run.subprocess.run") as run,
                patch("image_run.wait_for_stack") as wait,
            ):
                error = subprocess.CalledProcessError(1, "private")
                run.side_effect = [
                    error if failure == "up" else None,
                    *(
                        []
                        if failure in ("up", "wait")
                        else [error if failure == "Browser check" else None]
                    ),
                    error if failure == "down" else None,
                ]
                if failure == "wait":
                    wait.side_effect = RuntimeError("wait failed")
                command = 'podman --connection "local test" compose'
                if failure == "none":
                    image_run.check_compose(command)
                else:
                    with self.assertRaisesRegex(RuntimeError, f"{failure} failed") as raised:
                        image_run.check_compose(command)
                    self.assertNotIn("private", str(raised.exception))
                up, *browser, down = run.call_args_list
                if failure in ("up", "wait"):
                    self.assertFalse(browser)
                else:
                    self.assertEqual(len(browser), 1)
                    self.assertEqual(browser[0].args[0], ["node", "e2e/image-run.ts"])
                    self.assertEqual(browser[0].kwargs["cwd"], ROOT / "apps/web")
                    self.assertEqual(browser[0].kwargs["env"], up.kwargs["env"])
                prefix = ["podman", "--connection", "local test", "compose", "--profile", "app"]
                self.assertEqual(up.args[0], prefix + ["up", "--build", "--detach"])
                self.assertEqual(down.args[0], prefix + ["down", "--volumes"])
                self.assertEqual(up.kwargs["cwd"], ROOT)
                env = up.kwargs["env"]
                self.assertTrue(env["COMPOSE_PROJECT_NAME"].startswith("alert-board-check-"))
                self.assertEqual(down.kwargs["env"], env)
                if failure == "up":
                    wait.assert_not_called()
                else:
                    wait.assert_called_once_with(env)


class MainTest(unittest.TestCase):
    def test_wrong_usage_returns_two(self) -> None:
        self.assertEqual(image_run.main([]), 2)


if __name__ == "__main__":
    unittest.main()
