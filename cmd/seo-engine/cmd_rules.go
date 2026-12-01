package main

import (
	"flag"
	"fmt"
	"strings"

	"antigravity-seo/internal/rules"
)

func runRulesCmd(args []string) {
	fs := flag.NewFlagSet("rules", flag.ExitOnError)
	section := fs.String("section", "all", "Section to display: all, schema, crawlers, or cwv")
	asJSON := fs.Bool("json", false, "Output JSON")
	parseFlags(fs, args)

	sec := strings.ToLower(strings.TrimSpace(*section))
	switch sec {
	case "all", "schema", "crawlers", "cwv":
	default:
		fatal("invalid --section value %q (expected all, schema, crawlers, or cwv)", *section)
	}

	cat := rules.Get()

	if *asJSON {
		switch sec {
		case "schema":
			outputJSON(struct {
				LastVerified string            `json:"last_verified"`
				Schema       rules.SchemaRules `json:"schema"`
			}{LastVerified: cat.LastVerified, Schema: cat.Schema})
		case "crawlers":
			outputJSON(struct {
				LastVerified string              `json:"last_verified"`
				Crawlers     []rules.CrawlerRule `json:"crawlers"`
			}{LastVerified: cat.LastVerified, Crawlers: cat.Crawlers})
		case "cwv":
			outputJSON(struct {
				LastVerified string         `json:"last_verified"`
				CWV          rules.CWVRules `json:"cwv"`
			}{LastVerified: cat.LastVerified, CWV: cat.CWV})
		default:
			outputJSON(cat)
		}
		return
	}

	fmt.Printf("\n=== ECOSYSTEM RULES CATALOG (verified %s) ===\n", cat.LastVerified)

	if sec == "all" || sec == "schema" {
		fmt.Println("\nSchema — Hard-Deprecated Types (blocked in linter):")
		for _, d := range cat.Schema.DeprecatedTypes {
			if d.BlockInLinter {
				fmt.Printf("  %-22s [%s] %s\n", d.Type, d.EffectiveDate, d.Note)
			}
		}
		fmt.Println("\nSchema — Retired Rich Results (warning only, no ranking penalty):")
		for _, d := range cat.Schema.DeprecatedTypes {
			if !d.BlockInLinter {
				fmt.Printf("  %-22s [%s] %s\n", d.Type, d.EffectiveDate, d.Note)
			}
		}
		fmt.Printf("\nSchema — Supported Types (%d):\n", len(cat.Schema.SupportedTypes))
		for _, s := range cat.Schema.SupportedTypes {
			fmt.Printf("  %-22s required: %s\n", s.Type, strings.Join(s.RequiredFields, ", "))
		}
	}

	if sec == "all" || sec == "crawlers" {
		fmt.Printf("\nCrawlers (%d):\n", len(cat.Crawlers))
		for _, c := range cat.Crawlers {
			fmt.Printf("  %-22s %-13s %-16s %s\n", c.UserAgent, c.Vendor, "["+c.Category+"]", c.Purpose)
		}
	}

	if sec == "all" || sec == "cwv" {
		fmt.Println("\nCore Web Vitals Thresholds:")
		for _, m := range []rules.CWVThreshold{cat.CWV.LCP, cat.CWV.INP, cat.CWV.CLS} {
			fmt.Printf("  %-4s good <= %g %s | needs improvement <= %g %s | poor > %g %s\n",
				m.Metric, m.GoodMax, m.Unit, m.NeedsImprovementMax, m.Unit, m.NeedsImprovementMax, m.Unit)
		}
		if len(cat.CWV.DeprecatedMetrics) > 0 {
			fmt.Printf("  Deprecated: %s\n", strings.Join(cat.CWV.DeprecatedMetrics, ", "))
		}
	}

	fmt.Println()
}
