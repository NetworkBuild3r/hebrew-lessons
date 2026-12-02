# SPEC-001 · content: Curated pointed Modern Hebrew sentences for Lessons 1–10

## Metadata

```yaml
spec_id: SPEC-001
initiative_id: INIT-041
title: "Curated pointed Modern Hebrew sentences for Lessons 1–10"
domain: content
status: complete
blocks: [SPEC-002, SPEC-003]
```

## What to build

### `internal/speech/sentences.go`
- `type CourseSentence struct { Lesson int; Pointed string; Translit string; English string; Tokens []string }`
- `func LessonSentences(lesson int) []CourseSentence` returns the curated 3–5 word Modern Hebrew sentences for `lesson` (2–3 sentences per lesson for Lessons 1–10).
- Every sentence has:
  - Pointed Modern Hebrew (`Pointed`) with `niqqud`
  - Natural spoken transliteration (`Translit`)
  - Clear English translation (`English`)
  - Ordered pointed-Hebrew word tokens (`Tokens`, 2–6 tokens) used by SPEC-003's scrambled sentence builder.
- `func CourseSentenceTexts() []string` returns all unique pointed sentence strings so `hebrew audio-ensure` or pre-warmers can include them if desired.

## Acceptance criteria

- [ ] Lessons 1 through 10 each have at least 2 curated pointed Modern Hebrew sentences.
- [ ] Every sentence has non-empty `Pointed`, `Translit`, `English`, and at least 2 `Tokens`.
- [ ] No duplicate pointed sentences exist across lessons.
- [ ] `go test ./internal/speech/...` passes.
