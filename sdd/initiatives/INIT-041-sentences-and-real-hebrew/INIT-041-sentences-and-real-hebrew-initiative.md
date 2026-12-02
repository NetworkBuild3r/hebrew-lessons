# INIT-041: Sentences & Real Hebrew Practice

**Initiative ID:** INIT-041 · **Status:** in progress · **Created:** 2026-12-01 · **Owner:** Brian Nelson
**Discipline Profile:** `software` · **Ticket:** none · **Branch:** `main` (in place)
**Builds on:** [INIT-040](../INIT-040-teach-the-language/INIT-040-teach-the-language-initiative.md), [RSCH-001](../../research/RSCH-001-english-to-hebrew-learning/RSCH-001-english-to-hebrew-learning-report.md), [RSCH-003](../../research/RSCH-003-language-learning-science/RSCH-003-language-learning-science-report.md), [RSCH-004](../../research/RSCH-004-course-design-and-lesson-types/RSCH-004-course-design-and-lesson-types-report.md), [RSCH-011](../../research/RSCH-011-practice-layouts-that-teach/RSCH-011-practice-layouts-that-teach-report.md)

## Why

The research in this repo (`RSCH-001`, `RSCH-003`, `RSCH-004`, `RSCH-011`) is clear:
1. Deliberate word-card drills are only ~25% of language acquisition; isolated word recall collapses to 25–39% on delayed tests unless words are met and used in real sentences.
2. ElevenLabs pronounces short Hebrew words much more naturally inside 3–5 word phrases than as bare function words (`אֶת`, `שֶׁל`).
3. `RSCH-011` evaluated five practice layouts beyond checked review and found **only one** cleared 3.0/5.0: **scrambled pointed-Hebrew sentence build with no English on the chips** (3.50/5.00), because it forces real Hebrew word-order production without giving the answer away.

Right now, a learner can study Lessons 1–10 of the common-word course and never hear, read, or build a single Hebrew sentence.

## Specs

- **SPEC-001** (`content`): Curated, pointed Modern Hebrew mini-sentences for Lessons 1–10 (`internal/speech/sentences.go` + `sentences_test.go`), using natural spoken forms and everyday prefixes in context.
- **SPEC-002** (`web`): Voiced "Hear them in real Hebrew" section on `/lessons/{number}` with on-demand cached ElevenLabs audio, pointed Hebrew, transliteration, English translation, and a "Listen, then say it aloud" shadow cue.
- **SPEC-003** (`web`): Interactive "Build the sentence" practice on `/lessons/{number}` (`RSCH-011` layout C: English prompt, scrambled pointed-Hebrew word chips with no English on chips, tap-to-order build zone, Check/Reset/Next, and audio replay on feedback).

## Constraints

- **No invented or broken Hebrew.** Every sentence is curated, pointed Modern Hebrew with natural spoken verb forms.
- **ElevenLabs audio only, permanently cached.** No browser Web Speech API fallback.
- **Strict CSP & CSS lint.** External JS only (`sentence_build.js`), logical CSS properties only, `tokens.css` variables only, verified by `TestShippedCSS*` and `TestMotionLint*`.
- **Local verification only.** All specs verified with `go test`, `go build`, and live browser QA on `http://127.0.0.1:8080`.
