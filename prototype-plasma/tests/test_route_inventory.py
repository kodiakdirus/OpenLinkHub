from __future__ import annotations

from collections import Counter
import json
from pathlib import Path
import re
import unittest


REPOSITORY = Path(__file__).resolve().parents[2]
SERVER_SOURCE = REPOSITORY / "src" / "server" / "server.go"
INVENTORY = (
    REPOSITORY
    / "prototype-plasma"
    / "docs"
    / "BACKEND_ROUTE_INVENTORY.md"
)


@unittest.skipUnless(SERVER_SOURCE.is_file(), "Service-source audit requires the full OpenLinkHub repository")
class RouteInventoryTests(unittest.TestCase):
    def test_every_registered_api_route_is_documented(self) -> None:
        source = SERVER_SOURCE.read_text(encoding="utf-8")
        documentation = INVENTORY.read_text(encoding="utf-8")
        registered = [
            (method, path)
            for path, method in re.findall(
                r'handleFunc\(r,\s*"(/api[^"]*)",\s*http\.Method'
                r"(Get|Post|Put|Delete)",
                source,
            )
        ]
        registered.extend(
            (method.title(), path)
            for method, path in re.findall(r'r.HandleFunc\("(GET|PUT|DELETE) (/api[^" ]+)"', source)
        )
        documented = set(
            re.findall(r"`(GET|POST|PUT|DELETE) (/api[^` ]*)`", documentation)
        )

        self.assertEqual(len(registered), 176)
        self.assertEqual(
            Counter(method.upper() for method, _path in registered),
            Counter({"GET": 48, "POST": 107, "PUT": 14, "DELETE": 7}),
        )
        missing = {
            (method.upper(), path)
            for method, path in registered
            if (method.upper(), path) not in documented
        }
        self.assertEqual(missing, set())

    def test_every_route_has_a_delivery_gate(self) -> None:
        coverage = json.loads((INVENTORY.parent / "control-coverage.json").read_text())
        routes = coverage["routes"]
        documented = set(re.findall(r"`(GET|POST|PUT|DELETE) (/api[^` ]*)`", INVENTORY.read_text()))
        self.assertEqual({(r["method"], r["path"]) for r in routes}, documented)
        self.assertEqual(len(routes), len(documented))
        self.assertTrue(all(r["gate"] in {f"G{i}" for i in range(8)} and r["status"] for r in routes))


class ControlInventoryTests(unittest.TestCase):
    def test_qml_sources_and_demo_definitions_remain_in_the_inventory(self) -> None:
        root = INVENTORY.parents[1]
        coverage = json.loads((INVENTORY.parent / "control-coverage.json").read_text())
        sources = {s["source"]: s for s in coverage["sources"]}
        paths = {p.relative_to(root).as_posix(): p for p in (root / "qml").rglob("*.qml")}
        self.assertEqual(sources.keys(), paths.keys())
        for name, path in paths.items():
            widgets = re.findall(r"\b(Button|ToolButton|CheckBox|Switch|Slider|ComboBox|TextField|SpinBox)\s*\{", path.read_text())
            self.assertEqual(sources[name]["interactiveControls"], len(widgets), name)
            self.assertTrue(sources[name]["disposition"])
        definitions = Counter(re.findall(r'control\("([^"]+)",\s*"([^"]*)",\s*"([^"]+)"', (root / "qml/Main.qml").read_text()))
        self.assertEqual(Counter((c["title"], c["description"], c["kind"]) for c in coverage["demoControls"]), definitions)


if __name__ == "__main__":
    unittest.main()
