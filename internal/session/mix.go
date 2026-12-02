package session

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/NetworkBuild3r/hebrew-lessons/internal/activity"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/fsrs"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/learner"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/sessionlimits"
)

const (
	// SessionMinMinutes and SessionMaxMinutes are one review sitting
	// (ADR-0033 D10, amended 2026-11-11). A sitting is about 20 minutes,
	// the block in the one study we have. Cards that do not fit stay due.
	SessionMinMinutes    = 20
	SessionMaxMinutes    = 20
	SessionTargetMinutes = 20

	// MinPlannedSeconds is the fastest pace used to size the list.
	// A quicker tap does not add more questions.
	MinPlannedSeconds = 30

	// AnswerPaceWindow is how many of the newest timed answers make the
	// median seconds per answer. Fewer than this uses DefaultSecondsPerAnswer.
	AnswerPaceWindow = 200

	// DefaultSecondsPerAnswer is the pace when fewer than AnswerPaceWindow
	// timed answers exist. 75 seconds fills the 20-minute target with 16 cards.
	DefaultSecondsPerAnswer = 75

	// SessionCap is the card count at the default pace.
	// MaxCardsPerSitting is the most study questions one sitting lists.
	SessionCap         = SessionTargetMinutes * 60 / DefaultSecondsPerAnswer
	MaxCardsPerSitting = SessionTargetMinutes * 60 / MinPlannedSeconds

	// MaxKindRun is the longest run of one activity kind while another kind
	// is still waiting (ADR-0028 D6).
	MaxKindRun = 1

	// TargetSuccess is the session success rate the default mix aims at.
	// The literal lives in sessionlimits so the authoring coach reads the
	// same value BuildSession uses.
	TargetSuccess = sessionlimits.TargetSuccess

	// MaxNewPerSession is the high-tier new-card cap (NewPerSessionHigh).
	// A new card has no review yet. BuildSession applies the accuracy tier
	// via newAllowance (INIT-027/SPEC-005, ADR-0023 D5).
	MaxNewPerSession = sessionlimits.MaxNewPerSession

	// NewPerSessionLow is the new-card cap below NewTierLow.
	NewPerSessionLow = sessionlimits.NewPerSessionLow
	// NewPerSessionMid is the new-card cap from NewTierLow through NewTierHigh,
	// and the no-history allowance.
	NewPerSessionMid = sessionlimits.NewPerSessionMid
	// NewPerSessionHigh is the new-card cap above NewTierHigh.
	NewPerSessionHigh = sessionlimits.NewPerSessionHigh

	// KnownSuccess is the success rate assumed for a stable known card
	// when TargetSuccess is turned into a known-card share.
	KnownSuccess = 0.95

	// StruggleSuccess is the success rate assumed for a struggling card
	// when TargetSuccess is turned into a known-card share.
	StruggleSuccess = 0.50

	// RecentReviews is how many of the learner's latest ratings the mix reads.
	RecentReviews = 50

	// LowAccuracy is the recent Good/Easy share below which the known-card
	// share rises. It matches sessionlimits.NewTierLow (INIT-027/SPEC-005).
	LowAccuracy = sessionlimits.NewTierLow

	// HighAccuracy is the recent Good/Easy share above which the
	// struggling-card share rises. It matches sessionlimits.NewTierHigh.
	HighAccuracy = sessionlimits.NewTierHigh

	// AccuracyShareShift is how far the known-card share moves when recent
	// accuracy is below LowAccuracy or above HighAccuracy.
	AccuracyShareShift = 0.15

	// DefaultKnownShare is the in-band known-card fraction, about 7/9 (0.778).
	// TargetSuccess 0.85 is the success rate that fraction is chosen to hit
	// when a known card succeeds at KnownSuccess and a struggling card
	// succeeds at StruggleSuccess.
	DefaultKnownShare = (TargetSuccess - StruggleSuccess) / (KnownSuccess - StruggleSuccess)

	// LowAccuracyKnownShare is DefaultKnownShare plus AccuracyShareShift.
	LowAccuracyKnownShare = DefaultKnownShare + AccuracyShareShift

	// HighAccuracyKnownShare is DefaultKnownShare minus AccuracyShareShift.
	HighAccuracyKnownShare = DefaultKnownShare - AccuracyShareShift

	// NoHistoryAccuracy is the accuracy used when the learner has no review
	// inside the clock's window. It sits on the default share.
	NoHistoryAccuracy = TargetSuccess

	// MaxStruggleRun is the longest run of struggling cards while a known
	// card is still waiting.
	MaxStruggleRun = 2

	// RequeueGap is how many other cards sit between a miss and that card's
	// single re-queue.
	RequeueGap = 3

	// StruggleLapses is the lifetime lapse count that marks a due card
	// as struggling.
	StruggleLapses = 2

	// ConfusionWindow is how far back an Again, and a confusion_misses row,
	// still changes the mix. It matches the window StruggleStats counts.
	ConfusionWindow = 7 * 24 * time.Hour

	// KindLetter is one step of a letter-pair drill.
	KindLetter = "letter"
	// KindPattern is one step of an agreement drill.
	KindPattern = "pattern"

	// DrillSteps is the length of one confusion drill.
	// A key produces one drill per session, not one drill per miss.
	// INIT-027/SPEC-003: three steps, not four.
	DrillSteps = 3

	// DrillCap is the most drill steps one session weaves in.
	// Study cards still fill SessionCap and are not dropped to make room.
	// Drill steps past this cap wait for a later session.
	// INIT-027/SPEC-003: six steps, not twenty.
	DrillCap = 6

	// MaxKeptQueue is the longest in-progress list the player keeps:
	// study cards, new cards, drills, and one re-queue of each.
	// A longer list was sized by an older budget and is rebuilt.
	MaxKeptQueue = 2 * (MaxCardsPerSitting + MaxNewPerSession + DrillCap)

	// DrillClearStreak is how many right, non-slow drill answers in a row
	// clear a confusion pair. INIT-027/SPEC-003.
	DrillClearStreak = 3

	// DrillMedianMin is how many timed right drill answers must exist before
	// a slow cut applies. INIT-027/SPEC-003.
	DrillMedianMin = 10

	// DrillMedianWindow is how many of the newest timed right drill answers
	// make the median for the slow cut. INIT-027/SPEC-003.
	DrillMedianWindow = 50

	// DrillSlowFactor is how far past the drill median a right answer must be
	// to break the clear streak. Same value as evidence.SlowFactor; written as
	// a literal so mix does not import evidence. INIT-027/SPEC-003.
	DrillSlowFactor = 2

	// MinMissesForDrill is the 7-day count that adds a drill.
	// The count is rows in confusion_misses, not a stored counter.
	MinMissesForDrill = 2
)

// Plan is how many cards of each kind a full SessionCap queue aims to take
// before due cards backfill a side that ran short.
type Plan struct {
	Known    int
	Struggle int
}

// KnownShare returns the known-card fraction for a recent Good/Easy share.
// Values from LowAccuracy through HighAccuracy use DefaultKnownShare.
// The result stays inside 0..1.
func KnownShare(accuracy float64) float64 {
	share := DefaultKnownShare
	switch {
	case accuracy < LowAccuracy:
		share = LowAccuracyKnownShare
	case accuracy > HighAccuracy:
		share = HighAccuracyKnownShare
	}
	if share < 0 {
		return 0
	}
	if share > 1 {
		return 1
	}
	return share
}

// PlanFor splits SessionCap into known and struggling slots for accuracy.
// The split rounds the known share with math.Round (half away from zero).
func PlanFor(accuracy float64) Plan {
	return planFor(accuracy, SessionCap)
}

// planFor is PlanFor for a card count from the minute budget.
func planFor(accuracy float64, cap int) Plan {
	if cap < 0 {
		cap = 0
	}
	known := int(math.Round(float64(cap) * KnownShare(accuracy)))
	if known < 0 {
		known = 0
	}
	if known > cap {
		known = cap
	}
	return Plan{Known: known, Struggle: cap - known}
}

// CardsForPace turns seconds per answer into a card count whose planned
// length is between SessionMinMinutes and SessionMaxMinutes, aiming at
// SessionTargetMinutes. A non-positive pace uses DefaultSecondsPerAnswer.
// minutes is that planned length, rounded to the nearest minute.
func CardsForPace(seconds float64) (cards, minutes int) {
	if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		seconds = DefaultSecondsPerAnswer
	}
	if seconds < MinPlannedSeconds {
		seconds = MinPlannedSeconds
	}
	lo := float64(SessionMinMinutes * 60)
	hi := float64(SessionMaxMinutes * 60)
	target := float64(SessionTargetMinutes * 60)
	cards = int(math.Round(target / seconds))
	if cards < 1 {
		cards = 1
	}
	for cards > 1 && float64(cards)*seconds > hi {
		cards--
	}
	for float64(cards)*seconds < lo && float64(cards+1)*seconds <= hi {
		cards++
	}
	if cards > MaxCardsPerSitting {
		cards = MaxCardsPerSitting
	}
	minutes = int(math.Round(float64(cards) * seconds / 60))
	if minutes < SessionMinMinutes {
		minutes = SessionMinMinutes
	}
	if minutes > SessionMaxMinutes {
		minutes = SessionMaxMinutes
	}
	return cards, minutes
}

// Candidate is one card the mixer can see. The loader fills it. mix does
// not read the store.
type Candidate struct {
	ID          int64
	LexemeID    int64
	Skill       string
	Due         time.Time
	Lapses      int
	Latest      int
	HasRating   bool
	RecentLapse bool
	Confused    bool
	KnownLexeme bool
	// Kind is letter or pattern for a drill step. Empty is a study card.
	Kind string
	// Key is the confusion key, for example ב/כ. Empty on a study card.
	Key string
	// Step is 0..DrillSteps-1 and distinguishes the steps of one drill.
	Step int
	// HasIntro is true when the word's intro lesson is known.
	// IntroPosition is that unit's position. IntroLesson is lesson_ix.
	HasIntro      bool
	IntroPosition int
	IntroLesson   int
	// HasFreq is true when FreqRank is a real frequency rank.
	// A missing rank sorts after every rank that is present.
	HasFreq  bool
	FreqRank int

	// Source says where the word came from. The zero value is SourceOther.
	Source Source

	// Skills is how the learner model sees the card's word in each skill, and Facts says
	// which activities can ask it. Exposed is true when the word has been shown with no
	// question asked. A candidate with no Skills has no model data: it is asked as a
	// flashcard through its own skill.
	Skills  []activity.SkillView
	Facts   activity.Facts
	Exposed bool
	// ImplyingCardID is the word's card for the skill that Implies this card's
	// skill, or 0 when there is none. ImplyingRecentAgainOrHard is that card's
	// Again-or-Hard flag inside ConfusionWindow (implied rows excluded).
	// build fills both from the cards it already loaded. INIT-027/SPEC-004.
	ImplyingCardID            int64
	ImplyingRecentAgainOrHard bool
}

type kind int

const (
	kindSkip kind = iota
	kindStruggle
	kindKnown
	kindNew
)

func accuracyOf(ratings []int) float64 {
	if len(ratings) == 0 {
		return NoHistoryAccuracy
	}
	good := 0
	for _, rating := range ratings {
		if rating == int(fsrs.Good) || rating == int(fsrs.Easy) {
			good++
		}
	}
	return float64(good) / float64(len(ratings))
}

// mix orders candidates and returns the queue. accuracy is the recent
// Good/Easy share, now is the clock, and seed breaks due-time ties.
func mix(cands []Candidate, accuracy float64, now time.Time, seed int64) []CardRef {
	cards, _ := mixGate(cands, accuracy, now, seed, activity.OpenGate())
	return cards
}

// mixGate is mix for a learner whose skills are open as gate says. Choosing cards is
// the old mix. Each card is then asked through its own skill, or moved up, as annotate
// does (INIT-027/SPEC-004). SkippedNoAudio counts due listen cards left out because
// they have no clip (ADR-0028 D6). The queue holds at most SessionCap study cards.
func mixGate(cands []Candidate, accuracy float64, now time.Time, seed int64, gate activity.Gate, stretched ...bool) ([]CardRef, int) {
	return mixGateCap(cands, accuracy, now, seed, gate, SessionCap, stretched...)
}

// mixGateCap is mixGate with an explicit card count from the minute budget.
func mixGateCap(cands []Candidate, accuracy float64, now time.Time, seed int64, gate activity.Gate, cap int, stretched ...bool) ([]CardRef, int) {
	askable, skipped := filterReviewAskable(cands, now)
	queue := mixCards(askable, accuracy, now, seed, cap, stretched...)
	byID := make(map[int64]Candidate, len(askable))
	for _, c := range askable {
		byID[c.ID] = c
	}
	// Kind weave can put the same lexeme side by side; separate again after it.
	// Production (type_it, dictation) is asked before a meaning pick of the same word.
	return separateLexemes(limitKindRuns(productionFirst(annotate(queue, byID, gate)))), skipped
}

// productionFirst moves a typing or dictation visit ahead of a meaning pick
// of the same reviewed word (ADR-0033 D10). Brand-new words keep recognition
// (hearing/reading) ahead of typing from memory. Drills are left where they are.
func productionFirst(queue []CardRef) []CardRef {
	out := append([]CardRef(nil), queue...)
	for i := 0; i < len(out); i++ {
		if !meaningPick(out[i]) {
			continue
		}
		for j := i + 1; j < len(out); j++ {
			if out[j].LexemeID != out[i].LexemeID || !productionAsk(out[j]) || out[j].New {
				continue
			}
			card := out[j]
			copy(out[i+1:j+1], out[i:j])
			out[i] = card
			break
		}
	}
	return out
}

func productionAsk(ref CardRef) bool {
	if ref.CardID <= 0 || ref.Kind == KindLetter || ref.Kind == KindPattern {
		return false
	}
	return ref.Activity == activity.TypeIt || ref.Activity == activity.Dictation
}

func meaningPick(ref CardRef) bool {
	if ref.CardID <= 0 || ref.LexemeID == 0 || ref.Kind == KindLetter || ref.Kind == KindPattern {
		return false
	}
	switch ref.Activity {
	case activity.ReadPick, activity.ListenPick, activity.WordMatch, activity.AudioMatch:
		return true
	default:
		return false
	}
}

// filterReviewAskable drops due listening cards that have no clip (ADR-0028 D6).
// Those stay due and are counted in SkippedNoAudio. A closed letters gate is not
// an omission: ChooseSkill keeps the flashcard sentinel so promoteFlashcard can
// serve a two-choice read_pick. Drills pass through. Lessons do not use this path.
func filterReviewAskable(cands []Candidate, now time.Time) (kept []Candidate, skippedNoAudio int) {
	kept = make([]Candidate, 0, len(cands))
	for _, c := range cands {
		if c.Kind == KindLetter || c.Kind == KindPattern {
			kept = append(kept, c)
			continue
		}
		if c.Skill == fsrs.SkillListen && !c.Facts.HasAudio && !c.Due.After(now) {
			skippedNoAudio++
			continue
		}
		kept = append(kept, c)
	}
	return kept, skippedNoAudio
}

// annotate gives every study visit its activity. The visit is asked through the
// card's own skill (ChooseSkill), or through the implying skill when every
// move-up condition in INIT-027/SPEC-004 holds. OwnActivity keeps the own-skill
// activity so a wrong moved-up answer can requeue as the own skill. CardID and
// Skill stay the due card the mix chose.
//
// Visits are taken in queue order. ChooseSkill alternates the everyday and
// match kinds by position in that skill's run. A new card whose word has never
// been shown opens with an exposure.
func annotate(queue []CardRef, byID map[int64]Candidate, gate activity.Gate) []CardRef {
	visits := map[string]int{}
	queued := map[lexemeSkill]bool{}
	for _, ref := range queue {
		if ref.CardID <= 0 || ref.Kind == KindLetter || ref.Kind == KindPattern {
			continue
		}
		queued[lexemeSkill{ref.LexemeID, ref.Skill}] = true
	}
	for i := range queue {
		ref := &queue[i]
		if ref.CardID <= 0 || ref.Kind == KindLetter || ref.Kind == KindPattern {
			continue
		}
		c, ok := byID[ref.CardID]
		if !ok {
			continue
		}
		ref.Intro = ref.New && !c.Exposed
		own := activity.ChooseSkill(c.Skill, gate, c.Facts, visits)
		ref.OwnActivity = own.Kind
		ref.Activity, ref.AskSkill = own.Kind, c.Skill
		ref.MovedUp = false
		if canMoveUp(c, *ref, gate, queued) {
			imply, _ := activity.Implies(c.Skill)
			up := activity.ChooseSkill(imply, gate, c.Facts, visits)
			if up.Kind != activity.Flashcard {
				ref.MovedUp = true
				ref.Activity, ref.AskSkill = up.Kind, up.Skill
				visits[imply]++
				continue
			}
		}
		if own.Kind != activity.Flashcard {
			visits[c.Skill]++
		}
	}
	return queue
}

type lexemeSkill struct {
	lexeme int64
	skill  string
}

// canMoveUp is true when every INIT-027/SPEC-004 move-up condition holds.
func canMoveUp(c Candidate, ref CardRef, gate activity.Gate, queued map[lexemeSkill]bool) bool {
	if ref.New || !c.HasRating {
		return false
	}
	imply, ok := activity.Implies(c.Skill)
	if !ok {
		return false
	}
	if !ownSkillStrong(c) {
		return false
	}
	if !gate.Open(imply) || len(activity.Fitting(imply, c.Facts)) == 0 {
		return false
	}
	if c.ImplyingRecentAgainOrHard {
		return false
	}
	if queued[lexemeSkill{c.LexemeID, imply}] {
		return false
	}
	return true
}

func ownSkillStrong(c Candidate) bool {
	for _, v := range c.Skills {
		if v.Skill != c.Skill {
			continue
		}
		return v.State == learner.Known || v.State == learner.Solid
	}
	return false
}

func mixCards(cands []Candidate, accuracy float64, now time.Time, seed int64, cap int, stretched ...bool) []CardRef {
	study, letters, patterns := splitKinds(cands)
	ordered := append([]Candidate(nil), study...)
	sortCandidates(seed, ordered)
	dueS, dueK, fresh := splitPools(ordered, now)
	planned := assemble(dueS, dueK, accuracy, cap)
	// New cards do not take a known or struggle slot or a drill step.
	// They keep their order and are seeded through the woven queue, so
	// they are not a block at the end. A pass then separates two visits
	// of one lexeme when another card can stand between them.
	fresh = orderNew(fresh)
	n := newAllowance(accuracy, len(fresh), stretched...)
	woven := weave(planned, drillCards(letters), drillCards(patterns))
	return separateLexemes(interleaveNew(woven, newRefs(take(fresh, n)), seed))
}

// newMixSalt is mixed into the sitting seed when new cards are placed.
// It is not a card id, so it does not collide with the due-time tie break.
const newMixSalt int64 = 0x4E4557

// interleaveNew places fresh cards through base. The order of each list
// stays as it was. The seed picks where the new cards sit. When base is
// not empty, at least one of its cards stands after the new cards, so the
// new cards are not a suffix. An empty side returns the other side.
func interleaveNew(base, fresh []CardRef, seed int64) []CardRef {
	if len(fresh) == 0 {
		return append([]CardRef(nil), base...)
	}
	if len(base) == 0 {
		return append([]CardRef(nil), fresh...)
	}
	phase := int(tieBreak(seed, newMixSalt) % uint64(len(base)))
	out := make([]CardRef, 0, len(base)+len(fresh))
	bi := 0
	for fi := range fresh {
		slot := ((fi+1)*len(base) + phase) / (len(fresh) + 1)
		for bi < slot {
			out = append(out, base[bi])
			bi++
		}
		out = append(out, fresh[fi])
	}
	for bi < len(base) {
		out = append(out, base[bi])
		bi++
	}
	return out
}

// separateLexemes moves a card that shares a lexeme with the visit before
// it to the nearest later seat where it is not beside that lexeme, the gap
// it left is not that lexeme, and the struggle run stays within MaxStruggleRun.
// A pair with no such seat stays: no other arrangement exists. Drills are
// not lexeme visits.
func separateLexemes(cards []CardRef) []CardRef {
	out := append([]CardRef(nil), cards...)
	for i := 1; i < len(out); i++ {
		if !sameVisitLexeme(out[i-1], out[i]) {
			continue
		}
		for dest := i + 1; dest < len(out); dest++ {
			next := movedCard(out, i, dest)
			if sameVisitLexeme(next[dest-1], next[dest]) {
				continue
			}
			if dest+1 < len(next) && sameVisitLexeme(next[dest], next[dest+1]) {
				continue
			}
			if sameVisitLexeme(next[i-1], next[i]) {
				continue
			}
			if struggleRun(next) >= 0 {
				continue
			}
			out = next
			i--
			break
		}
	}
	return out
}

func movedCard(cards []CardRef, from, to int) []CardRef {
	out := append([]CardRef(nil), cards...)
	card := out[from]
	copy(out[from:to], out[from+1:to+1])
	out[to] = card
	return out
}

func sameVisitLexeme(a, b CardRef) bool {
	if a.LexemeID == 0 || b.LexemeID == 0 {
		return false
	}
	if a.Kind == KindLetter || a.Kind == KindPattern || b.Kind == KindLetter || b.Kind == KindPattern {
		return false
	}
	return a.LexemeID == b.LexemeID
}

// struggleRun is the index of a struggling card that extends a run past
// MaxStruggleRun while a known card is still waiting. -1 means the queue
// holds the cap. New cards and drills are not known cards and they break a run.
func struggleRun(cards []CardRef) int {
	run := 0
	for i, card := range cards {
		if !card.Struggling {
			run = 0
			continue
		}
		run++
		if run > MaxStruggleRun && knownLater(cards, i) {
			return i
		}
	}
	return -1
}

func knownLater(cards []CardRef, i int) bool {
	for _, card := range cards[i+1:] {
		if card.New || card.Kind == KindLetter || card.Kind == KindPattern {
			continue
		}
		if !card.Struggling {
			return true
		}
	}
	return false
}

func splitKinds(cands []Candidate) (study, letters, patterns []Candidate) {
	for _, c := range cands {
		switch c.Kind {
		case KindLetter:
			letters = append(letters, c)
		case KindPattern:
			patterns = append(patterns, c)
		default:
			study = append(study, c)
		}
	}
	return study, letters, patterns
}

func drillCards(in []Candidate) []CardRef {
	out := make([]CardRef, len(in))
	for i, c := range in {
		out[i] = CardRef{
			CardID:   c.ID,
			LexemeID: c.LexemeID,
			Kind:     c.Kind,
			Key:      c.Key,
			Step:     c.Step,
		}
	}
	return out
}

// weave inserts drill steps after the study cards without dropping any of
// them or changing their order. One letter step and one pattern step follow
// each study card until that kind runs out. Leftover steps alternate at the
// end. An empty drill plan returns the study queue as it was built.
func weave(cards, letters, patterns []CardRef) []CardRef {
	if len(letters) == 0 && len(patterns) == 0 {
		return cards
	}
	out := make([]CardRef, 0, len(cards)+len(letters)+len(patterns))
	li, pi := 0, 0
	for _, card := range cards {
		out = append(out, card)
		if li < len(letters) {
			out = append(out, letters[li])
			li++
		}
		if pi < len(patterns) {
			out = append(out, patterns[pi])
			pi++
		}
	}
	for li < len(letters) || pi < len(patterns) {
		if li < len(letters) {
			out = append(out, letters[li])
			li++
		}
		if pi < len(patterns) {
			out = append(out, patterns[pi])
			pi++
		}
	}
	return out
}

func sortCandidates(seed int64, cands []Candidate) {
	// Card ids are unique, so this order is total and the sort is deterministic.
	slices.SortFunc(cands, func(a, b Candidate) int {
		if n := a.Due.Compare(b.Due); n != 0 {
			return n
		}
		if n := cmp.Compare(tieBreak(seed, a.ID), tieBreak(seed, b.ID)); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

// tieBreak mixes seed and id. It is a pure function, so the queue does not
// draw from math/rand. The seed is the injected source.
func tieBreak(seed, id int64) uint64 {
	z := uint64(seed) ^ (uint64(id) * 0x9E3779B97F4A7C15)
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

func splitPools(cands []Candidate, now time.Time) (dueS, dueK, fresh []Candidate) {
	for _, c := range cands {
		switch classify(c, now) {
		case kindStruggle:
			dueS = append(dueS, c)
		case kindKnown:
			dueK = append(dueK, c)
		case kindNew:
			fresh = append(fresh, c)
		}
	}
	return dueS, dueK, fresh
}

// classify puts a reviewed due card into struggle or known. A reviewed card that
// is not due is skipped: a known card that is not due is never queued
// (INIT-027/SPEC-004, ADR-0023 D3). New-card rules are unchanged.
func classify(c Candidate, now time.Time) kind {
	switch c.Skill {
	case fsrs.SkillRead, fsrs.SkillRecall, fsrs.SkillListen, fsrs.SkillSpell:
	default:
		return kindSkip
	}
	// A card with no review is new once it is due. It is not struggling
	// and it is not known. A future due date waits.
	if !c.HasRating {
		if c.Due.After(now) {
			return kindSkip
		}
		return kindNew
	}
	if c.Due.After(now) {
		return kindSkip
	}
	weak := c.Latest == int(fsrs.Again) || c.Latest == int(fsrs.Hard)
	if c.Lapses >= StruggleLapses || weak || c.Confused || c.RecentLapse {
		return kindStruggle
	}
	return kindKnown
}

// assemble takes due struggling and due known cards only. A known card that is
// not due is never added to fill the known share (INIT-027/SPEC-004). After
// PlanFor sets the known/struggle cap, each pool shares its seats among skills
// in proportion to that pool's due counts (largest remainder, at least one
// each). Room left under SessionCap is filled from the other due side under
// the overall skill shares. Inside a skill the soonest-due order is kept
// (ADR-0028 D6).
func assemble(dueS, dueK []Candidate, accuracy float64, cap int) []CardRef {
	plan := planFor(accuracy, cap)
	typedTaken := map[int64]bool{}
	take := func(pool []Candidate, n int, shares, used map[string]int) []Candidate {
		if n <= 0 {
			return nil
		}
		var out []Candidate
		for _, c := range pool {
			if len(out) >= n {
				break
			}
			if share, ok := shares[c.Skill]; ok && used[c.Skill] >= share {
				continue
			}
			if (c.Skill == fsrs.SkillRecall || c.Skill == fsrs.SkillSpell) && typedTaken[c.LexemeID] {
				continue
			}
			out = append(out, c)
			used[c.Skill]++
			if c.Skill == fsrs.SkillRecall || c.Skill == fsrs.SkillSpell {
				typedTaken[c.LexemeID] = true
			}
		}
		return out
	}
	shareS := skillShares(countBySkill(dueS), plan.Struggle)
	shareK := skillShares(countBySkill(dueK), plan.Known)
	usedS, usedK := map[string]int{}, map[string]int{}
	s := take(dueS, plan.Struggle, shareS, usedS)
	k := take(dueK, plan.Known, shareK, usedK)
	room := cap - len(s) - len(k)
	overall := skillShares(countBySkill(append(append([]Candidate{}, dueS...), dueK...)), cap)
	usedAll := map[string]int{}
	for skill, n := range usedS {
		usedAll[skill] += n
	}
	for skill, n := range usedK {
		usedAll[skill] += n
	}
	if room > 0 {
		s = append(s, take(skipTaken(dueS, s), room, overall, usedAll)...)
		room = cap - len(s) - len(k)
	}
	if room > 0 {
		k = append(k, take(skipTaken(dueK, k), room, overall, usedAll)...)
	}
	return interleave(refs(k, false), refs(s, true))
}

func countBySkill(cands []Candidate) map[string]int {
	out := map[string]int{}
	for _, c := range cands {
		out[c.Skill]++
	}
	return out
}

func skipTaken(pool, taken []Candidate) []Candidate {
	have := map[int64]bool{}
	for _, c := range taken {
		have[c.ID] = true
	}
	var out []Candidate
	for _, c := range pool {
		if !have[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

// skillShares splits slots among skills with due cards by largest remainder.
// Each skill with due cards gets at least one slot when slots allow.
func skillShares(dueBySkill map[string]int, slots int) map[string]int {
	type part struct {
		skill string
		due   int
		exact float64
		got   int
	}
	var parts []part
	totalDue := 0
	for _, skill := range activity.Skills {
		n := dueBySkill[skill]
		if n <= 0 {
			continue
		}
		parts = append(parts, part{skill: skill, due: n})
		totalDue += n
	}
	out := map[string]int{}
	if len(parts) == 0 || slots <= 0 || totalDue == 0 {
		return out
	}
	if slots < len(parts) {
		slices.SortFunc(parts, func(a, b part) int {
			if n := cmp.Compare(b.due, a.due); n != 0 {
				return n
			}
			return slices.Index(activity.Skills, a.skill) - slices.Index(activity.Skills, b.skill)
		})
		for i := 0; i < slots; i++ {
			out[parts[i].skill] = 1
		}
		return out
	}
	remain := slots - len(parts)
	for i := range parts {
		parts[i].got = 1
		if remain > 0 {
			parts[i].exact = float64(remain) * float64(parts[i].due) / float64(totalDue)
			parts[i].got += int(parts[i].exact)
		}
	}
	used := 0
	for _, p := range parts {
		used += p.got
	}
	leftover := slots - used
	if leftover > 0 {
		slices.SortFunc(parts, func(a, b part) int {
			fa, fb := a.exact-float64(int(a.exact)), b.exact-float64(int(b.exact))
			if n := cmp.Compare(fb, fa); n != 0 {
				return n
			}
			if n := cmp.Compare(b.due, a.due); n != 0 {
				return n
			}
			return slices.Index(activity.Skills, a.skill) - slices.Index(activity.Skills, b.skill)
		})
		for i := 0; i < leftover; i++ {
			parts[i%len(parts)].got++
		}
	}
	for _, p := range parts {
		out[p.skill] = p.got
	}
	return out
}

// limitKindRuns reorders study visits so the same activity kind does not run
// longer than MaxKindRun while another kind is still waiting. Cards are never
// dropped (ADR-0028 D6). Drill steps keep their seats.
func limitKindRuns(queue []CardRef) []CardRef {
	out := append([]CardRef(nil), queue...)
	var study []CardRef
	var seats []int
	for i, ref := range out {
		if studyKind(ref) {
			study = append(study, ref)
			seats = append(seats, i)
		}
	}
	if len(study) == 0 {
		return out
	}
	spread := spreadKinds(study)
	for i, seat := range seats {
		out[seat] = spread[i]
	}
	return out
}

func spreadKinds(cards []CardRef) []CardRef {
	pending := append([]CardRef(nil), cards...)
	out := make([]CardRef, 0, len(cards))
	run := 0
	var prev activity.Kind
	for len(pending) > 0 {
		pick := 0
		if run >= MaxKindRun && prev != "" {
			for i, c := range pending {
				if c.Activity != prev {
					pick = i
					break
				}
			}
		}
		c := pending[pick]
		pending = append(pending[:pick], pending[pick+1:]...)
		if c.Activity == prev {
			run++
		} else {
			prev, run = c.Activity, 1
		}
		out = append(out, c)
	}
	return out
}

func studyKind(ref CardRef) bool {
	if ref.Kind == KindLetter || ref.Kind == KindPattern || ref.CardID <= 0 {
		return false
	}
	return ref.Activity != "" && ref.Activity != activity.Flashcard
}

func take(in []Candidate, n int) []Candidate {
	if n <= 0 || len(in) == 0 {
		return nil
	}
	if n > len(in) {
		n = len(in)
	}
	return append([]Candidate{}, in[:n]...)
}

// newAllowance is how many of available new cards this session takes from
// recent accuracy (INIT-027/SPEC-005, ADR-0023 D5). Below NewTierLow the cap
// is NewPerSessionLow; from NewTierLow through NewTierHigh it is
// NewPerSessionMid; above NewTierHigh it is NewPerSessionHigh. No-history
// accuracy (NoHistoryAccuracy) lands in the mid tier. The planned-queue
// size does not change the cap.
func newAllowance(accuracy float64, available int, stretched ...bool) int {
	// A sitting that ran a long right streak earned the high new-card tier even
	// when the rolling accuracy has not crossed HighAccuracy yet: five right in a
	// row is the signal that the learner can take more words (temper.go).
	if len(stretched) > 0 && stretched[0] {
		accuracy = stretchedShare()
	}
	limit := NewPerSessionMid
	switch {
	case accuracy < LowAccuracy:
		limit = NewPerSessionLow
	case accuracy > HighAccuracy:
		limit = NewPerSessionHigh
	}
	if limit < 0 {
		limit = 0
	}
	if available < limit {
		return available
	}
	return limit
}

// orderNew sorts new cards by the intro unit's position, then that
// lesson's index, then frequency rank when the card has one, then id.
// A card with no intro lesson sorts after every card that has one.
// A card with no frequency rank sorts after every card that has one.
func orderNew(in []Candidate) []Candidate {
	out := append([]Candidate(nil), in...)
	slices.SortFunc(out, func(a, b Candidate) int {
		if n := cmp.Compare(introKey(a), introKey(b)); n != 0 {
			return n
		}
		if n := cmp.Compare(a.IntroLesson, b.IntroLesson); n != 0 {
			return n
		}
		if n := cmp.Compare(rankKey(a), rankKey(b)); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}

func introKey(c Candidate) int {
	if !c.HasIntro {
		return math.MaxInt
	}
	return c.IntroPosition
}

func rankKey(c Candidate) int {
	if !c.HasFreq {
		return math.MaxInt
	}
	return c.FreqRank
}

func newRefs(cards []Candidate) []CardRef {
	out := make([]CardRef, len(cards))
	for i, c := range cards {
		out[i] = CardRef{
			CardID:   c.ID,
			LexemeID: c.LexemeID,
			Skill:    c.Skill,
			Kind:     c.Skill,
			New:      true,
			Source:   c.Source,
		}
	}
	return out
}

func refs(cards []Candidate, struggling bool) []CardRef {
	out := make([]CardRef, len(cards))
	for i, c := range cards {
		out[i] = CardRef{
			CardID:     c.ID,
			LexemeID:   c.LexemeID,
			Skill:      c.Skill,
			Struggling: struggling,
			Kind:       c.Skill,
			Source:     c.Source,
		}
	}
	return out
}

// interleave spreads struggling cards through the known cards.
// A run stops at MaxStruggleRun while a known card is still waiting.
// The placement test is integer, so the same lists always interleave
// the same way. An empty known list leaves the struggling cards in order.
func interleave(known, struggle []CardRef) []CardRef {
	n := len(known) + len(struggle)
	out := make([]CardRef, 0, n)
	ki, si := 0, 0
	run := 0
	sN := len(struggle)
	for len(out) < n {
		kLeft := len(known) - ki
		sLeft := sN - si
		switch {
		case sLeft == 0:
			out = append(out, known[ki])
			ki++
			run = 0
		case kLeft == 0:
			out = append(out, struggle[si])
			si++
			run++
		case run >= MaxStruggleRun:
			out = append(out, known[ki])
			ki++
			run = 0
		case si*n < (len(out)+1)*sN:
			out = append(out, struggle[si])
			si++
			run++
		default:
			out = append(out, known[ki])
			ki++
			run = 0
		}
	}
	return out
}
