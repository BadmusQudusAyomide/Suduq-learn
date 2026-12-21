from worker.retrieval import hybrid_rank, validate_citations, MISSING_INFORMATION

def test_hybrid_ranking_and_citation_validation():
    rows = [{"text": "memory management allocates pages", "semantic_score": .8, "document_id": "d1", "page_number": 4}, {"text": "unrelated topic", "semantic_score": .9, "document_id": "d2", "page_number": 2}]
    assert hybrid_rank(rows, "memory pages")[0]["document_id"] == "d1"
    assert validate_citations(rows)
    assert not validate_citations([{"document_id": "d1", "text": "no location"}])
    assert "uploaded course materials" in MISSING_INFORMATION
