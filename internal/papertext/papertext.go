// Package papertext extracts bounded text excerpts from uploaded research documents.
package papertext

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func Excerpt(ctx context.Context, path string, limit int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var data []byte
	var err error
	switch strings.ToLower(filepath.Ext(path)) {
	case ".docx":
		return word(path, limit)
	case ".pdf":
		cmd := exec.CommandContext(ctx, "pdftotext", "-f", "1", "-l", "24", "-enc", "UTF-8", path, "-")
		if _, e := exec.LookPath("pdftotext"); e != nil && runtime.GOOS == "darwin" {
			cmd = exec.CommandContext(ctx, "swift", "-e", `import PDFKit
guard let pdf = PDFDocument(url: URL(fileURLWithPath:CommandLine.arguments[1])) else {exit(1)}
for i in 0..<min(pdf.pageCount,24) {print(pdf.page(at:i)?.string ?? "")}`, path)
		}
		out, e := cmd.StdoutPipe()
		if e != nil {
			return "", e
		}
		if e = cmd.Start(); e != nil {
			return "", e
		}
		data, err = io.ReadAll(io.LimitReader(out, 1<<20))
		if len(data) == 1<<20 {
			cancel()
		}
		if e = cmd.Wait(); e != nil && len(data) == 0 {
			return "", e
		}
	case ".tex", ".txt", ".md":
		f, e := os.Open(path)
		if e != nil {
			return "", e
		}
		defer f.Close()
		data, err = io.ReadAll(io.LimitReader(f, 1<<20))
	default:
		return "", errors.New("不支持此文件格式")
	}
	return compact(string(data), limit), err
}

func compact(text string, limit int) string {
	chars := []rune(strings.Join(strings.Fields(text), " "))
	return string(chars[:min(limit, len(chars))])
}

func word(path string, limit int) (string, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer archive.Close()
	f, err := archive.Open("word/document.xml")
	if err != nil {
		return "", err
	}
	defer f.Close()
	d := xml.NewDecoder(io.LimitReader(f, 8<<20))
	var out strings.Builder
	for out.Len() < 4*limit {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if start, ok := tok.(xml.StartElement); ok {
			switch start.Name.Local {
			case "p", "tab", "br":
				out.WriteString(" ")
			case "t":
				var text string
				if err := d.DecodeElement(&text, &start); err != nil {
					return "", err
				}
				out.WriteString(text)
			}
		}
	}
	return compact(out.String(), limit), nil
}
