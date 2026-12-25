package lines

import "testing"

func TestSpaceGitURL(t *testing.T) {
	cases := map[string]string{
		"https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy": "https://code.srdcloud.cn/DICT-YCG/codefree_crazy",
		"https://user:pass@example.test/repo?ref=main#frag":      "https://example.test/repo",
		"ssh://git@example.test:2222/repo?ref=main#frag":         "ssh://git@example.test:2222/repo",
		"ssh://git:pass@example.test/repo":                       "ssh://git@example.test/repo",
		"git@example.test:repo":                                  "git@example.test:repo",
	}
	for in, want := range cases {
		if got := spaceGitURL(in); got != want {
			t.Errorf("spaceGitURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPluginGitURL(t *testing.T) {
	cases := map[string]string{
		"https://yuzg2@example.test:8443/repo?ref=main#frag": "https://yuzg2@example.test/repo?ref=main#frag",
		"http://example.test/repo":                           "http://example.test/repo",
		"ssh://git@example.test:2222/repo":                   "ssh://git@example.test:2222/repo",
		"  https://example.test/repo  ":                      "https://example.test/repo",
	}
	for in, want := range cases {
		if got := pluginGitURL(in); got != want {
			t.Errorf("pluginGitURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeRemotesDeduplicates(t *testing.T) {
	got := normalizeRemotes([]string{
		"https://a@example.test/repo",
		"https://b@example.test/repo",
		"https://example.test/other",
	}, spaceGitURL)
	if len(got) != 2 || got[0] != "https://example.test/repo" || got[1] != "https://example.test/other" {
		t.Fatalf("got %#v", got)
	}
}
