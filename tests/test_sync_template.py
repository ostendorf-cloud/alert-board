# SPDX-License-Identifier: Elastic-2.0
"""Tests of scripts/sync_template.py, with a fake template in a temporary git repository."""

import contextlib
import io
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import sync_template  # noqa: E402

# A stand-in for new_repo.py: it writes the files of the fake template into --target.
FAKE_NEW_REPO = """\
import sys
from pathlib import Path

target = Path(sys.argv[sys.argv.index("--target") + 1])
(target / ".github/workflows").mkdir(parents=True)
(target / ".github/workflows/check.yaml").write_text(Path("files/check.yaml").read_text())
(target / "renovate.json").write_text(Path("files/renovate.json").read_text())
(target / "README.md").write_text("not managed\\n")
owned = Path("files/owned")
for path in owned.rglob("*"):
    if path.is_file():
        out = target / path.relative_to(owned)
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(path.read_text())
extra = Path("files/extra.yaml")
if extra.exists():
    (target / ".github/workflows/extra.yaml").write_text(extra.read_text())
"""


def git(root: Path, *arguments: str) -> None:
    command = ["git", "-c", "user.name=T", "-c", "user.email=t@example.com"]
    command += ["-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", *arguments]
    subprocess.run(command, cwd=root, check=True, capture_output=True)


def publish(template: Path, tag: str, files: dict[str, str]) -> None:
    """Writes the files of the fake template, commits them and tags the commit."""
    (template / "scripts").mkdir(exist_ok=True)
    (template / "files").mkdir(exist_ok=True)
    (template / "scripts" / "new_repo.py").write_text(
        FAKE_NEW_REPO.replace('Path("files/', f'Path("{template}/files/'), encoding="utf-8"
    )
    for name, text in files.items():
        path = template / "files" / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
    git(template, "add", "-A")
    git(template, "commit", "-m", f"release {tag}")
    git(template, "tag", tag)


class Fixture(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.work = Path(directory.name)
        self.template = self.work / "template"
        self.template.mkdir()
        git(self.template, "init", "-b", "main")
        publish(self.template, "v1.0.0", {"check.yaml": "one\n", "renovate.json": "{}\n"})
        self.repo = self.work / "repo"
        self.repo.mkdir()
        (self.repo / ".github/workflows").mkdir(parents=True)
        (self.repo / ".github/workflows/check.yaml").write_text("one\n")
        (self.repo / "renovate.json").write_text("{}\n")
        manifest = {
            "template": str(self.template),
            "tag": "v1.0.0",
            "variant": "collection",
            "parameters": {"name": "demo", "owner": "acme"},
            "files": sync_template.managed_hashes(self.repo),
        }
        (self.repo / sync_template.MANIFEST).write_text(json.dumps(manifest), encoding="utf-8")

    def sync(self, *arguments: str) -> tuple[int, str]:
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            code = sync_template.main(list(arguments), self.repo)
        return code, out.getvalue()

    def read(self, name: str) -> str:
        return (self.repo / name).read_text(encoding="utf-8")


class Sync(Fixture):
    def test_an_unchanged_template_is_up_to_date(self):
        code, out = self.sync("--tag", "v1.0.0")
        self.assertEqual((code, out.strip()), (0, "up to date"))

    def test_the_newest_tag_is_used_without_a_tag(self):
        publish(self.template, "v1.1.0", {"check.yaml": "two\n"})
        code, out = self.sync()
        self.assertEqual(code, 1)
        self.assertIn("differs: .github/workflows/check.yaml", out)

    def test_a_dry_run_shows_the_diff_and_changes_nothing(self):
        publish(self.template, "v1.1.0", {"check.yaml": "two\n"})
        code, out = self.sync("--tag", "v1.1.0")
        self.assertEqual(code, 1)
        self.assertIn("-one\n+two\n", out)
        self.assertEqual(self.read(".github/workflows/check.yaml"), "one\n")

    def test_apply_replaces_an_unchanged_file_and_records_the_tag_and_hash(self):
        publish(self.template, "v1.1.0", {"check.yaml": "two\n"})
        code, _ = self.sync("--tag", "v1.1.0", "--apply")
        self.assertEqual(code, 0)
        self.assertEqual(self.read(".github/workflows/check.yaml"), "two\n")
        manifest = json.loads(self.read(sync_template.MANIFEST))
        self.assertEqual(manifest["tag"], "v1.1.0")
        self.assertEqual(manifest["files"], sync_template.managed_hashes(self.repo))

    def test_a_file_changed_locally_is_reported_and_kept(self):
        (self.repo / ".github/workflows/check.yaml").write_text("mine\n")
        publish(self.template, "v1.1.0", {"check.yaml": "two\n", "renovate.json": '{"a": 1}\n'})
        code, out = self.sync("--tag", "v1.1.0", "--apply")
        self.assertEqual(code, 1)
        self.assertIn("changed locally, kept: .github/workflows/check.yaml", out)
        self.assertEqual(self.read(".github/workflows/check.yaml"), "mine\n")
        self.assertEqual(self.read("renovate.json"), '{"a": 1}\n')
        manifest = json.loads(self.read(sync_template.MANIFEST))
        old = sync_template.file_hash(b"one\n")
        self.assertEqual(manifest["files"][".github/workflows/check.yaml"], old)

    def test_a_file_new_in_the_template_is_added_only_with_apply(self):
        publish(self.template, "v1.1.0", {"extra.yaml": "new\n"})
        code, out = self.sync("--tag", "v1.1.0")
        self.assertEqual(code, 1)
        self.assertIn("new: .github/workflows/extra.yaml", out)
        self.assertFalse((self.repo / ".github/workflows/extra.yaml").exists())
        self.sync("--tag", "v1.1.0", "--apply")
        self.assertEqual(self.read(".github/workflows/extra.yaml"), "new\n")

    def test_a_file_that_left_the_template_is_reported_and_kept(self):
        publish(self.template, "v1.1.0", {"extra.yaml": "x\n"})
        self.sync("--tag", "v1.1.0", "--apply")
        (self.template / "files" / "extra.yaml").unlink()
        publish(self.template, "v1.2.0", {})
        code, out = self.sync("--tag", "v1.2.0")
        self.assertEqual(code, 1)
        self.assertIn("no longer in the template, kept: .github/workflows/extra.yaml", out)
        self.assertTrue((self.repo / ".github/workflows/extra.yaml").exists())

    def test_a_file_that_already_equals_the_template_is_recorded(self):
        (self.repo / ".github/workflows/check.yaml").write_text("two\n")
        (self.repo / ".github/workflows/extra.yaml").write_text("new\n")
        publish(self.template, "v1.1.0", {"check.yaml": "two\n", "extra.yaml": "new\n"})
        code, _ = self.sync("--tag", "v1.1.0", "--apply")
        self.assertEqual(code, 0)
        manifest = json.loads(self.read(sync_template.MANIFEST))
        self.assertEqual(manifest["files"], sync_template.managed_hashes(self.repo))
        code, out = self.sync("--tag", "v1.1.0")
        self.assertEqual((code, out.strip()), (0, "up to date"))

    def test_an_unknown_tag_is_an_error(self):
        with contextlib.redirect_stderr(io.StringIO()):
            code, _ = self.sync("--tag", "v9.9.9")
        self.assertEqual(code, 2)

    def test_a_missing_manifest_is_an_error(self):
        (self.repo / sync_template.MANIFEST).unlink()
        with contextlib.redirect_stderr(io.StringIO()):
            code, _ = self.sync()
        self.assertEqual(code, 2)

    def test_the_parameters_reach_the_template(self):
        seen = self.work / "seen"
        script = self.template / "scripts" / "new_repo.py"
        script.write_text(
            script.read_text(encoding="utf-8")
            + f"\nPath({str(seen)!r}).write_text(' '.join(sys.argv[1:]))\n",
            encoding="utf-8",
        )
        git(self.template, "add", "-A")
        git(self.template, "commit", "-m", "record")
        git(self.template, "tag", "v1.2.0")
        self.sync("--tag", "v1.2.0")
        arguments = seen.read_text(encoding="utf-8")
        self.assertIn("--variant collection", arguments)
        self.assertIn("--name demo", arguments)
        self.assertIn("--owner acme", arguments)


WORKFLOW = """\
name: check
on:
  push:
jobs:
  # run: task check:comment
  words:
    steps:
      - run: task check:words
"""
BLOCK = """\
  check:words:
    desc: Count the words
    cmds:
      - python scripts/check_words.py"""
TASKS = f"""\
tasks:
  check:
    deps:
      - check:words

{BLOCK}

  # the next task
  fmt:
    cmds: []
"""
MAP = '{"words": ["**/*.md"]}\n'
TEST = "import sys\n\nimport check_words  # noqa: E402\n"


class RemainingEdits(Fixture):
    """The fake template has a job whose task, key and test the repository lacks."""

    def setUp(self):
        super().setUp()
        publish(
            self.template,
            "v1.1.0",
            {
                "check.yaml": WORKFLOW,
                "owned/Taskfile.yaml": TASKS,
                "owned/.github/affected-checks.json": MAP,
                "owned/tests/test_check_words.py": TEST,
                "owned/tests/test_own.py": "import other\n",
            },
        )
        self.write(".github/workflows/check.yaml", WORKFLOW)
        self.write("Taskfile.yaml", TASKS)
        self.write(".github/affected-checks.extra.json", MAP)
        self.write("tests/test_check_words.py", "extended\n")
        manifest = json.loads(self.read(sync_template.MANIFEST))
        manifest["files"] = sync_template.managed_hashes(self.repo)
        self.write(sync_template.MANIFEST, json.dumps(manifest))

    def write(self, name: str, text: str) -> None:
        path = self.repo / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")

    def owned(self) -> dict[str, bytes]:
        return {
            path.relative_to(self.repo).as_posix(): path.read_bytes()
            for path in self.repo.rglob("*")
            if path.is_file() and path.name != sync_template.MANIFEST
        }

    def assert_left(self, expected: str) -> None:
        for arguments in ((), ("--apply",)):
            with self.subTest(arguments=arguments):
                before = self.owned()
                code, out = self.sync("--tag", "v1.1.0", *arguments)
                self.assertEqual(code, 1)
                self.assertEqual(out, expected)
                self.assertEqual(self.owned(), before)

    def test_nothing_is_left_when_every_edit_is_made(self):
        code, out = self.sync("--tag", "v1.1.0", "--apply")
        self.assertEqual((code, out), (0, "up to date\n"))

    def test_a_missing_task(self):
        self.write("Taskfile.yaml", TASKS.replace(BLOCK, ""))
        self.assert_left(f"edit by hand: Taskfile.yaml: add the task check:words\n{BLOCK}\n")

    def test_a_missing_dependency(self):
        self.write("Taskfile.yaml", TASKS.replace("      - check:words\n", "      # check:words\n"))
        self.assert_left(
            "edit by hand: Taskfile.yaml: add to the deps of the task check\n      - check:words\n"
        )

    def test_a_missing_key(self):
        (self.repo / ".github/affected-checks.extra.json").unlink()
        self.assert_left(
            'edit by hand: .github/affected-checks.json: add the key words\n"words": ["**/*.md"]\n'
        )

    def test_a_missing_test_of_a_managed_script(self):
        (self.repo / "tests/test_check_words.py").unlink()
        self.assert_left(
            "edit by hand: tests/test_check_words.py: add the file\n"
            "--- /dev/null\n+++ b/tests/test_check_words.py\n@@ -0,0 +1,3 @@\n"
            "+import sys\n+\n+import check_words  # noqa: E402\n"
        )

    def test_a_wrong_name_in_a_document(self):
        for document in ("AGENTS.md", "CONTRIBUTING.md"):
            self.write(document, "of the template `demo`\nsee `.demo.json`, not x.demo.json\n")
        expected = "".join(
            f"edit by hand: {document}:1: replace\ntemplate `demo`\nwith\ntemplate `template`\n"
            f"edit by hand: {document}:2: replace\n.demo.json\nwith\n.template.json\n"
            for document in ("AGENTS.md", "CONTRIBUTING.md")
        )
        self.assert_left(expected)
        for document in ("AGENTS.md", "CONTRIBUTING.md"):
            self.write(document, "of the template `template`\nsee `.template.json`\n")
        code, out = self.sync("--tag", "v1.1.0")
        self.assertEqual((code, out), (0, "up to date\n"))

    def test_a_locally_changed_managed_file_shows_its_diff(self):
        self.write(".github/workflows/check.yaml", "mine\n")
        code, out = self.sync("--tag", "v1.1.0", "--apply")
        self.assertEqual(code, 1)
        self.assertIn("changed locally, kept: .github/workflows/check.yaml\n--- a/", out)
        self.assertIn("+      - run: task check:words\n", out)

    def test_a_deleted_managed_file_shows_the_whole_file(self):
        (self.repo / "renovate.json").unlink()
        code, out = self.sync("--tag", "v1.1.0")
        self.assertEqual(code, 1)
        self.assertIn("changed locally, kept: renovate.json\n--- /dev/null\n", out)


class OwnReplacement(Fixture):
    def test_a_replaced_script_asks_for_a_second_run(self):
        fake = self.template / "scripts" / "new_repo.py"
        addition = (
            '\n(target / "scripts").mkdir()\n'
            '(target / "scripts/sync_template.py").write_text("new\\n")\n'
        )
        publish(self.template, "v1.1.0", {"check.yaml": "one\n", "marker": "x"})
        fake.write_text(fake.read_text(encoding="utf-8") + addition, encoding="utf-8")
        git(self.template, "commit", "-am", "script")
        git(self.template, "tag", "v1.2.0")
        _, out = self.sync("--tag", "v1.2.0")
        self.assertNotIn("second time", out)
        _, out = self.sync("--tag", "v1.2.0", "--apply")
        self.assertIn("run it a second time", out)


class Managed(unittest.TestCase):
    def test_the_script_of_the_release_workflow_is_managed(self):
        self.assertTrue(sync_template.is_managed("scripts/publish_release_assets.py"))

    def test_the_managed_files_are_the_listed_ones(self):
        self.assertTrue(sync_template.is_managed(".github/workflows/check.yaml"))
        self.assertTrue(sync_template.is_managed("scripts/check_wording.py"))
        self.assertTrue(sync_template.is_managed("hooks/git/commit-msg"))
        self.assertFalse(sync_template.is_managed("README.md"))
        self.assertFalse(sync_template.is_managed("scripts/other.py"))

    def test_wrong_usage_is_two(self):
        with contextlib.redirect_stderr(io.StringIO()):
            self.assertEqual(sync_template.main(["--nope"]), 2)


if __name__ == "__main__":
    unittest.main()
