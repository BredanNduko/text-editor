package reloaded

// fixQuotes attaches a pair of standalone quote marks to the words between them:
// ' so easy ' becomes 'so easy'. A mark without a partner is left alone.
func fixQuotes(words []string) []string {
	var fixed []string
	for i := 0; i < len(words); i++ {
		closing := -1
		if words[i] == "'" {
			closing = closingQuote(words, i+1)
		}
		if closing == -1 || closing == i+1 {
			fixed = append(fixed, words[i])
			continue
		}
		inside := append([]string(nil), words[i+1:closing]...)
		inside[0] = "'" + inside[0]
		inside[len(inside)-1] += words[closing]
		fixed = append(fixed, inside...)
		i = closing
	}
	return fixed
}

// closingQuote finds the next word that is a quote mark, perhaps followed by punctuation.
func closingQuote(words []string, from int) int {
	for i := from; i < len(words); i++ {
		if words[i][0] == '\'' && isPunctuation(words[i]) {
			return i
		}
	}
	return -1
}
