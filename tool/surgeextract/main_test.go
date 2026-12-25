package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestConvertDomainSetLine(t *testing.T) {
	tests := []struct {
		line, want string
		skipped    bool
	}{
		{line: "example.com", want: "full:example.com"},
		{line: ".Example.com", want: "domain:example.com"},
		{line: "a_b.example.com", skipped: true},
		{line: "-a.example.com", skipped: true},
		{line: "a..example.com", skipped: true},
		{line: "7h15.ru1353t.1s.m4d3.by.5ukk4w.skk.moe", skipped: true},
		{line: "latency-test.skk.moe", want: "full:latency-test.skk.moe"},
	}
	for _, tt := range tests {
		got, err := convertDomainSetLine(tt.line)
		if got != tt.want || errors.Is(err, errSkipped) != tt.skipped || (err != nil && !tt.skipped) {
			t.Errorf("convertDomainSetLine(%q) = %q, %v", tt.line, got, err)
		}
	}
}

func TestConvertRuleSetLine(t *testing.T) {
	tests := []struct {
		line, want       string
		skipped, failure bool
	}{
		{line: "DOMAIN,example.com", want: "full:example.com"},
		{line: "DOMAIN-SUFFIX,ai", want: "domain:ai"},
		{line: "DOMAIN-SUFFIX,example.com,extended-matching", want: "domain:example.com"},
		{line: "DOMAIN-KEYWORD,Example-", want: "keyword:example-"},
		{line: "DOMAIN-KEYWORD,_vmind.example.com", want: `regexp:_vmind\.example\.com`},
		{line: "DOMAIN-WILDCARD,cdn-?.*.example.com", want: `regexp:^cdn-.\..*\.example\.com$`},
		{line: "DOMAIN,this_ruleset_is_made_by_sukkaw.ruleset.skk.moe", skipped: true},
		{line: "IP-CIDR,192.0.2.0/24,no-resolve", skipped: true},
		{line: "PROCESS-NAME,example", skipped: true},
		{line: "AND,((DOMAIN,example.com), (DEST-PORT,443))", skipped: true},
		{line: "DOMAIN-KEYWORD,", failure: true},
		{line: "DOMAIN-UNKNOWN,example.com", skipped: true},
		{line: "<html>", failure: true},
	}
	for _, tt := range tests {
		got, err := convertRuleSetLine(tt.line)
		if got != tt.want || errors.Is(err, errSkipped) != tt.skipped || (err != nil) != (tt.skipped || tt.failure) {
			t.Errorf("convertRuleSetLine(%q) = %q, %v", tt.line, got, err)
		}
	}
}

func TestWildcardToRegexp(t *testing.T) {
	re := regexp.MustCompile(wildcardToRegexp("*.img?.example.com"))
	for domain, want := range map[string]bool{
		"a.img1.example.com":    true,
		"a.b.img1.example.com":  true,
		"a.img.example.com":     false,
		"a.img12.example.com":   false,
		"a.img1.example.com.cn": false,
		"a.img1.examplexcom":    false,
	} {
		if got := re.MatchString(domain); got != want {
			t.Errorf("match %q = %v, want %v", domain, got, want)
		}
	}
}

func TestRun(t *testing.T) {
	merged := Category{Name: "merged", Sources: []string{"non_ip/merged"}, Merge: true}
	fresh := Category{Name: "fresh", Sources: []string{"domainset/fresh", "non_ip/fresh"}}
	valid := map[string]string{
		"domainset/fresh.conf": "# comment\n.b.com\n\na.com\n",
		"non_ip/fresh.conf":    "DOMAIN,a.com\nDOMAIN-KEYWORD,c\n",
		"non_ip/merged.conf":   "DOMAIN-SUFFIX,new.com\n",
	}
	tests := []struct {
		name       string
		categories []Category
		input      map[string]string // Overrides valid; an empty value removes the file
		output     map[string]string
		want       map[string]string
		wantErr    string
	}{
		{
			name:       "success",
			categories: []Category{fresh, merged},
			output:     map[string]string{"merged": "old.com"},
			want: map[string]string{
				"fresh":  "\ndomain:b.com\nfull:a.com\nkeyword:c\n",
				"merged": "old.com\ndomain:new.com\n",
			},
		},
		{
			name:       "name conflict",
			categories: []Category{merged, fresh},
			output:     map[string]string{"merged": "old.com", "fresh": "upstream.com"},
			want:       map[string]string{"merged": "old.com", "fresh": "upstream.com"},
			wantErr:    "already exists",
		},
		{
			name:       "merge target missing",
			categories: []Category{merged},
			wantErr:    "does not exist",
		},
		{
			name:       "source missing",
			categories: []Category{merged, fresh},
			input:      map[string]string{"non_ip/fresh.conf": ""},
			output:     map[string]string{"merged": "old.com"},
			want:       map[string]string{"merged": "old.com"},
			wantErr:    "fresh.conf",
		},
		{
			name:       "source without rules",
			categories: []Category{merged},
			input:      map[string]string{"non_ip/merged.conf": "# comment\n"},
			output:     map[string]string{"merged": "old.com"},
			want:       map[string]string{"merged": "old.com"},
			wantErr:    "has 0 rules",
		},
		{
			name:       "too few rules",
			categories: []Category{{Name: "fresh", Sources: fresh.Sources, Min: 4}},
			wantErr:    "has 3 rules, expected at least 4",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, output := t.TempDir(), t.TempDir()
			for _, files := range []map[string]string{valid, tt.input} {
				for name, content := range files {
					writeTestFile(t, filepath.Join(input, name), content)
				}
			}
			for name, content := range tt.output {
				writeTestFile(t, filepath.Join(output, name), content)
			}

			err := run(input, output, tt.categories)
			if tt.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}

			entries, err := os.ReadDir(output)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != len(tt.want) {
				t.Errorf("got %d output files, want %d", len(entries), len(tt.want))
			}
			for name, want := range tt.want {
				got, err := os.ReadFile(filepath.Join(output, name))
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != want {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}
		})
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if content == "" {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
