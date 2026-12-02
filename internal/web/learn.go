package web

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/NetworkBuild3r/hebrew-lessons/internal/activity"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/audio"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/auth"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/db"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/evidence"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/fsrs"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/learner"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/placement"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/session"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/studyday"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/units"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/web/views"
)

// maxStudyQueues is the most review queues kept in memory.
// The oldest is dropped when a new one would pass this.
const maxStudyQueues = 128

// server holds the learner's database and the in-memory study queues.
// Queues are keyed by the auth session id hash. A restart drops them.
// An auth session can slide for 30 days. A study queue does not: it is
// rebuilt when it is Done, and when the store clock passes the study-day
// rollover (4:00 in the learner's zone).
type server struct {
	store         *db.Store
	audioDir      string
	voices        audio.Voices
	study         *session.Service
	engine        *activity.Engine
	deck          placementDeck
	runs          placementRuns
	recheck       PlacementEngine
	bands         learner.BandSource
	showRoots     bool
	showIsaiah    bool
	showPlacement bool
	showCheckIn   bool
	localDev      bool
	zones         *studyday.Resolver
	speech        *audio.Generator
	clipFlight    clipFlightState

	mu     sync.Mutex
	queues map[string]*studyQueue
	// fixedReviewSeed keeps the service seed for every sitting. Tests that
	// inject a Service set it so the queue stays deterministic. Production
	// draws a seed once per sitting.
	fixedReviewSeed bool
}

// studyQueue is one auth session's review, including the counts the card view shows.
type studyQueue struct {
	userID   int64
	sess     *session.Session
	cur      session.CardRef
	has      bool
	index    int
	total    int
	retry    bool
	answered int
	correct  int
	done     bool
	revealed bool
	builtAt  time.Time
	// rollover is studyday.DueCutoff when the queue was built. Answers and the
	// queue itself last until then (INIT-027/SPEC-006, ADR-0023 D6).
	rollover time.Time
	// seed is the mix seed for this sitting. It is drawn once, when the queue
	// is built, and kept until the queue is Done or the study day ends, so a
	// reload serves the same order.
	seed int64
	// asked is the side a two-part letter or pattern step asks. It is pinned
	// when the step is served (and kept after a pick), so a study-day rollover
	// cannot switch the side mid-step. INIT-029/SPEC-005.
	asked string
	// servedAt is when the current letter or pattern pick was served. Drill
	// latency is now.Sub(servedAt).
	servedAt time.Time
	// item is the checked activity the current card is asked through. It is nil for a
	// flashcard and a drill. fb is set from the checked answer until Continue.
	// drillFB is set from a letter or pattern pick until Continue.
	item    *activity.Item
	fb      *answerState
	drillFB *drillState
	// teach is true when the current visit introduces a word the learner has
	// never met. The first screen shows the word and its meaning, and Continue
	// asks the question. Nothing is graded on the teach screen.
	teach bool
	// exposed is set once this visit has written its lesson_intro exposure, so the
	// teach screen and the question that follows it cannot record it twice.
	exposed bool
	// tally is a copy of Session.Tally when the sitting finished, so a reload
	// of the done screen shows the same rows.
	tally    session.Tally
	hasTally bool
	// lessonNum is the 1-based common-word course lesson number when this
	// queue was started from /lessons/{number}, or 0 for a general review.
	lessonNum int
}

// sameDay reports whether now is still before this queue's study-day rollover.
func (q *studyQueue) sameDay(now time.Time) bool {
	return q != nil && !q.rollover.IsZero() && now.Before(q.rollover)
}

// drillState is a letter-pick answer kept until Continue so a reload of /review
// shows the same feedback.
type drillState struct {
	correct bool
	cleared bool
}

func newServer(store *db.Store) *server {
	s := &server{
		store:  store,
		queues: map[string]*studyQueue{},
	}
	if store != nil {
		// 1 is the band-slip tie-break (BuildSessionFor) and the seed an
		// injected service replaces. GET /review does not use it: queueLocked
		// draws a seed for the sitting and passes that to BuildSessionWithSeed.
		s.study = session.New(store, store.Clock(), 1)
		s.useActivityKey(nil)
		appLoc, err := studyday.AppZone("")
		if err == nil {
			if zones, zerr := studyday.NewResolver(store, appLoc); zerr == nil {
				s.zones = zones
			}
		}
	}
	return s
}

// useActivityKey builds the activity engine. key signs the item tokens; nil gives a
// random key for the life of the process (activity.KeyFromSecret("")).
func (s *server) useActivityKey(key []byte) {
	if s == nil || s.store == nil {
		return
	}
	clk := s.store.Clock()
	opts := []activity.Option{}
	if len(key) > 0 {
		opts = append(opts, activity.WithKey(key))
	}
	s.engine = activity.New(s.store, clk, evidence.New(s.store, fsrs.New(s.store, clk), clk), opts...)
}

func (s *server) loadHome(r *http.Request) (HomeVM, string, string, error) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok || s == nil || s.store == nil {
		return HomeVM{}, views.AddressMasculine, "", nil
	}
	vm, situation, err := s.learnerHome(r.Context(), user.ID, user.Email)
	if err != nil {
		return HomeVM{}, "", "", err
	}
	gender, err := s.addressGender(r.Context(), user.ID)
	if err != nil {
		return HomeVM{}, "", "", err
	}
	return vm, gender, situation, nil
}

func (s *server) learnerHome(ctx context.Context, userID int64, name string) (HomeVM, string, error) {
	vm := HomeVM{Learner: LearnerVM{ID: userID, Name: name}}
	if s == nil || s.store == nil || s.store.Clock() == nil {
		return vm, "", fmt.Errorf("web: store clock is not configured")
	}
	now := s.store.Clock().Now()
	due, err := s.store.ListDueCards(ctx, userID, now)
	if err != nil {
		return HomeVM{}, "", err
	}
	vm.DueCount = len(due)

	// Today's "Words you know" is Hebrew-from-English proved (ADR-0033 D6).
	// WaitingWords stays WaitingForSecondDay. KnownLexemeIDs stays the reading set.
	sum, err := s.model().Summary(ctx, userID)
	if err != nil {
		return HomeVM{}, "", err
	}
	vm.KnownWords = recallProved(sum)
	vm.WaitingWords = sum.WaitingForSecondDay

	next, situation, _, _, _, _, err := s.unitProgress(ctx, userID)
	if err != nil {
		return HomeVM{}, "", err
	}
	vm.NextUnit = next

	vm.Placement, err = s.placementVM(ctx, userID)
	if err != nil {
		return HomeVM{}, "", err
	}
	return vm, situation, nil
}

// unitProgress returns the next published shared unit this learner has not
// finished, that unit's situation line, and the finished counts.
// UnitsInScope already leaves another learner's units out. Totals then keep
// published shared units and this learner's own published units. Unpublished
// units and units they reported are left out. A unit is finished only when it
// has at least one lesson and every one of those lessons is finished. A
// finished run whose index is past the current lesson count does not count.
// The lesson counts are the lessons inside the units that count. The next
// unit stays the first unfinished shared unit.
func (s *server) unitProgress(ctx context.Context, userID int64) (*UnitRefVM, string, int, int, int, int, error) {
	units, err := s.store.UnitsInScope(ctx, userID)
	if err != nil {
		return nil, "", 0, 0, 0, 0, err
	}
	finishes, err := s.store.FinishedLessons(ctx, userID)
	if err != nil {
		return nil, "", 0, 0, 0, 0, err
	}
	// A unit the learner reported is hidden for them: it is not next, and it does
	// not count in their totals.
	reported, err := s.store.HiddenUnitIDs(ctx, userID)
	if err != nil {
		return nil, "", 0, 0, 0, 0, err
	}
	hidden := map[int64]bool{}
	for _, id := range reported {
		hidden[id] = true
	}
	var next *UnitRefVM
	situation := ""
	unitsDone, unitsTotal, lessonsDone, lessonsTotal := 0, 0, 0, 0
	for _, unit := range units {
		if hidden[unit.ID] || unit.Status != "published" {
			continue
		}
		n := db.LessonCount(unit.Doc)
		unitsTotal++
		lessonsTotal += n
		got := 0
		for ix := 0; ix < n; ix++ {
			if _, ok := finishes[unit.ID][ix]; ok {
				got++
			}
		}
		lessonsDone += got
		whole := n > 0 && got == n
		if whole {
			unitsDone++
		}
		if unit.Scope == "shared" && !whole && next == nil {
			next = &UnitRefVM{ID: unit.ID, Position: unit.Position, Title: unit.Title}
			situation = unit.Situation
		}
	}
	return next, situation, unitsDone, unitsTotal, lessonsDone, lessonsTotal, nil
}

func (s *server) placementVM(ctx context.Context, userID int64) (*PlacementVM, error) {
	latest, ok, err := s.store.LatestPlacement(ctx, userID)
	if err != nil || !ok {
		return nil, err
	}
	_, active, err := s.store.OpenPlacementRun(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &PlacementVM{
		Active:              active,
		Finished:            latest.Finished,
		CardsRated:          latest.CardsRated,
		Level:               latest.Level,
		EstimatedKnownWords: latest.EstimatedKnownWords,
		TakenAt:             latest.TakenAt,
	}, nil
}

func (s *server) addressGender(ctx context.Context, userID int64) (string, error) {
	if s == nil || s.store == nil || userID == 0 {
		return views.AddressMasculine, nil
	}
	gender, err := s.store.AddressGender(ctx, userID)
	if err != nil {
		return "", err
	}
	if gender == views.AddressFeminine {
		return views.AddressFeminine, nil
	}
	return views.AddressMasculine, nil
}

func homeToView(lang, csrf, gender, situation string, vm HomeVM) views.Home {
	ui := views.UIFor(lang, gender)
	ui.Situation = situation
	home := views.Home{
		UI:        ui,
		CSRF:      csrf,
		Due:       vm.DueCount,
		DueText:   strconv.Itoa(vm.DueCount),
		KnownText: strconv.Itoa(vm.KnownWords),
		Words:     []views.Chip{},
	}
	if vm.WaitingWords > 0 {
		home.WaitingText = strconv.Itoa(vm.WaitingWords)
	}
	fillPlacement(&home, vm.Placement)
	return home
}

// fillPlacement copies the learner's placement onto the Today card.
// A nil value leaves the card off the page only when the caller then sets
// an inactive shell. Active and finished runs also fill the data attributes.
func fillPlacement(home *views.Home, p *PlacementVM) {
	if home == nil || p == nil {
		return
	}
	home.Placement = &views.PlacementVM{
		Active:              p.Active,
		Finished:            p.Finished,
		CardsRated:          p.CardsRated,
		Level:               p.Level,
		EstimatedKnownWords: p.EstimatedKnownWords,
		TakenAt:             p.TakenAt,
	}
	state := placementState(p)
	if state == "" {
		return
	}
	home.PlacementState = state
	home.PlacementWords = strconv.Itoa(p.EstimatedKnownWords)
	home.PlacementLevel = strconv.Itoa(p.Level)
	home.PlacementRated = strconv.Itoa(p.CardsRated)
	if !p.TakenAt.IsZero() {
		home.PlacementAt = db.FormatTime(p.TakenAt)
	}
}

func placementState(p *PlacementVM) string {
	if p == nil {
		return ""
	}
	if p.Active {
		return "active"
	}
	if p.Finished {
		return "finished"
	}
	return ""
}

func (s *server) sessionKey(r *http.Request) (string, *auth.User, bool) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok || user == nil {
		return "", nil, false
	}
	sess, ok := auth.CurrentSession(r.Context())
	if !ok || sess.IDHash == "" || sess.UserID != user.ID {
		return "", user, false
	}
	return sess.IDHash, user, true
}

// needsNewQueue reports whether queueLocked would build a fresh sitting for
// this session, so callers can warm ElevenLabs audio before acquiring s.mu.
func (s *server) needsNewQueue(key string, userID int64) bool {
	if s == nil || s.study == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	prev := s.queues[key]
	return prev == nil || prev.userID != userID || prev.done || !prev.sameDay(now) || prev.total > session.MaxKeptQueue
}

// queueLocked returns the study queue for this auth session.
// A queue past its study-day rollover is rebuilt. A finished sitting is kept
// when the rebuild is also finished, so its count stays on the done screen.
// The caller holds s.mu.
func (s *server) queueLocked(ctx context.Context, key string, userID int64) (*studyQueue, error) {
	now := s.now()
	prev := s.queues[key]
	if prev != nil && prev.userID == userID && !prev.done && prev.sameDay(now) && prev.total <= session.MaxKeptQueue {
		return prev, nil
	}
	// No learner database: Review stays on the empty done state. That page is
	// not a civil day, so it does not invent a zone.
	if s.study == nil {
		q := &studyQueue{userID: userID, done: true, builtAt: now}
		s.rememberLocked(key, q, now)
		return q, nil
	}
	z, err := s.learnerZone(ctx, userID)
	if err != nil {
		return nil, err
	}
	rollover := studyday.DueCutoff(now, z)
	seed, err := s.reviewSeedLocked()
	if err != nil {
		return nil, err
	}
	built, err := s.study.BuildSessionWithSeed(ctx, userID, seed)
	if err != nil {
		return nil, err
	}
	// The session was built for userID. The caller is the signed-in learner, and
	// session/doc.go asks the handler to check that before it serves the queue.
	if built.UserID() != userID {
		return nil, fmt.Errorf("web: session belongs to learner %d, not %d", built.UserID(), userID)
	}
	q := &studyQueue{userID: userID, sess: built, builtAt: now, seed: seed, rollover: rollover}
	if err := s.advance(ctx, q); err != nil {
		return nil, err
	}
	// A finished sitting stays on the next read when nothing new is due, so the
	// done screen can still name how many cards that sitting reviewed.
	if q.done && prev != nil && prev.userID == userID && prev.done && prev.answered > 0 && prev.sameDay(now) {
		return prev, nil
	}
	s.rememberLocked(key, q, now)
	return q, nil
}

// rememberLocked stores q and keeps the map within maxStudyQueues.
// Queues past their study-day rollover are dropped first. The caller holds s.mu.
func (s *server) rememberLocked(key string, q *studyQueue, now time.Time) {
	s.evictLocked(now)
	delete(s.queues, key)
	for len(s.queues) >= maxStudyQueues {
		s.dropOldestLocked()
	}
	s.queues[key] = q
}

// evictLocked drops queues past their study-day rollover, then the oldest
// until the map is within maxStudyQueues. The caller holds s.mu.
func (s *server) evictLocked(now time.Time) {
	for key, q := range s.queues {
		if q == nil || !q.sameDay(now) {
			delete(s.queues, key)
		}
	}
	for len(s.queues) > maxStudyQueues {
		s.dropOldestLocked()
	}
}

func (s *server) dropOldestLocked() {
	oldestKey := ""
	var oldest time.Time
	for key, q := range s.queues {
		if q == nil {
			delete(s.queues, key)
			return
		}
		if oldestKey == "" || q.builtAt.Before(oldest) {
			oldestKey = key
			oldest = q.builtAt
		}
	}
	if oldestKey != "" {
		delete(s.queues, oldestKey)
	}
}

// reviewSeedLocked is the mix seed for a new sitting. The caller holds s.mu.
// A fixed seed is the one the service was built with, so tests that inject
// a Service keep a deterministic queue. Otherwise the seed is drawn once
// and stored on the queue.
func (s *server) reviewSeedLocked() (int64, error) {
	if s.fixedReviewSeed && s.study != nil {
		return s.study.Seed(), nil
	}
	return drawReviewSeed()
}

// drawReviewSeed reads 8 bytes from crypto/rand. The value is the sitting
// seed. Zero is a valid seed. The queue stores it, so later requests in
// the sitting do not draw again.
func drawReviewSeed() (int64, error) {
	var buf [8]byte
	if _, err := cryptorand.Read(buf[:]); err != nil {
		return 0, fmt.Errorf("web: review seed: %w", err)
	}
	return int64(binary.LittleEndian.Uint64(buf[:])), nil
}

func (s *server) now() time.Time {
	if s != nil && s.store != nil && s.store.Clock() != nil {
		return s.store.Clock().Now()
	}
	return time.Now().UTC()
}

// advance serves the next card that can be asked. A word the lexicon cannot
// turn into a checked question is skipped, and so is a letter step whose
// example cannot hide the asked letter, and a pattern pair with neither a
// gloss cue nor a blankable agreement example. Neither skip writes a grade
// (INIT-028/SPEC-002, INIT-029/SPEC-005).
func (s *server) advance(ctx context.Context, q *studyQueue) error {
	if q != nil {
		q.revealed = false
		q.asked = ""
		q.servedAt = time.Time{}
		q.item = nil
		q.fb = nil
		q.drillFB = nil
		q.teach = false
		q.exposed = false
	}
	if q == nil || q.sess == nil {
		if q != nil {
			q.done = true
			q.has = false
			q.snapshotTally()
		}
		return nil
	}
	for n := 0; n < 64; n++ {
		card, ok := q.sess.Next()
		if !ok {
			_, total, _ := q.sess.Place()
			q.done = true
			q.has = false
			q.total = total
			q.index = total
			q.retry = false
			q.snapshotTally()
			return nil
		}
		q.cur = card
		q.has = true
		q.done = false
		q.item = nil
		q.asked = ""
		q.servedAt = time.Time{}
		q.index, q.total, q.retry = q.sess.Place()
		// A word the learner has never seen is taught before it is asked. The
		// mix sets Intro on exactly that visit, and asking "What does this mean?"
		// of a word shown for the first time a second ago is a guaranteed miss.
		q.teach = card.Intro && !q.retry && s.isTeachable(ctx, q.userID, card.LexemeID)
		if q.teach {
			// The teach screen is the exposure: the word is shown with no question
			// asked. Record it now, so the model knows the word was seen even if the
			// learner leaves before Continue.
			if err := s.recordExposure(ctx, q.userID, card.LexemeID); err != nil {
				return err
			}
			q.exposed = true
			return nil
		}
		if err := s.prepareItem(ctx, q); err != nil {
			return err
		}
		if parts := pairParts(q); parts != nil {
			z, err := s.learnerZone(ctx, q.userID)
			if err != nil {
				return err
			}
			q.asked = pickPart(q.cur.CardID, studyday.DueCutoff(s.now(), z), parts)
			q.servedAt = s.now()
		}
		show, err := s.askable(ctx, q)
		if err != nil {
			return err
		}
		if show {
			return nil
		}
	}
	q.done = true
	q.has = false
	q.snapshotTally()
	return nil
}

// askable reports whether the served visit can be shown. A word with no
// checked item is not shown. A letter pair with an example is shown only
// when the asked letter is actually missing and the other choice is not
// still written in that example. A pattern pair is shown only when a real
// cue exists: different glosses, or a shared gloss with a blankable
// agreement example (INIT-029/SPEC-005).
func (s *server) askable(ctx context.Context, q *studyQueue) (bool, error) {
	if q == nil {
		return false, nil
	}
	if q.item != nil {
		return true, nil
	}
	if mode, ok := views.LookupReviewMode(q.cur.Kind); ok && !mode.Lexeme {
		parts := pairParts(q)
		if parts == nil {
			return true, nil
		}
		if q.cur.Kind == session.KindPattern {
			_, _, _, good, err := s.patternPick(ctx, q.userID, q.cur.Key, q.asked, parts)
			return good, err
		}
		ex, ok, err := s.confusionExample(ctx, q.userID, fsrs.MissLetterPair, q.cur.Key)
		if err != nil {
			return false, err
		}
		if !ok || ex.TextNFC == "" {
			return true, nil
		}
		_, _, good := letterAsk(ex.TextNFC, q.asked, parts)
		return good, nil
	}
	return false, nil
}

// snapshotTally stores the sitting's counters on the queue for the done screen.
func (q *studyQueue) snapshotTally() {
	if q == nil || q.sess == nil {
		return
	}
	q.tally = q.sess.Tally()
	q.hasTally = true
}

func (s *server) cardVM(ctx context.Context, q *studyQueue) (ReviewCardVM, error) {
	vm := ReviewCardVM{Done: true}
	if q == nil {
		return vm, nil
	}
	vm.Index = q.index
	vm.Total = q.total
	vm.Retry = q.retry
	vm.Answered = q.answered
	vm.Correct = q.correct
	vm.Done = q.done || !q.has
	vm.Revealed = q.revealed
	if vm.Done {
		if q.hasTally {
			vm.MovedUp = q.tally.MovedUp
			vm.PairsCleared = q.tally.PairsCleared
			vm.Slow = q.tally.Slow
			vm.NewMet = q.tally.NewMet
			vm.Eased = q.tally.Eased
		}
		return vm, nil
	}
	ref := q.cur
	vm.CardID = ref.CardID
	vm.Kind = ref.Kind
	vm.Source = string(ref.Source)
	// The teach screen shows the word and its meaning. No item is built, so
	// nothing is asked and nothing is graded until Continue.
	if q.teach {
		face, ok, err := s.store.LexemeByID(ctx, ref.LexemeID)
		if err != nil {
			return ReviewCardVM{}, err
		}
		if !ok {
			return ReviewCardVM{}, fmt.Errorf("web: lexeme %d: not found", ref.LexemeID)
		}
		url, err := s.clipURL(ctx, face.TextNFC, face.AudioID)
		if err != nil {
			return ReviewCardVM{}, err
		}
		vm.Teach = true
		vm.Pointed = face.TextNFC
		vm.Unpointed = units.Plain(face.TextNFC)
		vm.Translit = face.Translit
		vm.AudioURL = url
		vm.Back = CardBackVM{Translit: face.Translit, Gender: face.Gender, Gloss: face.Gloss}
		return vm, nil
	}
	if q.item != nil {
		// A checked activity carries its own prompt. Nothing about the word goes on
		// the card: the answer is not in the page until Check has run.
		vm.Item = q.item
		vm.Answer = q.fb
		return vm, nil
	}
	// A mode that is not a lexeme loads from its key. Letter and pattern are
	// those modes today. A later one is the same path once its entry says so.
	if mode, ok := views.LookupReviewMode(ref.Kind); ok && !mode.Lexeme {
		vm.Pointed = ref.Key
		vm.Unpointed = units.Plain(ref.Key)
		if err := s.fillDrill(ctx, q.userID, &vm); err != nil {
			return ReviewCardVM{}, err
		}
		parts := splitDrillKey(ref.Key)
		letterPair := ref.Kind == session.KindLetter && len(parts) >= 2
		patternPair := ref.Kind == session.KindPattern && len(parts) >= 2
		if q.asked != "" {
			vm.Asked = q.asked
		}
		switch {
		case (letterPair || patternPair) && q.drillFB != nil:
			// Pick feedback: show the full answer (sides, cues, example).
			vm.Drill = q.drillFB
			vm.Pointed = q.asked
			vm.Unpointed = units.Plain(q.asked)
			vm.Revealed = true
		case patternPair:
			// Timed pattern pick: gloss cue or blanked agreement example.
			// INIT-029/SPEC-005.
			vm.Pick = true
			vm.Asked = q.asked
			cue, blank, choices, good, err := s.patternPick(ctx, q.userID, ref.Key, q.asked, parts)
			if err != nil {
				return ReviewCardVM{}, err
			}
			vm.Pointed = ""
			vm.Unpointed = ""
			vm.AudioURL = ""
			if good {
				vm.Cue = cue
				vm.BlankedExample = blank
				vm.PickLetters = choices
				if blank != "" {
					vm.ExampleText = ""
					// Keep ExampleGloss off the ask front; the blank is the cue.
					vm.ExampleGloss = ""
				}
			} else {
				vm.PickLetters = parts
			}
		case letterPair:
			// Timed pick: blank the example (or letter clip/sound), two buttons.
			vm.Pick = true
			vm.Asked = q.asked
			if vm.ExampleText != "" {
				blanked, choices, good := letterAsk(vm.ExampleText, q.asked, parts)
				vm.Pointed = ""
				vm.Unpointed = ""
				if good {
					vm.BlankedExample = blanked
					vm.PickLetters = choices
				} else {
					// The complete word is not a missing-letter prompt.
					vm.ExampleText = ""
					vm.ExampleGloss = ""
					vm.BlankedExample = ""
					vm.PickLetters = parts
				}
			} else {
				vm.PickLetters = parts
				// Prompt is the asked letter's clip or sound; the glyph stays off.
				// Drop any other letter's clip fillDrill may have stored.
				vm.Pointed = ""
				vm.Unpointed = ""
				vm.AudioURL = ""
				if url, err := s.clipURL(ctx, q.asked, ""); err != nil {
					return ReviewCardVM{}, err
				} else if url != "" {
					vm.AudioURL = url
				}
			}
		case q.asked != "":
			// Single-letter reveal path: keep the posted letter.
			vm.Pointed = q.asked
			vm.Unpointed = units.Plain(q.asked)
		}
		return vm, nil
	}
	if s.store == nil || ref.LexemeID == 0 {
		return vm, fmt.Errorf("web: card %d has no lexeme", ref.CardID)
	}
	face, ok, err := s.store.LexemeByID(ctx, ref.LexemeID)
	if err != nil {
		return ReviewCardVM{}, err
	}
	if !ok {
		return ReviewCardVM{}, fmt.Errorf("web: lexeme %d: not found", ref.LexemeID)
	}
	// Lessons play the clip AudioByText finds. lexemes.audio_id stays empty:
	// import and generate write audio_assets, and nothing copies that id onto
	// the lexeme. A review that only read audio_id rendered no <audio> and no orb.
	audioURL, err := s.clipURL(ctx, face.TextNFC, face.AudioID)
	if err != nil {
		return ReviewCardVM{}, err
	}
	vm.AudioURL = audioURL
	vm.Pointed = face.TextNFC
	vm.Unpointed = units.Plain(face.TextNFC)
	vm.Translit = face.Translit
	vm.Back = CardBackVM{Translit: face.Translit, Gender: face.Gender, Gloss: face.Gloss}
	show, err := s.showUnpointed(ctx, ref.CardID, ref.Skill)
	if err != nil {
		return ReviewCardVM{}, err
	}
	vm.ShowUnpointed = show
	// The four study skills keep the fallback below, including a recall skill
	// forcing the recall face. Any other registered mode keeps the kind the
	// queue put on the card, so adding the mode entry is enough.
	if _, ok := views.LookupReviewMode(ref.Kind); ok && !studySkillKind(ref.Kind) {
		vm.Kind = ref.Kind
		return vm, nil
	}
	switch ref.Kind {
	case fsrs.SkillRead, fsrs.SkillRecall, fsrs.SkillListen, fsrs.SkillSpell:
		vm.Kind = ref.Kind
	default:
		if ref.Skill == fsrs.SkillRecall {
			vm.Kind = fsrs.SkillRecall
		} else {
			vm.Kind = fsrs.SkillRead
		}
	}
	if ref.Skill == fsrs.SkillRecall {
		vm.Kind = fsrs.SkillRecall
	}
	return vm, nil
}

func studySkillKind(kind string) bool {
	switch kind {
	case fsrs.SkillRead, fsrs.SkillRecall, fsrs.SkillListen, fsrs.SkillSpell:
		return true
	default:
		return false
	}
}

// fillDrill loads a card that is not a lexeme. Letter and pattern are the
// modes that need it. A later mode whose card is a lexeme does not come
// through here. A mode that is not a lexeme adds a branch in this switch.
// The reveal route and the grade guard do not grow a branch for it.
// The key stays the prompt. Names, sounds, glosses, the example word, and
// its clip are answer fields. ConcealFront keeps them off the page until
// the reveal.
func (s *server) fillDrill(ctx context.Context, userID int64, vm *ReviewCardVM) error {
	key := vm.Pointed
	parts := splitDrillKey(key)
	switch vm.Kind {
	case session.KindLetter:
		z, err := s.learnerZone(ctx, userID)
		if err != nil {
			return err
		}
		vm.Asked = pickPart(vm.CardID, studyday.DueCutoff(s.now(), z), parts)
		stored := make([]string, 0, len(parts))
		sides := make([]views.DrillSide, 0, len(parts))
		for _, part := range parts {
			sound, err := s.letterSound(ctx, part)
			if err != nil {
				return err
			}
			stored = append(stored, sound)
			side := views.DrillSide{Hebrew: part, Sound: sound}
			if e, ok := views.LookupAlefbet(part); ok {
				side.Name = e.Name
				side.NameTranslit = e.Translit
				side.Sound = e.Sound
			} else {
				side.Name = views.LetterName(part)
			}
			sides = append(sides, side)
		}
		vm.Sides = sides
		if len(parts) == 1 {
			if e, ok := views.LookupAlefbet(parts[0]); ok {
				vm.LooksLike = views.FirstAlefbetCue(e.Cue)
			}
		}
		vm.TellApart = views.AlefbetTellApart(parts)
		vm.PairNote = views.AlefbetPairNote(parts)
		vm.DageshNote = views.LetterDageshNote(parts, stored)
		vm.DageshHard = views.DageshHardNote(parts)
		ex, ok, err := s.confusionExample(ctx, userID, fsrs.MissLetterPair, key)
		if err != nil {
			return err
		}
		if ok {
			vm.ExampleText = ex.TextNFC
			vm.ExampleTranslit = ex.Translit
			vm.ExampleGloss = ex.Gloss
			url, err := s.clipURL(ctx, ex.TextNFC, ex.AudioID)
			if err != nil {
				return err
			}
			vm.AudioURL = url
		}
	case session.KindPattern:
		// Pattern pairs ask one side (pickPart) as a checked two-choice pick.
		// INIT-029/SPEC-005.
		z, err := s.learnerZone(ctx, userID)
		if err != nil {
			return err
		}
		vm.Asked = pickPart(vm.CardID, studyday.DueCutoff(s.now(), z), parts)
		var found map[string]db.LexemeView
		if s != nil && s.store != nil {
			found, err = s.store.LexemesByText(ctx, parts)
			if err != nil {
				return err
			}
		}
		sides := make([]views.DrillSide, 0, len(parts))
		for _, part := range parts {
			side := views.DrillSide{Hebrew: part}
			if row, ok := found[part]; ok {
				side.Translit = row.Translit
				side.Gloss = row.Gloss
			}
			sides = append(sides, side)
		}
		vm.Sides = sides
		ex, ok, err := s.confusionExample(ctx, userID, fsrs.MissAgreement, key)
		if err != nil {
			return err
		}
		if ok {
			vm.ExampleText = ex.TextNFC
			vm.ExampleTranslit = ex.Translit
			vm.ExampleGloss = ex.Gloss
			url, err := s.clipURL(ctx, ex.TextNFC, ex.AudioID)
			if err != nil {
				return err
			}
			vm.AudioURL = url
		}
		// Feedback plays a clip: the example when there is one, else the asked form
		// (INIT-029/SPEC-006). The ask front clears AudioURL for a gloss cue.
		if vm.AudioURL == "" && vm.Asked != "" {
			url, err := s.clipURL(ctx, vm.Asked, "")
			if err != nil {
				return err
			}
			vm.AudioURL = url
		}
	}
	// A two-letter pick that has an example word uses that word's clip only.
	// A missing example clip must not fall back to a pair letter, or the
	// asked letter's sound is on the page before the pick.
	pairWithExample := vm.Kind == session.KindLetter && len(parts) >= 2 && vm.ExampleText != ""
	if vm.AudioURL == "" && vm.Kind == session.KindLetter && !pairWithExample {
		for _, part := range parts {
			url, err := s.clipURL(ctx, part, "")
			if err != nil {
				return err
			}
			if url != "" {
				vm.AudioURL = url
				break
			}
		}
	}
	// A single-letter front shows that letter. Pair picks set Pointed in cardVM.
	if vm.Kind == session.KindLetter && vm.Asked != "" && len(parts) < 2 {
		vm.Pointed = vm.Asked
		vm.Unpointed = units.Plain(vm.Asked)
	}
	return nil
}

// patternPick builds the cue for a pattern pair. When the two sides have
// different glosses, cue is the asked side's English gloss. When they share a
// gloss, blank is the learner's agreement-miss example with the asked form
// removed. options are always the two Hebrew forms. ok is false when neither
// cue exists. INIT-029/SPEC-005.
func (s *server) patternPick(ctx context.Context, userID int64, key, asked string, parts []string) (cue, blank string, options []string, ok bool, err error) {
	if len(parts) < 2 || asked == "" {
		return "", "", nil, false, nil
	}
	options = append([]string(nil), parts...)
	var found map[string]db.LexemeView
	if s != nil && s.store != nil {
		found, err = s.store.LexemesByText(ctx, parts)
		if err != nil {
			return "", "", nil, false, err
		}
	}
	gloss := make([]string, len(parts))
	for i, part := range parts {
		if row, hit := found[part]; hit {
			gloss[i] = row.Gloss
		}
	}
	askedGloss := ""
	for i, part := range parts {
		if part == asked {
			askedGloss = gloss[i]
			break
		}
	}
	if gloss[0] != gloss[1] {
		if askedGloss == "" {
			return "", "", nil, false, nil
		}
		return askedGloss, "", options, true, nil
	}
	ex, hit, err := s.confusionExample(ctx, userID, fsrs.MissAgreement, key)
	if err != nil {
		return "", "", nil, false, err
	}
	if !hit || ex.TextNFC == "" {
		return "", "", nil, false, nil
	}
	blanked, good := patternBlank(ex.TextNFC, asked)
	if !good {
		return "", "", nil, false, nil
	}
	return "", blanked, options, true, nil
}

// patternBlank blanks the asked form from an agreement example. ok is false
// when the form cannot be removed, matching letterAsk / ADR-0024 D4.
// INIT-029/SPEC-005.
func patternBlank(example, asked string) (blanked string, ok bool) {
	if example == "" || asked == "" {
		return "", false
	}
	blanked = blankAskedLetter(example, asked)
	if blanked == example || !strings.Contains(blanked, "___") || letterIn(blanked, asked) {
		return "", false
	}
	return blanked, true
}

// letterAsk blanks the asked letter and keeps only choices that are not still
// written in the prompt. ok is false when the letter cannot be removed or a
// second choice is not available. INIT-028/SPEC-002.
func letterAsk(example, asked string, parts []string) (blanked string, choices []string, ok bool) {
	if example == "" || asked == "" {
		return "", nil, false
	}
	blanked = blankAskedLetter(example, asked)
	if blanked == example || !strings.Contains(blanked, "___") || letterIn(blanked, asked) {
		return "", nil, false
	}
	for _, part := range parts {
		if part == "" || letterIn(blanked, part) {
			continue
		}
		choices = append(choices, part)
	}
	if len(choices) < 2 {
		return "", nil, false
	}
	return blanked, choices, true
}

// letterIn reports whether letter is still visible in text, including when
// the stored letter and the word differ only by vowel points.
func letterIn(text, letter string) bool {
	if text == "" || letter == "" {
		return false
	}
	if strings.Contains(text, letter) {
		return true
	}
	plain := units.Plain(letter)
	if plain == "" || plain == letter {
		return false
	}
	return strings.Contains(units.Plain(text), plain)
}

// blankAskedLetter replaces the first occurrence of asked in text with a cloze blank.
func blankAskedLetter(text, asked string) string {
	if text == "" || asked == "" {
		return text
	}
	if i := strings.Index(text, asked); i >= 0 {
		return text[:i] + "___" + text[i+len(asked):]
	}
	plainAsked := units.Plain(asked)
	if plainAsked != "" && plainAsked != asked {
		if i := strings.Index(text, plainAsked); i >= 0 {
			return text[:i] + "___" + text[i+len(plainAsked):]
		}
	}
	return text
}

// letterSound is a Latin reading stored for this exact letter.
// Placement syllables match only when the text is the letter itself.
// A lexicon row whose text is the letter contributes its transliteration.
// A bare letter with neither has no sound, and the caller does not invent one.
func (s *server) letterSound(ctx context.Context, letter string) (string, error) {
	letters, err := placement.Letters()
	if err != nil {
		return "", err
	}
	for _, l := range letters {
		if (l.LetterNFC == letter || l.SyllableText == letter) && l.Sound != "" {
			return l.Sound, nil
		}
	}
	if s == nil || s.store == nil || letter == "" {
		return "", nil
	}
	found, err := s.store.LexemesByText(ctx, []string{letter})
	if err != nil {
		return "", err
	}
	if row, ok := found[letter]; ok {
		return row.Translit, nil
	}
	return "", nil
}

func (s *server) confusionExample(ctx context.Context, userID int64, kind, key string) (db.LexemeRef, bool, error) {
	if s == nil || s.store == nil || userID == 0 || key == "" {
		return db.LexemeRef{}, false, nil
	}
	id, ok, err := s.store.LatestConfusionLexeme(ctx, userID, kind, key)
	if err != nil || !ok {
		return db.LexemeRef{}, false, err
	}
	return s.store.LexemeByID(ctx, id)
}

// learnerZone is the signed-in learner's civil-day zone (or the app zone).
// INIT-026/SPEC-006.
func (s *server) learnerZone(ctx context.Context, userID int64) (studyday.Zone, error) {
	if s == nil || s.zones == nil {
		return studyday.Zone{}, fmt.Errorf("web: study zones not configured")
	}
	return s.zones.For(ctx, userID)
}

// pickPart chooses one part of a pair. The seed is the card id plus the
// learner's study-day cutoff from studyday.DueCutoff. The same study day
// asks the same letter. The next study day can ask the other one.
// One part is returned as itself. A reveal does not call this again: the
// posted letter is what the back shows.
func pickPart(cardID int64, cutoff time.Time, parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	src := rand.NewPCG(uint64(cardID), uint64(cutoff.Unix()))
	return parts[rand.New(src).Uint64N(uint64(len(parts)))]
}

func splitDrillKey(key string) []string {
	if key == "" {
		return nil
	}
	parts := strings.Split(key, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, part)
		}
	}
	if len(out) == 0 {
		return []string{key}
	}
	return out
}

// showUnpointed uses fsrs.ShowUnpointed. A recall card, a drill, and a card
// below 21 days of stability stay pointed.
func (s *server) showUnpointed(ctx context.Context, cardID int64, skill string) (bool, error) {
	if s == nil || s.store == nil || cardID <= 0 || skill != fsrs.SkillRead {
		return false, nil
	}
	row, err := s.store.GetCard(ctx, cardID)
	if err != nil {
		return false, err
	}
	logs, err := s.store.ReviewLogs(ctx, cardID)
	if err != nil {
		return false, err
	}
	ratings := make([]fsrs.Rating, len(logs))
	for i, log := range logs {
		ratings[i] = fsrs.Rating(log.Rating)
	}
	return fsrs.ShowUnpointed(fsrs.Card{
		Skill:     row.Skill,
		Stability: row.Stability,
		Ratings:   ratings,
	}), nil
}

// clipURLCached resolves an already-stored clip without invoking ElevenLabs.
func (s *server) clipURLCached(ctx context.Context, text, audioID string) (string, error) {
	if s != nil && s.store != nil {
		key := units.Normalize(text)
		if key != "" {
			asset, ok, err := s.store.AudioByText(ctx, key)
			if err != nil {
				return "", err
			}
			if ok && asset.ID != "" {
				return "/audio/" + asset.ID + ".mp3", nil
			}
		}
	}
	if audioID != "" {
		return "/audio/" + audioID + ".mp3", nil
	}
	return "", nil
}

// clipURL is the clip the lesson player would use for this pointed text.
// AudioByText prefers the newest eleven_v4, then eleven_v3, then legacy.
// audioID is the lexeme column, used only when no asset is stored for the text,
// so a fixture that sets audio_id and does not insert audio_assets still plays.
// When neither exists and ElevenLabs is configured, it synthesizes and caches
// the clip on demand.
func (s *server) clipURL(ctx context.Context, text, audioID string) (string, error) {
	url, err := s.clipURLCached(ctx, text, audioID)
	if err != nil || url != "" {
		return url, err
	}
	if s != nil && s.store != nil && s.speech != nil && s.speech.TTS != nil {
		key := units.Normalize(text)
		if key != "" {
			s.ensureWordClips(ctx, []string{key})
			return s.clipURLCached(ctx, text, audioID)
		}
	}
	return "", nil
}

// attachReviewClips resolves each feedback clip the way clipURL does for
// flashcards and lessons: AudioByText first, then the lexeme audio_id, then
// on-demand ElevenLabs synthesis. It also attaches the word's transliteration
// when available so the learner can read how it sounds.
// The prompt of a reading item stays without a clip.
func (s *server) attachReviewClips(ctx context.Context, card *views.ReviewCard) error {
	if card == nil || card.Act == nil || card.Act.Feedback == nil {
		return nil
	}
	fb := card.Act.Feedback
	if fb.Hebrew != "" {
		url, err := s.clipURL(ctx, fb.Hebrew, audioIDOf(fb.AudioURL))
		if err != nil {
			return err
		}
		fb.AudioURL = url
		if fb.Translit == "" && s != nil && s.store != nil {
			if lex, err := s.store.LexemesByText(ctx, []string{units.Normalize(fb.Hebrew)}); err == nil {
				if row, ok := lex[units.Normalize(fb.Hebrew)]; ok {
					fb.Translit = row.Translit
				}
			}
		}
	}
	for i := range fb.Pairs {
		if fb.Pairs[i].Hebrew == "" {
			continue
		}
		url, err := s.clipURL(ctx, fb.Pairs[i].Hebrew, audioIDOf(fb.Pairs[i].AudioURL))
		if err != nil {
			return err
		}
		fb.Pairs[i].AudioURL = url
	}
	return nil
}

// audioIDOf pulls the asset id out of /audio/<id>.mp3, or "".
func audioIDOf(url string) string {
	const prefix, suffix = "/audio/", ".mp3"
	if !strings.HasPrefix(url, prefix) || !strings.HasSuffix(url, suffix) {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(url, prefix), suffix)
}

func reviewView(lang, csrf, lede string, vm ReviewCardVM) views.ReviewCard {
	card := views.ReviewCard{
		CSRF:          csrf,
		Lang:          lang,
		Lede:          lede,
		CardID:        vm.CardID,
		Kind:          vm.Kind,
		Pointed:       vm.Pointed,
		Unpointed:     vm.Unpointed,
		ShowUnpointed: vm.ShowUnpointed,
		AudioURL:      vm.AudioURL,
		Gloss:         vm.Back.Gloss,
		Translit:      vm.Translit,
		Gender:        vm.Back.Gender,
		Index:         vm.Index,
		Total:         vm.Total,
		Retry:         vm.Retry,
		Done:          vm.Done,
		Revealed:      vm.Revealed,
		Answered:      vm.Answered,
		Correct:       vm.Correct,
		MovedUp:       vm.MovedUp,
		PairsCleared:  vm.PairsCleared,
		Slow:          vm.Slow,
		NewMet:        vm.NewMet,
		Source:        vm.Source,
		Teach:         vm.Teach,
		Eased:         vm.Eased,
		NextHref:      vm.NextHref,
		NextLabel:     vm.NextLabel,
	}
	if vm.Teach {
		// The teach screen's whole point is the meaning, so it returns before
		// ConcealFront, which would take the gloss off a read card.
		return card
	}
	if vm.Item != nil {
		card.Act = activityView(lang, csrf, vm)
		return card
	}
	if vm.Pick {
		card.Pick = true
		card.Cue = vm.Cue
		card.PickLetters = vm.PickLetters
		card.BlankedExample = vm.BlankedExample
		card.ExampleGloss = vm.ExampleGloss
		card.AudioURL = vm.AudioURL
		if vm.ExampleText == "" && vm.Cue == "" {
			// No example: surface the asked letter's English sound as the prompt,
			// never its name or the tell-apart cue.
			for _, side := range vm.Sides {
				if side.Hebrew == vm.Asked && side.Sound != "" {
					card.PickSound = side.Sound
					break
				}
			}
		}
		return card
	}
	card.Sides = vm.Sides
	card.ExampleText = vm.ExampleText
	card.ExampleTranslit = vm.ExampleTranslit
	card.ExampleGloss = vm.ExampleGloss
	card.LooksLike = vm.LooksLike
	card.TellApart = vm.TellApart
	card.PairNote = vm.PairNote
	card.DageshNote = vm.DageshNote
	card.DageshHard = vm.DageshHard
	if vm.Drill != nil {
		card.AfterDrill = true
		card.DrillCorrect = vm.Drill.correct
		card.DrillCleared = vm.Drill.cleared
		card.Revealed = true
		return card
	}
	// The mode's hold decides what the front may carry. A revealed card passes through.
	return views.ConcealFront(card)
}

func reviewStatus(err error) int {
	if errors.Is(err, session.ErrNotServed) || errors.Is(err, session.ErrNotRevealed) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}
