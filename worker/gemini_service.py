import json, os, time, urllib.request, urllib.error

class GeminiEmbeddingService:
    def __init__(self, api_key=None, model=None, dimensions=None, timeout=30):
        self.api_key = api_key or os.getenv("GEMINI_API_KEY", "")
        self.model = model or os.getenv("GEMINI_EMBEDDING_MODEL", "gemini-embedding-001")
        self.dimensions = int(dimensions or os.getenv("GEMINI_EMBEDDING_DIMENSIONS", "768"))
        self.timeout = timeout

    def embed(self, text: str) -> tuple[list[float], dict]:
        if not self.api_key:
            raise RuntimeError("GEMINI_API_KEY_REQUIRED")
        payload = json.dumps({"content": {"parts": [{"text": text}]}, "output_dimensionality": self.dimensions}).encode()
        request = urllib.request.Request(f"https://generativelanguage.googleapis.com/v1beta/models/{self.model}:embedContent", data=payload, headers={"Content-Type": "application/json", "x-goog-api-key": self.api_key})
        last = None
        for attempt in range(3):
            try:
                with urllib.request.urlopen(request, timeout=self.timeout) as response:
                    result = json.loads(response.read())
                    values = result.get("embedding", {}).get("values", [])
                    if not values: raise RuntimeError("GEMINI_EMPTY_EMBEDDING")
                    return values, result.get("usageMetadata", {})
            except urllib.error.HTTPError as error:
                detail = error.read().decode("utf-8", errors="replace")[:500]
                last = RuntimeError(f"GEMINI_HTTP_{error.code}: {detail}")
                if error.code not in (429, 500, 502, 503, 504): raise last
            except (urllib.error.URLError, TimeoutError) as error:
                last = error
            time.sleep(0.2 * (2 ** attempt))
        raise last or RuntimeError("GEMINI_REQUEST_FAILED")
