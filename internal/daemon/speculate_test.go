package daemon

import "testing"

func TestSameWords(t *testing.T) {
	if !sameWords("hallo, dit is een Test", "Hallo dit is een test.") {
		t.Error("punctuation and case should not count")
	}
	if sameWords("hallo dit is", "hallo dit is een test") {
		t.Error("more words is a change")
	}
}
