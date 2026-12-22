# SPDX-License-Identifier: Elastic-2.0
"""Takes later changes of the template into this repository.

Usage:
    python scripts/sync_template.py [--tag vX.Y.Z] [--apply]

The manifest file (MANIFEST below), written when the repository was created, names the
template, its tag, the variant and the parameters, and holds a hash of every managed file. The
script clones the
template at the tag, renders it with the recorded parameters by running the new_repo.py of that
tag, and compares each managed file:

- the local file still has the recorded hash: it is replaced (--apply) or its diff is shown
- the local file differs from the recorded hash: it is reported as changed locally and kept
- the file is new in the template: it is added (--apply) or listed
- the file left the template: it is reported and kept

A managed file that is changed locally is shown with its diff to the template.

The script never edits a file that the repository owns. It names each edit that is left for those
files, as "edit by hand: <file>: <what>" followed by the text to use:

- a task or a dependency of the task check that a job of check.yaml needs
- a key of a job that no affected-checks map has
- a missing test of a managed script
- a wrong name of the template or of the manifest in AGENTS.md or CONTRIBUTING.md

It does not list template changes to files that the repository owns. CONTRIBUTING.md of the
template says how to take them over by hand.

When --apply replaces this script, run it a second time: the running copy is the old one.

Without --tag the newest tag of the template is used. With --apply the file records the new tag
and hashes. Exits 0 when nothing is left to do or the changes were applied, 1 when a change is
waiting, a file is changed locally or an edit is left (also with --apply), 2 for wrong usage or
an error.
"""

from __future__ import annotations

import argparse
import difflib
import fnmatch
import hashlib
import json
import re
import subprocess
import sys
import tempfile
from collections.abc import Sequence
from dataclasses import dataclass, field
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
# The name is split so that new_repo.py does not rewrite it with the template name.
MANIFEST = ".scaff" + "old.json"

# The files the template keeps up to date. Globs over paths relative to the repository root.
MANAGED = (
    ".github/workflows/*.yaml",
    "hooks/git/*",
    "scripts/check_*.py",
    "scripts/commit_msg.py",
    "scripts/license_files.py",
    "scripts/affected_checks.py",
    "scripts/sync_template.py",
    # The managed release.yaml of the variant go-cli calls it, so the two move together.
    "scripts/publish_release_assets.py",
    "renovate.json",
    ".editorconfig",
    ".claude/settings.json",
)


class SyncError(Exception):
    """The sync cannot go on."""


@dataclass
class Plan:
    """What a sync finds, by file path."""

    replace: dict[str, str] = field(default_factory=dict)  # path -> new text
    add: dict[str, str] = field(default_factory=dict)
    local: list[str] = field(default_factory=list)  # changed locally, kept
    removed: list[str] = field(default_factory=list)  # left the template, kept
    record: dict[str, str] = field(default_factory=dict)  # already equal, hash to record

    @property
    def pending(self) -> bool:
        return bool(self.replace or self.add or self.local or self.removed)


def is_managed(path: str) -> bool:
    return any(fnmatch.fnmatchcase(path, pattern) for pattern in MANAGED)


def file_hash(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def managed_hashes(root: Path) -> dict[str, str]:
    """Returns the sha256 of every managed file below root, by relative path."""
    found: dict[str, str] = {}
    for path in sorted(root.rglob("*")):
        relative = path.relative_to(root).as_posix()
        if path.is_file() and not relative.startswith(".git/") and is_managed(relative):
            found[relative] = file_hash(path.read_bytes())
    return found


def read_manifest(root: Path) -> dict:
    try:
        data = json.loads((root / MANIFEST).read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise SyncError(f"{MANIFEST}: {error}") from error
    for key in ("template", "tag", "variant", "parameters", "files"):
        if key not in data:
            raise SyncError(f"{MANIFEST}: the key {key} is missing")
    return data


def plan_sync(root: Path, recorded: dict[str, str], rendered: Path) -> Plan:
    """Compares the local files with the recorded hashes and the newly rendered files."""
    plan = Plan()
    fresh = managed_hashes(rendered)
    for path, new_hash in fresh.items():
        local = root / path
        local_hash = file_hash(local.read_bytes()) if local.is_file() else None
        text = (rendered / path).read_text(encoding="utf-8")
        if local_hash == new_hash:
            if recorded.get(path) != new_hash:
                plan.record[path] = new_hash
            continue
        if path not in recorded:
            if local_hash is None:
                plan.add[path] = text
            else:
                plan.local.append(path)
        elif local_hash == recorded[path]:
            plan.replace[path] = text
        else:
            plan.local.append(path)
    plan.removed = sorted(path for path in recorded if path not in fresh)
    return plan


def diff_of(root: Path, path: str, new_text: str) -> str:
    """Returns the diff from the local file, which may be missing, to the new text."""
    local = root / path
    old, name = [], "/dev/null"
    if local.is_file():
        old, name = local.read_text(encoding="utf-8").splitlines(keepends=True), f"a/{path}"
    lines = difflib.unified_diff(old, new_text.splitlines(keepends=True), name, f"b/{path}")
    return "".join(lines)


def read_text(path: Path) -> str:
    """Returns the text of the file, or an empty string when there is none."""
    return path.read_text(encoding="utf-8") if path.is_file() else ""


def check_jobs(workflow: str) -> dict[str, list[str]]:
    """Returns the check tasks that each job of a workflow runs.

    The workflow and the Taskfile are read as text: the standard library has no YAML parser.
    """
    jobs: dict[str, list[str]] = {}
    inside, job = False, ""
    for line in workflow.splitlines():
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        if not line.startswith(" "):
            inside = line.rstrip() == "jobs:"
        elif inside and (header := re.match(r"  ([\w-]+):\s*$", line)):
            job = header[1]
            jobs[job] = []
        elif inside and job:
            jobs[job] += re.findall(r"\brun:\s*task (check:[\w-]+)", line)
    return jobs


def task_block(taskfile: str, name: str) -> str:
    """Returns the lines of one task of a Taskfile, or an empty string."""
    header = re.compile(rf"""  (["']?){re.escape(name)}\1:(\s|$)""")
    block: list[str] = []
    for line in taskfile.splitlines():
        if not block:
            if header.match(line):
                block.append(line)
            continue
        text = line.lstrip()
        if text and not text.startswith("#") and len(line) - len(text) <= 2:
            break
        block.append(line)
    while block and (not block[-1].strip() or block[-1].lstrip().startswith("#")):
        block.pop()
    return "\n".join(block)


def lists_dependency(block: str, name: str) -> bool:
    """True when a line below the task name, comments aside, names the task."""
    word = re.compile(rf"(?<![\w:-]){re.escape(name)}(?![\w:-])")
    return any(word.search(line.split("#", 1)[0]) for line in block.splitlines()[1:])


def task_edits(root: Path, rendered: Path, jobs: dict[str, list[str]]) -> list[str]:
    local = read_text(root / "Taskfile.yaml")
    fresh = read_text(rendered / "Taskfile.yaml")
    edits = []
    for name in dict.fromkeys(name for names in jobs.values() for name in names):
        block = task_block(fresh, name)
        if block and not task_block(local, name):
            edits.append(f"edit by hand: Taskfile.yaml: add the task {name}\n{block}")
        if lists_dependency(task_block(fresh, "check"), name) and not lists_dependency(
            task_block(local, "check"), name
        ):
            edits.append(
                f"edit by hand: Taskfile.yaml: add to the deps of the task check\n      - {name}"
            )
    return edits


def affected_maps(root: Path) -> dict[str, dict]:
    """Returns every affected-checks map below root, by relative path."""
    maps = {}
    for path in sorted(root.glob(".github/affected-checks*.json")):
        relative = path.relative_to(root).as_posix()
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except json.JSONDecodeError as error:
            raise SyncError(f"{relative}: {error}") from error
        if not isinstance(data, dict):
            raise SyncError(f"{relative}: not a map")
        maps[relative] = data
    return maps


def map_edits(root: Path, rendered: Path, jobs: dict[str, list[str]]) -> list[str]:
    known = {key for data in affected_maps(root).values() for key in data}
    fresh = affected_maps(rendered)
    edits = []
    for job in jobs:
        found = next(((path, data[job]) for path, data in fresh.items() if job in data), None)
        if found and job not in known:
            path, patterns = found
            entry = f"{json.dumps(job)}: {json.dumps(patterns)}"
            edits.append(f"edit by hand: {path}: add the key {job}\n{entry}")
    return edits


def test_edits(root: Path, rendered: Path) -> list[str]:
    """Names each test of a managed script that is missing. A test that differs may be extended."""
    edits = []
    for path in sorted(rendered.glob("tests/test_*.py")):
        relative = path.relative_to(rendered).as_posix()
        text = path.read_text(encoding="utf-8")
        modules = re.findall(r"^(?:import|from)[ \t]+(\w+)", text, re.MULTILINE)
        if not (root / relative).exists() and any(
            is_managed(f"scripts/{module}.py") for module in modules
        ):
            diff = diff_of(root, relative, text).rstrip("\n")
            edits.append(f"edit by hand: {relative}: add the file\n{diff}")
    return edits


def name_edits(root: Path, manifest: dict) -> list[str]:
    """Names each line of a document that has the repository name where the template is meant."""
    name = manifest["parameters"]["name"]
    template = manifest["template"].rstrip("/").rsplit("/", 1)[-1].removesuffix(".git")
    if name == template:
        return []
    wrong = (
        (rf"template `{re.escape(name)}`", f"template `{name}`", f"template `{template}`"),
        (rf"(?<![\w-])\.{re.escape(name)}\.json", f".{name}.json", f".{template}.json"),
    )
    edits = []
    for document in ("AGENTS.md", "CONTRIBUTING.md"):
        for number, line in enumerate(read_text(root / document).splitlines(), start=1):
            for pattern, old, new in wrong:
                if re.search(pattern, line):
                    edits.append(f"edit by hand: {document}:{number}: replace\n{old}\nwith\n{new}")
    return edits


def remaining_edits(root: Path, rendered: Path, manifest: dict) -> list[str]:
    """Returns the edits that are left for the files the repository owns."""
    jobs = check_jobs(read_text(rendered / ".github/workflows/check.yaml"))
    return [
        *task_edits(root, rendered, jobs),
        *map_edits(root, rendered, jobs),
        *test_edits(root, rendered),
        *name_edits(root, manifest),
    ]


def apply_plan(root: Path, plan: Plan, manifest: dict, tag: str, rendered: Path) -> None:
    """Writes the new files and records the new tag and hashes of the files that are in sync."""
    for path, text in {**plan.replace, **plan.add}.items():
        target = root / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text, encoding="utf-8")
        if (rendered / path).stat().st_mode & 0o111:
            target.chmod(target.stat().st_mode | 0o111)
    fresh = managed_hashes(rendered)
    files = {p: h for p, h in manifest["files"].items() if p in fresh or p in plan.removed}
    for path in [*plan.replace, *plan.add, *plan.record]:
        files[path] = fresh[path]
    manifest["files"] = {p: files[p] for p in sorted(files)}
    manifest["tag"] = tag
    (root / MANIFEST).write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")


def run(*command: str, cwd: Path | None = None) -> str:
    result = subprocess.run(command, cwd=cwd, capture_output=True, text=True)
    if result.returncode != 0:
        raise SyncError(f"{' '.join(command)}: {result.stderr.strip()}")
    return result.stdout


def newest_tag(url: str) -> str:
    """Returns the newest version tag of the template repository."""
    lines = run("git", "ls-remote", "--tags", "--refs", "--sort=-v:refname", url).splitlines()
    tags = [line.split("refs/tags/", 1)[1] for line in lines if "refs/tags/" in line]
    if not tags:
        raise SyncError(f"{url} has no tag")
    return tags[0]


def render(url: str, tag: str, manifest: dict, work: Path) -> Path:
    """Clones the template at the tag and renders it with the recorded parameters."""
    source = work / "template"
    out = work / "rendered"
    run("git", "clone", "--quiet", "--depth", "1", "--branch", tag, url, str(source))
    parameters = manifest["parameters"]
    command = [
        sys.executable,
        str(source / "scripts" / "new_repo.py"),
        "--variant",
        manifest["variant"],
        "--target",
        str(out),
    ]
    for key, value in parameters.items():
        command += [f"--{key}", str(value)]
    run(*command)
    return out


def main(argv: Sequence[str], root: Path = ROOT) -> int:
    parser = argparse.ArgumentParser(prog="sync_template.py", exit_on_error=False)
    parser.add_argument("--tag", default="")
    parser.add_argument("--apply", action="store_true")
    try:
        args = parser.parse_args(argv)
    except argparse.ArgumentError, SystemExit:
        return 2
    try:
        manifest = read_manifest(root)
        url = manifest["template"]
        tag = args.tag or newest_tag(url)
        with tempfile.TemporaryDirectory() as directory:
            rendered = render(url, tag, manifest, Path(directory))
            plan = plan_sync(root, manifest["files"], rendered)
            edits = remaining_edits(root, rendered, manifest)
            report(root, plan, args.apply, rendered, edits)
            if args.apply:
                apply_plan(root, plan, manifest, tag, rendered)
    except SyncError as error:
        print(f"sync template: {error}", file=sys.stderr)
        return 2
    if args.apply:
        return 1 if plan.local or edits else 0
    return 1 if plan.pending or edits else 0


def report(root: Path, plan: Plan, apply: bool, rendered: Path, edits: list[str]) -> None:
    for path, text in plan.replace.items():
        print(f"{'replace' if apply else 'differs'}: {path}")
        if not apply:
            print(diff_of(root, path, text), end="")
    for path in plan.add:
        print(f"{'add' if apply else 'new'}: {path}")
    for path in plan.local:
        print(f"changed locally, kept: {path}")
        print(diff_of(root, path, (rendered / path).read_text(encoding="utf-8")), end="")
    for path in plan.removed:
        print(f"no longer in the template, kept: {path}")
    for edit in edits:
        print(edit)
    if apply and "scripts/sync_template.py" in {*plan.replace, *plan.add}:
        print(
            "scripts/sync_template.py was replaced: run it a second time, this run was the old one"
        )
    if not plan.pending and not edits:
        print("up to date")


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
