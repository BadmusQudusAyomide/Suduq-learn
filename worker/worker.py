"""Small, restart-safe document worker for Neon-backed processing jobs."""
import hashlib, json, logging, os, time, tempfile, urllib.request
from pathlib import Path
from urllib.parse import urlparse
import psycopg
from extractor import extract_document, chunk_units
from gemini_service import GeminiEmbeddingService

logging.basicConfig(level=os.getenv("LOG_LEVEL", "INFO"), format="%(asctime)s %(levelname)s %(message)s")
log = logging.getLogger("examprep.worker")

def storage_path(key):
    if key.startswith("https://") or key.startswith("http://"):
        suffix = Path(urlparse(key).path).suffix or ".bin"
        handle = tempfile.NamedTemporaryFile(delete=False, suffix=suffix)
        handle.close()
        urllib.request.urlretrieve(key, handle.name)
        return Path(handle.name)
    root = Path(os.getenv("STORAGE_ROOT", "storage/private")); clean = Path(key).name
    if clean != key: raise ValueError("invalid storage key")
    return root / clean

def claim_job(conn):
    with conn.transaction():
        row = conn.execute("""WITH next_job AS (SELECT id FROM document_jobs WHERE status='queued' AND available_at <= now() AND attempts < max_attempts ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE document_jobs j SET status='processing', attempts=j.attempts+1, started_at=now(), updated_at=now() FROM next_job WHERE j.id=next_job.id RETURNING j.id,j.document_id,j.owner_user_id""").fetchone()
        if not row: return None
        conn.execute("UPDATE course_documents SET status='processing', error_message=NULL WHERE id=%s", (row[1],))
        return row

def process_job(conn, job):
    job_id, document_id, owner_id = job
    doc = conn.execute("SELECT course_id,title,storage_key,category,lecture_week_id FROM course_documents WHERE id=%s AND owner_user_id=%s", (document_id, owner_id)).fetchone()
    if not doc: raise RuntimeError("DOCUMENT_NOT_FOUND")
    units = extract_document(storage_path(doc[2])); chunks = chunk_units(units)
    conn.execute("DELETE FROM document_pages WHERE document_id=%s", (document_id,))
    page_ids = {}
    for unit in units:
        page_id = conn.execute("""INSERT INTO document_pages(document_id,owner_user_id,course_id,page_number,slide_number,original_text,char_count,extraction_status,metadata) VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s) RETURNING id""", (document_id,owner_id,doc[0],unit.page_number,unit.slide_number,unit.text,len(unit.text),unit.extraction_status,json.dumps(unit.metadata))).fetchone()[0]
        page_ids[(unit.page_number, unit.slide_number)] = page_id
    service = GeminiEmbeddingService()
    conn.execute("DELETE FROM document_chunks WHERE document_id=%s", (document_id,))
    for chunk in chunks:
        started = time.perf_counter()
        vector, usage = service.embed(f"title: {doc[1]} | text: {chunk['text']}")
        page_id = page_ids.get((chunk["page_number"], chunk["slide_number"]))
        vector_value = "[" + ",".join(str(float(value)) for value in vector) + "]"
        conn.execute("""INSERT INTO document_chunks(document_id,page_id,owner_user_id,course_id,lecture_week_id,category,page_number,slide_number,original_text,embedding,extraction_status) VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s,%s::vector,%s)""", (document_id,page_id,owner_id,doc[0],doc[4],doc[3],chunk["page_number"],chunk["slide_number"],chunk["text"],vector_value,chunk["extraction_status"]))
        latency = int((time.perf_counter() - started) * 1000)
        conn.execute("""INSERT INTO ai_runs(owner_user_id,course_id,document_id,operation,model,status,input_tokens,metadata,latency_ms) VALUES(%s,%s,%s,'embedding',%s,'succeeded',%s,%s,%s)""", (owner_id, doc[0], document_id, service.model, usage.get("promptTokenCount", 0), json.dumps({"dimensions": len(vector)}), latency))
    conn.execute("UPDATE course_documents SET status='processed', page_count=%s, processed_at=now(), low_text_pages=(SELECT COALESCE(jsonb_agg(page_number) FILTER (WHERE extraction_status IN ('low_text','empty')), '[]'::jsonb) FROM document_pages WHERE document_id=%s) WHERE id=%s", (len(units),document_id,document_id))
    conn.execute("UPDATE document_jobs SET status='completed',completed_at=now(),updated_at=now() WHERE id=%s", (job_id,))

def fail_job(conn, job, error):
    safe = type(error).__name__
    with conn.transaction():
        conn.execute("UPDATE document_jobs SET status=CASE WHEN attempts < max_attempts THEN 'queued' ELSE 'failed' END,error_message=%s,updated_at=now() WHERE id=%s", (safe,job[0]))
        conn.execute("UPDATE course_documents SET status=CASE WHEN (SELECT status FROM document_jobs WHERE id=%s)='failed' THEN 'failed' ELSE 'queued' END,error_message=%s WHERE id=%s", (job[0],safe,job[1]))

def main():
    dsn=os.getenv("DATABASE_URL");
    if not dsn: raise SystemExit("DATABASE_URL is required")
    poll=float(os.getenv("PROCESSOR_POLL_SECONDS","3"))
    while True:
        try:
            with psycopg.connect(dsn) as conn:
                job=claim_job(conn)
                if job:
                    try:
                        with conn.transaction(): process_job(conn,job)
                        log.info("processed document_id=%s job_id=%s",job[1],job[0])
                    except Exception as error:
                        log.exception("document processing failed document_id=%s",job[1]); fail_job(conn,job,error)
                else: time.sleep(poll)
        except Exception:
            log.exception("worker database cycle failed"); time.sleep(poll)

if __name__ == "__main__": main()
