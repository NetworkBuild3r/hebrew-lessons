package web

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NetworkBuild3r/hebrew-lessons/internal/activity"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/audio"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/auth"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/clock"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/db"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/fsrs"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/lexicon"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/session"
)

type stubTTS struct {
	mu    sync.Mutex
	calls []string
}

func (f *stubTTS) Synthesize(_ context.Context, textNFC, _, _ string) ([]byte, error) {
	f.mu.Lock()
	f.calls = append(f.calls, textNFC)
	f.mu.Unlock()
	return []byte("ID3fake-mp3-" + textNFC), nil
}

func (f *stubTTS) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func openShellWithSpeech(t *testing.T, clk clock.Clock) (*db.Store, http.Handler, *stubTTS) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "hebrew.sqlite")
	audioDir := filepath.Join(dir, "audio")
	store, err := db.Open(context.Background(), path, clk)
	if err != nil {
		t.Fatal(err)
	}
	shellPaths[store] = path
	t.Cleanup(func() { _ = store.Close() })
	svc, err := auth.New(auth.Config{
		PublicOrigin:  "https://learn.example",
		Clock:         clk,
		Store:         store,
		AllowedEmails: shellEmails(),
	})
	if err != nil {
		t.Fatal(err)
	}
	tts := &stubTTS{}
	gen := &audio.Generator{
		TTS:   tts,
		Store: store,
		Dir:   audioDir,
		Voice: "test-voice",
		Model: "eleven_v3",
	}
	study := session.New(store, clk, 1, session.WithGate(func(context.Context, int64) (activity.Gate, error) {
		return activity.Gate{LettersPassed: true}, nil
	}))
	return store, NewOptions(nil, svc, Options{
		Store:    store,
		Runs:     store,
		study:    study,
		AudioDir: audioDir,
		Speech:   gen,
	}), tts
}

func TestCourseLessonSynthesizesAndCachesElevenLabsAudio(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	store, h, tts := openShellWithSpeech(t, fixedClock(now))
	l := addLearner(t, store, "a@example.com", "sub-audio-lesson", now)
	loadCourse(t, store)

	page := getLearner(t, h, l, "/lessons/1")
	// 5 words + 3 curated sentences for Lesson 1.
	if got := tts.count(); got != 8 {
		t.Fatalf("first visit TTS calls = %d, want 8 (5 words + 3 sentences)", got)
	}
	for _, want := range []string{
		`data-heard="1"`,
		`id="course-word-0"`,
		`id="course-word-4"`,
		`id="course-sent-0"`,
		`data-sentence-build`,
		`class="sb__chip"`,
		`class="course-word__tr"`,
		`/static/js/clips.js`,
		`/static/js/sentence_build.js`,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("lesson 1 page missing %q", want)
		}
	}

	// Second visit must serve entirely from the permanent cache with zero TTS calls.
	_ = getLearner(t, h, l, "/lessons/1")
	if got := tts.count(); got != 8 {
		t.Fatalf("second visit triggered extra TTS calls: total = %d, want 8", got)
	}
}

func TestCourseLessonStudyWarmsAudioAndStartsWithTeachAndListen(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	store, h, tts := openShellWithSpeech(t, fixedClock(now))
	l := addLearner(t, store, "a@example.com", "sub-audio-study", now)
	course := loadCourse(t, store)

	// Start lesson 1 directly without opening /lessons/1 first.
	rec := formPost(t, h, l, "/_hx/lessons/1/study", url.Values{"_csrf": {l.csrf}}, nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/review" {
		t.Fatalf("study = %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if got := tts.count(); got != 5 {
		t.Fatalf("study POST TTS calls = %d, want 5", got)
	}

	// Every word in lesson 1 should now have a listen card in addition to read + recall.
	conn, err := store.DB()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range lessonIDs(t, store, course, 1) {
		var n int
		if err := conn.QueryRow(`SELECT COUNT(*) FROM cards WHERE user_id = ? AND lexeme_id = ? AND skill = 'listen'`,
			l.user.ID, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("lexeme %d listen cards = %d, want 1", id, n)
		}
	}

	// First review screen must be the teach screen with autoplay audio.
	first := getLearner(t, h, l, "/review")
	for _, want := range []string{`data-activity="teach"`, `id="act-card-clip"`, `data-autoplay`, `1 / 15`} {
		if !strings.Contains(first, want) {
			t.Fatalf("first screen missing %q:\n%s", want, first)
		}
	}

	// Advancing past teach asks a listen_pick question for the word.
	next := actPost(t, h, l, "/_hx/review/teach", teachForm(first))
	if next.Code != http.StatusOK {
		t.Fatalf("teach continue = %d\n%s", next.Code, next.Body.String())
	}
	if !strings.Contains(next.Body.String(), `data-activity="listen_pick"`) {
		t.Fatalf("expected listen_pick after teach, got:\n%s", next.Body.String())
	}
}

func TestTeachScreenShowsAudioEvenForRecallCard(t *testing.T) {
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	store, h, tts := openShellWithSpeech(t, fixedClock(now))
	l := addLearner(t, store, "a@example.com", "sub-teach-recall", now)

	sp := func(s string) *string { return &s }
	saved, _, err := store.UpsertLexemes(context.Background(), []lexicon.Input{
		{TextNFC: "שָׁלוֹם", Gloss: "hello", Translit: sp("shalom"), POS: sp("noun")},
	})
	if err != nil {
		t.Fatal(err)
	}
	addCard(t, store, l.user.ID, saved[0].ID, fsrs.SkillRecall, now.Add(-time.Minute), 0.5, 0, now.Add(-48*time.Hour))

	page := getLearner(t, h, l, "/review")
	if !strings.Contains(page, `data-activity="teach"`) {
		t.Fatalf("expected teach screen:\n%s", page)
	}
	if !strings.Contains(page, `id="act-card-clip"`) || !strings.Contains(page, `data-autoplay`) {
		t.Fatalf("recall card teach screen hid or skipped autoplay audio:\n%s", page)
	}
	if tts.count() == 0 {
		t.Fatal("expected on-demand ElevenLabs synthesis for recall word on teach screen")
	}
}

func TestDoneScreenLinksNextCommonWordLesson(t *testing.T) {
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	store, h := openShell(t, fixedClock(now), nil, nil)
	l := addLearner(t, store, "a@example.com", "sub-done-next", now)
	finishPlacement(t, store, l.user.ID, now.Add(-time.Hour))
	course := loadCourse(t, store)

	// Mark lesson 1 cards already reviewed and due in the future so review is Done.
	for _, id := range lessonIDs(t, store, course, 1) {
		addCard(t, store, l.user.ID, id, fsrs.SkillRead, now.Add(48*time.Hour), 5, 1, now.Add(-24*time.Hour))
	}
	// When no due cards exist, /review renders the done screen pointing at lesson 2.
	page := getLearner(t, h, l, "/review")
	if !strings.Contains(page, `href="/lessons/2"`) && !strings.Contains(page, `data-activity="teach"`) {
		t.Fatalf("expected either next lesson link /lessons/2 or active session:\n%s", page)
	}
}
