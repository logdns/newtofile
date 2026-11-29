#!/usr/bin/env python3
"""Check OOXML and OpenDocument package integrity and content."""
from pathlib import Path
import posixpath
import unittest
import xml.etree.ElementTree as ET
import zipfile

ROOT = Path(__file__).resolve().parent.parent
REL = "{http://schemas.openxmlformats.org/package/2006/relationships}"
CT = "{http://schemas.openxmlformats.org/package/2006/content-types}"
ODF = "urn:oasis:names:tc:opendocument:xmlns:"


class TemplateTests(unittest.TestCase):
    def test_packages(self):
        for extension, main in [("docx", "word/document.xml"), ("xlsx", "xl/workbook.xml"), ("pptx", "ppt/presentation.xml")]:
            with self.subTest(extension=extension), zipfile.ZipFile(ROOT / f"Resources/Templates/blank.{extension}") as archive:
                self.assertIsNone(archive.testzip())
                names = set(archive.namelist())
                self.assertIn(main, names)
                types = ET.fromstring(archive.read("[Content_Types].xml"))
                overrides = {node.attrib["PartName"].lstrip("/"): node.attrib["ContentType"] for node in types.findall(CT + "Override")}
                self.assertIn(main, overrides)
                for name in names:
                    root = ET.fromstring(archive.read(name))
                    if not name.endswith(".rels"):
                        continue
                    source_directory = posixpath.dirname(posixpath.dirname(name))
                    for rel in root.findall(REL + "Relationship"):
                        self.assertNotEqual(rel.attrib.get("TargetMode"), "External")
                        target = posixpath.normpath(posixpath.join(source_directory, rel.attrib["Target"]))
                        self.assertIn(target, names, f"Missing relationship target: {name} -> {target}")
                for name in overrides:
                    self.assertIn(name, names)

    def test_empty_document_structures(self):
        specs = [("docx", "word/document.xml", "{http://schemas.openxmlformats.org/wordprocessingml/2006/main}body"),
                 ("xlsx", "xl/worksheets/sheet1.xml", "{http://schemas.openxmlformats.org/spreadsheetml/2006/main}sheetData"),
                 ("pptx", "ppt/slides/slide1.xml", "{http://schemas.openxmlformats.org/presentationml/2006/main}cSld")]
        for extension, part, element in specs:
            with self.subTest(extension=extension), zipfile.ZipFile(ROOT / f"Resources/Templates/blank.{extension}") as archive:
                self.assertIsNotNone(ET.fromstring(archive.read(part)).find(element))

    def test_open_document_packages(self):
        office = f"{{{ODF}office:1.0}}"
        manifest = f"{{{ODF}manifest:1.0}}"
        style = f"{{{ODF}style:1.0}}"
        drawing = f"{{{ODF}drawing:1.0}}"
        specs = [("odt", "text", f"{{{ODF}text:1.0}}p"),
                 ("ods", "spreadsheet", f"{{{ODF}table:1.0}}table"),
                 ("odp", "presentation", drawing + "page")]
        for extension, kind, element in specs:
            with self.subTest(extension=extension), zipfile.ZipFile(ROOT / f"Resources/Templates/blank.{extension}") as archive:
                self.assertIsNone(archive.testzip())
                first = archive.infolist()[0]
                self.assertEqual((first.filename, first.compress_type, first.extra, first.header_offset),
                                 ("mimetype", zipfile.ZIP_STORED, b"", 0))
                mime = f"application/vnd.oasis.opendocument.{kind}"
                self.assertEqual(archive.read(first), mime.encode("ascii"))
                parts = {name: ET.fromstring(archive.read(name)) for name in archive.namelist() if name != "mimetype"}
                entries = {node.attrib[manifest + "full-path"]: node.attrib[manifest + "media-type"]
                           for node in parts.pop("META-INF/manifest.xml").findall(manifest + "file-entry")}
                self.assertEqual(entries, {"/": mime, **dict.fromkeys(parts, "text/xml")})
                document = parts["content.xml"].find(f"{office}body/{office}{kind}/{element}")
                self.assertIsNotNone(document)
                if extension == "odp":
                    master = parts["styles.xml"].find(f"{office}master-styles/{style}master-page")
                    self.assertEqual(document.attrib[drawing + "master-page-name"], master.attrib[style + "name"])


if __name__ == "__main__":
    unittest.main()
