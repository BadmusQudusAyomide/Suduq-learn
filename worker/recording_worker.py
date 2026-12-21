import logging,os,time,psycopg
from audio_transcriber import process_recording
logging.basicConfig(level=os.getenv("LOG_LEVEL","INFO"));log=logging.getLogger("examprep.recording-worker")
def main():
    dsn=os.getenv("DATABASE_URL");
    if not dsn: raise SystemExit("DATABASE_URL is required")
    while True:
        with psycopg.connect(dsn) as conn:
            job=conn.execute("""WITH next AS (SELECT id FROM recording_jobs WHERE status='queued' ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE recording_jobs j SET status='processing',attempts=attempts+1,updated_at=now() FROM next WHERE j.id=next.id RETURNING j.id,j.recording_id,j.owner_user_id""").fetchone()
            if not job: time.sleep(float(os.getenv("PROCESSOR_POLL_SECONDS","3")));continue
            try:
                conn.execute("UPDATE course_recordings SET processing_status='processing',transcript_status='processing' WHERE id=%s",(job[1],));process_recording(conn,job[1],job[2],os.getenv("STORAGE_ROOT","storage/private"));log.info("processed recording_id=%s",job[1])
            except Exception as error:
                log.exception("recording processing failed recording_id=%s",job[1]);conn.execute("UPDATE recording_jobs SET status='failed',updated_at=now() WHERE id=%s",(job[0],));conn.execute("UPDATE course_recordings SET processing_status='failed',transcript_status='failed',error_message=%s WHERE id=%s",(type(error).__name__,job[1]))
if __name__=="__main__":main()
