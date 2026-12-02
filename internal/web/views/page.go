package views

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/a-h/templ"
)

// AppName is the pointed Hebrew wordmark. English sits beside mixed runs
// in its own bdi, not inside this string.
const AppName = "דֶּרֶךְ עִבְרִית"

// Sign-in copy. One interface language at a time. English is the default;
// ?lang=he is the Hebrew shell. GoogleSignInStart is auth's browser
// sign-in route. The shell only links to it.
//
// SignInGoogleHE is Google's Hebrew button label, unpointed, with the
// word Google rendered separately in Latin. SignInWord is the pointed
// teaser on the night slate. SignInLedeHE points עִבְרִית with sheva
// (U+05B0) under the bet.
const (
	SignInTitleHE     = "כְּנִיסָה"
	SignInTitleEN     = "Sign in"
	SignInLedeHE      = "עִבְרִית, כְּמוֹ שֶׁהַמֶּחְקָר אוֹמֵר"
	SignInLedeEN      = "Hebrew, the way research says works"
	SignInGoogleHE    = "כניסה באמצעות"
	SignInGoogleEN    = "Sign in with Google"
	SignInWord        = "כִּסֵּא"
	SignInWordGloss   = "(kisé, chair)"
	GoogleSignInStart = "/auth/google/start"
)

// UI is the shell copy for one language. Lang is he or en.
type UI struct {
	Lang            string
	Dir             string
	Skip            string
	Nav             string
	Today           string
	Review          string
	Progress        string
	Lessons         string
	Me              string
	Dark            string
	Light           string
	Logout          string
	Heading         string
	DueKicker       string
	DueLabel        string
	DueHint         string
	Start           string
	NextKicker      string
	Situation       string
	Open            string
	ZeroHE          string
	ZeroEN          string
	NoneHE          string
	NoneEN          string
	NoneMoreHE      string
	NoneMoreEN      string
	ReviewHeading   string
	ReviewLede      string
	ProgressHeading string
	ProgressLede    string
	WordsLabel      string
	UnitsLabel      string
	LessonHeading   string
	LessonLede      string
}

// AddressGender is "m" or "f": how Hebrew copy addresses the learner.
// An empty users.address_gender is masculine.
const (
	AddressMasculine = "m"
	AddressFeminine  = "f"
)

// Address picks Hebrew copy for address_gender. Anything other than "f" is masculine.
func Address(gender, masculine, feminine string) string {
	if gender == AddressFeminine {
		return feminine
	}
	return masculine
}

// UIFor returns the Hebrew shell for lang "he" and the English shell otherwise.
// An empty lang is English: a request with no ?lang and no hebrew_lang cookie
// uses this default. addressGender selects masculine or feminine Hebrew imperatives.
func UIFor(lang, addressGender string) UI {
	if lang == "he" {
		return hebrewUI(addressGender)
	}
	return englishUI()
}

func hebrewUI(addressGender string) UI {
	return UI{
		Lang: "he", Dir: "rtl",
		// Lessons and Me are the two destinations SPEC-017 added. Not yet checked against Pealim.
		Lessons: "שִׁעוּרִים", Me: "\u05e9\u05b6\u05dc\u05bc\u05b4\u05d9",
		Skip: Address(addressGender, "דַּלֵּג לַתֹּכֶן", "דַּלְּגִי לַתֹּכֶן"), Nav: "רָאשִׁי",
		Today: "הַיּוֹם", Review: "חֲזָרָה", Progress: "הִתְקַדְּמוּת",
		Dark: "כֵּהֶה", Light: "בָּהִיר", Logout: "יְצִיאָה",
		Heading:   "הַיּוֹם",
		DueKicker: "לַחֲזָרָה", DueLabel: "מִלִּים מֻכָּנוֹת", DueHint: "עַד עֶשְׂרִים בְּיוֹם",
		Start:      Address(addressGender, "הַתְחֵל", "הַתְחִילִי"),
		NextKicker: "הַשִּׁעוּר הַבָּא",
		Open:       "לַשִּׁעוּר",
		ZeroHE:     "אֵין חֲזָרוֹת עַכְשָׁיו", ZeroEN: "Nothing due",
		NoneHE: "אֵין שִׁעוּר בַּתּוֹר", NoneEN: "No lesson published yet",
		NoneMoreHE: "הַשִּׁעוּר הַבָּא יוֹפִיעַ כָּאן", NoneMoreEN: "Your next lesson will appear here",
		ReviewHeading: "חֲזָרָה", ReviewLede: "הַתּוֹר עוֹד רֵיק.",
		ProgressHeading: "הִתְקַדְּמוּת", ProgressLede: "מִלִּים שֶׁאֶפְשָׁר לִזְכֹּר, וִיחִידוֹת שֶׁהֻשְׁלְמוּ.",
		WordsLabel: "מִלִּים", UnitsLabel: "יְחִידוֹת",
		LessonHeading: "הַשִּׁעוּר", LessonLede: "מִכָּאן נִכְנָסִים לַשִּׁעוּר.",
	}
}

func englishUI() UI {
	return UI{
		Lang: "en", Dir: "ltr",
		Skip: "Skip to content", Nav: "Main",
		Today: "Today", Review: "Review", Progress: "Progress",
		Lessons: "Lessons", Me: "My stuff",
		Dark: "Dark", Light: "Light", Logout: "Log out",
		Heading:   "Today",
		DueKicker: "To review", DueLabel: "Words ready", DueHint: "Up to twenty a day",
		Start:      "Start",
		NextKicker: "Next lesson",
		Open:       "Open lesson",
		ZeroHE:     "אֵין חֲזָרוֹת עַכְשָׁיו", ZeroEN: "Nothing due",
		NoneHE: "אֵין שִׁעוּר בַּתּוֹר", NoneEN: "No lesson published yet",
		NoneMoreHE: "הַשִּׁעוּר הַבָּא יוֹפִיעַ כָּאן", NoneMoreEN: "Your next lesson will appear here",
		ReviewHeading: "Review", ReviewLede: "The queue is still empty.",
		ProgressHeading: "Progress", ProgressLede: "Words you can remember, and units you have finished.",
		WordsLabel: "Words", UnitsLabel: "Units",
		LessonHeading: "Lesson", LessonLede: "The lesson opens from here.",
	}
}

// DocTitle is the document title for a nav id: today, review, progress, lesson.
func (u UI) DocTitle(current string) string {
	name := u.Heading
	switch current {
	case "review":
		name = u.ReviewHeading
	case "progress":
		name = u.ProgressHeading
	case "lesson":
		name = u.LessonHeading
	case "lessons":
		name = u.Lessons
	case "me":
		name = u.Me
	case "signin":
		if u.Lang == "en" {
			name = SignInTitleEN
		} else {
			name = SignInTitleHE
		}
	}
	return name + " · " + AppName
}

// Href keeps the Hebrew shell on in-app links. English is the default, so
// those links stay bare; ?lang=en is only needed to override a Hebrew cookie.
func (u UI) Href(path string) string {
	if u.Lang == "he" {
		return path + "?lang=he"
	}
	return path
}

// Page is the data the layout shell needs. CSRF is the token auth.CSRFToken
// returned for this request.
// SectionLink is a section that has something to show. The phone reaches it
// from the page. The desktop rail lists it beside the five destinations.
type SectionLink struct {
	Href  string
	Label string
	Icon  string
	ID    string
}

type Page struct {
	UI
	Title    string
	CSRF     string
	Current  string
	Sections []SectionLink
	// LocalDev shows the dev-only local learner button on the sign-in page.
	LocalDev bool
}

// NewPage builds a shell page. lang "he" selects the Hebrew UI. Any other
// value, including empty, selects English.
func NewPage(lang, csrf, current string) Page {
	ui := UIFor(lang, AddressMasculine)
	return Page{UI: ui, Title: ui.DocTitle(current), CSRF: csrf, Current: current}
}

// PlacementVM is the Today placement card.
// The same fields live on internal/web/viewmodel.go as HomeVM.Placement.
// Nil means the learner has never taken the check.
// A non-nil value with Active false and Finished false is the shell built
// without a placement store, so the card stays off.
type PlacementVM struct {
	Active              bool
	Finished            bool
	CardsRated          int
	Level               int
	EstimatedKnownWords int
	TakenAt             time.Time
}

// Home is Today. Due is the review count from the scheduler.
// Lesson is false when no published lesson is waiting. LessonTitle is that
// lesson's unit title. LessonGloss is the transliteration and English
// meaning, including the parentheses. LessonHref is the path of that lesson,
// without a language query. Words are its new-word chips.
// KnownText is the known-word count. WaitingText is Summary.WaitingForSecondDay
// when above zero (ADR-0031 D5); empty hides the second figure. Placement is nil
// when the learner has never taken the check. PlacementState is "", "active", or "finished".
type Home struct {
	UI
	CSRF           string
	Due            int
	DueText        string
	KnownText      string
	WaitingText    string
	Lesson         bool
	LessonTitle    string
	LessonGloss    string
	LessonHref     string
	Words          []Chip
	Placement      *PlacementVM
	PlacementState string
	PlacementWords string
	PlacementLevel string
	PlacementRated string
	PlacementAt    string
	// Today is what the shell decided for this visit: the one next action and the
	// cards beside it (INIT-015/SPEC-017).
	Today TodayView
	// Sections are Learn, Roots, and Isaiah when those pages exist.
	Sections []SectionLink
}

// ReviewCard is one study visit, or Done when the queue is finished.
type ReviewCard struct {
	CSRF          string
	Lang          string
	Lede          string
	CardID        int64
	Kind          string
	Pointed       string
	Unpointed     string
	ShowUnpointed bool
	AudioURL      string
	Gloss         string
	Translit      string
	Gender        string
	Index         int
	Total         int
	Retry         bool
	Done          bool
	Revealed      bool
	Answered      int
	Correct       int
	// Act is the checked activity this visit is asked through. Nil means the card is
	// a flashcard (or a drill), graded by the learner.
	Act *ActivityView
	// Teach is true on the first screen of a word the learner has never met. The
	// page shows the word and its meaning and asks nothing; Continue builds the
	// question. This is the answer to "why am I being quizzed on a word I have
	// never seen": nothing is asked before it is shown.
	Teach bool
	// Sides, ExampleText, ExampleTranslit, and ExampleGloss are the drill answer.
	// They are empty until the card is revealed, so the front has no answer markup.
	// TellApart and DageshNote are the same: empty when the data has no cue.
	// LooksLike is the first cue of a single letter. PairNote is the line
	// under a pair cue. DageshHard is the word-initial line for a single
	// ב, כ, or פ, and for a dagesh pair of those letters.
	Sides           []DrillSide
	ExampleText     string
	ExampleTranslit string
	ExampleGloss    string
	LooksLike       string
	TellApart       string
	PairNote        string
	DageshNote      string
	DageshHard      string
	// Pick is a two-letter letter step or pattern pick before the learner chooses.
	// BlankedExample is the confusion word/example with the asked form replaced
	// by ___. Cue is the English gloss when a pattern pair is asked by gloss
	// (INIT-029/SPEC-005). PickLetters are the two buttons in key order.
	// PickSound is the asked letter's English sound when there is no example
	// and no clip.
	Pick           bool
	Cue            string
	BlankedExample string
	PickLetters    []string
	PickSound      string
	// AfterDrill is set after a letter pick until Continue. DrillCorrect /
	// DrillCleared are the outcome of that pick.
	AfterDrill   bool
	DrillCorrect bool
	DrillCleared bool
	// Done-screen tally rows (zero means omit).
	MovedUp      int
	PairsCleared int
	Slow         int
	NewMet       int
	// Eased is how many cards frustration took out of this sitting.
	Eased int
	// Source is course, tutor, or other. The front of a study card names it.
	Source string
	// NextHref and NextLabel are the next thing to do on the done screen. A
	// sitting that ends on its own with only "Back to Today" sends the learner
	// away; the next course lesson keeps them in.
	NextHref  string
	NextLabel string
}

// DrillSide is one letter, or one agreement form, on the back of a drill card.
// For a letter, Name, NameTranslit, and Sound come from the alef-bet table:
// the name with niqqud, its transliteration, and the plain-English sound.
// The keyboard name table is separate and still has no niqqud. Translit and
// Gloss are the lexicon reading and meaning of an agreement form. An example
// word is carried on the card, not on the side.
type DrillSide struct {
	Hebrew       string
	Name         string
	NameTranslit string
	Sound        string
	Translit     string
	Gloss        string
}

// answerSide reports whether this render may show the transliteration and the clip.
// That follows the mode's hold, not a list of card types. A revealed card or a
// teach screen may always show both. Read and listen hold neither the
// transliteration nor the clip, so both stay on the front. Every other current
// mode holds both, so both wait.
func answerSide(c ReviewCard) bool {
	if c.Revealed || c.Teach {
		return true
	}
	hold := ReviewModeFor(c.Kind).Hold
	return !hold.Translit && !hold.Audio
}

// Flag is the attribute value for a bool.
func Flag(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// Num is the decimal form of n for a template.
func Num(n int) string { return strconv.Itoa(n) }

// Num64 is the decimal form of n for a template.
func Num64(n int64) string { return strconv.FormatInt(n, 10) }

// Page is the shell around Today.
func (h Home) Page() Page {
	return Page{UI: h.UI, Title: h.DocTitle("today"), CSRF: h.CSRF, Current: "today", Sections: h.Sections}
}

// Chip is one new-word chip. Gender is "m" or "f" for a noun, otherwise empty.
// Gloss is the English transliteration and meaning, including the parentheses,
// so the Hebrew word is never the only thing on the chip.
type Chip struct {
	Text   string
	Gender string
	Gloss  string
}

// GenderLabel is the noun chip ז׳ or נ׳. Other values have no chip.
func GenderLabel(gender string) string {
	switch gender {
	case AddressMasculine:
		return "ז׳"
	case AddressFeminine:
		return "נ׳"
	default:
		return ""
	}
}

// BtnClass is the one primary on Today. primary is the filled action.
func BtnClass(primary bool) string {
	if primary {
		return "btn btn-primary"
	}
	return "btn btn-tonal"
}

// HXHeaders is the JSON object htmx sends as request headers from <body hx-headers>.
func HXHeaders(token string) string {
	b, err := json.Marshal(map[string]string{"X-CSRF-Token": token})
	if err != nil {
		return "{}"
	}
	return string(b)
}

// IconHref points at one symbol in the vendored sprite. Unknown names fall
// back to help so a typo cannot request streak or xp.
func IconHref(name string) templ.SafeURL {
	return templ.SafeURL(iconRef(name))
}

func iconClass(directional bool) string {
	if directional {
		return "icon icon-directional"
	}
	return "icon"
}

// ThemeBoot is the theme script that used to run inline in the document head.
// The same bytes are now /static/js/theme.js, loaded as a blocking classic
// script before the first stylesheet. The key, the data-theme attribute, and
// the light/dark default (no attribute, so the system decides) are unchanged.
// localStorage is already inside the try.
const ThemeBoot = `(function(){try{var t=localStorage.getItem("hebrew-theme");if(t==="light"||t==="dark")document.documentElement.setAttribute("data-theme",t)}catch(e){}})()`
