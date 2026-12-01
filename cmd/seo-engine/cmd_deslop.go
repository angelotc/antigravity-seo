package main

import (
	"flag"
	"fmt"
	"strings"

	"antigravity-seo/internal/audit"
)

func runDeslopCmd(args []string) {
	fs := flag.NewFlagSet("deslop", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "Output JSON")
	timeoutSec := fs.Int("timeout", 15, "Timeout in seconds")
	failOn := addFailOnFlag(fs)
	positional := parseFlags(fs, args)

	if len(positional) < 1 {
		fatal("URL argument required")
	}
	checkFailOn(*failOn)
	targetURL := normalizeURL(positional[0])
	res, _ := fetchTarget(*timeoutSec, targetURL)

	report, err := audit.InspectDeslop(targetURL, res.Body)
	if err != nil {
		fatal("deslop audit error: %v", err)
	}

	sevs := issueSeverities(report.Issues)

	if *asJSON {
		outputJSON(report)
		exitIfFindings(*failOn, sevs)
		return
	}

	fmt.Printf("\n=== DESLOP & AUTHENTICITY AUDIT: %s ===\n", targetURL)
	fmt.Printf("Authenticity Score: %d/100 (Slop Risk: %s)\n", report.AuthenticityScore, strings.ToUpper(report.SlopRisk))
	fmt.Printf("Length:             %d %s (script: %s)\n", report.WordCount, report.LengthUnit, report.Script)
	fmt.Printf("AI Clichés:         %d (%.1f per 1k %s)\n", report.ClicheCount, report.ClicheDensityPer1k, report.LengthUnit)
	fmt.Printf("Filler Openings:    %d\n", report.FillerOpeningCount)
	fmt.Printf("Sentences:          %d (avg %.1f %s, burstiness %.2f)\n",
		report.SentenceCount, report.AvgSentenceWords, report.LengthUnit, report.SentenceBurstiness)
	fmt.Printf("Repetition Ratio:   %.1f%%\n", report.RepetitionRatio*100)

	ev := report.EvidenceSignals
	fmt.Printf("Evidence Signals:   author=%t | date=%t | external_citations=%d | numeric_data=%d | tables=%d | first_hand=%d\n",
		ev.HasAuthorByline, ev.HasPublishDate, ev.ExternalCitations, ev.NumericDataPoints, ev.TableCount, ev.FirstHandMarkers)

	if len(report.ClicheMatches) > 0 {
		fmt.Println("\nTop Cliché Matches:")
		limit := len(report.ClicheMatches)
		if limit > 10 {
			limit = 10
		}
		for _, m := range report.ClicheMatches[:limit] {
			fmt.Printf("  - %-28q (%dx)\n", m.Phrase, m.Count)
		}
	}

	if len(report.Issues) > 0 {
		fmt.Println("\nFindings:")
		for _, issue := range report.Issues {
			fmt.Printf("  [%-8s] %s: %s\n", issue.Severity, issue.Category, issue.Message)
			if issue.Details != "" {
				fmt.Printf("             %s\n", issue.Details)
			}
		}
	}
	fmt.Println()
	exitIfFindings(*failOn, sevs)
}
