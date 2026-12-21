# Phase 7 — Gemini Real-Time Voice Tutor

Implemented the real-time Voice Tutor foundation using Gemini Live API WebSockets.

## Delivered

- Server-authenticated voice session creation bound to an owned course.
- Short-lived Gemini Live token generation; the long-lived API key is never sent to the browser.
- Natural, guided, and revision voice modes.
- Browser microphone capture with echo cancellation, noise suppression, and automatic gain control.
- PCM microphone streaming to Gemini Live and native audio playback from Gemini.
- Server VAD interruption handling through Gemini `interrupted` events.
- Listening, connecting, speaking, thinking/error states, mute, end session, session timer, and live transcript UI.
- Voice session ownership and session lifecycle tables in Neon.
- Input and output transcription configuration for visible transcript text.

## API

- `POST /api/v1/courses/{courseId}/voice/token`
- `DELETE /api/v1/voice-sessions/{sessionId}`

## Configuration

```env
GEMINI_LIVE_MODEL=gemini-2.5-flash-native-audio-preview-12-2025
```

The model remains configurable because Live model availability changes. The browser uses the constrained ephemeral-token WebSocket endpoint and never receives `GEMINI_API_KEY`.

## Verification

- Migration `006_voice_tutor.sql` applied successfully to Neon.
- Go tests passed.
- Frontend production build passed.

The live Gemini connection was not smoke-tested without a configured API key that has Live API and ephemeral-token access. If token creation or model access fails, the UI reports the real error and does not provide simulated audio.

This follows Google’s [Live API WebSocket guidance](https://ai.google.dev/gemini-api/docs/live-api/get-started-websocket) and its documented ephemeral-token flow.
