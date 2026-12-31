# SPDX-License-Identifier: Elastic-2.0
"""Compare the published examples with the chart, server and command sources."""

import json
import re
import textwrap
import unittest
from http import HTTPStatus
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CHART = ROOT / "charts/alert-board"
LOCALES = (ROOT / "docs", ROOT / "docs/de")


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


class DocumentationTest(unittest.TestCase):
    def test_install_examples(self) -> None:
        fixture = read(CHART / "ci/minimal-values.yaml")
        values = "\n".join(line for line in fixture.splitlines() if not line.startswith("#"))
        defaults = dict(
            re.findall(r'^([a-zA-Z]+SecretKey): "(.+)"$', read(CHART / "values.yaml"), re.M)
        )
        guides = [next(root.glob("01.*/2.*.md")) for root in LOCALES]
        for path in [*guides, CHART / "README.md.gotmpl"]:
            with self.subTest(path=path):
                page = read(path)
                examples = [
                    textwrap.dedent(block).strip()
                    for block in re.findall(r"```yaml\n(.*?)```", page, re.S)
                ]
                self.assertIn(values, examples)
                for prefix, name in re.findall(r'^([a-zA-Z]+Secret)Name: "(.+)"$', fixture, re.M):
                    key = defaults[prefix + "Key"]
                    self.assertIn(f"create secret generic {name} --from-file={key}=", page)

    def test_reference_tables(self) -> None:
        cli = read(ROOT / "cmd/alert-board/main.go")
        tools = re.findall(r'addTool\(s, srv, "(\w+)"', read(ROOT / "internal/httpserver/mcp.go"))
        counters = re.findall(
            r'Int64Counter\("([\w.]+)"', read(ROOT / "internal/metrics/metrics.go")
        )
        for root in LOCALES:
            with self.subTest(locale=root):
                commands = read(next(root.glob("04.*/2.*.md")))
                self.assertSetEqual(
                    set(re.findall(r'"(--[\w-]+)"', cli)),
                    set(re.findall(r"`(--[\w-]+)`", commands)),
                )
                guide = read(next(root.glob("02.*/9.*.md")))
                self.assertCountEqual(tools, re.findall(r"^\| `(\w+)` \|", guide, re.M))
                metrics = read(next(root.glob("05.*/1.*.md")))
                self.assertCountEqual(
                    [name.replace(".", "_") + "_total" for name in counters],
                    re.findall(r"^\| `(alertboard_\w+)`", metrics, re.M),
                )

    def test_truenas_guide(self) -> None:
        spec = read(ROOT / "api/openapi.yaml")
        operations = {
            operation: (method.upper(), path, body)
            for path, method, operation, body in re.findall(
                r"^  (/[^:\n]+):\n    (\w+):\n      operationId: (\w+Opsgenie)\n(.*?)(?=^  /)",
                spec,
                re.M | re.S,
            )
        }
        create, collection, schema = operations["receiveOpsgenie"]
        delete, item, parameters = operations["resolveOpsgenie"]
        [(query, value)] = re.findall(
            r"- name: (\w+)\s+in: query\s+required: true\s+schema: .*enum: \[(\w+)\]",
            parameters,
        )
        limits = dict(re.findall(r"(\w+): \{ type: string, .*maxLength: (\d+)", schema))
        [tags] = re.findall(r"maxItems: (\d+)", schema)
        [details] = re.findall(r"Keys and values together can have up to (\d+)", schema)
        self.assertIn(f"maxLength: {limits['alias']} }}", parameters)
        for root in LOCALES:
            with self.subTest(locale=root):
                guide = read(root / "02.guides/13.connect-truenas.md")
                [base] = re.findall(r"`(/v1/intake/[^`]+)`", guide)
                routes = re.findall(r"^- `([A-Z]+) (/[^`]+)`", guide, re.M)
                self.assertCountEqual(
                    [(create, collection), (delete, f"{item}?{query}={value}")],
                    [(method, base + path) for method, path in routes],
                )
                plain = re.sub(r"(?<=\d)[.,](?=\d)", "", guide)
                for field in ("alias", "message", "description", "source"):
                    self.assertRegex(plain, rf"`{field}`[^\d\n]*{limits[field]}\b")
                self.assertRegex(
                    plain, rf"\b{tags} [Tt]ags [^\d\n]*{limits['items']}\b[^\d\n]*{details}\b"
                )
                [listing] = re.findall(r"`GET (/v1/organizations/[^`]+)`", guide)
                self.assertRegex(
                    spec,
                    rf"  {re.escape(listing)}:\n(?:    .*\n)*    get:\n"
                    r"      operationId: listSources",
                )

    def test_token_routes(self) -> None:
        access = read(ROOT / "internal/httpserver/access.go")
        routes = set(re.findall(r'"([A-Z]+ /v1/organizations/[^"]+)"', access))
        documented = set()
        spec = read(ROOT / "api/openapi.yaml")
        for path, operations in re.findall(
            r"^  (/v1/[^:]+):\n(.*?)(?=^  /|^components:)", spec, re.M | re.S
        ):
            for method, operation in re.findall(
                r"^    ([a-z]+):\n(.*?)(?=^    [a-z]+:|\Z)", operations, re.M | re.S
            ):
                if "- apiToken:" in operation:
                    documented.add(f"{method.upper()} {path}")
        self.assertTrue(routes)
        self.assertSetEqual(routes, documented)

    def test_rate_limits(self) -> None:
        auth = read(ROOT / "internal/auth/auth.go")
        access = read(ROOT / "internal/httpserver/access.go")
        limits = dict(
            re.findall(r"(\w+):\s+(?:auth\.)?NewLimiter\((\d+), time.Minute,", auth + access)
        )
        labels = {
            "attempts": ("Sign-in attempts", "Anmeldeversuche"),
            "providerCalls": ("OIDC requests", "OIDC-Anfragen"),
            "unknownPing": ("Pings to unknown addresses", "Pings an unbekannte Adressen"),
            "badToken": ("Invalid tokens", "Ungültige Tokens"),
            "test": ("Test messages", "Testnachrichten"),
            "testModel": ("Model tests", "Modelltests"),
            "addTarget": (
                "Requests to add a repository",
                "Anfragen zum Hinzufügen eines Repositorys",
            ),
            "finishTarget": ("GitHub callbacks", "Rückmeldungen von GitHub"),
            "createTicket": ("New issues", "Neue Issues"),
            "manageWrite": ("Writes", "Schreibanfragen"),
        }
        self.assertEqual(limits.keys(), labels.keys())
        for language, root in enumerate(LOCALES):
            with self.subTest(locale=root):
                page = read(next(root.glob("04.*/1.*.md")))
                rows = re.findall(r"^\| ([^|\n]+) \| [^|\n]+ \| (\d+) \|$", page, re.M)
                self.assertCountEqual(
                    rows, [(names[language], limits[key]) for key, names in labels.items()]
                )

    def test_manage_example(self) -> None:
        access = read(ROOT / "internal/httpserver/access.go")
        writes = re.findall(r"manageWrite:\s+auth.NewLimiter\((\d+), time.Minute,", access)
        self.assertEqual(len(writes), 1)
        setup = read(ROOT / "internal/httpserver/setup.go")
        spec = read(ROOT / "api/openapi.yaml")
        for root in LOCALES:
            with self.subTest(locale=root):
                guide = read(next(root.glob("02.*/10.*.md")))
                self.assertIn(writes[0], guide)
                problem = json.loads(guide.split("```json\n", 1)[1].split("```", 1)[0])
                self.assertIn(f"            - {problem['code']}\n", spec)
                status = HTTPStatus(problem["status"]).name.title().replace("_", "")
                code = problem["code"].title().replace("_", "")
                title, detail = problem["title"], problem["detail"]
                self.assertIn(
                    f'problem(http.Status{status}, gen.{code}, "{title}", "{detail}")',
                    setup,
                )
