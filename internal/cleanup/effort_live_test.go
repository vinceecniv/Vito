package cleanup

// A live comparison of reasoning efforts (and models) on the user's own
// dictations: the raw transcripts in a copy of their history, cleaned by the
// OpenAI-compatible endpoint in their config, each variant timed. Guarded,
// since it spends the user's tokens:
//
//	VITO_EFFORT_DB=<copy of vito.db> VITO_EFFORT_OUT=<dir> \
//	  go test ./internal/cleanup/ -run LiveEffort -v -timeout 30m
//
// VITO_EFFORT_N picks how many dictations (default 30), VITO_EFFORT_VARIANTS
// which variants ("model@effort,…", default the configured model at medium
// — Groq's own default — and at low). An empty effort means Vito's choice
// (Effort). The texts and outputs go to VITO_EFFORT_OUT only.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"vito/internal/config"

	_ "modernc.org/sqlite"
)

func TestLiveEffort(t *testing.T) {
	dbPath := os.Getenv("VITO_EFFORT_DB")
	if dbPath == "" {
		t.Skip("VITO_EFFORT_DB not set")
	}
	out := os.Getenv("VITO_EFFORT_OUT")
	if out == "" {
		t.Fatal("VITO_EFFORT_OUT not set")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "vito", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var full config.Config
	if err := json.Unmarshal(b, &full); err != nil {
		t.Fatal(err)
	}
	base := full.Cleanup
	base.Provider = "openai"
	n := 30
	if v, err := strconv.Atoi(os.Getenv("VITO_EFFORT_N")); err == nil && v > 0 {
		n = v
	}
	variants := os.Getenv("VITO_EFFORT_VARIANTS")
	if variants == "" {
		variants = base.OpenAIModel + "@medium," + base.OpenAIModel + "@low"
	}

	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// The newest dictations that were cleaned, spread over the lengths:
	// every k-th of the last 10n.
	rows, err := db.Query(`SELECT raw, COALESCE(app,''), COALESCE(app_id,''), words FROM history
		WHERE cleanup_used=1 AND COALESCE(origin,'')='' AND COALESCE(command_text,'')='' AND words>=4
		ORDER BY ts DESC LIMIT ?`, n*10)
	if err != nil {
		t.Fatal(err)
	}
	type item struct {
		raw, app, appID string
		words           int
	}
	var all []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.raw, &it.app, &it.appID, &it.words); err != nil {
			t.Fatal(err)
		}
		all = append(all, it)
	}
	rows.Close()
	if len(all) == 0 {
		t.Skip("no dictations")
	}
	step := len(all) / n
	if step < 1 {
		step = 1
	}
	var items []item
	for i := 0; i < len(all) && len(items) < n; i += step {
		items = append(items, all[i])
	}

	type result struct {
		Variant string `json:"variant"`
		MS      int64  `json:"ms"`
		Out     int64  `json:"out_tokens"`
		Text    string `json:"text"`
		Err     string `json:"err,omitempty"`
	}
	vs := strings.Split(variants, ",")
	res := make([][]result, len(items))
	for i, it := range items {
		for _, v := range vs {
			model, effort, _ := strings.Cut(v, "@")
			cfg := base.ForApp(it.appID, it.app)
			cfg.OpenAIModel, cfg.ReasoningEffort = model, effort
			// Groq's free tier allows 8000 tokens a minute: a 429 waits and
			// tries again, and only the attempt that answered is timed.
			var (
				txt string
				u   Usage
				err error
				t0  time.Time
			)
			for try := 0; try < 8; try++ {
				ctx, cancel := context.WithTimeout(context.Background(), Timeout(cfg.TimeoutMS, it.raw)+10*time.Second)
				t0 = time.Now()
				txt, u, err = NewOpenAICleaner(cfg).Clean(ctx, it.raw, full.STT.Language, full.Dictionary.Corrections, "")
				cancel()
				if err == nil || !strings.Contains(err.Error(), "HTTP 429") {
					break
				}
				time.Sleep(15 * time.Second)
			}
			ms := time.Since(t0).Milliseconds()
			r := result{Variant: v, MS: ms, Out: u.OutputTokens, Text: Plain(txt)}
			if err != nil {
				r.Err = err.Error()
			}
			res[i] = append(res[i], r)
		}
		t.Logf("%d/%d (%d words)", i+1, len(items), it.words)
	}

	// Per variant: time and tokens, and how often the text equals the first
	// variant's (the reference).
	for vi, v := range vs {
		var ms, outT []int64
		same, errs := 0, 0
		for i := range items {
			r := res[i][vi]
			if r.Err != "" {
				errs++
				continue
			}
			ms, outT = append(ms, r.MS), append(outT, r.Out)
			if res[i][0].Err == "" && strings.TrimSpace(r.Text) == strings.TrimSpace(res[i][0].Text) {
				same++
			}
		}
		t.Logf("%-28s ms p50=%d p90=%d  out p50=%d  same-as-ref %d/%d  errors %d",
			v, pct(ms, .5), pct(ms, .9), pct(outT, .5), same, len(items), errs)
	}
	type row struct {
		Raw     string   `json:"raw"`
		Words   int      `json:"words"`
		Results []result `json:"results"`
	}
	var dump []row
	for i, it := range items {
		dump = append(dump, row{it.raw, it.words, res[i]})
	}
	jb, _ := json.MarshalIndent(dump, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "effort-results.json"), jb, 0o600); err != nil {
		t.Fatal(err)
	}
	fmt.Println("written", filepath.Join(out, "effort-results.json"))
}

func pct(xs []int64, p float64) int64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]int64(nil), xs...)
	sort.Slice(s, func(a, b int) bool { return s[a] < s[b] })
	i := int(p * float64(len(s)))
	if i >= len(s) {
		i = len(s) - 1
	}
	return s[i]
}
