package reloaded

import "testing"

func TestFormat(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"hexadecimal", "1E (hex) files were added", "30 files were added"},
		{"binary", "It has been 10 (bin) years", "It has been 2 years"},
		{"not a number", "zebra (hex) stays", "zebra stays"},
		{"upper case", "Ready, set, go (up) !", "Ready, set, GO!"},
		{"lower case", "I should stop SHOUTING (low)", "I should stop shouting"},
		{"capital", "Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge"},
		{"several words", "This is so exciting (up, 2)", "This is SO EXCITING"},
		{"more words than there are", "just two (cap, 9)", "Just Two"},
		{"no space before a command", "loud(up) and Quiet(low)", "LOUD and quiet"},
		{"commands follow each other", "one TWO three (up) (cap)", "one TWO Three"},
		{"commands run in order", "one two (up, 2) (low)", "ONE two"},
		{"command with nothing before it", "(up) hello", "hello"},
		{"commas", "I was sitting over there ,and then BAMM !!", "I was sitting over there, and then BAMM!!"},
		{"dots", "I was thinking ... You were right", "I was thinking... You were right"},
		{"quotes", "I am the best : ' awesome '", "I am the best: 'awesome'"},
		{"long quotes", "As Elton John said: ' I am the most well-known man '", "As Elton John said: 'I am the most well-known man'"},
		{"punctuation after a quote", "he said ' yes ' , twice", "he said 'yes', twice"},
		{"a lonely quote", "rock ' roll", "rock ' roll"},
		{"article", "There it was. A amazing rock!", "There it was. An amazing rock!"},
		{"article before h", "a honest man and a cat", "an honest man and a cat"},
		{"article after a command", "a APPLE (low)", "an apple"},
		{"lines", "first line (up)\n\nsecond ,line", "first LINE\n\nsecond, line"},
		{"other alphabets", "élan (cap) ñandú (up)", "Élan ÑANDÚ"},
		{"empty", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Format(test.in); got != test.want {
				t.Errorf("Format(%q)\n got %q\nwant %q", test.in, got, test.want)
			}
		})
	}
}
