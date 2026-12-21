from pathlib import Path
from reportlab.pdfgen import canvas
from pptx import Presentation
from docx import Document
from worker.extractor import extract_document, chunk_units

def test_pdf_page_preservation(tmp_path):
    path = tmp_path / "lecture.pdf"; pdf = canvas.Canvas(str(path)); pdf.drawString(72, 720, "Operating systems coordinate hardware and software resources."); pdf.showPage(); pdf.drawString(72, 720, "Processes are programs in execution."); pdf.save()
    pages = extract_document(path)
    assert [p.page_number for p in pages] == [1, 2]
    assert pages[0].extraction_status == "extracted"

def test_pptx_slide_preservation(tmp_path):
    path = tmp_path / "lecture.pptx"; presentation = Presentation()
    for text in ("Memory management allocates address space.", "Scheduling selects the next runnable process."):
        slide = presentation.slides.add_slide(presentation.slide_layouts[5]); slide.shapes.title.text = text
    presentation.save(path)
    slides = extract_document(path)
    assert [p.slide_number for p in slides] == [1, 2]

def test_docx_and_txt_and_chunks(tmp_path):
    docx = tmp_path / "notes.docx"; doc = Document(); doc.add_paragraph("Virtual memory maps logical addresses to physical memory."); doc.save(docx)
    txt = tmp_path / "notes.txt"; txt.write_text("A database index accelerates lookup by maintaining an ordered access structure.", encoding="utf-8")
    assert extract_document(docx)[0].page_number == 1
    assert extract_document(txt)[0].page_number == 1
    chunks = chunk_units(extract_document(txt), max_chars=30)
    assert chunks and chunks[0]["page_number"] == 1
