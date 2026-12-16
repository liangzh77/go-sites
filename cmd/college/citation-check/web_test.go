package citation

import (
	"bytes"
	"io/fs"
	"testing"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

func TestCitationWebAccountBarAssetsInSync(t *testing.T) {
	css, err := fs.ReadFile(assets, "web/account-bar.css")
	if err != nil {
		t.Fatalf("read web/account-bar.css: %v", err)
	}
	if !bytes.Equal(css, collegehub.AccountBarCSS()) {
		t.Fatalf("cmd/college/citation-check/web/account-bar.css drifted from internal/collegehub/assets/account-bar.css")
	}

	js, err := fs.ReadFile(assets, "web/account-bar.js")
	if err != nil {
		t.Fatalf("read web/account-bar.js: %v", err)
	}
	if !bytes.Equal(js, collegehub.AccountBarJS()) {
		t.Fatalf("cmd/college/citation-check/web/account-bar.js drifted from internal/collegehub/assets/account-bar.js")
	}
}
