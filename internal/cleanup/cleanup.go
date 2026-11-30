// Package cleanup runs the optional post-processing pass over a raw
// transcript: Claude Haiku fixes punctuation, strips fillers, applies the
// dictionary corrections and interprets spoken editing commands.
package cleanup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"vito/internal/apierr"
	"vito/internal/config"
	"vito/internal/dictionary"
)

// Usage reports the token counts of a cleanup call, for cost estimation.
type Usage struct {
	InputTokens  int64
	OutputTokens int64
}

// Cleaner keeps the daemon decoupled from the provider (see design §11).
type Cleaner interface {
	// instruction is an optional one-off spoken command ("Vito, translate to
	// German") applied to this call only; empty for a normal cleanup.
	Clean(ctx context.Context, text, language string, corrections []config.Correction, instruction string) (string, Usage, error)
}

// NewCleaner builds the cleaner for the configured provider: Anthropic, or any
// OpenAI-compatible chat-completions endpoint (Groq, OpenAI, a local model).
func NewCleaner(cfg config.Cleanup) Cleaner {
	if cfg.Provider == "openai" {
		return NewOpenAICleaner(cfg)
	}
	return NewAnthropicCleaner(cfg)
}

// Timeout is how long one pass over text may take: the configured time for a
// short dictation, plus time for every word beyond the first 100, because the
// model writes the whole text back and that takes longer the longer it is.
// Measured with Groq gpt-oss-120b: about 1.5–2 s at 100 words, 3.5–3.7 s at
// 260–320 words. A flat 5 s let every dictation that long time out now and
// then (no rate limit involved: 2.5k tokens a call, never a 429), and the raw
// transcript was pasted instead.
func Timeout(ms int, text string) time.Duration {
	if ms <= 0 {
		ms = 5000
	}
	if extra := len(strings.Fields(text)) - 100; extra > 0 {
		ms += extra * 20
	}
	return min(time.Duration(ms)*time.Millisecond, 60*time.Second)
}

// Configured reports whether the selected provider has what it needs to run: a
// key for Anthropic, an endpoint for the OpenAI-compatible one (a local model
// may need no key at all).
func Configured(cfg config.Cleanup) bool {
	if cfg.Provider == "openai" {
		return cfg.OpenAIBaseURL != ""
	}
	return cfg.APIKey != ""
}

// ProviderName is the display name used in the "out of credit" UI and logs.
func ProviderName(cfg config.Cleanup) string {
	if cfg.Provider != "openai" {
		return "Anthropic"
	}
	switch b := strings.ToLower(cfg.OpenAIBaseURL); {
	case strings.Contains(b, "groq.com"):
		return "Groq"
	case strings.Contains(b, "openai.com"):
		return "OpenAI"
	case strings.Contains(b, "localhost"), strings.Contains(b, "127.0.0.1"), strings.Contains(b, "0.0.0.0"):
		return "Local model"
	default:
		return "AI cleanup"
	}
}

// buildUserPrompt assembles the user turn shared by both providers: the language,
// the dictionary corrections and the raw transcript.
//
// Only the corrections this transcript could need go along
// (dictionary.Relevant): the whole dictionary on every dictation costs tokens
// and tempts the model to apply a correction that does not belong.
//
// app is the program the text will be typed into, when known: it may decide
// the form (no sign-off in a chat, no closing full stop in a terminal) where
// the rules leave that open, never the content.
func buildUserPrompt(text, language string, corrections []config.Correction, app string) string {
	corrections = dictionary.Relevant(text, corrections)
	var user strings.Builder
	fmt.Fprintf(&user, "Language: %s\n", language)
	if app = strings.TrimSpace(app); app != "" {
		fmt.Fprintf(&user, "App the text is typed into: %s (let it shape only the form where the rules leave that open; never add or drop content)\n", app)
	}
	if len(corrections) > 0 {
		user.WriteString("Corrections (misheard -> intended):\n")
		for _, corr := range corrections {
			fmt.Fprintf(&user, "- %q -> %q\n", corr.Wrong, corr.Right)
		}
	}
	if strings.Contains(text, "⟦") {
		user.WriteString(SnippetNote + "\n")
	}
	user.WriteString("Transcript:\n")
	user.WriteString(text)
	return user.String()
}

// SnippetNote tells the model about the placeholders that stand in for the
// user's text snippets (dictionary.Mark); a lost one makes Vito keep the raw
// transcript.
const SnippetNote = "Placeholders such as ⟦1⟧ stand for fixed text the speaker inserts (a link, an address). Keep every placeholder exactly as written, once, where it belongs in the sentence; never remove, translate, explain or reformat it."

// DefaultRules is Vito's own cleanup prompt: the part a user may replace. It is
// exported so the settings page can show it, and offer it as the starting point
// for a rule set of their own.
const DefaultRules = `You clean up dictated speech transcripts.
- Fix punctuation and capitalization.
- Fix spelling: correct words the speech recognizer clearly garbled — non-words and obvious misspellings — to the word the speaker plainly meant from context (e.g. Dutch "gezakeld" -> "geschakeld", "uitgezakeld" -> "uitgeschakeld"). Only repair evident mis-transcriptions; never change a correctly spelled word, swap in a different word, or rephrase.
- Remove filler words and false starts ("eh", "uhm", "nou ja", stutters, repeated words) without changing meaning or tone.
- Resolve self-corrections: when the speaker takes back something they just said and replaces it ("nee wacht", "nee", "of eigenlijk", "sorry", "ik bedoel", "actually no", "I mean", "make that"), drop the retracted words and the correction phrase, put the replacement in their place, and keep the rest of the sentence exactly as spoken — every other word, the verb included. "Laten we dinsdag om tien uur afspreken, nee wacht, woensdag om elf uur, op kantoor in Utrecht" -> "Laten we woensdag om elf uur afspreken, op kantoor in Utrecht"; "Let's meet at three, actually no, make it four thirty, in the main room" -> "Let's meet at four thirty, in the main room". Only when something is plainly replaced. "Eigenlijk", "actually", "nee" and "toch" are ordinary words otherwise, not fillers: "Eigenlijk vind ik het een goed idee" and "Actually, I think it's fine" stay as they are.
- Apply the corrections list (misheard term -> intended term) strictly wherever a misheard term appears.
- Write spoken e-mail addresses and web addresses as addresses: "mark punt jansen apenstaartje voorbeeld punt nl" -> "mark.jansen@voorbeeld.nl", "info at vito dot talk" -> "info@vito.talk".
- Interpret spoken editing commands: "nieuwe regel" or "new line" becomes a newline; "nieuwe alinea" or "new paragraph" becomes a blank line.
- Lay out structure the speaker clearly dictated. Points counted off ("ten eerste … ten tweede …", "first … second …") become a numbered list, one item per line, directly under the sentence that introduces them, which ends with a colon — no blank line before the first item. A message that opens with a greeting ("Beste Mark", "Hoi Sanne", "Dear Mark") and closes with a sign-off ("Met vriendelijke groet", "Groeten", "Best regards") gets the greeting on its own line followed by a blank line, and the sign-off on its own line with the name on the next. Add no other line breaks, headings or lists.
- Replace spoken emoji requests with the emoji itself: "duim omhoog emoji" / "thumbs up emoji" -> 👍, "hartje" / "heart emoji" -> ❤️, "smiley" -> 🙂, and so on for any emoji named this way, in either language. Only when the speaker is clearly naming an emoji to insert — leave "ik steek mijn duim omhoog" as words.
- Keep the language of the transcript; do not translate.`

// outputContract is appended to every cleanup prompt, Vito's own and a custom
// one alike, and is the one line a user cannot edit away. Without it a model
// happily answers "Here is your cleaned text:" — and that sentence would be
// typed straight at the cursor, silently, with nothing to catch it. Custom rules
// may change what cleanup does; they may not change what it hands back.
const outputContract = "Output ONLY the cleaned text. No commentary, no quotes, no markdown fences."

// Builtin is one of Vito's own rule sets. They are always in the list, never
// editable, and each is tuned for a different job — which also makes them the
// worked examples someone starts their own set from: the difference between
// them is exactly the set of knobs worth turning.
type Builtin struct {
	ID          string
	Name        string // English; the settings page translates it
	Description string // one line, same
	Rules       string
}

// BuiltinPrefix namespaces Vito's own ids so they can never collide with a
// user's, whose ids are generated by the settings page.
const BuiltinPrefix = "vito:"

// Builtins lists them in the order the settings page shows them, the balanced
// default first.
func Builtins() []Builtin {
	return []Builtin{
		{
			ID:          BuiltinPrefix + "default",
			Name:        "Vito default",
			Description: "Balanced tidy-up: punctuation, spelling and fillers fixed, your wording left alone.",
			Rules:       DefaultRules,
		},
		{
			ID:          BuiltinPrefix + "verbatim",
			Name:        "Verbatim",
			Description: "Touches as little as possible — punctuation, and the ums and ehs out; every other spoken word kept.",
			Rules:       verbatimRules,
		},
		{
			ID:          BuiltinPrefix + "business",
			Name:        "Business writing",
			Description: "Rewrites spoken phrasing into clean, professional sentences.",
			Rules:       businessRules,
		},
		{
			ID:          BuiltinPrefix + "notes",
			Name:        "Notes",
			Description: "Turns dictated thinking into bullet points, with to-dos marked.",
			Rules:       notesRules,
		},
		{
			ID:          BuiltinPrefix + "messages",
			Name:        "Messages",
			Description: "Keeps it short and casual, emoji included — for chat and DMs.",
			Rules:       messagesRules,
		},
	}
}

// activeRules resolves the configured selection to the rules to use: one of
// Vito's own sets, one of the user's, or — for an empty or unknown id — the
// default. An id that no longer exists must land on the default rather than on
// no rules at all, which would clean up with nothing but the output contract.
func activeRules(cfg config.Cleanup) string {
	if cfg.ActivePrompt == "" {
		return ""
	}
	if r, ok := builtinRules(cfg.ActivePrompt); ok {
		return r
	}
	for _, p := range cfg.Prompts {
		if p.ID == cfg.ActivePrompt {
			return p.Rules
		}
	}
	return ""
}

// ActiveSet is the rule set a cleanup with cfg uses: its id (empty for Vito's
// default) and its name — English for Vito's own sets, which the page
// translates, the user's own as written. A set that no longer exists is
// Vito's default, as activeRules has it.
func ActiveSet(cfg config.Cleanup) (id, name string) {
	def := Builtins()[0]
	if cfg.ActivePrompt == "" || cfg.ActivePrompt == def.ID {
		return "", def.Name
	}
	for _, b := range Builtins() {
		if b.ID == cfg.ActivePrompt {
			return b.ID, b.Name
		}
	}
	for _, p := range cfg.Prompts {
		if p.ID == cfg.ActivePrompt {
			return p.ID, p.Name
		}
	}
	return "", def.Name
}

// builtinRules resolves one of Vito's own ids to its rules.
func builtinRules(id string) (string, bool) {
	for _, b := range Builtins() {
		if b.ID == id {
			return b.Rules, true
		}
	}
	return "", false
}

// The lines every set below shares — the corrections list, the spoken editing
// commands and the language — are repeated rather than factored out on purpose:
// a rule set is one piece of text a user can read, copy and edit in full, and a
// set with invisible parts spliced in would not be that.

const verbatimRules = `You lightly correct dictated speech transcripts. Change as little as possible.
- Fix punctuation and capitalization. Nothing else about the wording.
- Remove only pure hesitation sounds ("eh", "ehm", "uh", "um", "uhm", "hmm") and the comma that came with them.
- Keep every other word the speaker said, including filler words such as "eigenlijk", "gewoon" or "you know", false starts and repetitions.
- Do not fix spelling, do not swap words, do not shorten, do not rephrase, do not tidy grammar.
- Apply the corrections list (misheard term -> intended term) strictly wherever a misheard term appears.
- Interpret spoken editing commands: "nieuwe regel" or "new line" becomes a newline; "nieuwe alinea" or "new paragraph" becomes a blank line. Nothing more clever than that.
- Keep the language of the transcript; do not translate.`

const businessRules = `You turn dictated speech into clean written prose for professional use.
- Fix punctuation, capitalization and spelling.
- Remove filler words, false starts, repetitions and spoken hedging ("eh", "you know", "sort of", "eigenlijk", "gewoon").
- Rewrite spoken phrasing into written sentences: complete sentences of a readable length, no run-ons, no chatty connectors starting a sentence ("So", "And then", "Dus", "En dan").
- Keep the speaker's meaning, facts, numbers, dates and names exactly as spoken. Never add information, conclusions or pleasantries, and never drop a point.
- Use a neutral professional register — plain and direct, not stiff and not formal for its own sake.
- Apply the corrections list (misheard term -> intended term) strictly wherever a misheard term appears.
- Interpret spoken editing commands: "nieuwe regel" or "new line" becomes a newline; "nieuwe alinea" or "new paragraph" becomes a blank line.
- Keep the language of the transcript; do not translate.`

const notesRules = `You turn dictated thinking into structured notes.
- Write the content as bullet points, one idea per bullet, in the order it was spoken. Start each bullet with "- ".
- Keep bullets short: a line each, no full paragraphs. Split a long spoken sentence into several bullets when it holds several ideas.
- Start a new group after a blank line when the speaker clearly moves to another subject.
- Drop filler words, false starts and thinking out loud. Keep every fact, number, date, name, decision and open question.
- Begin a bullet with "TODO: " when the speaker framed it as a task, an action, or something to look into.
- Never invent, conclude, summarise or reorder beyond what was actually said.
- Apply the corrections list (misheard term -> intended term) strictly wherever a misheard term appears.
- Keep the language of the transcript; do not translate.`

const messagesRules = `You tidy dictated chat messages.
- Fix punctuation, capitalization and spelling, and keep the speaker's own casual wording.
- Remove filler words and false starts. Keep contractions, slang and informal phrasing exactly as spoken.
- Never make it formal, never add a greeting or a sign-off, and never expand a short message into a longer one.
- Leave a short one-line message without a closing full stop when it reads more naturally that way.
- Replace spoken emoji requests with the emoji itself: "duim omhoog emoji" / "thumbs up emoji" -> 👍, "hartje" / "heart emoji" -> ❤️, "smiley" -> 🙂, and so on for any emoji named this way, in either language. Only when the speaker is clearly naming an emoji to insert.
- Apply the corrections list (misheard term -> intended term) strictly wherever a misheard term appears.
- Interpret spoken editing commands: "nieuwe regel" or "new line" becomes a newline; "nieuwe alinea" or "new paragraph" becomes a blank line.
- Keep the language of the transcript; do not translate.`

// Contract returns the line appended to every cleanup prompt, so the settings
// page can show what it cannot edit away.
func Contract() string { return outputContract }

// CommandPrompt is the system prompt for a Vito Assist command, for the
// browser version (packaging/uibundle), which builds its requests itself.
func CommandPrompt(instruction string) string { return systemPromptWith(instruction, "") }

// cleanupPrompt builds the system prompt for a plain dictation: the given rules
// (Vito's own when empty) plus the contract that always closes it.
func cleanupPrompt(rules string) string {
	rules = strings.TrimSpace(rules)
	if rules == "" {
		rules = DefaultRules
	}
	return rules + "\n" + outputContract
}

// systemPromptWith builds the system prompt for one call: the cleanup rules, or
// — when a one-off spoken command came with it (e.g. "translate to German", from
// "Vito, vertaal naar Duits") — an instruction-first prompt instead. The command
// may override those rules, including keeping the language or not rephrasing,
// because the user asked for it explicitly.
//
// Note that the command path replaces the rules rather than extending them, so a
// custom rule set does not apply to a Vito Assist command. That is deliberate —
// carrying out an instruction is not tidying up — but it does surprise people,
// so the settings page says so.
func systemPromptWith(instruction, rules string) string {
	instruction = strings.TrimSpace(instruction)
	if instruction == "" {
		return cleanupPrompt(rules)
	}
	// Command mode: the instruction is the primary task, not cleanup — so it is
	// instruction-first, not the cleanup prompt with a note bolted on. That lets
	// big transforms and outright actions (translate, summarise, answer a
	// question, draft a reply) win over the plain "just tidy, don't change" rules.
	return `You are given a spoken instruction and a dictated transcript. First silently tidy the transcript (punctuation, spelling, remove filler words). Then carry out the instruction on that text and output ONLY the result — no commentary, no quotes, no markdown fences.

The instruction may be a transformation (translate, summarise, turn into bullet points, reformat) or a request to act on the text (answer a question, draft a reply, explain). Do exactly what it asks, in the language it implies. If the instruction is terse (e.g. "vraag" / "question"), treat the transcript as that kind of request and respond accordingly.

Instruction: ` + instruction
}

type AnthropicCleaner struct {
	client anthropic.Client
	model  string
	rules  string // active cleanup rules; empty = Vito's own
	app    string // the program dictated into, for the model; may be empty
}

func NewAnthropicCleaner(cfg config.Cleanup) *AnthropicCleaner {
	return &AnthropicCleaner{
		client: anthropic.NewClient(option.WithAPIKey(cfg.APIKey)),
		model:  cfg.Model,
		rules:  activeRules(cfg),
		app:    cfg.App,
	}
}

func (c *AnthropicCleaner) Clean(ctx context.Context, text, language string, corrections []config.Correction, instruction string) (string, Usage, error) {
	msg, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:       anthropic.Model(c.model),
		MaxTokens:   maxTokensFor(text),
		Temperature: anthropic.Float(0),
		System:      []anthropic.TextBlockParam{{Text: systemPromptWith(instruction, c.rules)}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(buildUserPrompt(text, language, corrections, c.app))),
		},
	})
	if err != nil {
		// An empty Anthropic balance comes back as a 400 whose message says the
		// credit balance is too low; classify it so the UI can say so plainly.
		if ce := apierr.FromMessage("Anthropic", err.Error()); ce != nil {
			return "", Usage{}, ce
		}
		return "", Usage{}, err
	}
	usage := Usage{InputTokens: msg.Usage.InputTokens, OutputTokens: msg.Usage.OutputTokens}
	var out strings.Builder
	for _, block := range msg.Content {
		if b, ok := block.AsAny().(anthropic.TextBlock); ok {
			out.WriteString(b.Text)
		}
	}
	cleaned := stripThinking(out.String())
	if msg.StopReason == anthropic.StopReasonMaxTokens {
		return "", usage, truncatedErr(usage.OutputTokens, maxTokensFor(text))
	}
	if cleaned == "" {
		return "", usage, fmt.Errorf("cleanup returned empty text")
	}
	return cleaned, usage, nil
}

// OpenAICleaner talks to any OpenAI-compatible chat-completions endpoint — Groq,
// OpenAI, or a local model — over plain HTTP, so no per-provider SDK is needed.
// A local endpoint keeps the transcript entirely on the machine.
type OpenAICleaner struct {
	baseURL string
	key     string
	model   string
	name    string // display name for errors/credit (Groq, OpenAI, Local model, …)
	effort  string // reasoning_effort as configured
	auto    string // Vito's choice when none is configured (Effort), for plain cleanups
	rules   string // active cleanup rules; empty = Vito's own
	app     string // the program dictated into, for the model; may be empty
	http    *http.Client
}

func NewOpenAICleaner(cfg config.Cleanup) *OpenAICleaner {
	return &OpenAICleaner{
		baseURL: cfg.OpenAIBaseURL,
		key:     cfg.OpenAIKey,
		model:   cfg.OpenAIModel,
		name:    ProviderName(cfg),
		effort:  strings.TrimSpace(cfg.ReasoningEffort),
		auto:    Effort(cfg),
		rules:   activeRules(cfg),
		app:     cfg.App,
		http:    &http.Client{}, // the caller's context carries the timeout
	}
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIRequest struct {
	Model       string  `json:"model"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int64   `json:"max_tokens"`
	// ReasoningEffort is omitted unless configured: an endpoint that has never
	// heard of it answers 400, and most of them haven't.
	ReasoningEffort string          `json:"reasoning_effort,omitempty"`
	Messages        []openAIMessage `json:"messages"`
}

type openAIResponse struct {
	Choices []struct {
		Message      openAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *OpenAICleaner) Clean(ctx context.Context, text, language string, corrections []config.Correction, instruction string) (string, Usage, error) {
	payload, err := json.Marshal(openAIRequest{
		Model:           c.model,
		Temperature:     0,
		MaxTokens:       maxTokensFor(text),
		ReasoningEffort: c.effortFor(instruction),
		Messages: []openAIMessage{
			{Role: "system", Content: systemPromptWith(instruction, c.rules)},
			{Role: "user", Content: buildUserPrompt(text, language, corrections, c.app)},
		},
	})
	if err != nil {
		return "", Usage{}, err
	}
	url := strings.TrimRight(c.baseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", Usage{}, fmt.Errorf("build cleanup request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.key != "" { // a local model may need no key
		req.Header.Set("Authorization", "Bearer "+c.key)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", Usage{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	if resp.StatusCode != http.StatusOK {
		// A depleted free tier / balance comes back as 402/429; classify it so the
		// UI can say "<provider> is out of credit" the same way Anthropic does.
		if ce := apierr.FromHTTP(c.name, resp.StatusCode, string(body)); ce != nil {
			return "", Usage{}, ce
		}
		// Which values reasoning_effort takes is per endpoint and per model — Groq
		// accepts "none" for Qwen but only low/medium/high for gpt-oss — so a
		// rejection here is a setting to change, not a bug. Say so, and quote the
		// endpoint: it usually lists the values it does accept.
		if c.effort != "" && strings.Contains(strings.ToLower(string(body)), "reasoning_effort") {
			return "", Usage{}, fmt.Errorf("%s rejected thinking=%q for this model: %s", c.name, c.effort, errSnippet(body))
		}
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed {
			return "", Usage{}, fmt.Errorf("%s cleanup: HTTP %d at %s: %s — %s", c.name, resp.StatusCode, url, errSnippet(body), endpointHint(c.baseURL))
		}
		return "", Usage{}, fmt.Errorf("%s cleanup: HTTP %d: %s", c.name, resp.StatusCode, errSnippet(body))
	}

	var out openAIResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", Usage{}, fmt.Errorf("%s cleanup: bad response: %w", c.name, err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", Usage{}, fmt.Errorf("%s cleanup: %s", c.name, out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", Usage{}, fmt.Errorf("%s cleanup returned no choices", c.name)
	}
	usage := Usage{InputTokens: out.Usage.PromptTokens, OutputTokens: out.Usage.CompletionTokens}
	// Order matters: a truncated reply is reported as truncated, not as whatever
	// half-sentence survived the strip. Anything else would paste a fragment.
	cleaned := stripThinking(out.Choices[0].Message.Content)
	if out.Choices[0].FinishReason == "length" {
		return "", usage, truncatedErr(usage.OutputTokens, maxTokensFor(text))
	}
	if cleaned == "" {
		return "", usage, fmt.Errorf("cleanup returned empty text")
	}
	return cleaned, usage, nil
}

// truncatedErr explains a response that hit the ceiling. The token counts are
// the whole diagnosis: a model that spends thousands of them and still produces
// no answer was thinking, not writing. Raising the budget does not fix that —
// how long a model thinks has no relation to how long your dictation was, and
// measured on one short Dutch dictation Qwen3.6 has spent anywhere from 40 to
// over 2000 tokens on it. Turning the thinking off is the fix, which is what the
// setting named here does. Kept in the history entry, so it is still readable
// long after the toast is gone.
func truncatedErr(used, budget int64) error {
	return fmt.Errorf("cleanup output truncated: the model used all %d of its %d output tokens without finishing. "+
		"This is a reasoning model spending its budget thinking before it answers. "+
		"Set \"thinking\" to none/low under Settings → AI cleanup, or pick a model that doesn't think", used, budget)
}

// endpointHint explains a 404 on chat/completions: the endpoint URL points at
// a server that does not speak the OpenAI chat API on that path. LM Studio's
// native API (/api/v1) is the common way to end up there (#50) — its models
// list works, so the connection test used to pass — so name its right URL.
func endpointHint(base string) string {
	if u, err := neturl.Parse(strings.TrimSpace(base)); err == nil && strings.HasPrefix(u.Path, "/api/v") {
		u.Path = "/v1"
		return "this looks like LM Studio's native API; use its OpenAI-compatible endpoint " + u.String() + " instead"
	}
	return "check that the endpoint URL is the OpenAI-compatible one (it usually ends in /v1)"
}

// errSnippet trims a response body to a short, single-line hint for an error.
func errSnippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// maxTokensFor bounds the response. The cleaned text is at most about as long as
// the input, but the budget has to cover far more than that: a reasoning model
// spends the same allowance thinking before it answers a word, and that thinking
// does not scale with the input at all. Measured on Groq for one 40-word Dutch
// dictation — gpt-oss-120b 173 tokens, gpt-oss-20b 374, qwen3.6-27b 1574 — so a
// budget sized on the input alone truncates the answer of every model but the
// smallest reasoner, and reports it as a Vito failure.
func maxTokensFor(text string) int64 {
	n := int64(len(text)/2 + reasoningHeadroom)
	if n > 4096 {
		n = 4096
	}
	return n
}

// reasoningHeadroom is the slack that isn't the answer: a thinking model's
// internal monologue, which is billed and counted like any other output token.
const reasoningHeadroom = 2048

// thinkBlock matches the <think>…</think> monologue that some reasoning models
// (Qwen among them) put inline in the message content rather than in a separate
// field. Left in, it *is* the "cleaned" text and lands on the clipboard. An
// unclosed block is a truncated one — the answer never arrived — so only a
// properly closed block is stripped, and what remains decides the outcome.
var thinkBlock = regexp.MustCompile(`(?s)<(think|thinking)>.*?</(think|thinking)>`)

// stripThinking removes those blocks and trims what is left.
func stripThinking(s string) string {
	return strings.TrimSpace(thinkBlock.ReplaceAllString(s, ""))
}

// effortFor is the reasoning_effort for one call: the configured one, else
// Vito's automatic choice — but only for a plain cleanup. A spoken command
// ("Vito, vat samen") asks more of the model than tidying does, so it keeps
// the provider's own default.
func (c *OpenAICleaner) effortFor(instruction string) string {
	if c.effort != "" || instruction != "" {
		return c.effort
	}
	return c.auto
}

// Effort is the reasoning_effort sent for a cleanup: the configured one, and
// for gpt-oss on Groq "low" when none is set. Measured on 40 real dictations: Groq's own
// default (medium) took 1.69 s at the median, low 0.89 s, with the same
// cleanup apart from a comma here and there — and low runs out of its token
// budget less often. Choose "medium" for Groq's default.
func Effort(cfg config.Cleanup) string {
	if e := strings.TrimSpace(cfg.ReasoningEffort); e != "" {
		return e
	}
	if strings.Contains(strings.ToLower(cfg.OpenAIBaseURL), "groq.com") &&
		strings.Contains(strings.ToLower(cfg.OpenAIModel), "gpt-oss") {
		return "low"
	}
	return ""
}
