"""Bounded audio transcription worker. Gemini receives one generated audio chunk per request."""
import base64,json,os,subprocess,tempfile,time,urllib.request,urllib.parse
from pathlib import Path
def chunks(path:Path, directory:Path):
    seconds=int(os.getenv("AUDIO_CHUNK_SECONDS","600"));out=directory/"chunk_%03d.m4a";subprocess.run([os.getenv("FFMPEG_PATH","ffmpeg"),"-y","-i",str(path),"-f","segment","-segment_time",str(seconds),"-c:a","aac","-b:a","64k",str(out)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);return sorted(directory.glob("chunk_*.m4a")),seconds
def transcribe(path:Path,offset:float):
    key=os.getenv("GEMINI_API_KEY","");model=os.getenv("GEMINI_TRANSCRIPTION_MODEL","gemini-2.5-flash");
    if not key: raise RuntimeError("GEMINI_API_KEY_REQUIRED")
    data=base64.b64encode(path.read_bytes()).decode();prompt='Transcribe this lecture accurately. Return JSON only as an array of objects with startSeconds, endSeconds, text, and speakerLabel. Use speaker labels only as Speaker 1, Speaker 2 when reliably distinguishable. Do not invent names. Preserve the spoken language and do not summarize.'
    payload={"contents":[{"parts":[{"text":prompt},{"inline_data":{"mime_type":"audio/mp4","data":data}}]}],"generationConfig":{"responseMimeType":"application/json"}}
    req=urllib.request.Request(f"https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent",data=json.dumps(payload).encode(),headers={"Content-Type":"application/json","x-goog-api-key":key})
    with urllib.request.urlopen(req,timeout=120) as response: result=json.loads(response.read())
    text=result["candidates"][0]["content"]["parts"][0]["text"];segments=json.loads(text)
    for segment in segments:
        segment["startSeconds"]=float(segment.get("startSeconds",0))+offset;segment["endSeconds"]=float(segment.get("endSeconds",segment["startSeconds"]))+offset
        if segment.get("speakerLabel") not in ("Speaker 1","Speaker 2","Speaker 3","Speaker 4","Speaker 5","Speaker 6","Speaker 7","Speaker 8"): segment["speakerLabel"]=None
    return segments
def process_recording(conn,recording_id,owner_id,storage_root):
    row=conn.execute("SELECT storage_key FROM course_recordings WHERE id=%s AND owner_user_id=%s",(recording_id,owner_id)).fetchone();
    if not row: raise RuntimeError("RECORDING_NOT_FOUND")
    source=Path(storage_root)/Path(row[0]).name
    downloaded=None
    if str(row[0]).startswith(("https://", "http://")):
        suffix=Path(urllib.parse.urlparse(row[0]).path).suffix or ".bin"
        downloaded=Path(tempfile.mktemp(suffix=suffix));urllib.request.urlretrieve(row[0],downloaded);source=downloaded
    try:
        with tempfile.TemporaryDirectory() as temp:
            files,step=chunks(source,Path(temp));all_segments=[]
            for i,file in enumerate(files): all_segments.extend(transcribe(file,i*step))
    finally:
        if downloaded: downloaded.unlink(missing_ok=True)
    with conn.transaction():
        conn.execute("DELETE FROM transcript_segments WHERE recording_id=%s",(recording_id,))
        for i,s in enumerate(all_segments): conn.execute("INSERT INTO transcript_segments(recording_id,owner_user_id,segment_index,start_seconds,end_seconds,speaker_label,text) VALUES(%s,%s,%s,%s,%s,%s,%s)",(recording_id,owner_id,i,s["startSeconds"],s["endSeconds"],s.get("speakerLabel"),s["text"]))
        conn.execute("UPDATE course_recordings SET processing_status='processed',transcript_status='completed',processed_at=now() WHERE id=%s",(recording_id,))
        conn.execute("UPDATE recording_jobs SET status='completed',updated_at=now() WHERE recording_id=%s",(recording_id,))
