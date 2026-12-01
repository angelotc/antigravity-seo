// Package rules embeds the canonical ecosystem rules catalog (schema
// deprecations & supported rich results, search/AI crawler directory, and
// Core Web Vitals thresholds) so audits, linters, robots.txt evaluation,
// and the `seo-engine rules` CLI stay in lockstep from one source of truth.
package rules

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed catalog.json
var catalogJSON []byte

// Catalog is the root ecosystem rules document.
type Catalog struct {
	LastVerified string        `json:"last_verified"`
	Schema       SchemaRules   `json:"schema"`
	Crawlers     []CrawlerRule `json:"crawlers"`
	CWV          CWVRules      `json:"cwv"`
}

// SchemaRules groups deprecated/retired and supported structured data types.
type SchemaRules struct {
	DeprecatedTypes []DeprecatedSchemaRule `json:"deprecated_types"`
	SupportedTypes  []SupportedSchemaRule  `json:"supported_types"`
}

// DeprecatedSchemaRule describes a Schema.org type whose Google rich result
// was removed or retired.
type DeprecatedSchemaRule struct {
	Type          string `json:"type"`
	EffectiveDate string `json:"effective_date"`
	BlockInLinter bool   `json:"block_in_linter"`
	Note          string `json:"note"`
}

// SupportedSchemaRule lists a Google Rich Results type and its recommended/required fields.
type SupportedSchemaRule struct {
	Type           string   `json:"type"`
	RequiredFields []string `json:"required_fields"`
}

// CrawlerRule describes a search engine, AI search, AI training, or user-triggered fetcher bot.
type CrawlerRule struct {
	UserAgent string `json:"user_agent"`
	Vendor    string `json:"vendor"`
	Category  string `json:"category"` // search, ai_search, ai_training, ai_user_fetcher, crawler
	Purpose   string `json:"purpose"`
}

// CWVThreshold holds good and needs-improvement upper bounds for a Core Web Vital.
type CWVThreshold struct {
	Metric              string  `json:"metric"`
	Unit                string  `json:"unit"`
	GoodMax             float64 `json:"good_max"`
	NeedsImprovementMax float64 `json:"needs_improvement_max"`
}

// CWVRules holds current Core Web Vitals thresholds and deprecated metrics.
type CWVRules struct {
	LCP               CWVThreshold `json:"lcp"`
	INP               CWVThreshold `json:"inp"`
	CLS               CWVThreshold `json:"cls"`
	DeprecatedMetrics []string     `json:"deprecated_metrics"`
}

var (
	loadedCatalog    Catalog
	deprecatedByType map[string]DeprecatedSchemaRule
	supportedByType  map[string][]string
	crawlerByUA      map[string]CrawlerRule
)

func init() {
	if err := json.Unmarshal(catalogJSON, &loadedCatalog); err != nil {
		panic(fmt.Sprintf("internal/rules: invalid embedded catalog.json: %v", err))
	}
	deprecatedByType = make(map[string]DeprecatedSchemaRule, len(loadedCatalog.Schema.DeprecatedTypes))
	for _, d := range loadedCatalog.Schema.DeprecatedTypes {
		deprecatedByType[d.Type] = d
	}
	supportedByType = make(map[string][]string, len(loadedCatalog.Schema.SupportedTypes))
	for _, s := range loadedCatalog.Schema.SupportedTypes {
		supportedByType[s.Type] = s.RequiredFields
	}
	crawlerByUA = make(map[string]CrawlerRule, len(loadedCatalog.Crawlers))
	for _, c := range loadedCatalog.Crawlers {
		crawlerByUA[strings.ToLower(c.UserAgent)] = c
	}
}

// Get returns a defensive copy of the embedded ecosystem rules catalog.
func Get() Catalog {
	out := Catalog{
		LastVerified: loadedCatalog.LastVerified,
		Schema: SchemaRules{
			DeprecatedTypes: append([]DeprecatedSchemaRule(nil), loadedCatalog.Schema.DeprecatedTypes...),
			SupportedTypes:  make([]SupportedSchemaRule, len(loadedCatalog.Schema.SupportedTypes)),
		},
		Crawlers: append([]CrawlerRule(nil), loadedCatalog.Crawlers...),
		CWV: CWVRules{
			LCP:               loadedCatalog.CWV.LCP,
			INP:               loadedCatalog.CWV.INP,
			CLS:               loadedCatalog.CWV.CLS,
			DeprecatedMetrics: append([]string(nil), loadedCatalog.CWV.DeprecatedMetrics...),
		},
	}
	for i, s := range loadedCatalog.Schema.SupportedTypes {
		out.Schema.SupportedTypes[i] = SupportedSchemaRule{
			Type:           s.Type,
			RequiredFields: append([]string(nil), s.RequiredFields...),
		}
	}
	return out
}

// LookupDeprecatedSchema looks up a Schema.org type in the deprecated/retired catalog.
func LookupDeprecatedSchema(schemaType string) (DeprecatedSchemaRule, bool) {
	rule, ok := deprecatedByType[schemaType]
	return rule, ok
}

// IsBlockedDeprecatedSchema reports whether schemaType is hard-deprecated and
// must be blocked by the JSON-LD schema linter.
func IsBlockedDeprecatedSchema(schemaType string) bool {
	rule, ok := deprecatedByType[schemaType]
	return ok && rule.BlockInLinter
}

// SupportedSchemaFields returns a copy of the required/recommended fields for
// a supported Google Rich Results schema type.
func SupportedSchemaFields(schemaType string) ([]string, bool) {
	fields, ok := supportedByType[schemaType]
	if !ok {
		return nil, false
	}
	return append([]string(nil), fields...), true
}

// Crawlers returns a copy of the canonical crawler directory.
func Crawlers() []CrawlerRule {
	return append([]CrawlerRule(nil), loadedCatalog.Crawlers...)
}

// LookupCrawler finds a crawler entry by user-agent (case-insensitive).
func LookupCrawler(userAgent string) (CrawlerRule, bool) {
	rule, ok := crawlerByUA[strings.ToLower(strings.TrimSpace(userAgent))]
	return rule, ok
}
