package rules

import "testing"

func TestCatalogLoadsAndHasExpectedSections(t *testing.T) {
	cat := Get()
	if cat.LastVerified != "2026-12-01" {
		t.Errorf("expected last_verified 2026-12-01, got %q", cat.LastVerified)
	}
	if len(cat.Schema.DeprecatedTypes) != 12 {
		t.Errorf("expected 12 deprecated/retired schema types, got %d", len(cat.Schema.DeprecatedTypes))
	}
	if len(cat.Schema.SupportedTypes) != 16 {
		t.Errorf("expected 16 supported schema types, got %d", len(cat.Schema.SupportedTypes))
	}
	if len(cat.Crawlers) != 14 {
		t.Errorf("expected 14 crawlers, got %d", len(cat.Crawlers))
	}
}

func TestHardDeprecatedVsRetiredSchemas(t *testing.T) {
	blocked := []string{
		"HowTo", "SpecialAnnouncement", "ClaimReview", "VehicleListing",
		"EstimatedSalary", "LearningVideo", "CourseInfo", "BookActions",
		"PracticeProblem", "Quiz",
	}
	for _, typ := range blocked {
		if !IsBlockedDeprecatedSchema(typ) {
			t.Errorf("expected %s to be blocked in linter", typ)
		}
		rule, ok := LookupDeprecatedSchema(typ)
		if !ok || rule.EffectiveDate == "" || rule.Note == "" {
			t.Errorf("expected full metadata for %s, got %+v (ok=%t)", typ, rule, ok)
		}
	}

	retired := []string{"FAQPage", "Course"}
	for _, typ := range retired {
		if IsBlockedDeprecatedSchema(typ) {
			t.Errorf("retired type %s must NOT block in linter", typ)
		}
		rule, ok := LookupDeprecatedSchema(typ)
		if !ok {
			t.Errorf("retired type %s should exist in LookupDeprecatedSchema", typ)
		}
		if rule.Note == "" {
			t.Errorf("retired type %s should have a note", typ)
		}
	}

	if IsBlockedDeprecatedSchema("Organization") {
		t.Error("Organization should not be deprecated")
	}
}

func TestCrawlersDirectoryAndCategories(t *testing.T) {
	want := map[string]struct {
		vendor   string
		category string
	}{
		"Googlebot":             {"Google", "search"},
		"Google-Extended":       {"Google", "ai_training"},
		"Google-CloudVertexBot": {"Google", "ai_user_fetcher"},
		"OAI-SearchBot":         {"OpenAI", "ai_search"},
		"GPTBot":                {"OpenAI", "ai_training"},
		"ChatGPT-User":          {"OpenAI", "ai_user_fetcher"},
		"Claude-SearchBot":      {"Anthropic", "ai_search"},
		"ClaudeBot":             {"Anthropic", "ai_training"},
		"Claude-User":           {"Anthropic", "ai_user_fetcher"},
		"PerplexityBot":         {"Perplexity", "ai_search"},
		"Perplexity-User":       {"Perplexity", "ai_user_fetcher"},
		"Applebot-Extended":     {"Apple", "ai_training"},
		"CCBot":                 {"Common Crawl", "crawler"},
		"Bytespider":            {"ByteDance", "ai_training"},
	}

	for ua, exp := range want {
		got, ok := LookupCrawler(ua)
		if !ok {
			t.Errorf("crawler %s missing from catalog", ua)
			continue
		}
		if got.Vendor != exp.vendor || got.Category != exp.category {
			t.Errorf("crawler %s = (%q, %q), want (%q, %q)", ua, got.Vendor, got.Category, exp.vendor, exp.category)
		}
		if got.Purpose == "" {
			t.Errorf("crawler %s missing purpose", ua)
		}
	}
}

func TestCWVThresholds(t *testing.T) {
	cat := Get()
	if cat.CWV.LCP.GoodMax != 2500 || cat.CWV.LCP.NeedsImprovementMax != 4000 {
		t.Errorf("unexpected LCP thresholds: %+v", cat.CWV.LCP)
	}
	if cat.CWV.INP.GoodMax != 200 || cat.CWV.INP.NeedsImprovementMax != 500 {
		t.Errorf("unexpected INP thresholds: %+v", cat.CWV.INP)
	}
	if cat.CWV.CLS.GoodMax != 0.1 || cat.CWV.CLS.NeedsImprovementMax != 0.25 {
		t.Errorf("unexpected CLS thresholds: %+v", cat.CWV.CLS)
	}
	if len(cat.CWV.DeprecatedMetrics) == 0 {
		t.Error("expected FID in deprecated_metrics")
	}
}

func TestGetReturnsDefensiveCopy(t *testing.T) {
	c1 := Get()
	c1.Crawlers[0].UserAgent = "MUTATED"
	c1.Schema.SupportedTypes[0].RequiredFields[0] = "MUTATED"

	c2 := Get()
	if c2.Crawlers[0].UserAgent == "MUTATED" {
		t.Error("Get() must return a copy of Crawlers")
	}
	if c2.Schema.SupportedTypes[0].RequiredFields[0] == "MUTATED" {
		t.Error("Get() must return a copy of RequiredFields")
	}
}
