package speech

// CourseSentence is one curated, pointed Modern Hebrew sentence tied to a
// numbered common-word lesson. Tokens are the pointed Hebrew words in order
// for the scrambled sentence-build activity (RSCH-011 Layout C).
type CourseSentence struct {
	Lesson   int
	Pointed  string
	Translit string
	English  string
	Tokens   []string
}

// courseSentences holds natural, spoken Modern Hebrew mini-sentences for the
// early common-word lessons. Each sentence uses words from its lesson and
// earlier lessons, showing natural spoken present-tense forms and everyday
// prefixes in context.
var courseSentences = []CourseSentence{
	// Lesson 1: אֲנִי, אַתָּה, הוּא, הִיא, אֲנַחְנוּ
	{
		Lesson:   1,
		Pointed:  "אֲנִי וְאַתָּה",
		Translit: "ani ve'ata",
		English:  "I and you (m.)",
		Tokens:   []string{"אֲנִי", "וְאַתָּה"},
	},
	{
		Lesson:   1,
		Pointed:  "הוּא וְהִיא",
		Translit: "hu vehi",
		English:  "he and she",
		Tokens:   []string{"הוּא", "וְהִיא"},
	},
	{
		Lesson:   1,
		Pointed:  "אֲנַחְנוּ כָּאן",
		Translit: "anakhnu kan",
		English:  "we are here",
		Tokens:   []string{"אֲנַחְנוּ", "כָּאן"},
	},

	// Lesson 2: אַתֶּם, הֵם, אֶת, לֹא, זֶה
	{
		Lesson:   2,
		Pointed:  "זֶה לֹא הוּא",
		Translit: "ze lo hu",
		English:  "that is not him",
		Tokens:   []string{"זֶה", "לֹא", "הוּא"},
	},
	{
		Lesson:   2,
		Pointed:  "לֹא אֲנִי, הֵם",
		Translit: "lo ani, hem",
		English:  "not me, them",
		Tokens:   []string{"לֹא", "אֲנִי,", "הֵם"},
	},
	{
		Lesson:   2,
		Pointed:  "זֶה לֹא אֲנַחְנוּ",
		Translit: "ze lo anakhnu",
		English:  "that is not us",
		Tokens:   []string{"זֶה", "לֹא", "אֲנַחְנוּ"},
	},

	// Lesson 3: שֶׁל, הָיָה, מָה, עַל, כֹּל
	{
		Lesson:   3,
		Pointed:  "מָה זֶה?",
		Translit: "ma ze?",
		English:  "what is this?",
		Tokens:   []string{"מָה", "זֶה?"},
	},
	{
		Lesson:   3,
		Pointed:  "זֶה שֶׁלּוֹ",
		Translit: "ze shelo",
		English:  "this is his",
		Tokens:   []string{"זֶה", "שֶׁלּוֹ"},
	},
	{
		Lesson:   3,
		Pointed:  "עַל מָה זֶה?",
		Translit: "al ma ze?",
		English:  "what is this about?",
		Tokens:   []string{"עַל", "מָה", "זֶה?"},
	},

	// Lesson 4: יָדַע, כֵּן, יֵשׁ, עָשָׂה, אֲבָל
	{
		Lesson:   4,
		Pointed:  "אֲנִי לֹא יוֹדֵעַ",
		Translit: "ani lo yodea",
		English:  "I don't know",
		Tokens:   []string{"אֲנִי", "לֹא", "יוֹדֵעַ"},
	},
	{
		Lesson:   4,
		Pointed:  "אֲנִי יוֹדֵעַ אֶת זֶה",
		Translit: "ani yodea et ze",
		English:  "I know this",
		Tokens:   []string{"אֲנִי", "יוֹדֵעַ", "אֶת", "זֶה"},
	},
	{
		Lesson:   4,
		Pointed:  "מָה אַתָּה עוֹשֶׂה?",
		Translit: "ma ata ose?",
		English:  "what are you (m.) doing?",
		Tokens:   []string{"מָה", "אַתָּה", "עוֹשֶׂה?"},
	},

	// Lesson 5: טוֹב, רָצָה, אִם, עִם, אָמַר
	{
		Lesson:   5,
		Pointed:  "אֲנִי רוֹצֶה אֶת זֶה",
		Translit: "ani rotse et ze",
		English:  "I want this",
		Tokens:   []string{"אֲנִי", "רוֹצֶה", "אֶת", "זֶה"},
	},
	{
		Lesson:   5,
		Pointed:  "כֵּן, זֶה טוֹב",
		Translit: "ken, ze tov",
		English:  "yes, this is good",
		Tokens:   []string{"כֵּן,", "זֶה", "טוֹב"},
	},
	{
		Lesson:   5,
		Pointed:  "מָה הוּא אוֹמֵר?",
		Translit: "ma hu omer?",
		English:  "what is he saying?",
		Tokens:   []string{"מָה", "הוּא", "אוֹמֵר?"},
	},

	// Lesson 6: אָז, בְּסֵדֶר, צָרִיךְ, רַק, חָשַׁב
	{
		Lesson:   6,
		Pointed:  "אָז זֶה בְּסֵדֶר",
		Translit: "az ze beseder",
		English:  "so it is okay",
		Tokens:   []string{"אָז", "זֶה", "בְּסֵדֶר"},
	},
	{
		Lesson:   6,
		Pointed:  "אֲנִי צָרִיךְ אֶת זֶה",
		Translit: "ani tsarikh et ze",
		English:  "I need this",
		Tokens:   []string{"אֲנִי", "צָרִיךְ", "אֶת", "זֶה"},
	},
	{
		Lesson:   6,
		Pointed:  "מָה אַתָּה חוֹשֵׁב?",
		Translit: "ma ata khoshev?",
		English:  "what do you (m.) think?",
		Tokens:   []string{"מָה", "אַתָּה", "חוֹשֵׁב?"},
	},

	// Lesson 7: כָּאן, הָלַךְ, דָּבָר, אִישׁ, אַל
	{
		Lesson:   7,
		Pointed:  "הוּא הוֹלֵךְ כָּאן",
		Translit: "hu holekh kan",
		English:  "he is walking here",
		Tokens:   []string{"הוּא", "הוֹלֵךְ", "כָּאן"},
	},
	{
		Lesson:   7,
		Pointed:  "זֶה דָּבָר טוֹב",
		Translit: "ze davar tov",
		English:  "this is a good thing",
		Tokens:   []string{"זֶה", "דָּבָר", "טוֹב"},
	},

	// Lesson 8: כָּךְ, יוֹתֵר, שָׁם, יָכֹל, רָאָה
	{
		Lesson:   8,
		Pointed:  "אֲנִי רוֹאֶה אֶת זֶה",
		Translit: "ani ro'e et ze",
		English:  "I see this",
		Tokens:   []string{"אֲנִי", "רוֹאֶה", "אֶת", "זֶה"},
	},
	{
		Lesson:   8,
		Pointed:  "זֶה יוֹתֵר טוֹב",
		Translit: "ze yoter tov",
		English:  "this is better",
		Tokens:   []string{"זֶה", "יוֹתֵר", "טוֹב"},
	},
	{
		Lesson:   8,
		Pointed:  "הוּא שָׁם, לֹא כָּאן",
		Translit: "hu sham, lo kan",
		English:  "he is there, not here",
		Tokens:   []string{"הוּא", "שָׁם,", "לֹא", "כָּאן"},
	},

	// Lesson 9: עַכְשָׁיו, אֶחָד, מַשֶּׁהוּ, לָמָּה, בָּא
	{
		Lesson:   9,
		Pointed:  "אֲנִי בָּא עַכְשָׁיו",
		Translit: "ani ba akhshav",
		English:  "I am coming now",
		Tokens:   []string{"אֲנִי", "בָּא", "עַכְשָׁיו"},
	},
	{
		Lesson:   9,
		Pointed:  "לָמָּה אַתָּה כָּאן?",
		Translit: "lama ata kan?",
		English:  "why are you (m.) here?",
		Tokens:   []string{"לָמָּה", "אַתָּה", "כָּאן?"},
	},
	{
		Lesson:   9,
		Pointed:  "יֵשׁ כָּאן מַשֶּׁהוּ",
		Translit: "yesh kan mashehu",
		English:  "there is something here",
		Tokens:   []string{"יֵשׁ", "כָּאן", "מַשֶּׁהוּ"},
	},

	// Lesson 10: זֹאת, אוֹ, זְמַן, נָכוֹן, כְּמוֹ
	{
		Lesson:   10,
		Pointed:  "זֶה נָכוֹן",
		Translit: "ze nakhon",
		English:  "that is right",
		Tokens:   []string{"זֶה", "נָכוֹן"},
	},
	{
		Lesson:   10,
		Pointed:  "יֵשׁ לָנוּ זְמַן",
		Translit: "yesh lanu zman",
		English:  "we have time",
		Tokens:   []string{"יֵשׁ", "לָנוּ", "זְמַן"},
	},
	{
		Lesson:   10,
		Pointed:  "כָּאן אוֹ שָׁם?",
		Translit: "kan o sham?",
		English:  "here or there?",
		Tokens:   []string{"כָּאן", "אוֹ", "שָׁם?"},
	},
}

// LessonSentences returns the curated pointed Modern Hebrew sentences for the
// given 1-based course lesson number, or nil when none are curated yet.
func LessonSentences(lesson int) []CourseSentence {
	var out []CourseSentence
	for _, s := range courseSentences {
		if s.Lesson == lesson {
			cp := s
			cp.Tokens = append([]string(nil), s.Tokens...)
			out = append(out, cp)
		}
	}
	return out
}

// CourseSentenceTexts returns every unique pointed sentence text across all
// curated lessons in lesson order.
func CourseSentenceTexts() []string {
	seen := make(map[string]bool, len(courseSentences))
	out := make([]string, 0, len(courseSentences))
	for _, s := range courseSentences {
		if seen[s.Pointed] {
			continue
		}
		seen[s.Pointed] = true
		out = append(out, s.Pointed)
	}
	return out
}
