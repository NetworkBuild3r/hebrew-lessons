package speech

import (
	"strings"
	"testing"
)

func TestLessonSentencesAreValidAndComplete(t *testing.T) {
	seen := map[string]int{}
	for lesson := 1; lesson <= 10; lesson++ {
		list := LessonSentences(lesson)
		if len(list) < 2 {
			t.Fatalf("lesson %d has %d sentences, want at least 2", lesson, len(list))
		}
		for _, s := range list {
			if strings.TrimSpace(s.Pointed) == "" {
				t.Fatalf("lesson %d sentence has empty Pointed", lesson)
			}
			if strings.TrimSpace(s.Translit) == "" {
				t.Fatalf("lesson %d sentence %q has empty Translit", lesson, s.Pointed)
			}
			if strings.TrimSpace(s.English) == "" {
				t.Fatalf("lesson %d sentence %q has empty English", lesson, s.Pointed)
			}
			if len(s.Tokens) < 2 {
				t.Fatalf("lesson %d sentence %q has %d tokens, want at least 2", lesson, s.Pointed, len(s.Tokens))
			}
			if prev, dup := seen[s.Pointed]; dup {
				t.Fatalf("duplicate sentence %q in lessons %d and %d", s.Pointed, prev, lesson)
			}
			seen[s.Pointed] = lesson
		}
	}
	if got := len(CourseSentenceTexts()); got != len(seen) {
		t.Fatalf("CourseSentenceTexts() = %d, want %d", got, len(seen))
	}
}
