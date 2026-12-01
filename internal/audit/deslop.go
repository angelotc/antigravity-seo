package audit

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/net/html"

	"antigravity-seo/internal/textutil"
	"antigravity-seo/internal/urlnorm"
)

// ClicheMatch records one detected AI-cliché phrase and its occurrence count.
type ClicheMatch struct {
	Phrase string `json:"phrase"`
	Count  int    `json:"count"`
}

// EvidenceSummary summarizes concrete authenticity, attribution, and first-hand signals.
type EvidenceSummary struct {
	HasAuthorByline   bool `json:"has_author_byline"`
	HasPublishDate    bool `json:"has_publish_date"`
	ExternalCitations int  `json:"external_citations"`
	NumericDataPoints int  `json:"numeric_data_points"`
	TableCount        int  `json:"table_count"`
	FirstHandMarkers  int  `json:"first_hand_markers"`
}

// DeslopReport evaluates content authenticity, AI-slop risk, repetition, and empirical grounding.
type DeslopReport struct {
	URL                string          `json:"url"`
	WordCount          int             `json:"word_count"`
	LengthUnit         string          `json:"length_unit"`
	Script             string          `json:"script"`
	AuthenticityScore  int             `json:"authenticity_score"` // 0 - 100
	SlopRisk           string          `json:"slop_risk"`          // "low", "medium", "high"
	ClicheCount        int             `json:"cliche_count"`
	ClicheDensityPer1k float64         `json:"cliche_density_per_1k"`
	ClicheMatches      []ClicheMatch   `json:"cliche_matches"`
	FillerOpeningCount int             `json:"filler_opening_count"`
	SentenceCount      int             `json:"sentence_count"`
	AvgSentenceWords   float64         `json:"avg_sentence_words"`
	SentenceBurstiness float64         `json:"sentence_burstiness"` // stddev / mean
	RepetitionRatio    float64         `json:"repetition_ratio"`    // repeated shingle ratio
	EvidenceSignals    EvidenceSummary `json:"evidence_signals"`
	Issues             []AuditIssue    `json:"issues"`
}

type compiledPhrase struct {
	label string
	re    *regexp.Regexp
}

var aiClichePhrases = compilePhrases([]string{
	"delve into",
	"delve deeper",
	"delving into",
	"in today's fast-paced",
	"in today's digital",
	"in today's ever-evolving",
	"in today's world",
	"ever-evolving landscape",
	"digital landscape",
	"navigating the landscape",
	"navigating the complexities",
	"game-changer",
	"game changer",
	"testament to",
	"tapestry of",
	"rich tapestry",
	"unlock the power",
	"unlock the potential",
	"unleash the power",
	"embark on a journey",
	"embark on this journey",
	"seamlessly",
	"it is important to note",
	"it's important to note",
	"it is worth noting",
	"it's worth noting",
	"at the end of the day",
	"leverage the power",
	"harness the power",
	"revolutionize the way",
	"transform the way",
	"cutting-edge",
	"state-of-the-art",
	"comprehensive guide",
	"ultimate guide",
	"let's dive in",
	"dive deep into",
	"deep dive into",
	"foster a sense",
	"fostering innovation",
	"paramount importance",
	"crucial role",
	"pivotal role",
	"myriad of",
	"plethora of",
	"beacon of",
	"realm of",
	"symphony of",
	"elevate your",
	"supercharge your",
	"in conclusion",
	"all in all",
})

var fillerOpeningPrefixes = []string{
	"in today's",
	"when it comes to",
	"it is important to note",
	"it's important to note",
	"it is worth noting",
	"it's worth noting",
	"in conclusion,",
	"in conclusion ",
	"in summary,",
	"to summarize,",
	"to sum up,",
	"as we have seen",
	"as mentioned earlier",
	"as previously mentioned",
	"whether you're",
	"whether you are",
	"have you ever wondered",
	"in the world of",
	"in the realm of",
	"in an era of",
	"in this day and age",
	"first and foremost",
	"last but not least",
	"needless to say",
	"there is no denying",
	"it goes without saying",
}

var firstHandMarkerPatterns = compilePhrases([]string{
	"we tested",
	"i tested",
	"we measured",
	"i measured",
	"we benchmarked",
	"in our benchmark",
	"our benchmark",
	"our tests",
	"our testing",
	"our team",
	"in our experience",
	"our experiment",
	"we ran",
	"we observed",
	"we found that",
	"we analyzed",
	"we audited",
	"our audit",
	"case study",
	"first-hand",
	"firsthand",
	"hands-on",
	"our data shows",
	"in production",
	"we deployed",
	"we migrated",
	"we built",
})

var numericDataPattern = regexp.MustCompile(
	`(?i)(?:[$€£¥]\s*\d+(?:[.,]\d+)?(?:\s*[kmb])?|\b\d+(?:\.\d+)?\s*(?:%|ms|sec|seconds|kb|mb|gb|tb|px|fps|rpm|qps|rps|req/s|users|sites|pages|months|years|days|hours|x)\b|\b\d{1,3}(?:,\d{3})+\b)`,
)

var sentenceSplitPattern = regexp.MustCompile(`[.!?。！？]+(?:\s+|$)`)

func compilePhrases(phrases []string) []compiledPhrase {
	out := make([]compiledPhrase, 0, len(phrases))
	for _, p := range phrases {
		pat := `(?i)\b` + regexp.QuoteMeta(p) + `\b`
		out = append(out, compiledPhrase{
			label: p,
			re:    regexp.MustCompile(pat),
		})
	}
	return out
}

// InspectDeslop analyzes HTML content for AI-slop signals, structural uniformity,
// boilerplate repetition, and concrete empirical/attribution evidence.
func InspectDeslop(pageURL string, rawHTML []byte) (*DeslopReport, error) {
	doc, err := html.Parse(bytes.NewReader(rawHTML))
	if err != nil {
		return nil, fmt.Errorf("failed parsing HTML document: %w", err)
	}

	report := &DeslopReport{
		URL:               pageURL,
		AuthenticityScore: 100,
		SlopRisk:          "low",
		ClicheMatches:     []ClicheMatch{},
		Issues:            []AuditIssue{},
	}

	normBase, _ := urlnorm.Normalize(pageURL, nil)

	var paragraphs []string
	var bodyText strings.Builder
	var langHint string

	invisible := map[string]bool{
		"script": true, "style": true, "noscript": true, "template": true, "svg": true,
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)

			if tag == "html" {
				for _, a := range n.Attr {
					if strings.ToLower(a.Key) == "lang" {
						langHint = a.Val
					}
				}
			}

			if tag == "p" {
				text := strings.TrimSpace(nodeText(n))
				if text != "" {
					paragraphs = append(paragraphs, text)
				}
			}

			if tag == "table" {
				report.EvidenceSignals.TableCount++
			}

			// Author byline signals (aligned with content.go)
			if !report.EvidenceSignals.HasAuthorByline {
				for _, a := range n.Attr {
					lk := strings.ToLower(a.Key)
					lv := strings.ToLower(a.Val)
					if lk == "rel" && strings.Contains(lv, "author") {
						report.EvidenceSignals.HasAuthorByline = true
						break
					}
					if (lk == "class" || lk == "itemprop") &&
						(strings.Contains(lv, "byline") || strings.Contains(lv, "author")) {
						report.EvidenceSignals.HasAuthorByline = true
						break
					}
				}
			}

			// Publish/update date signals (aligned with content.go)
			if tag == "time" {
				for _, a := range n.Attr {
					if strings.ToLower(a.Key) == "datetime" && strings.TrimSpace(a.Val) != "" {
						report.EvidenceSignals.HasPublishDate = true
					}
				}
			}
			if tag == "meta" {
				var name, property, content string
				for _, a := range n.Attr {
					switch strings.ToLower(a.Key) {
					case "name":
						name = strings.ToLower(a.Val)
					case "property":
						property = strings.ToLower(a.Val)
					case "content":
						content = strings.TrimSpace(a.Val)
					}
				}
				if name == "author" && content != "" {
					report.EvidenceSignals.HasAuthorByline = true
				}
				if (property == "article:published_time" || property == "article:modified_time" || name == "date") && content != "" {
					report.EvidenceSignals.HasPublishDate = true
				}
			}

			// External citations
			if tag == "a" {
				for _, a := range n.Attr {
					if strings.ToLower(a.Key) != "href" {
						continue
					}
					href := strings.TrimSpace(a.Val)
					if href == "" {
						continue
					}
					lowerHref := strings.ToLower(href)
					if strings.HasPrefix(lowerHref, "mailto:") ||
						strings.HasPrefix(lowerHref, "tel:") ||
						strings.HasPrefix(lowerHref, "javascript:") ||
						strings.HasPrefix(href, "#") {
						continue
					}
					resolved, err := urlnorm.Normalize(href, normBase)
					if err != nil || resolved.Host == "" {
						continue
					}
					if normBase == nil || !strings.EqualFold(resolved.Host, normBase.Host) {
						report.EvidenceSignals.ExternalCitations++
					}
				}
			}

			if invisible[tag] {
				return
			}
		}

		if n.Type == html.TextNode {
			skip := false
			for p := n.Parent; p != nil; p = p.Parent {
				if p.Type == html.ElementNode && invisible[strings.ToLower(p.Data)] {
					skip = true
					break
				}
			}
			if !skip {
				bodyText.WriteString(n.Data)
				bodyText.WriteString(" ")
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	allText := normalizeTypographicQuotes(bodyText.String())
	script := textutil.ClassifyWithHint(allText, langHint)
	report.Script = script.String()

	length, unit := textutil.Length(allText, script)
	report.WordCount = length
	report.LengthUnit = string(unit)

	isLatin := script == textutil.Latin

	// 1. Numeric data points (script-agnostic)
	report.EvidenceSignals.NumericDataPoints = len(numericDataPattern.FindAllString(allText, -1))

	// 2. First-hand empirical markers
	for _, m := range firstHandMarkerPatterns {
		report.EvidenceSignals.FirstHandMarkers += len(m.re.FindAllStringIndex(allText, -1))
	}

	// 3. Repetition ratio (4-word shingles for space-delimited scripts, 6-rune shingles for CJK/NoSpace)
	report.RepetitionRatio = roundTo(computeRepetitionRatio(allText, script), 4)

	// 4. Sentence structure & burstiness
	sentenceSources := paragraphs
	if len(sentenceSources) == 0 && strings.TrimSpace(allText) != "" {
		sentenceSources = []string{allText}
	}
	sentCount, avgWords, burstiness := analyzeSentences(sentenceSources, script)
	report.SentenceCount = sentCount
	report.AvgSentenceWords = roundTo(avgWords, 2)
	report.SentenceBurstiness = roundTo(burstiness, 3)

	// 5. Latin-only English AI cliché & filler-opening analysis
	if isLatin {
		for _, phrase := range aiClichePhrases {
			hits := len(phrase.re.FindAllStringIndex(allText, -1))
			if hits > 0 {
				report.ClicheCount += hits
				report.ClicheMatches = append(report.ClicheMatches, ClicheMatch{
					Phrase: phrase.label,
					Count:  hits,
				})
			}
		}
		sort.Slice(report.ClicheMatches, func(i, j int) bool {
			if report.ClicheMatches[i].Count != report.ClicheMatches[j].Count {
				return report.ClicheMatches[i].Count > report.ClicheMatches[j].Count
			}
			return report.ClicheMatches[i].Phrase < report.ClicheMatches[j].Phrase
		})
		if report.WordCount > 0 {
			report.ClicheDensityPer1k = roundTo(float64(report.ClicheCount)/float64(report.WordCount)*1000.0, 2)
		}

		for _, p := range paragraphs {
			norm := strings.ToLower(strings.TrimSpace(normalizeTypographicQuotes(p)))
			for _, prefix := range fillerOpeningPrefixes {
				if strings.HasPrefix(norm, prefix) {
					report.FillerOpeningCount++
					break
				}
			}
		}
	}

	// 6. Scoring & diagnostic issues
	scoreDeslop(report, isLatin)

	return report, nil
}

func scoreDeslop(report *DeslopReport, isLatin bool) {
	// Cliché density penalties (Latin only)
	if isLatin && report.WordCount >= 40 {
		switch {
		case report.ClicheDensityPer1k >= 12.0 || report.ClicheCount >= 6:
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityCritical,
				Category: "AI Clichés",
				Message:  fmt.Sprintf("High AI-cliché density: %d matches (%.1f per 1,000 words)", report.ClicheCount, report.ClicheDensityPer1k),
				Details:  "Replace generic LLM phrasing with concrete, domain-specific statements.",
			})
			report.AuthenticityScore -= minInt(30, 15+report.ClicheCount*2)
		case report.ClicheDensityPer1k >= 5.0 || report.ClicheCount >= 3:
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityWarning,
				Category: "AI Clichés",
				Message:  fmt.Sprintf("Elevated AI-cliché density: %d matches (%.1f per 1,000 words)", report.ClicheCount, report.ClicheDensityPer1k),
				Details:  "Tighten formulaic phrasing to sound specific and authoritative.",
			})
			report.AuthenticityScore -= minInt(18, 6+report.ClicheCount*2)
		case report.ClicheCount > 0:
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityInfo,
				Category: "AI Clichés",
				Message:  fmt.Sprintf("%d mild AI-cliché phrase(s) detected (%.1f per 1,000 words)", report.ClicheCount, report.ClicheDensityPer1k),
			})
			report.AuthenticityScore -= minInt(5, report.ClicheCount*2)
		}
	}

	// Filler paragraph openings (Latin only)
	if isLatin && report.FillerOpeningCount > 0 {
		if report.FillerOpeningCount >= 3 {
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityWarning,
				Category: "Template Openers",
				Message:  fmt.Sprintf("%d paragraphs start with generic filler openings", report.FillerOpeningCount),
				Details:  "Lead paragraphs with the core claim, metric, or answer instead of throat-clearing intros.",
			})
			report.AuthenticityScore -= minInt(15, report.FillerOpeningCount*4)
		} else {
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityInfo,
				Category: "Template Openers",
				Message:  fmt.Sprintf("%d paragraph(s) start with generic filler openings", report.FillerOpeningCount),
			})
			report.AuthenticityScore -= report.FillerOpeningCount * 2
		}
	}

	// Sentence cadence uniformity (Latin only, requires sufficient sample size)
	if isLatin && report.SentenceCount >= 8 && report.WordCount >= 150 {
		if report.SentenceBurstiness < 0.20 {
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityWarning,
				Category: "Sentence Cadence",
				Message:  fmt.Sprintf("Robotic sentence uniformity: burstiness %.2f across %d sentences (avg %.1f words)", report.SentenceBurstiness, report.SentenceCount, report.AvgSentenceWords),
				Details:  "Mix concise punchy sentences with detailed explanations for natural cadence.",
			})
			report.AuthenticityScore -= 12
		} else if report.SentenceBurstiness < 0.28 {
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityInfo,
				Category: "Sentence Cadence",
				Message:  fmt.Sprintf("Low sentence length variation (burstiness %.2f across %d sentences)", report.SentenceBurstiness, report.SentenceCount),
			})
			report.AuthenticityScore -= 5
		}
	}

	// Boilerplate / shingle repetition (all scripts)
	if report.WordCount >= 60 {
		switch {
		case report.RepetitionRatio >= 0.25:
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityCritical,
				Category: "Repetition",
				Message:  fmt.Sprintf("High text repetition ratio (%.1f%% repeated shingles) — reads as templated/boilerplate stuffing", report.RepetitionRatio*100),
			})
			report.AuthenticityScore -= 25
		case report.RepetitionRatio >= 0.12:
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityWarning,
				Category: "Repetition",
				Message:  fmt.Sprintf("Elevated text repetition ratio (%.1f%% repeated shingles)", report.RepetitionRatio*100),
			})
			report.AuthenticityScore -= 12
		case report.RepetitionRatio >= 0.06:
			report.Issues = append(report.Issues, AuditIssue{
				Severity: SeverityInfo,
				Category: "Repetition",
				Message:  fmt.Sprintf("Moderate phrase repetition (%.1f%% repeated shingles)", report.RepetitionRatio*100),
			})
			report.AuthenticityScore -= 4
		}
	}

	// Evidence & attribution signals (all scripts)
	ev := report.EvidenceSignals
	if !ev.HasAuthorByline {
		report.Issues = append(report.Issues, AuditIssue{
			Severity: SeverityWarning,
			Category: "Attribution",
			Message:  "No author byline detected — anonymous pages score lower on authenticity and E-E-A-T",
		})
		report.AuthenticityScore -= 10
	}
	if !ev.HasPublishDate {
		report.Issues = append(report.Issues, AuditIssue{
			Severity: SeverityInfo,
			Category: "Attribution",
			Message:  "No publish or modified date detected",
		})
		report.AuthenticityScore -= 5
	}
	if ev.ExternalCitations == 0 && ev.NumericDataPoints == 0 && ev.TableCount == 0 && ev.FirstHandMarkers == 0 {
		report.Issues = append(report.Issues, AuditIssue{
			Severity: SeverityWarning,
			Category: "Original Evidence",
			Message:  "No empirical evidence signals detected (external citations, quantitative data, tables, or first-hand markers)",
			Details:  "Add primary sources, concrete numbers, benchmarks, or first-hand observations.",
		})
		report.AuthenticityScore -= 15
	} else if ev.ExternalCitations == 0 && report.WordCount >= 200 {
		report.Issues = append(report.Issues, AuditIssue{
			Severity: SeverityInfo,
			Category: "Original Evidence",
			Message:  "No external source citations detected",
		})
		report.AuthenticityScore -= 4
	}

	if report.AuthenticityScore < 0 {
		report.AuthenticityScore = 0
	}
	if report.AuthenticityScore > 100 {
		report.AuthenticityScore = 100
	}

	switch {
	case report.AuthenticityScore >= 75:
		report.SlopRisk = "low"
	case report.AuthenticityScore >= 45:
		report.SlopRisk = "medium"
	default:
		report.SlopRisk = "high"
	}
}

func normalizeTypographicQuotes(s string) string {
	r := strings.NewReplacer(
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
	)
	return r.Replace(s)
}

func computeRepetitionRatio(text string, sc textutil.Script) float64 {
	if sc == textutil.CJK || sc == textutil.NoSpace {
		var runes []rune
		for _, r := range text {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				runes = append(runes, unicode.ToLower(r))
			}
		}
		const shingleLen = 6
		if len(runes) < shingleLen {
			return 0
		}
		total := len(runes) - shingleLen + 1
		seen := make(map[string]struct{}, total)
		for i := 0; i < total; i++ {
			seen[string(runes[i:i+shingleLen])] = struct{}{}
		}
		return float64(total-len(seen)) / float64(total)
	}

	words := textutil.Words(strings.ToLower(text))
	const shingleLen = 4
	if len(words) < shingleLen {
		return 0
	}
	total := len(words) - shingleLen + 1
	seen := make(map[string]struct{}, total)
	for i := 0; i < total; i++ {
		key := words[i] + " " + words[i+1] + " " + words[i+2] + " " + words[i+3]
		seen[key] = struct{}{}
	}
	return float64(total-len(seen)) / float64(total)
}

func analyzeSentences(blocks []string, sc textutil.Script) (count int, avg float64, burstiness float64) {
	var lengths []float64
	minLen := 3
	if sc == textutil.CJK || sc == textutil.NoSpace {
		minLen = 6
	}

	for _, b := range blocks {
		parts := sentenceSplitPattern.Split(strings.TrimSpace(b), -1)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			n, _ := textutil.Length(part, sc)
			if n < minLen {
				continue
			}
			lengths = append(lengths, float64(n))
		}
	}

	count = len(lengths)
	if count == 0 {
		return 0, 0, 0
	}

	var sum float64
	for _, l := range lengths {
		sum += l
	}
	avg = sum / float64(count)
	if avg == 0 || count < 2 {
		return count, avg, 0
	}

	var sqDiff float64
	for _, l := range lengths {
		d := l - avg
		sqDiff += d * d
	}
	stddev := math.Sqrt(sqDiff / float64(count))
	burstiness = stddev / avg
	return count, avg, burstiness
}

func roundTo(val float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(val*p) / p
}
