package web

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/NetworkBuild3r/hebrew-lessons/internal/db"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/speech"
	"github.com/NetworkBuild3r/hebrew-lessons/internal/web/views"
)

// serveCourseLesson is GET /lessons/{number}: one lesson of five common words.
// The number is over the lessons whose words are in the database, the same list
// the Lessons page shows.
func (s *server) serveCourseLesson(w http.ResponseWriter, r *http.Request, lang, csrf string) {
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil || number < 1 {
		notFound(w, r)
		return
	}
	lesson, ok, err := s.studyableLesson(r, number)
	if err != nil {
		serverError(w)
		return
	}
	if !ok {
		notFound(w, r)
		return
	}
	page, user, err := s.pageFor(r, lang, csrf, "lessons")
	if err != nil {
		serverError(w)
		return
	}
	page.Title = "Lesson " + strconv.Itoa(number) + " · " + views.AppName
	v := views.CourseLessonPage{Page: page, Number: number}
	if count, err := s.studyableLessonCount(r); err == nil && number < count {
		v.NextNumber = number + 1
		v.NextHref = page.Href("/lessons/" + strconv.Itoa(number+1))
	}

	wordTexts := make([]string, 0, len(lesson.Words))
	for _, word := range lesson.Words {
		wordTexts = append(wordTexts, word.Pointed)
	}
	lessonSents := speech.LessonSentences(number)
	for _, sent := range lessonSents {
		wordTexts = append(wordTexts, sent.Pointed)
	}
	s.ensureWordClips(r.Context(), wordTexts)

	audioIDByOrder := map[int]string{}
	var ids []int64
	if user != nil && s.store != nil {
		var err error
		ids, err = s.lessonLexemeIDs(r.Context(), user.ID, lesson.Words)
		if err != nil {
			serverError(w)
			return
		}
		course, err := s.store.CourseLexemes(r.Context())
		if err != nil {
			serverError(w)
			return
		}
		byOrder := map[int]int64{}
		for _, row := range course {
			byOrder[row.Order] = row.LexemeID
		}
		for _, word := range lesson.Words {
			if lexID, ok := byOrder[word.Order]; ok {
				face, found, err := s.store.LexemeByID(r.Context(), lexID)
				if err != nil {
					serverError(w)
					return
				}
				if found && face.AudioID != "" {
					audioIDByOrder[word.Order] = face.AudioID
				}
			}
		}
		have, err := s.store.CourseCardLexemes(r.Context(), user.ID)
		if err != nil {
			serverError(w)
			return
		}
		done := len(ids) > 0
		for _, id := range ids {
			if !have[id] {
				done = false
			}
		}
		v.Done = done
	}

	allHaveClips := len(lesson.Words) > 0
	for _, word := range lesson.Words {
		row := views.CourseWordRow{Pointed: word.Pointed, English: word.Gloss, Translit: word.Translit}
		if e, found, err := speech.Lookup(word.Lemma); err != nil {
			serverError(w)
			return
		} else if found {
			row.Times = e.TimesLabel() + " times in every 1,000 words"
		}
		if clip, err := s.clipURLCached(r.Context(), word.Pointed, audioIDByOrder[word.Order]); err != nil {
			serverError(w)
			return
		} else if clip != "" {
			row.AudioURL = clip
		} else {
			allHaveClips = false
		}
		v.Words = append(v.Words, row)
	}
	if allHaveClips {
		v.Heard = "Every word here has a recording. Tap to listen before you study."
	}
	for i, sent := range lessonSents {
		clip, err := s.clipURLCached(r.Context(), sent.Pointed, "")
		if err != nil {
			serverError(w)
			return
		}
		v.Sentences = append(v.Sentences, views.CourseSentenceRow{
			Pointed:  sent.Pointed,
			Translit: sent.Translit,
			English:  sent.English,
			AudioURL: clip,
			Answer:   strings.Join(sent.Tokens, " "),
			Chips:    scrambleTokens(sent.Tokens, number+i),
		})
	}
	render(w, r, views.CourseLesson(v))
}

// scrambleTokens returns a deterministic permutation of tokens that is never
// identical to the original order when len(tokens) >= 2.
func scrambleTokens(tokens []string, seed int) []string {
	out := append([]string(nil), tokens...)
	n := len(out)
	if n < 2 {
		return out
	}
	shift := (seed % (n - 1)) + 1
	rot := make([]string, n)
	for i := range out {
		rot[i] = out[(i+shift)%n]
	}
	// If all tokens are somehow identical, return as-is; otherwise ensure order differs.
	same := true
	for i := range out {
		if rot[i] != out[i] {
			same = false
			break
		}
	}
	if same && n >= 2 {
		rot[0], rot[n-1] = rot[n-1], rot[0]
	}
	return rot
}

// postCourseLesson is POST /_hx/lessons/{number}/study. The words come from the
// lesson list on the server, never from the form.
func (s *server) postCourseLesson(w http.ResponseWriter, r *http.Request, lang, _ string) {
	back := "/review"
	if lang == "he" {
		back = "/review?lang=he"
	}
	key, user, ok := s.sessionKey(r)
	if !ok || user == nil || s == nil || s.store == nil || s.study == nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil || number < 1 {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	lesson, found, err := s.studyableLesson(r, number)
	if err != nil {
		serverError(w)
		return
	}
	if !found {
		notFound(w, r)
		return
	}
	wordTexts := make([]string, 0, len(lesson.Words))
	for _, word := range lesson.Words {
		wordTexts = append(wordTexts, word.Pointed)
	}
	s.ensureWordClips(r.Context(), wordTexts)

	ids, err := s.lessonLexemeIDs(r.Context(), user.ID, lesson.Words)
	if err != nil {
		serverError(w)
		return
	}
	if len(ids) > 0 {
		built, err := s.study.BuildLesson(r.Context(), user.ID, ids)
		if err != nil {
			serverError(w)
			return
		}
		if err := s.replaceQueueWithLesson(r.Context(), key, user.ID, built, number); err != nil {
			serverError(w)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// lessonLexemeIDs maps a lesson's words to stored lexemes by course order.
func (s *server) lessonLexemeIDs(ctx context.Context, userID int64, words []speech.CourseWord) ([]int64, error) {
	course, err := s.store.CourseLexemes(ctx)
	if err != nil {
		return nil, err
	}
	byOrder := map[int]db.CourseLexeme{}
	for _, row := range course {
		byOrder[row.Order] = row
	}
	out := make([]int64, 0, len(words))
	for _, w := range words {
		if row, ok := byOrder[w.Order]; ok {
			out = append(out, row.LexemeID)
		}
	}
	return out, nil
}

// studyableLesson is the lesson at that number among the lessons whose words are
// all in the database, which is the list the Lessons page shows.
func (s *server) studyableLesson(r *http.Request, number int) (speech.CourseLesson, bool, error) {
	kept, err := s.studyableLessons(r)
	if err != nil {
		return speech.CourseLesson{}, false, err
	}
	if number < 1 || number > len(kept) {
		return speech.CourseLesson{}, false, nil
	}
	return kept[number-1], true, nil
}

// studyableLessonCount is how many lessons the learner can open, so a lesson page
// knows whether there is a next one to link to.
func (s *server) studyableLessonCount(r *http.Request) (int, error) {
	kept, err := s.studyableLessons(r)
	if err != nil {
		return 0, err
	}
	return len(kept), nil
}

// studyableLessons is the course lessons whose words are all stored, which is the
// list the Lessons page shows.
func (s *server) studyableLessons(r *http.Request) ([]speech.CourseLesson, error) {
	lessons, err := speech.CourseLessons()
	if err != nil {
		return nil, err
	}
	course, err := s.store.CourseLexemes(r.Context())
	if err != nil {
		return nil, err
	}
	byOrder := map[int]db.CourseLexeme{}
	for _, row := range course {
		byOrder[row.Order] = row
	}
	kept := make([]speech.CourseLesson, 0, len(lessons))
	for _, lesson := range lessons {
		complete := true
		for _, w := range lesson.Words {
			if _, ok := byOrder[w.Order]; !ok {
				complete = false
				break
			}
		}
		if complete {
			kept = append(kept, lesson)
		}
	}
	return kept, nil
}
