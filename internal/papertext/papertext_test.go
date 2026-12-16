package papertext

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestExcerpt(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "research.docx")
	f, err := os.Create(doc)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	part, err := z.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write([]byte(`<document xmlns:w="urn:word"><w:p><w:t>水</w:t><w:t>循环</w:t></w:p><w:p><w:t>研究与数据</w:t></w:p></document>`)); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Excerpt(t.Context(), doc, 6); err != nil || s != "水循环 研究" {
		t.Fatalf("docx: %q %v", s, err)
	}
	tex := filepath.Join(dir, "main.tex")
	if err = os.WriteFile(tex, []byte("  示例 \n  paper  "), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := Excerpt(t.Context(), tex, 10); err != nil || s != "示例 paper" {
		t.Fatalf("tex: %q %v", s, err)
	}
}
