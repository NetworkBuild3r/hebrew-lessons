package web

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/NetworkBuild3r/hebrew-lessons/internal/audio"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/session"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/units"
)

// wordClipBudget bounds how long a page or review request will wait for
// ElevenLabs to synthesize missing word clips. Clips already stored in
// audio_assets are served immediately and never enter this path.
const wordClipBudget = 18 * time.Second

// maxReviewClipsPerBuild caps how many uncached clips a single review sitting
// will synthesize upfront before building the queue, keeping first-load latency
// bounded inside the HTTP write timeout.
const maxReviewClipsPerBuild = 12

type clipFlightCall struct {
	done chan struct{}
}

// clipFlightState deduplicates concurrent on-demand ElevenLabs requests for
// the same normalized Hebrew text across requests.
type clipFlightState struct {
	mu     sync.Mutex
	active map[string]*clipFlightCall
}

// ensureWordClips makes sure every pointed Hebrew text in texts has a cached
// ElevenLabs recording in audio_assets and on disk. Stored clips are skipped
// without hitting the network. Concurrent requests for the same word coalesce
// so ElevenLabs is never billed twice for one word. Provider errors are logged
// and swallowed so pages still render cleanly.
func (s *server) ensureWordClips(ctx context.Context, texts []string) {
	if s == nil || s.store == nil || s.speech == nil || s.speech.TTS == nil || s.speech.Store == nil {
		return
	}
	if len(texts) == 0 {
		return
	}

	// Filter to normalized, unique texts that do not yet have a stored clip.
	seen := make(map[string]struct{}, len(texts))
	var missing []string
	for _, raw := range texts {
		key := units.Normalize(raw)
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		if asset, ok, err := s.store.AudioByText(ctx, key); err == nil && ok && asset.ID != "" {
			continue
		}
		missing = append(missing, key)
	}
	if len(missing) == 0 {
		return
	}

	// Claim texts not already being synthesized by another request, and wait
	// on any that are.
	var own []string
	var wait []*clipFlightCall
	s.clipFlight.mu.Lock()
	if s.clipFlight.active == nil {
		s.clipFlight.active = map[string]*clipFlightCall{}
	}
	for _, key := range missing {
		if inFlight, ok := s.clipFlight.active[key]; ok {
			wait = append(wait, inFlight)
			continue
		}
		call := &clipFlightCall{done: make(chan struct{})}
		s.clipFlight.active[key] = call
		own = append(own, key)
	}
	s.clipFlight.mu.Unlock()

	if len(own) > 0 {
		func() {
			defer func() {
				s.clipFlight.mu.Lock()
				for _, key := range own {
					if call, ok := s.clipFlight.active[key]; ok {
						delete(s.clipFlight.active, key)
						close(call.done)
					}
				}
				s.clipFlight.mu.Unlock()
			}()

			budget := wordClipBudget
			if audio.CallBudget > 0 && audio.CallBudget < budget {
				budget = audio.CallBudget
			}
			gctx, cancel := context.WithTimeout(ctx, budget)
			defer cancel()

			for start := 0; start < len(own); start += audio.BatchSize {
				if gctx.Err() != nil {
					break
				}
				end := min(start+audio.BatchSize, len(own))
				results, err := s.speech.Generate(gctx, own[start:end])
				if err != nil {
					slog.Warn("on-demand word audio generation error", "err", err)
					return
				}
				for _, res := range results {
					if res.Status == audio.StatusFailed {
						slog.Warn("on-demand word audio failed", "text", res.TextNFC, "detail", res.Detail)
					}
				}
			}
		}()
	}

	for _, call := range wait {
		select {
		case <-call.done:
		case <-ctx.Done():
			return
		}
	}
}

// ensureReviewClips warms ElevenLabs audio for the learner's due study words
// and next few unintroduced course words before a review session is built, so
// listen cards and audio prompts are available immediately.
func (s *server) ensureReviewClips(ctx context.Context, userID int64) {
	if s == nil || s.store == nil || s.speech == nil || s.speech.TTS == nil || s.speech.Store == nil {
		return
	}
	now := s.now()
	cards, err := s.store.ListStudyCards(ctx, userID, now, now.Add(-session.ConfusionWindow))
	if err != nil {
		return
	}
	seenLex := map[int64]bool{}
	var texts []string
	addLex := func(lexID int64) {
		if len(texts) >= maxReviewClipsPerBuild || seenLex[lexID] {
			return
		}
		seenLex[lexID] = true
		face, ok, err := s.store.LexemeByID(ctx, lexID)
		if err != nil || !ok || face.TextNFC == "" || face.AudioID != "" {
			return
		}
		if asset, has, err := s.store.AudioByText(ctx, units.Normalize(face.TextNFC)); err == nil && has && asset.ID != "" {
			return
		}
		texts = append(texts, face.TextNFC)
	}
	for _, c := range cards {
		if c.Due.After(now) {
			continue
		}
		addLex(c.LexemeID)
	}
	if len(texts) < maxReviewClipsPerBuild {
		if course, err := s.store.CourseLexemes(ctx); err == nil {
			have, _ := s.store.CourseCardLexemes(ctx, userID)
			for _, row := range course {
				if len(texts) >= maxReviewClipsPerBuild {
					break
				}
				if have[row.LexemeID] {
					continue
				}
				addLex(row.LexemeID)
			}
		}
	}
	if len(texts) > 0 {
		s.ensureWordClips(ctx, texts)
	}
}
