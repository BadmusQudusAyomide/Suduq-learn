MISSING_INFORMATION = "I couldn't find sufficient information about this in your uploaded course materials."

def hybrid_rank(rows, query_terms, limit=8):
    terms = {term.lower() for term in query_terms.split() if term}
    scored = []
    for row in rows:
        text = row["text"].lower()
        keyword = sum(term in text for term in terms) / max(len(terms), 1)
        row = {**row, "score": 0.7 * float(row.get("semantic_score", 0)) + 0.3 * keyword}
        scored.append(row)
    return sorted(scored, key=lambda item: item["score"], reverse=True)[:limit]

def validate_citations(chunks):
    return all(c.get("document_id") and (c.get("page_number") or c.get("slide_number")) for c in chunks)
