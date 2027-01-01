package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testConfig = `{
	"cn_lists": ["geolocation-cn"],
	"non_cn_lists": ["geolocation-!cn"],
	"owner_exclude_prefixes": ["geolocation-"],
	"lists": [
		{"name": "non_ip/domestic", "min": 1, "rules": [{"target": "geolocation-cn"}]},
		{"name": "domainset/cdn_cn", "min": 1, "rules": [{"target": "vendor", "attr": "cn"}]},
		{"name": "domainset/download", "min": 1, "source": "domainset/download.conf", "rules": [
			{"section": ["Mirrors"], "target": "dev"},
			{"owner": true},
			{"section": ["(none)"], "match": "^s3\\.", "target": "geolocation-!cn", "attr": "static"}
		]}
	]
}`

func setup(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	*dataPath, *listPath, *sourcePath = filepath.Join(dir, "data"), filepath.Join(dir, "List"), filepath.Join(dir, "Source")
	*configPath, *reportPath = filepath.Join(dir, "config.json"), ""
	return dir
}

func testFiles() map[string]string {
	return map[string]string{
		"config.json":          testConfig,
		"data/geolocation-cn":  "site.cn\n",
		"data/geolocation-!cn": "include:vendor\ninclude:dev\nforeign.com\n",
		"data/vendor":          "vendor.com\n",
		"data/dev":             "dev.com\n",
		"List/non_ip/domestic.conf": "# comment\nDOMAIN,this_ruleset_is_made_by_sukkaw.ruleset.skk.moe\n" +
			"DOMAIN-SUFFIX,new.cn\nDOMAIN-SUFFIX,a.site.cn\nDOMAIN-SUFFIX,x.foreign.com\nDOMAIN-KEYWORD,wide\n" +
			"DOMAIN-WILDCARD,img?.w.cn\nDOMAIN-SUFFIX,cn\nPROCESS-NAME,foo\nDOMAIN,bad_name.cn\n",
		"List/domainset/cdn_cn.conf":     ".cdn.vendor.com\n",
		"List/domainset/download.conf":   "mirror.org\n.dl.vendor.com\ns3.store.com\ns3.new.cn\nwhat.org\n",
		"Source/domainset/download.conf": "# >> Mirrors\nmirror.org # note\n# >> Other\nwhat.org\n.dl.vendor.com\n",
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "data", name))
	if err != nil {
		t.Fatal(err)
	}
	_, added, _ := strings.Cut(string(b), "(AGPL-3.0)\n")
	return added
}

func TestMerge(t *testing.T) {
	dir := setup(t, testFiles())
	if err := run(); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"geolocation-cn":  "domain:new.cn\nregexp:^img.\\.w\\.cn$\n",
		"vendor":          "domain:cdn.vendor.com @cn\n",
		"dev":             "full:mirror.org\n",
		"geolocation-!cn": "full:s3.store.com @static\n", // s3.new.cn contradicts new.cn added before
	} {
		if got := read(t, dir, name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestAbortWithoutWriting(t *testing.T) {
	for name, change := range map[string]func(map[string]string){
		"list too short": func(f map[string]string) { f["List/domainset/download.conf"] = "# empty\n" },
		"list missing":   func(f map[string]string) { delete(f, "List/domainset/download.conf") },
		"source missing": func(f map[string]string) { delete(f, "Source/domainset/download.conf") },
		"target missing": func(f map[string]string) {
			delete(f, "data/dev")
			f["data/geolocation-!cn"] = "include:vendor\n"
		},
	} {
		t.Run(name, func(t *testing.T) {
			files := testFiles()
			change(files)
			dir := setup(t, files)
			if err := run(); err == nil {
				t.Fatal("expected an error")
			}
			if got := read(t, dir, "geolocation-cn"); got != "" {
				t.Errorf("data was modified: %q", got)
			}
		})
	}
}
