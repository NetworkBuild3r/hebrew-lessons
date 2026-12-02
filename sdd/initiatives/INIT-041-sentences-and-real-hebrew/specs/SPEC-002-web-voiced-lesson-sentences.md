# SPEC-002 · web: Voiced "Hear them in real Hebrew" section on `/lessons/{number}`

## Metadata

```yaml
spec_id: SPEC-002
initiative_id: INIT-041
title: "Voiced lesson sentences on /lessons/{number}"
domain: web
status: complete
blocked_by: [SPEC-001]
blocks: [SPEC-003]
```

## What to build

- `internal/web/course_lesson.go`:
  - Load `speech.LessonSentences(number)` on `GET /lessons/{number}`.
  - Include sentence `Pointed` strings in `s.ensureWordClips(r.Context(), texts)` so ElevenLabs synthesizes and caches sentence audio on demand alongside the 5 words.
  - Attach `AudioURL` per sentence using `s.clipURLCached`.
- `internal/web/views/course_lesson.templ` & `internal/web/static/css/shell.css`:
  - Render a **"Hear them in real Hebrew"** section when `len(v.Sentences) > 0`, showing each sentence's clickable audio orb (`@clip`), pointed Hebrew, transliteration, English translation, and a quiet "Listen, then say it aloud" cue.
  - Style with `tokens.css` variables and logical CSS properties only.

## Acceptance criteria

- [ ] `GET /lessons/1` renders the lesson's sentences with pointed Hebrew, transliteration, English, and clickable audio clips when TTS is configured.
- [ ] Second visit to `/lessons/1` serves all sentence clips from cache with zero additional TTS calls.
- [ ] `TestShippedCSS*`, `TestMotionLint*`, and new `internal/web` tests pass.
