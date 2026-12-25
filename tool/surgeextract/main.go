package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	inputDir  = flag.String("inputdir", "", "Path to the 'List' directory of the built Surge rulesets")
	outputDir = flag.String("outputdir", "./", "Data directory to place all generated files")
)

const (
	maxDomainLen int = 253 // Maximum length of a domain name
	maxLabelLen  int = 63  // Maximum length of a label of a domain name
)

// Category describes how a GeoSite category is assembled from Surge rulesets.
type Category struct {
	Name    string
	Sources []string // Paths relative to the input directory, without extension
	Merge   bool     // Append to the category that upstream already provides
	Min     int      // Fewer rules than this means the source is broken
}

var categories = []Category{
	{Name: "reject", Sources: []string{"domainset/reject", "non_ip/reject", "non_ip/reject-drop", "non_ip/reject-no-drop"}, Min: 100000},
	{Name: "reject-extra", Sources: []string{"domainset/reject_extra"}, Min: 50000},
	{Name: "reject-phishing", Sources: []string{"domainset/reject_phishing"}, Min: 50000},
	{Name: "sogouinput", Sources: []string{"non_ip/sogouinput"}},
	{Name: "speedtest", Sources: []string{"domainset/speedtest"}, Merge: true},
	{Name: "cdn", Sources: []string{"domainset/cdn", "non_ip/cdn"}},
	{Name: "stream", Sources: []string{"non_ip/stream"}},
	{Name: "stream-us", Sources: []string{"non_ip/stream_us"}},
	{Name: "stream-eu", Sources: []string{"non_ip/stream_eu"}},
	{Name: "stream-jp", Sources: []string{"non_ip/stream_jp"}},
	{Name: "stream-kr", Sources: []string{"non_ip/stream_kr"}},
	{Name: "stream-hk", Sources: []string{"non_ip/stream_hk"}},
	{Name: "stream-tw", Sources: []string{"non_ip/stream_tw"}},
	{Name: "stream-biliintl", Sources: []string{"non_ip/stream_biliintl"}},
	{Name: "ai", Sources: []string{"non_ip/ai"}},
	{Name: "apple-intelligence", Sources: []string{"non_ip/apple_intelligence"}, Merge: true},
	{Name: "telegram", Sources: []string{"non_ip/telegram"}, Merge: true},
	{Name: "apple-cdn", Sources: []string{"domainset/apple_cdn"}},
	{Name: "apple-services", Sources: []string{"non_ip/apple_services"}},
	{Name: "apple-cn", Sources: []string{"non_ip/apple_cn"}},
	{Name: "icloud-private-relay", Sources: []string{"domainset/icloud_private_relay"}},
	{Name: "microsoft-cdn", Sources: []string{"non_ip/microsoft_cdn"}},
	{Name: "microsoft", Sources: []string{"non_ip/microsoft"}, Merge: true},
	{Name: "neteasemusic", Sources: []string{"non_ip/neteasemusic"}},
	{Name: "download", Sources: []string{"domainset/download", "non_ip/download"}},
	{Name: "game-download", Sources: []string{"domainset/game-download"}},
	{Name: "lan", Sources: []string{"non_ip/lan"}},
	{Name: "domestic", Sources: []string{"non_ip/domestic"}},
	{Name: "domestic-cdn", Sources: []string{"non_ip/domestic_cdn"}},
	{Name: "direct", Sources: []string{"non_ip/direct"}},
	{Name: "gitlab", Sources: []string{"non_ip/gitlab"}, Merge: true},
	{Name: "global", Sources: []string{"non_ip/global"}},
}

// Surge rule types that have no equivalent in GeoSite.
var unsupportedRuleTypes = map[string]bool{
	"AND":          true,
	"OR":           true,
	"NOT":          true,
	"DEST-PORT":    true,
	"IP-ASN":       true,
	"IP-CIDR":      true,
	"IP-CIDR6":     true,
	"PROCESS-NAME": true,
	"URL-REGEX":    true,
	"USER-AGENT":   true,
}

// Rulesets carry fake domains under skk.moe as a watermark, such as
// "7h15.ru1353t.1s.m4d3.by.5ukk4w.skk.moe".
var watermark = regexp.MustCompile(`(?:5ukk4w|sukk4w|sukkaw).*\.skk\.moe$`)

var errSkipped = errors.New("rule skipped")

func validateDomainName(domain string) bool {
	if len(domain) > maxDomainLen {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if label == "" || len(label) > maxLabelLen || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		if !validateKeyword(label) {
			return false
		}
	}
	return true
}

// validateKeyword reports whether the encoder accepts the value as a keyword.
func validateKeyword(keyword string) bool {
	if keyword == "" {
		return false
	}
	for i := range keyword {
		c := keyword[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func convertDomain(ruleType, domain string) (string, error) {
	domain = strings.ToLower(domain)
	if watermark.MatchString(domain) {
		return "", fmt.Errorf("%w: watermark", errSkipped)
	}
	if !validateDomainName(domain) {
		return "", fmt.Errorf("%w: invalid domain", errSkipped)
	}
	return ruleType + ":" + domain, nil
}

func wildcardToRegexp(pattern string) string {
	quoted := regexp.QuoteMeta(strings.ToLower(pattern))
	return "^" + strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(quoted) + "$"
}

// convertDomainSetLine converts a line of a Surge DOMAIN-SET.
func convertDomainSetLine(line string) (string, error) {
	if domain, ok := strings.CutPrefix(line, "."); ok {
		return convertDomain("domain", domain)
	}
	return convertDomain("full", line)
}

// convertRuleSetLine converts a line of a Surge RULE-SET.
func convertRuleSetLine(line string) (string, error) {
	ruleType, rest, ok := strings.Cut(line, ",")
	if !ok {
		return "", fmt.Errorf("malformed rule %q", line)
	}
	value, _, _ := strings.Cut(rest, ",") // Drop options such as "no-resolve"
	value = strings.TrimSpace(value)

	switch ruleType {
	case "DOMAIN":
		return convertDomain("full", value)
	case "DOMAIN-SUFFIX":
		return convertDomain("domain", value)
	case "DOMAIN-KEYWORD":
		value = strings.ToLower(value)
		if value == "" {
			return "", fmt.Errorf("malformed rule %q", line)
		}
		if !validateKeyword(value) {
			// The encoder rejects keywords with characters such as '_'
			return "regexp:" + regexp.QuoteMeta(value), nil
		}
		return "keyword:" + value, nil
	case "DOMAIN-WILDCARD":
		if value == "" || strings.ContainsAny(value, " \t#") {
			return "", fmt.Errorf("malformed rule %q", line)
		}
		return "regexp:" + wildcardToRegexp(value), nil
	}
	if unsupportedRuleTypes[ruleType] {
		return "", fmt.Errorf("%w: %s", errSkipped, ruleType)
	}
	return "", fmt.Errorf("%w: [Warn] unknown rule type %q", errSkipped, ruleType)
}

// convertList reads a ruleset and adds the converted rules to the given set.
// It returns how many rules were skipped, grouped by reason.
func convertList(r io.Reader, isDomainSet bool, rules map[string]bool) (map[string]int, error) {
	convert := convertRuleSetLine
	if isDomainSet {
		convert = convertDomainSetLine
	}

	skipped := make(map[string]int)
	scanner := bufio.NewScanner(r)
	for lineIdx := 1; scanner.Scan(); lineIdx++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rule, err := convert(line)
		if errors.Is(err, errSkipped) {
			skipped[err.Error()]++
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineIdx, err)
		}
		rules[rule] = true
	}
	return skipped, scanner.Err()
}

func buildCategory(category Category, inputDir string) ([]string, error) {
	rules := make(map[string]bool)
	for _, source := range category.Sources {
		file, err := os.Open(filepath.Join(inputDir, filepath.FromSlash(source)+".conf"))
		if err != nil {
			return nil, err
		}
		skipped, err := convertList(file, strings.HasPrefix(source, "domainset/"), rules)
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("error in %q: %w", source, err)
		}
		for _, reason := range slices.Sorted(maps.Keys(skipped)) {
			fmt.Printf("%s: %s (%d)\n", source, reason, skipped[reason])
		}
	}
	if minimum := max(category.Min, 1); len(rules) < minimum {
		return nil, fmt.Errorf("category %q has %d rules, expected at least %d", category.Name, len(rules), minimum)
	}
	return slices.Sorted(maps.Keys(rules)), nil
}

// checkTarget makes sure that a new category never replaces an upstream one,
// and that a merged category still has an upstream one to be merged into.
func checkTarget(category Category, outputDir string) error {
	_, err := os.Stat(filepath.Join(outputDir, category.Name))
	switch {
	case err == nil && !category.Merge:
		return fmt.Errorf("category %q already exists in %q", category.Name, outputDir)
	case errors.Is(err, fs.ErrNotExist) && category.Merge:
		return fmt.Errorf("category %q to merge into does not exist in %q", category.Name, outputDir)
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	}
	return nil
}

func writeCategory(category Category, rules []string, outputDir string) error {
	flags := os.O_CREATE | os.O_WRONLY | os.O_EXCL
	if category.Merge {
		flags = os.O_WRONLY | os.O_APPEND
	}
	file, err := os.OpenFile(filepath.Join(outputDir, category.Name), flags, 0644)
	if err != nil {
		return err
	}
	// The leading newline guards against an upstream file without a trailing one
	_, err = file.WriteString("\n" + strings.Join(rules, "\n") + "\n")
	return errors.Join(err, file.Close())
}

func run(inputDir, outputDir string, categories []Category) error {
	// Convert and check everything first, so that a failure leaves no partial output
	converted := make([][]string, len(categories))
	for i, category := range categories {
		if err := checkTarget(category, outputDir); err != nil {
			return err
		}
		rules, err := buildCategory(category, inputDir)
		if err != nil {
			return err
		}
		converted[i] = rules
	}
	for i, category := range categories {
		if err := writeCategory(category, converted[i], outputDir); err != nil {
			return fmt.Errorf("failed to write category %q: %w", category.Name, err)
		}
		fmt.Printf("category %q: %d rules\n", category.Name, len(converted[i]))
	}
	return nil
}

func main() {
	flag.Parse()
	if err := run(*inputDir, *outputDir, categories); err != nil {
		fmt.Fprintf(os.Stderr, "[Fatal] critical error: %v\n", err)
		os.Exit(1)
	}
}
