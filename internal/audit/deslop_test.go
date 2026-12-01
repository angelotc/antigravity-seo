package audit

import (
	"strings"
	"testing"
)

func TestInspectDeslopAuthenticHumanArticle(t *testing.T) {
	html := []byte(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta name="author" content="Elena Vance">
  <meta property="article:published_time" content="2026-11-15T09:00:00Z">
</head>
<body>
  <article>
    <p class="byline">By <a rel="author" href="/authors/elena">Elena Vance</a> on <time datetime="2026-11-15">Nov 15, 2026</time></p>
    <p>Cold starts hurt latency. We tested 14 edge runtimes across 3 regions over 30 days and measured p95 TTFB under a 250 req/s synthetic checkout workload.</p>
    <p>The fastest worker finished in 42ms. By contrast, unoptimized container cold starts spiked past 1,400ms whenever traffic dropped for more than 12 minutes, which matches the findings published by <a href="https://web.dev/articles/ttfb">web.dev</a> and <a href="https://developer.mozilla.org/en-US/docs/Web/Performance">MDN</a>.</p>
    <p>Our team rebuilt the cache tier in Go. Memory usage fell by 61% and monthly compute bills dropped by $1,850.</p>
    <p>Short check: did prefetching help? Yes, on repeat navigations. On first-visit landing pages, cutting third-party scripts saved far more time than any server tweak we deployed in production.</p>
    <p>Below is our benchmark summary table comparing median latency, p99 tail spikes, and cold-start overhead across every region we audited.</p>
    <table><tr><th>Runtime</th><th>p95</th></tr><tr><td>Go</td><td>42ms</td></tr></table>
  </article>
</body>
</html>`)

	report, err := InspectDeslop("https://example.com/blog/edge-latency", html)
	if err != nil {
		t.Fatalf("InspectDeslop error: %v", err)
	}
	if report.Script != "latin" || report.LengthUnit != "words" {
		t.Errorf("unexpected script/unit: %q / %q", report.Script, report.LengthUnit)
	}
	if report.SlopRisk != "low" {
		t.Errorf("expected low slop risk for authentic article, got %q (score=%d, issues=%+v)", report.SlopRisk, report.AuthenticityScore, report.Issues)
	}
	if report.AuthenticityScore < 85 {
		t.Errorf("expected authenticity score >= 85, got %d (issues=%+v)", report.AuthenticityScore, report.Issues)
	}
	if report.ClicheCount != 0 {
		t.Errorf("expected 0 clichés, got %d (%+v)", report.ClicheCount, report.ClicheMatches)
	}
	if report.FillerOpeningCount != 0 {
		t.Errorf("expected 0 filler openings, got %d", report.FillerOpeningCount)
	}
	if !report.EvidenceSignals.HasAuthorByline || !report.EvidenceSignals.HasPublishDate {
		t.Errorf("expected author & publish date signals, got %+v", report.EvidenceSignals)
	}
	if report.EvidenceSignals.ExternalCitations != 2 {
		t.Errorf("expected 2 external citations, got %d", report.EvidenceSignals.ExternalCitations)
	}
	if report.EvidenceSignals.NumericDataPoints < 5 {
		t.Errorf("expected >=5 numeric data points, got %d", report.EvidenceSignals.NumericDataPoints)
	}
	if report.EvidenceSignals.TableCount != 1 {
		t.Errorf("expected 1 table, got %d", report.EvidenceSignals.TableCount)
	}
	if report.EvidenceSignals.FirstHandMarkers < 3 {
		t.Errorf("expected >=3 first-hand markers, got %d", report.EvidenceSignals.FirstHandMarkers)
	}
	if report.SentenceBurstiness < 0.30 {
		t.Errorf("expected natural varied burstiness >= 0.30, got %.3f", report.SentenceBurstiness)
	}
}

func TestInspectDeslopAISlopArticle(t *testing.T) {
	// Classic LLM slop: packed with clichés, filler openers, uniform sentence cadence,
	// repeated boilerplate shingles, and zero attribution or empirical evidence.
	html := []byte(`<!DOCTYPE html>
<html lang="en">
<body>
  <p>In today’s fast-paced digital landscape, organizations must delve into cutting-edge platforms to unlock the power of seamless growth. Modern teams rely on this game-changer as a testament to operational excellence across every channel.</p>
  <p>When it comes to scaling content workflows, leaders navigate the complexities of a rich tapestry of tools. Every department should embark on a journey that will transform the way teams collaborate daily.</p>
  <p>It is important to note that automated publishing plays a pivotal role in modern marketing strategies. Forward-thinking brands harness the power of smart workflows to elevate your brand presence everywhere.</p>
  <p>Whether you are building an enterprise portal or managing local campaigns, adopting this comprehensive guide remains of paramount importance. Teams that leverage the power of innovation stand out as a beacon of progress.</p>
  <p>In today's fast-paced digital landscape, organizations must delve into cutting-edge platforms to unlock the power of seamless growth. Modern teams rely on this game-changer as a testament to operational excellence across every channel.</p>
  <p>In conclusion, navigating the landscape of modern publishing requires adopting cutting-edge platforms seamlessly across teams. Organizations that supercharge your strategy will unlock the potential of every campaign.</p>
</body>
</html>`)

	report, err := InspectDeslop("https://example.com/slop", html)
	if err != nil {
		t.Fatalf("InspectDeslop error: %v", err)
	}
	if report.SlopRisk != "high" {
		t.Errorf("expected high slop risk, got %q (score=%d)", report.SlopRisk, report.AuthenticityScore)
	}
	if report.AuthenticityScore >= 45 {
		t.Errorf("expected low authenticity score (<45) for AI slop, got %d", report.AuthenticityScore)
	}
	if report.ClicheCount < 10 {
		t.Errorf("expected >=10 cliché matches, got %d (%+v)", report.ClicheCount, report.ClicheMatches)
	}
	if report.FillerOpeningCount < 5 {
		t.Errorf("expected >=5 filler openings, got %d", report.FillerOpeningCount)
	}
	if report.RepetitionRatio < 0.12 {
		t.Errorf("expected elevated repetition ratio (>=0.12), got %.4f", report.RepetitionRatio)
	}
	if report.SentenceBurstiness >= 0.25 {
		t.Errorf("expected uniform sentence burstiness (<0.25), got %.3f", report.SentenceBurstiness)
	}

	hasCritical := false
	for _, iss := range report.Issues {
		if iss.Severity == SeverityCritical {
			hasCritical = true
		}
	}
	if !hasCritical {
		t.Errorf("expected at least one CRITICAL issue for heavy AI slop, got %+v", report.Issues)
	}
}

func TestInspectDeslopCJKGracefulHandling(t *testing.T) {
	html := []byte(`<!DOCTYPE html>
<html lang="ja">
<head>
  <meta name="author" content="山田太郎">
  <meta property="article:published_time" content="2026-10-01">
</head>
<body>
  <article>
    <p>東京の不動産市場では、2026年の取引件数が前年比12.5%増加しました。詳細な統計は<a href="https://www.mlit.go.jp/">国土交通省</a>の公開データで確認できます。</p>
    <p>中古マンションの平均価格は渋谷区で1億2,500万円、港区で1億6,800万円となり、金利動向と駅距離による価格差が拡大しています。</p>
    <p>現地調査では主要15駅の築20年以内物件を比較し、管理費・修繕積立金と利回りの関係を整理しました。</p>
    <table><tr><th>エリア</th><th>平均利回り</th></tr><tr><td>渋谷区</td><td>4.1%</td></tr></table>
  </article>
</body>
</html>`)

	report, err := InspectDeslop("https://example.jp/tokyo-market", html)
	if err != nil {
		t.Fatalf("InspectDeslop error: %v", err)
	}
	if report.Script != "cjk" || report.LengthUnit != "characters" {
		t.Errorf("expected cjk/characters, got %q/%q", report.Script, report.LengthUnit)
	}
	if report.ClicheCount != 0 || report.FillerOpeningCount != 0 {
		t.Errorf("CJK page must not trigger English cliché/filler penalties, got cliches=%d fillers=%d", report.ClicheCount, report.FillerOpeningCount)
	}
	if report.SlopRisk != "low" || report.AuthenticityScore < 85 {
		t.Errorf("clean CJK page should have low slop risk and high score, got risk=%q score=%d issues=%+v", report.SlopRisk, report.AuthenticityScore, report.Issues)
	}
	if !report.EvidenceSignals.HasAuthorByline || !report.EvidenceSignals.HasPublishDate || report.EvidenceSignals.ExternalCitations != 1 || report.EvidenceSignals.TableCount != 1 {
		t.Errorf("expected CJK evidence signals preserved, got %+v", report.EvidenceSignals)
	}
}

func TestInspectDeslopRepetitionCatchesBoilerplate(t *testing.T) {
	block := "Buy cheap widgets online today with fast shipping and best prices guaranteed for every city. "
	html := []byte(`<html><body><p>` + strings.Repeat(block, 8) + `</p></body></html>`)

	report, err := InspectDeslop("https://example.com/doorway", html)
	if err != nil {
		t.Fatalf("InspectDeslop error: %v", err)
	}
	if report.RepetitionRatio < 0.50 {
		t.Errorf("expected very high repetition ratio (>0.50), got %.4f", report.RepetitionRatio)
	}
	foundRepIssue := false
	for _, iss := range report.Issues {
		if iss.Category == "Repetition" && iss.Severity == SeverityCritical {
			foundRepIssue = true
		}
	}
	if !foundRepIssue {
		t.Errorf("expected CRITICAL Repetition issue, got %+v", report.Issues)
	}
}
