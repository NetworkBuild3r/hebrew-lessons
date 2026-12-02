package views

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// The activity screens (INIT-015/SPEC-016): one frame for every activity.
// Progress sits at the top, the prompt in the middle, the answers in the thumb
// zone, and one gold action. A checked answer is followed by a feedback sheet
// that shows the right response (RSCH-006 [11]), not right or wrong alone.
//
// This file and activity.templ are the practice screens. The placement views
// (placement.templ) do not use anything from here: placement gives no
// feedback, so it must not share a component that could show any. A build-time
// test (activity_test.go) checks that.

// Phases of a checked activity.
const (
	// ActAsk is the question, before an answer.
	ActAsk = "ask"
	// ActFeedback is the screen after a checked answer: the options show
	// Correct or Wrong and the feedback sheet is up.
	ActFeedback = "feedback"
)

// Kinds the frame knows. They are the strings of activity.Kind; views does not
// import the engine, which keeps the screens a pure function of their data.
const (
	KindListenPick = "listen_pick"
	KindReadPick   = "read_pick"
	KindWordMatch  = "word_match"
	KindAudioMatch = "audio_match"
	KindTypeIt     = "type_it"
	KindDictation  = "dictation"
)

// The grade labels of the flashcard. They are neutral on purpose: no colour,
// no word that says right or wrong. The order is rating 1 to 4.
var GradeLabels = [4]string{"Forgot", "Hard", "Got it", "Easy"}

// OptionView is one answer of a pick item.
type OptionView struct {
	Text  string
	State AnswerState
}

// TileView is one tile of a match item. Key is the keyboard badge: a digit for
// the left column, a letter for the right. Name is the accessible name, which
// says what the tile is, so a screen-reader learner can pair without seeing it.
type TileView struct {
	Text     string
	Hebrew   bool
	AudioURL string
	Key      string
	Index    int
	Name     string
	State    AnswerState
	// Pair is the pair number once the tile is in a made pair. Empty before.
	Pair string
}

// ConfusionView is the line "You picked X. That's Y." Lead is "You picked" or
// "You typed". Picked is X. Thats is Y, a Hebrew word. PickedHebrew says X is
// Hebrew too (a typed answer).
type ConfusionView struct {
	Lead         string
	Picked       string
	PickedHebrew bool
	Thats        string
}

// SegView is a stretch of what the learner typed. Wrong letters are underlined.
// Missing is a letter the learner left out.
type SegView struct {
	Text    string
	Wrong   bool
	Missing bool
}

// PairView is a pair the sheet spells out after a match item: the word, what
// it means, and its clip.
type PairView struct {
	Hebrew   string
	Gloss    string
	AudioURL string
}

// FeedbackView is the sheet after a checked answer. It is built only from an
// activity.Result with Feedback set.
type FeedbackView struct {
	Correct  bool
	NearMiss bool
	DontKnow bool
	// Title is the one-line outcome: Correct, Not quite, Almost, or the line for a
	// learner who did not know.
	Title string
	// Answer is the right response: the gloss for a pick or match item, the pointed
	// Hebrew for a typed one.
	Answer string
	// Hebrew is the pointed form of the word asked.
	Hebrew   string
	Translit string
	Gloss    string
	// AudioURL is the clip of the word asked. Empty when the word has none.
	AudioURL   string
	Typed      []SegView
	TypedLabel string
	Confusions []ConfusionView
	Pairs      []PairView
	// AlsoCounts is "Also counts for reading" or "for listening" when Implied.
	AlsoCounts string
	// SlowLine is set when a right answer was slow.
	SlowLine string
	// AlsoRightID is the wrong graded attempt this feedback can take back.
	// Zero hides the button. A right answer and an ungraded reveal leave it zero.
	// INIT-038/SPEC-009.
	AlsoRightID int64
	// WrongQuestionID is the right graded attempt the learner can flag as a bad
	// question. Zero hides that button. INIT-039/SPEC-012.
	WrongQuestionID int64
	// UndoBatch is the flag batch a tap can put back. Empty hides Undo.
	UndoBatch string
}

// ActivityView is one checked activity, as a screen.
type ActivityView struct {
	Kind   string
	Phase  string
	CSRF   string
	Lang   string
	CardID int64
	// Token is the item token the answer post carries.
	Token string
	// Index and Total place the visit in the session.
	Index int
	Total int
	// Lead is the instruction above the prompt.
	Lead string
	// Source names where the word came from: course, tutor, or other.
	Source string
	// Hebrew, Gloss and AudioURL are the prompt, whichever the skill allows.
	Hebrew   string
	Gloss    string
	AudioURL string
	Options  []OptionView
	Left     []TileView
	Right    []TileView
	// HebrewCol marks the left column of a match item as Hebrew text, which is
	// laid out right to left.
	HebrewCol bool
	Feedback  *FeedbackView
}

// Typed reports whether the activity is answered with the Hebrew keyboard.
func (a ActivityView) Typed() bool { return a.Kind == KindTypeIt || a.Kind == KindDictation }

// Match reports whether the activity pairs two columns.
func (a ActivityView) Match() bool { return a.Kind == KindWordMatch || a.Kind == KindAudioMatch }

// Pick reports whether the activity is a four-option pick.
func (a ActivityView) Pick() bool { return a.Kind == KindListenPick || a.Kind == KindReadPick }

// Asking is true before the answer.
func (a ActivityView) Asking() bool { return a.Phase != ActFeedback }

// Done is how many visits are finished when the screen is shown.
func (a ActivityView) Done() int {
	if a.Asking() {
		return a.Index - 1
	}
	return a.Index
}

// Region is the accessible name of the activity frame.
func (a ActivityView) Region() string {
	if a.Asking() {
		return a.Lead
	}
	return "Feedback"
}

// OptionKeys are the keyboard badges of a pick item, in order.
var OptionKeys = []string{"1", "2", "3", "4"}

// MatchKeys are the right-column badges of a match item. The left column uses
// the digits.
const MatchKeys = "ABCDE"

// homeHref is the Today link that keeps the interface language.
func homeHref(lang string) string {
	if lang == "he" {
		return "/?lang=he"
	}
	return "/"
}

// ReviewedLine is the done-screen summary. Zero is an empty queue.
func ReviewedLine(n int) string {
	if n == 1 {
		return "You reviewed 1 card."
	}
	return "You reviewed " + strconv.Itoa(n) + " cards."
}

// Review string table (INIT-027/SPEC-006). English is the key; Hebrew fills when present.
var reviewHE = map[string]string{
	"Done for now":              "זהו להיום",
	"Back to Today":             "חזרה להיום",
	"Don't know":                "לא יודע/ת",
	"Cleared":                   "נוקה",
	"Continue":                  "המשך",
	"Also counts for reading":   "נספר גם לקריאה",
	"Also counts for listening": "נספר גם להאזנה",
	"Right, but slow. It will come back sooner.": "נכון, אבל לאט. זה יחזור מוקדם יותר.",
}

// ReviewT is UI copy for the review screens. Missing Hebrew falls back to English.
func ReviewT(lang, en string) templ.Component {
	return T(lang, reviewHE[en], en)
}

// SlowComingBack is the slow-right feedback line.
const SlowComingBack = "Right, but slow. It will come back sooner."

// AlsoRightPath is the tap that takes back a wrong graded answer.
// AlsoRightLabel is the button. AlsoRightTaken is the line after the tap.
// INIT-038/SPEC-009.
const (
	AlsoRightPath  = "/_hx/also-right"
	AlsoRightLabel = "My answer was also right"
	AlsoRightTaken = "Taken back. This answer no longer counts."

	WrongQuestionPath  = "/_hx/wrong-question"
	WrongQuestionLabel = "This question is wrong"
	UndoFlagPath       = "/_hx/undo-flag"
	UndoFlagLabel      = "Undo"
	UndoFlagDone       = "Put back. This answer counts again."
)

// AlsoCountsLine names the easier skill that an implied Good covered.
func AlsoCountsLine(skill string) string {
	switch skill {
	case "listen":
		return "Also counts for listening"
	default:
		return "Also counts for reading"
	}
}

// TallyLines are the non-zero done-screen rows for one sitting.
func TallyLines(movedUp, pairsCleared, slow, newMet int) []string {
	var lines []string
	if movedUp > 0 {
		lines = append(lines, strconv.Itoa(movedUp)+" moved up")
	}
	if pairsCleared > 0 {
		lines = append(lines, strconv.Itoa(pairsCleared)+" letter pairs cleared")
	}
	if slow > 0 {
		lines = append(lines, strconv.Itoa(slow)+" slow, coming back sooner")
	}
	if newMet > 0 {
		lines = append(lines, strconv.Itoa(newMet)+" new words")
	}
	return lines
}

// EasedLine is the done-screen line for a sitting frustration shortened. It says
// what happened and where the words went, so a shorter sitting does not read as a
// lost one.
func EasedLine(n int) string {
	if n == 1 {
		return "1 card saved for next time."
	}
	return strconv.Itoa(n) + " cards saved for next time."
}

// lowerKey is the data-hotkey of a badge: digits stay, letters go lower case.
func lowerKey(k string) string { return strings.ToLower(k) }

// actAttrs are the attributes of an answer option or a tile. Everything a
// script needs is a data attribute, so no script needs inline style.
func optionAttrs(key string, i int, asking bool) templ.Attributes {
	attrs := templ.Attributes{
		"data-pick":         Num(i),
		"data-hotkey":       lowerKey(key),
		"aria-keyshortcuts": key,
	}
	if !asking {
		attrs["aria-disabled"] = "true"
	}
	return attrs
}

func tileAttrs(t TileView, side string, asking bool) templ.Attributes {
	attrs := templ.Attributes{
		"data-tile":         side,
		"data-index":        Num(t.Index),
		"data-hotkey":       lowerKey(t.Key),
		"data-label":        t.Name,
		"aria-label":        t.Name,
		"aria-keyshortcuts": t.Key,
	}
	if t.Pair != "" {
		attrs["data-locked"] = ""
		attrs["aria-disabled"] = "true"
	}
	if !asking {
		attrs["aria-disabled"] = "true"
	}
	return attrs
}

// orbAttrs are the attributes of an audio orb: which audio element it plays and
// where the clip is. A prompt orb also carries data-hint: playing it a second
// time before answering counts as a hint (activity.Response.Hinted).
func orbAttrs(audioID, url string, prompt bool) templ.Attributes {
	attrs := templ.Attributes{"data-audio": audioID, "data-src": url}
	if prompt {
		attrs["data-hint"] = "replay"
	}
	return attrs
}

// buttonSubmit makes a Button a submit button. name and value are optional.
func submitAttrs(extra templ.Attributes) templ.Attributes {
	attrs := templ.Attributes{"type": "submit"}
	for k, v := range extra {
		attrs[k] = v
	}
	return attrs
}

// primaryAttrs is the gold action: it submits, and a script finds it by
// data-act-primary. disabled starts it off until there is an answer.
func primaryAttrs(disabled bool) templ.Attributes {
	attrs := submitAttrs(templ.Attributes{"data-act-primary": ""})
	if disabled {
		attrs["disabled"] = true
	}
	return attrs
}

func quietSubmit(name, value string) templ.Attributes {
	return submitAttrs(templ.Attributes{"name": name, "value": value, "formnovalidate": true})
}

// feedbackClass is the class of the sheet content, which the stylesheet keys the
// feedback colours on.
func feedbackClass(f *FeedbackView) string {
	if f == nil {
		return "fb"
	}
	if f.Correct {
		return "fb feedback-right"
	}
	return "fb feedback-wrong"
}

// flashPhase is the phase attribute of the flashcard frame.
func flashPhase(c ReviewCard) string {
	if c.Revealed {
		return ActFeedback
	}
	return ActAsk
}

// flashDone is the visits finished when the flashcard is shown.
func flashDone(c ReviewCard) int {
	if c.Revealed {
		return c.Index
	}
	return c.Index - 1
}

func letterPickPhase(c ReviewCard) string {
	if c.AfterDrill || c.Revealed {
		return ActFeedback
	}
	return ActAsk
}

func letterPickDone(c ReviewCard) int {
	if c.AfterDrill || c.Revealed {
		return c.Index
	}
	return c.Index - 1
}

func letterPickLead(c ReviewCard) string {
	if c.AfterDrill || c.Revealed {
		return PromptGrade
	}
	// Pattern picks ask which form fits the gloss or blank (INIT-029/SPEC-006).
	if c.Kind == "pattern" {
		if c.BlankedExample != "" {
			return "Which form is missing?"
		}
		return "Which form matches?"
	}
	return "Which letter is missing?"
}

// pickOptionsLabel is the aria-label on the two option buttons.
func pickOptionsLabel(c ReviewCard) string {
	if c.Kind == "pattern" {
		return "Which form"
	}
	return "Which letter"
}

// pickFeedbackFace is the answer face after a timed pick: pattern forms with
// glosses, or the letter back (INIT-029/SPEC-006).
func pickFeedbackFace(c ReviewCard) templ.Component {
	if c.Kind == "pattern" {
		return patternBack(c)
	}
	return letterBack(c)
}

func letterPickFeedbackClass(c ReviewCard) string {
	if c.DrillCorrect {
		return "fb feedback-right"
	}
	return "fb feedback-wrong"
}

// One English question per card type. A Designer ruling changes one line.
const (
	PromptRead       = "What does this word mean?"
	PromptRecall     = "How do you say this in Hebrew?"
	PromptLetter     = "What sound does this letter make?"
	PromptPattern    = "What does this pattern mean?"
	PromptPatternSay = "How do you say this in Hebrew?"
	PromptGrade      = "How well did you remember it?"
	PromptListen     = "What does the word you hear mean?"
	PromptSpell      = "How do you spell this word?"
)

// FrontHold is the answer fields a mode keeps off the unrevealed card.
// Hebrew clears the pointed text. Drill clears the sides, the example, and
// the cues. The clip and data-translit stay on the front only when the mode
// holds neither Translit nor Audio. Read and listen are that case.
type FrontHold struct {
	Hebrew   bool
	Translit bool
	Audio    bool
	Gloss    bool
	Gender   bool
	Drill    bool
}

// ReviewMode is one self-graded card type.
// Prompt, Front, Back, and Hold are the whole of what a mode owns.
// Match and picture match are not entries yet. Adding either one is a new
// element of ReviewModes. The reveal route and the grade guard do not change.
// Lexeme is true when the study loader already has the word. A mode with
// Lexeme false is loaded from its key beside fillDrill.
type ReviewMode struct {
	Kind   string
	Prompt func(key string) string
	Front  func(ReviewCard) templ.Component
	Back   func(ReviewCard) templ.Component
	Hold   FrontHold
	Lexeme bool
}

// ReviewModes is where a new review mode plugs in.
// One entry: the prompt, the front view, the back view, and the fields the
// front hides. GET /_hx/review/reveal and Session.Record stay the shared path.
// The slice is filled from init. A package-level literal would cycle: the
// faces call answerSide, and answerSide reads this table.
var ReviewModes []ReviewMode

func init() {
	ReviewModes = []ReviewMode{
		{Kind: "read", Prompt: constPrompt(PromptRead), Front: wordFront, Back: wordBack, Hold: holdGloss, Lexeme: true},
		{Kind: "listen", Prompt: constPrompt(PromptListen), Front: wordFront, Back: wordBack, Hold: holdGloss, Lexeme: true},
		{Kind: "recall", Prompt: constPrompt(PromptRecall), Front: glossFront, Back: glossBack, Hold: holdHebrew, Lexeme: true},
		{Kind: "spell", Prompt: constPrompt(PromptSpell), Front: glossFront, Back: glossBack, Hold: holdHebrew, Lexeme: true},
		{Kind: "letter", Prompt: LetterPrompt, Front: letterFront, Back: letterBack, Hold: holdDrill},
		{Kind: "pattern", Prompt: PatternPrompt, Front: patternFront, Back: patternBack, Hold: holdDrill},
	}
}

var (
	holdGloss  = FrontHold{Gloss: true, Gender: true}
	holdHebrew = FrontHold{Hebrew: true, Translit: true, Audio: true, Gender: true}
	holdDrill  = FrontHold{Translit: true, Audio: true, Gloss: true, Gender: true, Drill: true}
)

func constPrompt(text string) func(string) string {
	return func(string) string { return text }
}

// LookupReviewMode reports the entry for kind. An unknown kind, including a
// mode that has not been added yet, is not found.
func LookupReviewMode(kind string) (ReviewMode, bool) {
	for _, mode := range ReviewModes {
		if mode.Kind == kind {
			return mode, true
		}
	}
	return ReviewMode{}, false
}

// ReviewModeFor is the mode that renders kind. An unknown kind uses read,
// so the gloss stays off the front and the Hebrew stays.
func ReviewModeFor(kind string) ReviewMode {
	if mode, ok := LookupReviewMode(kind); ok {
		return mode
	}
	if mode, ok := LookupReviewMode("read"); ok {
		return mode
	}
	return ReviewMode{Kind: "read", Prompt: constPrompt(PromptRead), Hold: holdGloss, Lexeme: true}
}

// ConcealFront clears the fields the mode holds back. A revealed card is
// returned unchanged. The reveal handler does not do this itself.
func ConcealFront(card ReviewCard) ReviewCard {
	if card.Revealed {
		return card
	}
	hold := ReviewModeFor(card.Kind).Hold
	if hold.Hebrew {
		card.Pointed = ""
		card.Unpointed = ""
	}
	if hold.Translit {
		card.Translit = ""
	}
	if hold.Audio {
		card.AudioURL = ""
	}
	if hold.Gloss {
		card.Gloss = ""
	}
	if hold.Gender {
		card.Gender = ""
	}
	if hold.Drill {
		card.Sides = nil
		card.ExampleText = ""
		card.ExampleTranslit = ""
		card.ExampleGloss = ""
		card.LooksLike = ""
		card.TellApart = ""
		card.PairNote = ""
		card.DageshNote = ""
		card.DageshHard = ""
	}
	return card
}

// renderFace is the one face choice. The frame calls it for every mode.
func renderFace(c ReviewCard) templ.Component {
	mode := ReviewModeFor(c.Kind)
	face := mode.Front
	if c.Revealed {
		face = mode.Back
	}
	if face == nil {
		return templ.NopComponent
	}
	return face(c)
}

// LetterPrompt is the question for a letter drill.
// A pair is still one letter on the front, so the question does not change.
func LetterPrompt(string) string {
	return PromptLetter
}

// PatternPrompt is the one question for an agreement drill.
// A Hebrew key asks for the meaning. A key with no Hebrew letter asks how
// to say that English in Hebrew.
func PatternPrompt(key string) string {
	if hasHebrew(key) || key == "" {
		return PromptPattern
	}
	return PromptPatternSay
}

func hasHebrew(s string) bool {
	for _, r := range s {
		if r >= 0x0590 && r <= 0x05FF {
			return true
		}
	}
	return false
}

// answerLine is the pair back's one-line reading: translit, then sound.
func answerLine(side DrillSide) string {
	switch {
	case side.NameTranslit != "" && side.Sound != "":
		return side.NameTranslit + " · " + side.Sound
	case side.NameTranslit != "":
		return side.NameTranslit
	default:
		return side.Sound
	}
}

// askedSide is the letter the front showed.
func askedSide(c ReviewCard) DrillSide {
	for _, side := range c.Sides {
		if side.Hebrew == c.Pointed {
			return side
		}
	}
	if len(c.Sides) == 1 {
		return c.Sides[0]
	}
	return DrillSide{Hebrew: c.Pointed}
}

// DageshNote is the one-line contrast for a pair that is the same letter
// with and without a dagesh. Both sounds have to be stored. A missing sound
// returns empty rather than a guessed consonant.
func DageshNote(sides []DrillSide) string {
	if len(sides) != 2 {
		return ""
	}
	a, b := sides[0], sides[1]
	if a.Sound == "" || b.Sound == "" || stripDagesh(a.Hebrew) != stripDagesh(b.Hebrew) {
		return ""
	}
	aDot := strings.ContainsRune(a.Hebrew, '\u05BC')
	bDot := strings.ContainsRune(b.Hebrew, '\u05BC')
	if aDot == bDot {
		return ""
	}
	with, without := a, b
	if !aDot {
		with, without = b, a
	}
	return "With the dot: " + with.Sound + ". Without: " + without.Sound + "."
}

func stripDagesh(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\u05BC' {
			return -1
		}
		return r
	}, s)
}

// flashLead is the line under the prompt of a flashcard.
// The wording comes from the mode table. After the reveal every mode asks
// the same grade question.
func flashLead(c ReviewCard) string {
	if c.Revealed {
		return PromptGrade
	}
	prompt := ReviewModeFor(c.Kind).Prompt
	if prompt == nil {
		return PromptRead
	}
	return prompt(c.Pointed)
}

// flashHebrew is the Hebrew a flashcard shows: unpointed once the card is
// stable enough (fsrs.ShowUnpointed), pointed otherwise.
func flashHebrew(c ReviewCard) string {
	if c.ShowUnpointed {
		return c.Unpointed
	}
	return c.Pointed
}

// flashTranslit is the transliteration the flashcard may show on this render. On
// recall it names the answer, so it waits for the reveal.
func flashTranslit(c ReviewCard) string {
	if answerSide(c) {
		return c.Translit
	}
	return ""
}
