# SPEC-003 · web: Interactive "Build the sentence" practice (`RSCH-011` Layout C)

## Metadata

```yaml
spec_id: SPEC-003
initiative_id: INIT-041
title: "Interactive scrambled pointed-Hebrew sentence build on /lessons/{number}"
domain: web
status: complete
blocked_by: [SPEC-001, SPEC-002]
```

## What to build

- `internal/web/views/course_lesson.templ`:
  - Render a **"Build the sentence"** interactive card when `len(v.Sentences) > 0`:
    - Shows the English prompt for the active sentence (never giving away the Hebrew order).
    - Shows an empty build zone where tapped pointed-Hebrew chips appear in RTL order.
    - Shows a bank of scrambled pointed-Hebrew chips (**no English glosses on chips**, per `RSCH-011` Layout C).
    - Controls: **Check**, **Reset**, and **Next sentence** (plus progress counter `1 / N`).
    - Feedback region: shows Correct / Not quite, reveals the right pointed Hebrew + transliteration, and offers replay of the sentence's ElevenLabs clip.
  - Load `<script src={ Asset("/static/js/sentence_build.js") } defer></script>` (strict CSP: zero inline JS).
- `internal/web/static/js/sentence_build.js`:
  - Deterministic client-side chip tap-to-add / tap-to-remove, Check against `data-answer` token order, Reset, and Next sentence cycling.
  - Plays the sentence's `<audio>` clip on Check when available.
- `internal/web/static/css/shell.css`:
  - Mobile-first logical CSS for `.sentence-build`, `.sb__zone`, `.sb__bank`, `.sb__chip`, `.sb__actions`, `.sb__feedback` using only `tokens.css` variables.

## Acceptance criteria

- [ ] `/lessons/1` renders the Build the sentence widget with scrambled pointed-Hebrew chips and no English on chips.
- [ ] Tapping chips into the right order and clicking Check marks the sentence correct; wrong order marks it wrong and shows the right answer; Reset clears the build zone; Next advances to the next sentence.
- [ ] `TestShippedCSS*`, `TestMotionLint*`, `internal/web` tests, and live browser QA pass.
