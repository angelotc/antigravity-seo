package audit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/net/html"

	"antigravity-seo/internal/rules"
)

// SchemaBlock represents a single JSON-LD block extracted from a page
type SchemaBlock struct {
	RawJSON    string                 `json:"raw_json"`
	IsValid    bool                   `json:"is_valid"`
	ParseErr   string                 `json:"parse_error,omitempty"`
	Context    string                 `json:"context,omitempty"`
	Types      []string               `json:"types"`
	ParsedData map[string]interface{} `json:"parsed_data,omitempty"`
	Warnings   []string               `json:"warnings,omitempty"`
	Errors     []string               `json:"errors,omitempty"`
}

// SchemaAuditReport provides a complete evaluation of structured data
type SchemaAuditReport struct {
	URL         string        `json:"url"`
	BlocksCount int           `json:"blocks_count"`
	TypesFound  []string      `json:"types_found"`
	Blocks      []SchemaBlock `json:"blocks"`
	Score       int           `json:"score"` // 0 - 100
	Summary     string        `json:"summary"`
}

// ExtractJSONLDBlocks extracts all application/ld+json scripts from HTML
func ExtractJSONLDBlocks(rawHTML []byte) ([]string, error) {
	doc, err := html.Parse(bytes.NewReader(rawHTML))
	if err != nil {
		return nil, fmt.Errorf("failed parsing HTML for JSON-LD: %w", err)
	}

	var blocks []string
	var crawler func(*html.Node)

	crawler = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "script" {
			for _, attr := range n.Attr {
				if strings.ToLower(attr.Key) == "type" && strings.ToLower(strings.TrimSpace(attr.Val)) == "application/ld+json" {
					var sb strings.Builder
					for c := n.FirstChild; c != nil; c = c.NextSibling {
						if c.Type == html.TextNode || c.Type == html.RawNode {
							sb.WriteString(c.Data)
						}
					}
					content := strings.TrimSpace(sb.String())
					if content != "" {
						blocks = append(blocks, content)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			crawler(c)
		}
	}

	crawler(doc)
	return blocks, nil
}

// InspectSchema parses and audits JSON-LD blocks against Google Rich Results standards
func InspectSchema(url string, rawHTML []byte) *SchemaAuditReport {
	rawBlocks, _ := ExtractJSONLDBlocks(rawHTML)

	report := &SchemaAuditReport{
		URL:         url,
		BlocksCount: len(rawBlocks),
		TypesFound:  make([]string, 0),
		Blocks:      make([]SchemaBlock, 0),
		Score:       100,
	}

	if len(rawBlocks) == 0 {
		report.Score = 0
		report.Summary = "No structured data (JSON-LD) detected on the page."
		return report
	}

	for _, raw := range rawBlocks {
		block := SchemaBlock{
			RawJSON:  raw,
			Types:    make([]string, 0),
			Warnings: make([]string, 0),
			Errors:   make([]string, 0),
		}

		// Try parsing as object
		var obj map[string]interface{}
		err := json.Unmarshal([]byte(raw), &obj)

		if err != nil {
			// Try parsing as array
			var arr []map[string]interface{}
			if arrErr := json.Unmarshal([]byte(raw), &arr); arrErr != nil {
				block.IsValid = false
				block.ParseErr = fmt.Sprintf("Invalid JSON syntax: %v", err)
				block.Errors = append(block.Errors, block.ParseErr)
				report.Score -= 30
				report.Blocks = append(report.Blocks, block)
				continue
			}
			block.IsValid = true
			for _, item := range arr {
				extractTypesAndValidate(item, &block, report)
			}
		} else {
			block.IsValid = true
			block.ParsedData = obj
			if ctx, ok := obj["@context"].(string); ok {
				block.Context = ctx
			}

			// Check for @graph
			if graph, ok := obj["@graph"].([]interface{}); ok {
				for _, item := range graph {
					if itemMap, ok := item.(map[string]interface{}); ok {
						extractTypesAndValidate(itemMap, &block, report)
					}
				}
			} else {
				extractTypesAndValidate(obj, &block, report)
			}
		}

		report.Blocks = append(report.Blocks, block)
	}

	if report.Score < 0 {
		report.Score = 0
	}

	report.Summary = fmt.Sprintf("Found %d JSON-LD block(s) with types: %s. Score: %d/100",
		report.BlocksCount, strings.Join(report.TypesFound, ", "), report.Score)

	return report
}

func extractTypesAndValidate(item map[string]interface{}, block *SchemaBlock, report *SchemaAuditReport) {
	typeVal, hasType := item["@type"]
	if !hasType {
		block.Warnings = append(block.Warnings, "Object missing '@type' property")
		return
	}

	var types []string
	switch v := typeVal.(type) {
	case string:
		types = append(types, v)
	case []interface{}:
		for _, t := range v {
			if ts, ok := t.(string); ok {
				types = append(types, ts)
			}
		}
	}

	for _, t := range types {
		if !containsString(block.Types, t) {
			block.Types = append(block.Types, t)
		}
		if !containsString(report.TypesFound, t) {
			report.TypesFound = append(report.TypesFound, t)
		}

		// Deprecated or retired rich-result types from the canonical rules catalog
		if dep, ok := rules.LookupDeprecatedSchema(t); ok {
			if dep.BlockInLinter {
				block.Warnings = append(block.Warnings, fmt.Sprintf(
					"'%s' is deprecated (%s): %s", t, dep.EffectiveDate, dep.Note))
				report.Score -= 5
			} else {
				block.Warnings = append(block.Warnings, fmt.Sprintf(
					"'%s' rich results retired (%s): %s", t, dep.EffectiveDate, dep.Note))
			}
		}

		// Validate specific Google Rich Result types
		validateRichResultType(t, item, block, report)
	}

	// Block placeholder values that would ship template text to production.
	// This runs once per @type object, not once per type in that object's
	// @type array — a multi-@type block (e.g. ["Product", "Offer"]) has one
	// set of properties, so a placeholder in it should only be reported
	// (and penalized) once, not once per type name.
	for _, ph := range findPlaceholders(item, "") {
		block.Errors = append(block.Errors, fmt.Sprintf(
			"placeholder value %q left in property '%s'", truncate(ph.value, 60), ph.path))
		report.Score -= 10
	}
}

func validateRichResultType(schemaType string, data map[string]interface{}, block *SchemaBlock, report *SchemaAuditReport) {
	fields, ok := rules.SupportedSchemaFields(schemaType)
	if !ok {
		return
	}
	for _, field := range fields {
		checkRequiredField(data, field, schemaType, block, report)
	}
	if schemaType == "Product" {
		checkOfferFields(data, block, report)
	}
}

// checkOfferFields validates Product.offers price fields. offers may be a
// single Offer/AggregateOffer object, or an array of them (Google allows
// multiple offers per product) — every entry in the array is validated.
func checkOfferFields(data map[string]interface{}, block *SchemaBlock, report *SchemaAuditReport) {
	switch offers := data["offers"].(type) {
	case map[string]interface{}:
		checkOneOffer(offers, block, report)
	case []interface{}:
		for _, o := range offers {
			if offer, ok := o.(map[string]interface{}); ok {
				checkOneOffer(offer, block, report)
			}
		}
	}
}

func checkOneOffer(offer map[string]interface{}, block *SchemaBlock, report *SchemaAuditReport) {
	// AggregateOffer expresses price range via lowPrice/highPrice instead of
	// a single price; either shape is acceptable.
	offerType, _ := offer["@type"].(string)
	priceFields := []string{"price", "priceCurrency"}
	if offerType == "AggregateOffer" {
		priceFields = []string{"lowPrice", "priceCurrency"}
	}
	for _, f := range priceFields {
		if v, present := offer[f]; !present || v == nil || v == "" {
			block.Warnings = append(block.Warnings, fmt.Sprintf(
				"%s is missing '%s'", offerLabel(offerType), f))
			report.Score -= 3
		}
	}
}

func offerLabel(offerType string) string {
	if offerType == "" {
		return "Product.offers"
	}
	return fmt.Sprintf("Product.offers[@type=%s]", offerType)
}

func checkRequiredField(data map[string]interface{}, field string, schemaType string, block *SchemaBlock, report *SchemaAuditReport) {
	val, ok := data[field]
	if !ok || val == nil || val == "" {
		msg := fmt.Sprintf("%s is missing recommended Google Rich Results property: '%s'", schemaType, field)
		block.Warnings = append(block.Warnings, msg)
		report.Score -= 5
	}
}

func containsString(arr []string, target string) bool {
	for _, s := range arr {
		if s == target {
			return true
		}
	}
	return false
}
