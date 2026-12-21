from dataclasses import dataclass
from pathlib import Path
from typing import Any

MIN_TEXT_CHARS = 20

@dataclass
class SourceUnit:
    page_number: int | None
    slide_number: int | None
    text: str
    extraction_status: str
    metadata: dict[str, Any]

def _unit(page: int | None, slide: int | None, text: str, metadata=None) -> SourceUnit:
    clean = " ".join((text or "").split())
    status = "extracted" if len(clean) >= MIN_TEXT_CHARS else ("empty" if not clean else "low_text")
    return SourceUnit(page, slide, clean, status, metadata or {})

def extract_document(path: str | Path) -> list[SourceUnit]:
    path = Path(path)
    ext = path.suffix.lower()
    if ext == ".pdf":
        from pypdf import PdfReader
        return [_unit(i, None, page.extract_text() or "") for i, page in enumerate(PdfReader(str(path)).pages, 1)]
    if ext == ".pptx":
        from pptx import Presentation
        result = []
        for i, slide in enumerate(Presentation(str(path)).slides, 1):
            text = "\n".join(shape.text for shape in slide.shapes if hasattr(shape, "text"))
            result.append(_unit(None, i, text))
        return result
    if ext == ".docx":
        from docx import Document
        paragraphs = [p.text.strip() for p in Document(str(path)).paragraphs if p.text.strip()]
        text = "\n".join(paragraphs)
        return [_unit(i + 1, None, text[i:i + 5000], {"logical_page": True}) for i in range(0, len(text), 5000)] or [_unit(1, None, "", {"logical_page": True})]
    if ext == ".txt":
        text = path.read_text(encoding="utf-8", errors="replace")
        return [_unit(i + 1, None, text[i:i + 5000], {"logical_page": True}) for i in range(0, len(text), 5000)] or [_unit(1, None, "", {"logical_page": True})]
    raise ValueError("unsupported document type")

def chunk_units(units: list[SourceUnit], max_chars: int = 1800, overlap: int = 180) -> list[dict[str, Any]]:
    chunks: list[dict[str, Any]] = []
    for unit in units:
        if not unit.text:
            continue
        paragraphs = [p.strip() for p in unit.text.splitlines() if p.strip()] or [unit.text]
        buffer = ""
        for paragraph in paragraphs:
            if buffer and len(buffer) + len(paragraph) + 1 > max_chars:
                chunks.append({"page_number": unit.page_number, "slide_number": unit.slide_number, "text": buffer, "extraction_status": unit.extraction_status, "metadata": unit.metadata})
                buffer = buffer[-overlap:] + " " + paragraph
            else:
                buffer = (buffer + " " + paragraph).strip()
        if buffer:
            chunks.append({"page_number": unit.page_number, "slide_number": unit.slide_number, "text": buffer, "extraction_status": unit.extraction_status, "metadata": unit.metadata})
    return chunks
