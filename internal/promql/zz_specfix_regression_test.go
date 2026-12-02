package promql

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"metriselect/internal/policy"
)

func specFixPolicy(selectorLimit, regexLimit int) *policy.Policy {
	return &policy.Policy{
		Version:           "v1",
		MetricAllowlist:   map[string]bool{"http_requests_total": true},
		LabelAllowlist:    map[string]bool{"job": true, "zone": true},
		RegexAllowlist:    map[string]bool{"job": true},
		MatcherLimit:      8,
		RegexByteLimit:    regexLimit,
		SelectorByteLimit: selectorLimit,
	}
}

func TestSpecFix_EscapeLabelValueOrder(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "plain", "plain"},
		{"backslash doubled first", `a\b`, `a\\b`},
		{"quote escaped", `a"b`, `a\"b`},
		{"bare quote", `"`, `\"`},
		{"newline", "a\nb", `a\nb`},
		{"carriage return", "a\rb", `a\rb`},
		{"tab", "a\tb", `a\tb`},
		{"backslash before quote", `a\"`, `a\\\"`},
		{"trailing backslash", `trailing\`, `trailing\\`},
		{"all special chars", "\\\n\r\t\"", `\\\n\r\t\"`},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := escapeLabelValue(tc.in); got != tc.want {
				t.Fatalf("escapeLabelValue(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSpecFix_EscapeLabelValueRoundTrips(t *testing.T) {
	values := []string{
		`a\b`,
		"line1\nline2",
		"tab\there",
		"cr\rhere",
		`say "hi"`,
		`a\"b`,
		`trailing\`,
		`\\"`,
		"mix\twith\nnewlines\rand\"quotes\\",
		"unicode-é-☃",
	}
	for _, raw := range values {
		escaped := escapeLabelValue(raw)
		decoded, err := strconv.Unquote(`"` + escaped + `"`)
		if err != nil {
			t.Fatalf("unescaping %q (from %q) failed: %v", escaped, raw, err)
		}
		if decoded != raw {
			t.Fatalf("round trip changed value: raw=%q decoded=%q escaped=%q", raw, decoded, escaped)
		}
	}
}

func TestSpecFix_MetricNameGrammar(t *testing.T) {
	valid := []string{"a", "lives", "_job", ":job", "http_requests_total", "a:b_c1"}
	for _, name := range valid {
		if err := validateMetricName(name); err != nil {
			t.Errorf("validateMetricName(%q) unexpected error: %v", name, err)
		}
	}
	invalid := []string{"", "9lives", "1abc", "secret metric{", "bad-metric", "a b", `a\b`, `a"b`, "a{b}", "a.b"}
	for _, name := range invalid {
		if err := validateMetricName(name); err == nil {
			t.Errorf("validateMetricName(%q) expected rejection", name)
		}
	}
}

func TestSpecFix_BuildRejectsInvalidMetricName(t *testing.T) {
	b := NewBuilder(testPolicy())
	for _, metric := range []string{"9lives", "secret metric{", "bad metric", `a\b`, ""} {
		plan, err := b.Build(Request{Metric: metric})
		if err == nil {
			t.Errorf("metric %q was accepted with query %q", metric, plan.Query)
			continue
		}
		if plan.Query != "" || plan.Metric != "" {
			t.Errorf("metric %q returned usable plan %+v alongside error", metric, plan)
		}
	}
}

func TestSpecFix_MetricAllowlistSeparateFromLabelAllowlist(t *testing.T) {
	b := NewBuilder(testPolicy())
	for _, metric := range []string{"job", "zone", "secret_metric"} {
		plan, err := b.Build(Request{Metric: metric})
		if err == nil {
			t.Errorf("metric %q must be rejected by the metric allowlist, got query %q", metric, plan.Query)
			continue
		}
		if plan.Query != "" {
			t.Errorf("metric %q returned plan %q with error %v", metric, plan.Query, err)
		}
	}
}

func TestSpecFix_ReservedLabelKeys(t *testing.T) {
	p := specFixPolicy(512, 128)
	p.LabelAllowlist["__name__"] = true
	p.LabelAllowlist["__secret"] = true
	b := NewBuilder(p)
	for _, key := range []string{"__name__", "__secret", "__"} {
		_, err := b.Build(Request{
			Metric:   "http_requests_total",
			Matchers: []Matcher{{Key: key, Op: "=", Value: "job"}},
		})
		if err == nil {
			t.Errorf("reserved key %q must be rejected regardless of allow list", key)
		}
	}
}

func TestSpecFix_OperatorGating(t *testing.T) {
	b := NewBuilder(testPolicy())
	if _, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "zone", Op: "=~", Value: "us.*"}},
	}); err == nil {
		t.Fatal("zone is not regex-capable; =~ must be rejected")
	}
	if _, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "~~", Value: "x"}},
	}); err == nil {
		t.Fatal("unknown operator ~~ must be rejected")
	}
	plan, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=~", Value: "api"}},
	})
	if err != nil {
		t.Fatalf("regex on regex-capable job failed: %v", err)
	}
	if !strings.Contains(plan.Query, `job=~"^(?:api)$"`) {
		t.Fatalf("regex matcher not anchored as expected: %q", plan.Query)
	}
}

func TestSpecFix_RegexValidationAndLength(t *testing.T) {
	b := NewBuilder(testPolicy())
	if _, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=~", Value: "["}},
	}); err == nil {
		t.Fatal("invalid regex [ must be rejected")
	}
	tooLong := strings.Repeat("a", 129)
	if _, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=~", Value: tooLong}},
	}); err == nil {
		t.Fatal("129-byte pattern must exceed RegexByteLimit 128")
	}
	exact := strings.Repeat("a", 128)
	if _, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "!~", Value: exact}},
	}); err != nil {
		t.Fatalf("128-byte pattern at the limit should pass: %v", err)
	}
}

func TestSpecFix_RenderedRegexFullyAnchored(t *testing.T) {
	rendered := renderMatcher(Matcher{Key: "job", Op: "=~", Value: "api"})
	if rendered != `job=~"^(?:api)$"` {
		t.Fatalf("renderMatcher = %q", rendered)
	}
	inner := rendered[strings.IndexByte(rendered, '"')+1 : strings.LastIndexByte(rendered, '"')]
	pattern, err := strconv.Unquote(`"` + inner + `"`)
	if err != nil {
		t.Fatalf("unquote rendered regex: %v", err)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("rendered regex does not compile: %v", err)
	}
	if !re.MatchString("api") {
		t.Error("anchored pattern should match api")
	}
	for _, unwanted := range []string{"xxapixxx", "api2", "2api", "ap"} {
		if re.MatchString(unwanted) {
			t.Errorf("anchored pattern matched substring/adjacent value %q", unwanted)
		}
	}

	escaped := renderMatcher(Matcher{Key: "job", Op: "=~", Value: `a\.b`})
	const wantEscaped = `job=~"^(?:a\\.b)$"`
	if escaped != wantEscaped {
		t.Fatalf("escaped regex render = %q, want %q", escaped, wantEscaped)
	}
	inner = escaped[strings.IndexByte(escaped, '"')+1 : strings.LastIndexByte(escaped, '"')]
	pattern, err = strconv.Unquote(`"` + inner + `"`)
	if err != nil {
		t.Fatalf("unquote escaped regex: %v", err)
	}
	literal, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("escaped regex does not compile: %v", err)
	}
	if !literal.MatchString("a.b") || literal.MatchString("axb") {
		t.Errorf("escaped backslash pattern misbehaves: %q", pattern)
	}
}

func TestSpecFix_BudgetMeasuresRenderedQuery(t *testing.T) {
	b := NewBuilder(specFixPolicy(256, 64))

	quotes := strings.Repeat(`"`, 130)
	plan, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=", Value: quotes}},
	})
	if err == nil {
		t.Fatalf("287-byte rendered selector must exceed 256 budget, got plan %+v", plan)
	}
	if !strings.Contains(err.Error(), "287") {
		t.Errorf("budget error should report rendered size 287, got %v", err)
	}
	if plan.Query != "" || plan.Truncated {
		t.Errorf("over-budget request returned usable/truncated plan %+v", plan)
	}

	longPlain := strings.Repeat("x", 250)
	if plan, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=", Value: longPlain}},
	}); err == nil {
		t.Fatalf("277-byte rendered selector must be rejected, got %+v", plan)
	}

	ok, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=", Value: "api"}},
	})
	if err != nil {
		t.Fatalf("small selector should fit budget: %v", err)
	}
	if ok.Truncated {
		t.Fatal("successful plan must not be marked Truncated")
	}
}

func TestSpecFix_MatcherCountLimit(t *testing.T) {
	b := NewBuilder(specFixPolicy(512, 64))
	matchers := make([]Matcher, 0, 9)
	for i := 0; i < 9; i++ {
		matchers = append(matchers, Matcher{Key: "job", Op: "=", Value: "v"})
	}
	if _, err := b.Build(Request{Metric: "http_requests_total", Matchers: matchers}); err == nil {
		t.Fatal("9 matchers exceed MatcherLimit 8 and must be rejected")
	}
}
