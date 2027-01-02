"""Static regression checks for the offline product page, HOME-01."""
import re
import unittest
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]


class Page(HTMLParser):
    def __init__(self):
        super().__init__()
        self.tags = []
        self.headings = {"title": [], "h1": []}
        self.current = None

    def handle_starttag(self, tag, attrs):
        self.tags.append((tag, dict(attrs)))
        if tag in self.headings:
            self.current = tag
            self.headings[tag].append("")

    def handle_endtag(self, tag):
        if tag == self.current:
            self.current = None

    def handle_data(self, data):
        if self.current:
            self.headings[self.current][-1] += data


class TestHome(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.page = Page()
        cls.page.feed((ROOT / "index.html").read_text(encoding="utf-8"))
        cls.page.close()

    def test_headings(self):
        for name, values in self.page.headings.items():
            self.assertEqual(len(values), 1, name)
            self.assertTrue(values[0].strip(), name)

    def local_file(self, base, url):
        parts = urlsplit(url)
        path = unquote(parts.path)
        self.assertFalse(parts.scheme or parts.netloc or path.startswith("/") or "\\" in path, url)
        target = (base / path).resolve()
        self.assertTrue(target.is_relative_to(ROOT) and target.is_file() and target.stat().st_size, url)
        return target

    def test_links_and_assets(self):
        ids = [attrs["id"] for _, attrs in self.page.tags if "id" in attrs]
        self.assertEqual(len(ids), len(set(ids)), "duplicate id")
        assets = set()
        for tag, attrs in self.page.tags:
            for key in ("href", "src", "poster", "xlink:href"):
                if key not in attrs:
                    continue
                url = attrs[key].strip()
                if tag == "a" and url.startswith("https://"):
                    continue  # Only explicit navigation may leave the page.
                if url.startswith("#"):
                    self.assertIn(unquote(url[1:]), ids)
                else:
                    assets.add(self.local_file(ROOT, url))
        for sheet in list(assets):
            if sheet.suffix == ".css":
                css = sheet.read_text(encoding="utf-8")
                self.assertNotRegex(css, r"(?i)@import\b")
                for url in re.findall(r"(?i)url\(([^)]+)\)", css):
                    assets.add(self.local_file(sheet.parent, url.strip().strip("\"'")))
        for name in ("site.css", "site.js", "hero.webp", "logo.svg"):
            self.assertIn(ROOT / "web" / name, assets)

    def test_static_demo(self):
        for tag, attrs in self.page.tags:
            self.assertNotIn(tag, ("base", "form", "iframe", "embed", "object", "style"))
            self.assertNotRegex(attrs.get("style", ""), r"(?i)url\(")
            self.assertFalse({"ping", "srcset", "imagesrcset"} & attrs.keys())
            self.assertFalse(any(key.startswith("on") for key in attrs))
            self.assertNotEqual(attrs.get("http-equiv", "").lower(), "refresh")
            if tag == "script":
                self.assertEqual(self.local_file(ROOT, attrs["src"]), ROOT / "web/site.js")
        script = (ROOT / "web/site.js").read_text(encoding="utf-8")
        self.assertNotRegex(script, r"\b(fetch|XMLHttpRequest|WebSocket|EventSource|sendBeacon|"
                                    r"localStorage|sessionStorage|indexedDB|cookie|serviceWorker)\b")


if __name__ == "__main__":
    unittest.main()
