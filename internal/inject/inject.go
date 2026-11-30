// Package inject delivers the final text at the cursor.
package inject

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"vito/internal/config"
)

type Mode string

const (
	ModePaste         Mode = "paste"
	ModeType          Mode = "type"
	ModeClipboardOnly Mode = "clipboard_only"
)

// SelectMode maps the configured injection mode, falling back to the
// always-safe clipboard_only for anything unrecognised.
func SelectMode(cfg config.Injection) Mode {
	switch Mode(cfg.Mode) {
	case ModePaste, ModeType, ModeClipboardOnly:
		return Mode(cfg.Mode)
	default:
		return ModeClipboardOnly
	}
}

// Inject puts text at the cursor per the configured mode. It returns the mode
// actually used so callers can word the notification.
func Inject(cfg config.Injection, text string) (Mode, error) {
	restores.Wait() // the previous paste's clipboard is back before this one is used
	if text == "" {
		return "", fmt.Errorf("nothing to inject")
	}
	// A trailing space keeps back-to-back dictations separated. Added only to the
	// delivered text, not to what's stored/previewed.
	if cfg.AppendSpace {
		text += " "
	}
	mode := SelectMode(cfg)
	// A platform may have no way to press a key at all — a sandbox without an
	// injection route. Deliver to the clipboard instead of failing; the caller
	// reports the mode actually used, so the user is told where the text went.
	mode = adjustMode(cfg, mode)
	// The route can also turn out to be unavailable only once it is tried — a
	// portal that is advertised but has no backend behind it. injectPlatform
	// reports what it ended up doing, which may be "copied" where "pasted" was
	// asked for, so that is the mode the caller hears about.
	used, err := injectPlatform(cfg, mode, text)
	mode = used
	if err != nil {
		return mode, err
	}
	// Optionally submit the text with a trailing Enter (handy for chat/REPL
	// inputs like a Claude Code session). Best-effort: the text is already
	// delivered, so a failed Enter must not trigger a re-inject. Skipped for
	// clipboard-only, where nothing is typed into a field.
	if cfg.AppendEnter && mode != ModeClipboardOnly {
		_ = pressEnter()
	}
	return mode, nil
}

// restores counts clipboard restores still waiting to run (restoreLater).
var restores sync.WaitGroup

// restoreLater puts the user's own clipboard back once the app has had time
// to read the pasted text — in the background, so the dictation is done the
// moment the paste is sent instead of a RestoreDelay later. The next Inject
// and ReadClipboard wait for it. If the clipboard no longer holds the pasted
// text (the user copied something meanwhile), it is left alone.
func restoreLater(delayMS int, pasted, prev string, read func() (string, bool), write func(string) error) {
	restores.Add(1)
	go func() {
		defer restores.Done()
		time.Sleep(time.Duration(delayMS) * time.Millisecond)
		if cur, ok := read(); ok && strings.TrimSpace(cur) != strings.TrimSpace(pasted) {
			return
		}
		_ = write(prev) // best effort
	}()
}
