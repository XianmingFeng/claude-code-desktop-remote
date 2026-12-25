package cdp

import "testing"

func TestThirdPartyCodePage(t *testing.T) {
	for url, want := range map[string]bool{
		"app://localhost/epitaxy":                          true,
		"app://localhost/epitaxy/local_123":                true,
		"app://localhost/epitaxy/?a=2#tab":                 true,
		"app://localhost/epitaxy#start":                    true,
		"app://localhost/epitaxy-other":                    false,
		"app://localhost/":                                 false,
		"app://localhost/settings":                         false,
		"app://localhost.example/epitaxy":                  false,
		"https://example.org/?url=app://localhost/epitaxy": false,
		"app://localhost@other/epitaxy":                    false,
	} {
		if isThirdPartyCodePage(url) != want {
			t.Errorf("unexpected match for %s", url)
		}
	}
}
