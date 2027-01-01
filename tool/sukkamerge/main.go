// Command sukkamerge merges the domain lists built by SukkaW/Surge into the
// matching categories of a domain-list-community style data directory.
//
// The mapping lives in tasks/sukka.json. For every domain the first matching
// rule decides the target category. Domains which are already covered by the
// target, which contradict an existing CN / non-CN category, or which no rule
// can classify are not written.
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	dataPath   = flag.String("datapath", "", "Path to the data directory to be updated in place")
	listPath   = flag.String("listpath", "", "Path to the 'List' directory of the built rulesets")
	sourcePath = flag.String("sourcepath", "", "Path to the 'Source' directory of SukkaW/Surge")
	configPath = flag.String("config", "./tasks/sukka.json", "Path to the mapping config")
	reportPath = flag.String("report", "", "Write the decision for every rule to this CSV file (optional)")
)

const (
	actAdd          = "add"
	actCovered      = "covered"
	actConflictCN   = "skip: already in a CN category"
	actConflictNCN  = "skip: already in a non-CN category"
	actTLD          = "skip: bare TLD"
	actKeyword      = "skip: keyword too broad"
	actInvalid      = "skip: invalid domain"
	actListed       = "skip: listed in config"
	actUnclassified = "skip: unclassified"

	sectionNone = "(none)" // the domain is generated, i.e. absent from the source file
	watermark   = "this_ruleset_is_made_by_sukkaw"
)

// Rule selects a target for the domains meeting all of its conditions.
type Rule struct {
	Section []string `json:"section"`
	Match   string   `json:"match"`
	InList  string   `json:"in_list"`
	Target  string   `json:"target"`
	Owner   bool     `json:"owner"` // target the most specific category having the domain
	Attr    string   `json:"attr"`  // mark the domain, which is then written even if covered

	re     *regexp.Regexp
	inList *matcher
}

type ListConfig struct {
	Name     string   `json:"name"`
	Min      int      `json:"min"` // abort if the list has fewer domain rules
	Keywords bool     `json:"keywords"`
	Skip     []string `json:"skip"`
	Source   string   `json:"source"`
	Rules    []*Rule  `json:"rules"`
}

type Config struct {
	CNLists              []string      `json:"cn_lists"`
	NonCNLists           []string      `json:"non_cn_lists"`
	OwnerExclude         []string      `json:"owner_exclude"`
	OwnerExcludePrefixes []string      `json:"owner_exclude_prefixes"`
	Ignored              []string      `json:"ignored"`
	Lists                []*ListConfig `json:"lists"`
}

type entry struct {
	typ, value string
	attrs      []string
}

type inclusion struct {
	source    string
	must, ban []string
}

type list struct {
	entries    []entry
	inclusions []inclusion
}

// matcher answers whether a rule is fully covered by a set of entries.
type matcher struct {
	domains, fulls map[string]bool
	keywords       []string
	regexps        []*regexp.Regexp
	regexpSrc      map[string]bool
}

func newMatcher() *matcher {
	return &matcher{domains: map[string]bool{}, fulls: map[string]bool{}, regexpSrc: map[string]bool{}}
}

func (m *matcher) add(typ, value string) error {
	switch typ {
	case "domain":
		m.domains[value] = true
	case "full":
		m.fulls[value] = true
	case "keyword":
		m.keywords = append(m.keywords, value)
	case "regexp":
		if m.regexpSrc[value] {
			return nil
		}
		re, err := regexp.Compile(value)
		if err != nil {
			return err
		}
		m.regexpSrc[value] = true
		m.regexps = append(m.regexps, re)
	}
	return nil
}

func (m *matcher) covers(typ, value string) bool {
	switch typ {
	case "regexp":
		return m.regexpSrc[value]
	case "keyword":
		return slices.ContainsFunc(m.keywords, func(k string) bool { return strings.Contains(value, k) })
	}
	for d, ok := value, true; ok; _, d, ok = strings.Cut(d, ".") {
		if m.domains[d] {
			return true
		}
	}
	if slices.ContainsFunc(m.keywords, func(k string) bool { return strings.Contains(value, k) }) {
		return true
	}
	return typ == "full" && (m.fulls[value] ||
		slices.ContainsFunc(m.regexps, func(re *regexp.Regexp) bool { return re.MatchString(value) }))
}

type merger struct {
	cfg      *Config
	lists    map[string]*list
	matchers map[string]*matcher
	owners   map[string][]string // "type:value" -> categories
	cn, ncn  *matcher
	inCN     map[string]bool // categories feeding the CN lists
	inNCN    map[string]bool // categories feeding the non-CN lists
	added    map[string][]string
	report   [][]string
}

func readLines(file string, fn func(string) error) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			if err := fn(line); err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
		}
	}
	return scanner.Err()
}

func (m *merger) list(name string) *list {
	if m.lists[name] == nil {
		m.lists[name] = new(list)
	}
	return m.lists[name]
}

func (m *merger) loadData(dir string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := strings.ToLower(f.Name())
		l := m.list(name)
		err := readLines(filepath.Join(dir, f.Name()), func(line string) error {
			line, _, _ = strings.Cut(line, "#")
			parts := strings.Fields(line)
			if len(parts) == 0 {
				return nil
			}
			typ, value, ok := strings.Cut(parts[0], ":")
			if !ok {
				typ, value = "domain", typ
			}
			var attrs, affs []string
			for _, p := range parts[1:] {
				switch p[0] {
				case '@':
					attrs = append(attrs, strings.ToLower(p[1:]))
				case '&':
					affs = append(affs, strings.ToLower(p[1:]))
				}
			}
			if typ == "include" {
				inc := inclusion{source: strings.ToLower(value)}
				for _, a := range attrs {
					if ban, ok := strings.CutPrefix(a, "-"); ok {
						inc.ban = append(inc.ban, ban)
					} else {
						inc.must = append(inc.must, a)
					}
				}
				l.inclusions = append(l.inclusions, inc)
				return nil
			}
			if typ != "regexp" {
				value = strings.ToLower(value)
			}
			e := entry{typ, value, attrs}
			for _, n := range append(affs, name) {
				nl := m.list(n)
				nl.entries = append(nl.entries, e)
				if typ == "domain" || typ == "full" {
					m.owners[typ+":"+value] = append(m.owners[typ+":"+value], n)
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// resolve returns all entries of a category including the inherited ones.
func (m *merger) resolve(name string, stack []string) ([]entry, error) {
	l := m.lists[name]
	if l == nil {
		return nil, fmt.Errorf("category %q not found", name)
	}
	if slices.Contains(stack, name) {
		return nil, fmt.Errorf("circular inclusion in %q", name)
	}
	out := slices.Clone(l.entries)
	for _, inc := range l.inclusions {
		sub, err := m.resolve(inc.source, append(stack, name))
		if err != nil {
			return nil, err
		}
		for _, e := range sub {
			has := func(a string) bool { return slices.Contains(e.attrs, a) }
			if !slices.ContainsFunc(inc.must, func(a string) bool { return !has(a) }) && !slices.ContainsFunc(inc.ban, has) {
				out = append(out, e)
			}
		}
	}
	return out, nil
}

func (m *merger) matcherOf(names ...string) (*matcher, error) {
	key := strings.Join(names, "+")
	if mt := m.matchers[key]; mt != nil {
		return mt, nil
	}
	mt := newMatcher()
	for _, name := range names {
		entries, err := m.resolve(name, nil)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if err := mt.add(e.typ, e.value); err != nil {
				return nil, err
			}
		}
	}
	m.matchers[key] = mt
	return mt, nil
}

// closure returns the given categories and everything they include.
func (m *merger) closure(names []string) map[string]bool {
	seen := map[string]bool{}
	for queue := slices.Clone(names); len(queue) > 0; queue = queue[1:] {
		if seen[queue[0]] || m.lists[queue[0]] == nil {
			continue
		}
		seen[queue[0]] = true
		for _, inc := range m.lists[queue[0]].inclusions {
			queue = append(queue, inc.source)
		}
	}
	return seen
}

// ownerOf finds the most specific category which has the domain or its closest parent.
func (m *merger) ownerOf(typ, value string) string {
	best := func(key string) string {
		var names []string
		for _, n := range m.owners[key] {
			if !slices.Contains(m.cfg.OwnerExclude, n) &&
				!slices.ContainsFunc(m.cfg.OwnerExcludePrefixes, func(p string) bool { return strings.HasPrefix(n, p) }) {
				names = append(names, n)
			}
		}
		if len(names) == 0 {
			return ""
		}
		return slices.MinFunc(names, func(a, b string) int {
			ca, cb := strings.HasPrefix(a, "category-"), strings.HasPrefix(b, "category-")
			if ca != cb {
				if cb {
					return -1
				}
				return 1
			}
			if d := len(m.lists[a].entries) - len(m.lists[b].entries); d != 0 {
				return d
			}
			return strings.Compare(a, b)
		})
	}
	if typ == "full" {
		if o := best("full:" + value); o != "" {
			return o
		}
	}
	for d, ok := value, true; ok; _, d, ok = strings.Cut(d, ".") {
		if o := best("domain:" + d); o != "" {
			return o
		}
	}
	return ""
}

// parseRule converts a Surge rule. Rules which are not about domains return ok == false.
func parseRule(line string, domainset bool) (typ, value string, ok bool) {
	if line == "" || line[0] == '#' {
		return "", "", false
	}
	if domainset {
		line, _, _ = strings.Cut(line, "#")
		line = strings.ToLower(strings.TrimSpace(line))
		if d, isSuffix := strings.CutPrefix(line, "."); isSuffix {
			return "domain", d, d != ""
		}
		return "full", line, line != "" && !strings.HasPrefix(line, watermark)
	}
	parts := strings.SplitN(line, ",", 3)
	if len(parts) < 2 {
		return "", "", false
	}
	value, _, _ = strings.Cut(parts[1], "#")
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" || strings.HasPrefix(value, watermark) {
		return "", "", false
	}
	switch parts[0] {
	case "DOMAIN":
		return "full", value, true
	case "DOMAIN-SUFFIX":
		return "domain", value, true
	case "DOMAIN-KEYWORD":
		return "keyword", value, true
	case "DOMAIN-WILDCARD":
		return "wildcard", value, true
	}
	return "", "", false
}

func wildcardToRegexp(w string) string {
	return "^" + strings.NewReplacer(`\*`, `.*`, `\?`, `.`).Replace(regexp.QuoteMeta(w)) + "$"
}

var validDomain = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

func (m *merger) readList(name string) ([]entry, error) {
	var out []entry
	err := readLines(filepath.Join(*listPath, name+".conf"), func(line string) error {
		if typ, value, ok := parseRule(line, strings.HasPrefix(name, "domainset/")); ok {
			out = append(out, entry{typ: typ, value: value})
		}
		return nil
	})
	return out, err
}

// readSections maps the rules of a source file to the "# >> Section" they are in.
func readSections(file string, domainset bool) (map[string]string, error) {
	sections, current := map[string]string{}, sectionNone
	err := readLines(file, func(line string) error {
		if s, ok := strings.CutPrefix(line, "# >>"); ok {
			current = strings.TrimSpace(s)
		} else if typ, value, ok := parseRule(line, domainset); ok {
			sections[typ+":"+value] = current
		}
		return nil
	})
	return sections, err
}

func (m *merger) classify(rules []*Rule, e entry, section string) (target, attr string) {
	for _, r := range rules {
		if len(r.Section) > 0 && !slices.Contains(r.Section, section) ||
			r.re != nil && !r.re.MatchString(e.value) ||
			r.inList != nil && !r.inList.covers(e.typ, e.value) {
			continue
		}
		if !r.Owner {
			return r.Target, r.Attr
		}
		typ := e.typ
		if typ == "wildcard" {
			typ = "full"
		}
		if o := m.ownerOf(typ, e.value); o != "" {
			return o, r.Attr
		}
	}
	return "", ""
}

func (m *merger) decide(lc *ListConfig, e entry, target, attr string) (action, rule string, err error) {
	typ, value := e.typ, e.value
	if typ == "wildcard" {
		typ, value = "regexp", wildcardToRegexp(value)
	}
	rule = typ + ":" + value
	switch {
	case slices.Contains(lc.Skip, value):
		return actListed, rule, nil
	case target == "":
		return actUnclassified, rule, nil
	case typ == "keyword" && !lc.Keywords:
		return actKeyword, rule, nil
	case (typ == "domain" || typ == "full") && (len(value) > 253 || !validDomain.MatchString(value)):
		return actInvalid, rule, nil
	case typ == "domain" && !strings.Contains(value, ".") && target != "private":
		return actTLD, rule, nil
	}
	mt, err := m.matcherOf(target)
	if err != nil {
		return "", "", err
	}
	switch {
	case attr == "" && mt.covers(typ, value):
		return actCovered, rule, nil
	case attr != "cn" && m.inNCN[target] && m.cn.covers(typ, value):
		return actConflictCN, rule, nil
	case m.inCN[target] && m.ncn.covers(typ, value):
		return actConflictNCN, rule, nil
	}
	if attr != "" {
		rule += " @" + attr
	}
	// Keep the sets current so that later lists are checked against this rule too.
	sets := []*matcher{mt}
	if m.inCN[target] {
		sets = append(sets, m.cn)
	}
	if m.inNCN[target] {
		sets = append(sets, m.ncn)
	}
	for _, s := range sets {
		if err := s.add(typ, value); err != nil {
			return "", "", err
		}
	}
	return actAdd, rule, nil
}

func (m *merger) process(lc *ListConfig) error {
	entries, err := m.readList(lc.Name)
	if err != nil {
		return err
	}
	if len(entries) < lc.Min {
		return fmt.Errorf("%s has only %d domain rules, expected at least %d", lc.Name, len(entries), lc.Min)
	}
	var sections map[string]string
	if lc.Source != "" {
		sections, err = readSections(filepath.Join(*sourcePath, lc.Source), strings.HasPrefix(lc.Name, "domainset/"))
		if err != nil {
			return err
		}
	}
	stats := map[string]int{}
	for _, e := range entries {
		section := sectionNone
		if s, ok := sections[e.typ+":"+e.value]; ok {
			section = s
		}
		target, attr := m.classify(lc.Rules, e, section)
		action, rule, err := m.decide(lc, e, target, attr)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", lc.Name, e.value, err)
		}
		stats[action]++
		if action == actAdd {
			m.added[target] = append(m.added[target], rule)
		}
		if action == actUnclassified {
			fmt.Printf("[Warn] %s: unclassified %s (section %q)\n", lc.Name, rule, section)
		}
		m.report = append(m.report, []string{lc.Name, e.typ, e.value, target, action, rule})
	}
	fmt.Printf("%s: %d rules", lc.Name, len(entries))
	for _, a := range slices.Sorted(maps.Keys(stats)) {
		fmt.Printf(", %s=%d", a, stats[a])
	}
	fmt.Println()
	return nil
}

// prepareLists compiles the rules, checks their targets and warns about lists
// the config does not know yet.
func (m *merger) prepareLists() error {
	files, err := filepath.Glob(filepath.Join(*listPath, "*", "*.conf"))
	if err != nil {
		return err
	}
	var names []string
	for _, f := range files {
		name := path.Join(filepath.Base(filepath.Dir(f)), strings.TrimSuffix(filepath.Base(f), ".conf"))
		if !strings.HasPrefix(name, "ip/") {
			names = append(names, name)
		}
	}
	matches := func(pattern, name string) bool { ok, _ := path.Match(pattern, name); return ok }
	known := map[string]bool{}
	for _, lc := range m.cfg.Lists {
		if len(lc.Rules) == 0 {
			return fmt.Errorf("list %q has no rules", lc.Name)
		}
		for _, r := range lc.Rules {
			if r.Match != "" {
				if r.re, err = regexp.Compile(r.Match); err != nil {
					return err
				}
			}
			if r.InList != "" {
				entries, err := m.readList(r.InList)
				if err != nil {
					return err
				}
				r.inList = newMatcher()
				for _, e := range entries {
					if e.typ == "domain" || e.typ == "full" {
						r.inList.add(e.typ, e.value)
					}
				}
			}
			if !r.Owner && m.lists[r.Target] == nil {
				return fmt.Errorf("list %q: target category %q not found", lc.Name, r.Target)
			}
		}
		known[lc.Name] = true
	}
	for _, name := range names {
		if !known[name] && !slices.ContainsFunc(m.cfg.Ignored, func(p string) bool { return matches(p, name) }) {
			fmt.Printf("[Warn] list %q is not in the config and is not merged\n", name)
		}
	}
	return nil
}

func (m *merger) write() error {
	for _, target := range slices.Sorted(maps.Keys(m.added)) {
		rules := m.added[target]
		slices.Sort(rules)
		rules = slices.Compact(rules)
		f, err := os.OpenFile(filepath.Join(*dataPath, target), os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(f, "\n# Merged from SukkaW/Surge (AGPL-3.0)\n%s\n", strings.Join(rules, "\n"))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		fmt.Printf("%s: %d rules added\n", target, len(rules))
	}
	return nil
}

func (m *merger) writeReport() error {
	f, err := os.Create(*reportPath)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"list", "type", "value", "target", "action", "rule"})
	return w.WriteAll(m.report)
}

func run() error {
	b, err := os.ReadFile(*configPath)
	if err != nil {
		return err
	}
	m := &merger{
		cfg: new(Config), lists: map[string]*list{}, matchers: map[string]*matcher{},
		owners: map[string][]string{}, added: map[string][]string{},
	}
	if err := json.Unmarshal(b, m.cfg); err != nil {
		return fmt.Errorf("%s: %w", *configPath, err)
	}
	if err := m.loadData(*dataPath); err != nil {
		return err
	}
	if m.cn, err = m.matcherOf(m.cfg.CNLists...); err != nil {
		return err
	}
	if m.ncn, err = m.matcherOf(m.cfg.NonCNLists...); err != nil {
		return err
	}
	m.inCN, m.inNCN = m.closure(m.cfg.CNLists), m.closure(m.cfg.NonCNLists)
	if err := m.prepareLists(); err != nil {
		return err
	}
	for _, lc := range m.cfg.Lists {
		if err := m.process(lc); err != nil {
			return err
		}
	}
	if *reportPath != "" {
		if err := m.writeReport(); err != nil {
			return err
		}
	}
	return m.write() // nothing is written unless every list has been processed
}

func main() {
	flag.Parse()
	if err := run(); err != nil {
		fmt.Printf("[Fatal] sukkamerge: %v\n", err)
		os.Exit(1)
	}
}
