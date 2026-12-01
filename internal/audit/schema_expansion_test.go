package audit

import (
	"strings"
	"testing"
)

func TestSchemaExpandedTypes(t *testing.T) {
	html := []byte(`
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Event","name":"Open House","startDate":"2026-10-01T10:00","location":{"@type":"Place","name":"Tokyo"}}
</script>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"VideoObject"}
</script>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"JobPosting","title":"Agent","datePosted":"2026-09-01"}
</script>`)
	report := InspectSchema("https://example.com", html)

	joined := strings.Join(report.TypesFound, ",")
	for _, want := range []string{"Event", "VideoObject", "JobPosting"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected type %s in %v", want, report.TypesFound)
		}
	}

	// VideoObject missing 3 required fields, JobPosting missing 2 — warnings recorded
	totalWarnings := 0
	for _, b := range report.Blocks {
		totalWarnings += len(b.Warnings)
	}
	if totalWarnings < 5 {
		t.Errorf("expected >=5 missing-property warnings, got %d", totalWarnings)
	}
	if report.Score >= 80 {
		t.Errorf("incomplete schema should reduce score, got %d", report.Score)
	}
}

func TestSchemaDeprecatedTypeWarning(t *testing.T) {
	for _, typ := range []string{"HowTo", "BookActions", "PracticeProblem", "Quiz"} {
		html := []byte(`<script type="application/ld+json">
{"@context":"https://schema.org","@type":"` + typ + `","name":"Test"}
</script>`)
		report := InspectSchema("https://example.com", html)
		found := false
		for _, b := range report.Blocks {
			for _, w := range b.Warnings {
				if strings.Contains(w, "deprecated") {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s should produce a deprecation warning", typ)
		}
		if report.Score != 95 {
			t.Errorf("%s should deduct 5 points, got score %d", typ, report.Score)
		}
	}
}

func TestSchemaRetiredRichResultWarningWithoutPenalty(t *testing.T) {
	html := []byte(`<script type="application/ld+json">
{"@context":"https://schema.org","@type":"FAQPage","mainEntity":[{"@type":"Question","name":"Q","acceptedAnswer":{"@type":"Answer","text":"A"}}]}
</script>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Course","name":"Go 101","provider":{"@type":"Organization","name":"Acme"}}
</script>`)
	report := InspectSchema("https://example.com", html)
	if report.Score != 100 {
		t.Errorf("retired rich-result types with complete fields should not deduct score, got %d", report.Score)
	}
	var sawFAQ, sawCourse bool
	for _, b := range report.Blocks {
		for _, w := range b.Warnings {
			if strings.Contains(w, "May 7, 2026") {
				sawFAQ = true
			}
			if strings.Contains(w, "Course Info") {
				sawCourse = true
			}
		}
	}
	if !sawFAQ {
		t.Errorf("expected updated FAQPage retirement warning from catalog, got blocks: %+v", report.Blocks)
	}
	if !sawCourse {
		t.Errorf("expected Course retirement warning from catalog, got blocks: %+v", report.Blocks)
	}
}

func TestSchemaPlaceholderError(t *testing.T) {
	html := []byte(`<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Organization","name":"REPLACE_WITH_NAME","url":"https://example.com"}
</script>`)
	report := InspectSchema("https://example.com", html)
	if len(report.Blocks) != 1 || len(report.Blocks[0].Errors) == 0 {
		t.Fatalf("placeholder in schema value should produce block error, got %+v", report.Blocks)
	}
}

func TestSchemaPlaceholderCountedOncePerBlockNotPerType(t *testing.T) {
	// Multi-@type block: placeholder should be flagged once, not once per
	// type name.
	html := []byte(`<script type="application/ld+json">
{"@context":"https://schema.org","@type":["Product","SomeOtherType"],"name":"REPLACE_WITH_NAME"}
</script>`)
	report := InspectSchema("https://example.com", html)
	if len(report.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(report.Blocks))
	}
	placeholderErrs := 0
	for _, e := range report.Blocks[0].Errors {
		if strings.Contains(e, "placeholder") {
			placeholderErrs++
		}
	}
	if placeholderErrs != 1 {
		t.Errorf("expected exactly 1 placeholder error for a 2-type block, got %d: %v", placeholderErrs, report.Blocks[0].Errors)
	}
}

func TestSchemaOffersArray(t *testing.T) {
	html := []byte(`<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Product","name":"Sofa","image":"https://x/i.jpg","offers":[
  {"@type":"Offer","price":"199.99","priceCurrency":"USD"},
  {"@type":"Offer","availability":"https://schema.org/InStock"}
]}
</script>`)
	report := InspectSchema("https://example.com", html)
	found := false
	for _, b := range report.Blocks {
		for _, w := range b.Warnings {
			if strings.Contains(w, "offers") {
				found = true
			}
		}
	}
	if !found {
		t.Error("second offer in the array (missing price/priceCurrency) should warn even though the first is complete")
	}
}

func TestSchemaProductOffersDetail(t *testing.T) {
	html := []byte(`<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Product","name":"Sofa","image":"https://x/i.jpg","offers":{"@type":"Offer","availability":"https://schema.org/InStock"}}
</script>`)
	report := InspectSchema("https://example.com", html)
	found := false
	for _, b := range report.Blocks {
		for _, w := range b.Warnings {
			if strings.Contains(w, "offers") {
				found = true
			}
		}
	}
	if !found {
		t.Error("offers without price/priceCurrency should warn")
	}
}
