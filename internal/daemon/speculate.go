package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// The speculation probe measures, before anything is built, what cleaning up
// during the dictation would gain: Vito could send the transcript to the
// cleanup at every pause while the user speaks, and when the dictation then
// ends without anything new, paste that result at once instead of waiting
// for the cleanup after the stop.
//
// That pays only if the text heard at the last pause is the final transcript,
// and if the pause before the stop was long enough for such a pass. So every
// cleaned dictation appends one line to <UserCacheDir>/vito/speculation.jsonl
// with numbers only — never text: how long before the stop the transcript last
// changed, whether that text equals the final one, the word count and the
// stages' times. Read with scripts/speculation.py.
//
// Temporary: remove once the question is answered.

type specProbe struct {
	TS      int64 `json:"ts"`
	GapMS   int64 `json:"gap_ms"` // stop minus the last change of the live transcript
	Same    bool  `json:"same"`   // that live text equals the final transcript
	Words   int   `json:"words"`
	SttMS   int64 `json:"stt_ms"`
	CleanMS int64 `json:"clean_ms"`
}

const specProbeMax = 2 << 20 // stop writing at 2 MB

func probeSpeculation(s *session, stopAt time.Time, final string, t Timings) {
	at := s.heardAt.Load()
	heard, _ := s.heard.Load().(string)
	if at == 0 || heard == "" {
		return
	}
	p := specProbe{
		TS:      stopAt.UnixMilli(),
		GapMS:   stopAt.UnixMilli() - at,
		Same:    sameWords(heard, final),
		Words:   len(strings.Fields(final)),
		SttMS:   t.SttFinal.Milliseconds(),
		CleanMS: t.Cleanup.Milliseconds(),
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	path := filepath.Join(dir, "vito", "speculation.jsonl")
	if fi, err := os.Stat(path); err == nil && fi.Size() > specProbeMax {
		return
	}
	b, err := json.Marshal(p)
	if err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}

// sameWords compares two transcripts by their letters and digits only, so the
// punctuation and capitals a provider settles last do not count as a change.
func sameWords(a, b string) bool { return wordKey(a) == wordKey(b) }

func wordKey(s string) string {
	var sb strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
