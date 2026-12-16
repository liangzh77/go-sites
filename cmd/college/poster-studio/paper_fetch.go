package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	maxDownloadBytes  = 90 << 20  // 90 MB single download cap
	maxExtractedBytes = 160 << 20 // 160 MB total extracted archive cap
	maxExtractedFiles = 1200
)

type allowedProxyAddrKey struct{}

type safeExternalRoundTripper struct {
	base    *http.Transport
	proxyFn func(*http.Request) (*url.URL, error)
}

func validateExternalTargetURL(ctx context.Context, u *url.URL) error {
	if u == nil {
		return errors.New("空的请求 URL")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("不支持的协议 (%s)", u.Scheme)
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		return errors.New("缺少目标主机名")
	}
	lowerHost := strings.TrimSuffix(strings.ToLower(host), ".")
	if lowerHost == "localhost" ||
		strings.HasSuffix(lowerHost, ".localhost") ||
		strings.HasSuffix(lowerHost, ".local") ||
		strings.HasSuffix(lowerHost, ".internal") {
		return fmt.Errorf("拒绝访问内网或本地地址 (%s)", host)
	}
	if ip := net.ParseIP(host); ip != nil {
		if isBlockedIP(ip) {
			return fmt.Errorf("拒绝访问内网或本地地址 (%s)", host)
		}
		return nil
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(lookupCtx, host)
	if err != nil || len(ips) == 0 {
		return fmt.Errorf("无法解析目标域名 (%s): %w", host, err)
	}
	for _, ipAddr := range ips {
		if isBlockedIP(ipAddr.IP) {
			return fmt.Errorf("拒绝访问内网或本地地址 (%s)", host)
		}
	}
	return nil
}

func proxyDialAddr(u *url.URL) string {
	if u == nil {
		return ""
	}
	h := u.Hostname()
	if h == "" {
		return ""
	}
	p := u.Port()
	if p == "" {
		switch strings.ToLower(u.Scheme) {
		case "https":
			p = "443"
		case "socks5", "socks5h":
			p = "1080"
		default:
			p = "80"
		}
	}
	return net.JoinHostPort(h, p)
}

func (rt *safeExternalRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := validateExternalTargetURL(req.Context(), req.URL); err != nil {
		return nil, err
	}
	if rt.proxyFn != nil {
		if pURL, err := rt.proxyFn(req); err == nil && pURL != nil {
			if addr := proxyDialAddr(pURL); addr != "" {
				ctx := context.WithValue(req.Context(), allowedProxyAddrKey{}, addr)
				req = req.WithContext(ctx)
			}
		}
	}
	return rt.base.RoundTrip(req)
}

// newSafeExternalHTTPClient blocks connections to loopback, link-local, and RFC1918 private IPs to prevent SSRF,
// while permitting outbound connections through an operator-configured local HTTP/HTTPS/SOCKS proxy (e.g. 127.0.0.1:7897).
func newSafeExternalHTTPClient(timeout time.Duration) *http.Client {
	return newSafeExternalHTTPClientWithProxy(timeout, http.ProxyFromEnvironment)
}

func newSafeExternalHTTPClientWithProxy(timeout time.Duration, proxyFn func(*http.Request) (*url.URL, error)) *http.Client {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	tr := &http.Transport{
		Proxy: proxyFn,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if allowedProxy, _ := ctx.Value(allowedProxyAddrKey{}).(string); allowedProxy != "" && strings.EqualFold(addr, allowedProxy) {
				return dialer.DialContext(ctx, network, addr)
			}
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("unable to resolve host %s", host)
			}
			for _, ipAddr := range ips {
				if isBlockedIP(ipAddr.IP) {
					return nil, fmt.Errorf("拒绝访问内网或本地地址 (%s)", host)
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: &safeExternalRoundTripper{base: tr, proxyFn: proxyFn},
	}
}

func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	// Cloud metadata range 169.254.0.0/16 is covered by IsLinkLocalUnicast, also guard CGNAT 100.64.0.0/10
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 100 && (ip4[1]&0xc0) == 64 {
			return true
		}
		if ip4[0] == 0 {
			return true
		}
	}
	return false
}

func PreparePaperInput(ctx context.Context, job *ClaimedJob, jobDir string, tr Transport, logFn func(string)) error {
	return preparePaperInput(ctx, job, jobDir, tr, logFn, true)
}

func preparePaperInput(ctx context.Context, job *ClaimedJob, jobDir string, tr Transport, logFn func(string), renderPages bool) error {
	inputDir := filepath.Join(jobDir, "input")
	paperSrcDir := filepath.Join(inputDir, "paper_src")
	if err := os.MkdirAll(inputDir, 0o755); err != nil {
		return err
	}

	// If revising an existing version and input already exists in repo/worktree or isn't needed, only fetch if missing
	if job.ActionType == "revise" {
		if hasAnyFiles(inputDir) {
			return nil
		}
	}

	switch job.InputKind {
	case "arxiv":
		id := strings.TrimSpace(job.ArxivID)
		if id == "" {
			_, parsedID, _, err := ParsePaperLink(job.PaperURL)
			if err != nil || parsedID == "" {
				return errors.New("无效的 arXiv 编号")
			}
			id = parsedID
		}
		client := newSafeExternalHTTPClient(3 * time.Minute)

		// 1. Try downloading official LaTeX e-print source bundle first
		eprintURL := "https://arxiv.org/e-print/" + url.PathEscape(id)
		logFn(fmt.Sprintf("[input] 正在从 arXiv 拉取论文源码包 (%s)...", eprintURL))
		eprintTmp := filepath.Join(inputDir, "arxiv_eprint.bin")
		gotTexSrc := false
		if err := downloadExternalFile(ctx, client, eprintURL, eprintTmp); err == nil {
			if unpackErr := unpackArxivEprint(eprintTmp, paperSrcDir, filepath.Join(inputDir, "paper.pdf")); unpackErr == nil {
				if hasAnyFiles(paperSrcDir) {
					gotTexSrc = true
					logFn("[input] 已成功解包 arXiv 官方 LaTeX 源码与原图素材")
				}
			}
			_ = os.Remove(eprintTmp)
		}

		// 2. Also download PDF if not already present (either primary fallback or visual reference)
		pdfDst := filepath.Join(inputDir, "paper.pdf")
		if _, err := os.Stat(pdfDst); os.IsNotExist(err) {
			pdfURL := "https://arxiv.org/pdf/" + url.PathEscape(id) + ".pdf"
			logFn(fmt.Sprintf("[input] 正在下载 arXiv PDF (%s)...", pdfURL))
			if err := downloadExternalFile(ctx, client, pdfURL, pdfDst); err != nil && !gotTexSrc {
				return fmt.Errorf("无法从 arXiv 下载论文源码或 PDF (%s): %w", id, err)
			}
		}
		if !gotTexSrc {
			if err := ensureValidPDF(pdfDst); err != nil {
				return fmt.Errorf("arXiv 返回的文件不是有效 PDF: %w", err)
			}
			if renderPages {
				renderPDFPagesForAgent(ctx, pdfDst, filepath.Join(inputDir, "pdf_pages"), logFn)
			}
		}
		return nil

	case "pdf_url":
		client := newSafeExternalHTTPClient(3 * time.Minute)
		pdfDst := filepath.Join(inputDir, "paper.pdf")
		logFn(fmt.Sprintf("[input] 正在下载论文 PDF (%s)...", job.PaperURL))
		if err := downloadExternalFile(ctx, client, job.PaperURL, pdfDst); err != nil {
			return fmt.Errorf("下载论文 PDF 失败: %w", err)
		}
		if err := ensureValidPDF(pdfDst); err != nil {
			return err
		}
		if renderPages {
			renderPDFPagesForAgent(ctx, pdfDst, filepath.Join(inputDir, "pdf_pages"), logFn)
		}
		return nil

	case "upload_pdf":
		pdfDst := filepath.Join(inputDir, "paper.pdf")
		logFn("[input] 正在获取上传的论文 PDF...")
		if err := tr.FetchInput(ctx, job.JobID, job.InputFileRel, pdfDst); err != nil {
			return fmt.Errorf("拉取上传 PDF 失败: %w", err)
		}
		if err := ensureValidPDF(pdfDst); err != nil {
			return err
		}
		if renderPages {
			renderPDFPagesForAgent(ctx, pdfDst, filepath.Join(inputDir, "pdf_pages"), logFn)
		}
		return nil

	case "upload_archive":
		ext := ".zip"
		if strings.HasSuffix(strings.ToLower(job.InputFileRel), ".tar.gz") {
			ext = ".tar.gz"
		}
		arcDst := filepath.Join(inputDir, "uploaded_src"+ext)
		logFn("[input] 正在获取并解压上传的 LaTeX 源码压缩包...")
		if err := tr.FetchInput(ctx, job.JobID, job.InputFileRel, arcDst); err != nil {
			return fmt.Errorf("拉取上传源码包失败: %w", err)
		}
		defer os.Remove(arcDst)
		if ext == ".zip" {
			if err := extractZipSafe(arcDst, paperSrcDir); err != nil {
				return fmt.Errorf("解压 ZIP 源码包失败: %w", err)
			}
		} else {
			if err := extractTarGzSafe(arcDst, paperSrcDir); err != nil {
				return fmt.Errorf("解压 tar.gz 源码包失败: %w", err)
			}
		}
		return nil

	default:
		return fmt.Errorf("不支持的输入类型: %s", job.InputKind)
	}
}

func downloadExternalFile(ctx context.Context, client *http.Client, targetURL, dstPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "PosterStudio/1.0 (+https://liangz77.cn/poster-studio/)")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()

	n, err := io.Copy(f, io.LimitReader(resp.Body, maxDownloadBytes+1))
	if err != nil {
		_ = os.Remove(dstPath)
		return err
	}
	if n > maxDownloadBytes {
		_ = os.Remove(dstPath)
		return errors.New("远程文件体积超过 90 MB 限制")
	}
	return nil
}

func ensureValidPDF(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var head [5]byte
	if _, err := io.ReadFull(f, head[:]); err != nil {
		return errors.New("PDF 文件为空或损坏")
	}
	if !bytes.Equal(head[:], []byte("%PDF-")) {
		return errors.New("目标链接返回的不是有效的 PDF 文件（可能受防爬或登录限制，建议下载 PDF 后直接上传）")
	}
	return nil
}

func unpackArxivEprint(srcFile, dstSrcDir, dstPDF string) error {
	f, err := os.Open(srcFile)
	if err != nil {
		return err
	}
	defer f.Close()

	var head [8]byte
	n, _ := io.ReadFull(f, head[:])
	if n < 4 {
		return errors.New("empty eprint")
	}
	_, _ = f.Seek(0, io.SeekStart)

	// Case 1: Direct PDF
	if bytes.HasPrefix(head[:n], []byte("%PDF-")) {
		out, err := os.Create(dstPDF)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, f)
		return err
	}

	// Case 2: Gzip stream (either .tar.gz or single gzipped .tex)
	if head[0] == 0x1f && head[1] == 0x8b {
		if err := extractTarGzSafe(srcFile, dstSrcDir); err == nil && hasAnyFiles(dstSrcDir) {
			return nil
		}
		// Fallback: single gzipped .tex file
		_, _ = f.Seek(0, io.SeekStart)
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		if err := os.MkdirAll(dstSrcDir, 0o755); err != nil {
			return err
		}
		out, err := os.Create(filepath.Join(dstSrcDir, "main.tex"))
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, io.LimitReader(gz, maxExtractedBytes))
		return err
	}

	return errors.New("unknown eprint format")
}

func extractTarGzSafe(arcPath, dstDir string) error {
	f, err := os.Open(arcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	cleanRoot := filepath.Clean(dstDir) + string(os.PathSeparator)

	tr := tar.NewReader(gz)
	var totalBytes int64
	fileCount := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(strings.TrimPrefix(hdr.Name, "/"))
		if name == "" || strings.HasPrefix(filepath.Base(name), "._") {
			continue
		}
		target := filepath.Join(dstDir, name)
		if !strings.HasPrefix(filepath.Clean(target)+string(os.PathSeparator), cleanRoot) && filepath.Clean(target) != filepath.Clean(dstDir) {
			return fmt.Errorf("archive path traversal blocked: %s", hdr.Name)
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			fileCount++
			if fileCount > maxExtractedFiles {
				return errors.New("压缩包文件数量超出安全上限")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			written, copyErr := io.Copy(out, io.LimitReader(tr, maxExtractedBytes-totalBytes+1))
			_ = out.Close()
			if copyErr != nil {
				return copyErr
			}
			totalBytes += written
			if totalBytes > maxExtractedBytes {
				return errors.New("压缩包解压总大小超过 160 MB 限制")
			}
		}
	}
	return nil
}

func extractZipSafe(zipPath, dstDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	cleanRoot := filepath.Clean(dstDir) + string(os.PathSeparator)

	var totalBytes int64
	fileCount := 0
	for _, zf := range zr.File {
		name := filepath.FromSlash(strings.TrimPrefix(zf.Name, "/"))
		if name == "" || strings.Contains(name, "__MACOSX") || strings.HasPrefix(filepath.Base(name), "._") {
			continue
		}
		target := filepath.Join(dstDir, name)
		if !strings.HasPrefix(filepath.Clean(target)+string(os.PathSeparator), cleanRoot) && filepath.Clean(target) != filepath.Clean(dstDir) {
			return fmt.Errorf("zip path traversal blocked: %s", zf.Name)
		}
		if zf.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if zf.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		fileCount++
		if fileCount > maxExtractedFiles {
			return errors.New("压缩包文件数量超出安全上限")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			rc.Close()
			return err
		}
		written, copyErr := io.Copy(out, io.LimitReader(rc, maxExtractedBytes-totalBytes+1))
		_ = out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
		totalBytes += written
		if totalBytes > maxExtractedBytes {
			return errors.New("压缩包解压总大小超过 160 MB 限制")
		}
	}
	return nil
}

func hasAnyFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) > 0
}

// renderPDFPagesForAgent renders up to the first 12 pages of a PDF-only paper as PNGs on macOS
// so the AI agent can inspect charts/diagrams visually and crop authentic figures when no TeX bundle is available.
func renderPDFPagesForAgent(ctx context.Context, pdfPath, outDir string, logFn func(string)) {
	if runtime.GOOS != "darwin" {
		return
	}
	if _, err := exec.LookPath("swift"); err != nil {
		return
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return
	}
	const swiftPages = `
import Foundation
import CoreGraphics
import ImageIO
import UniformTypeIdentifiers

let args = CommandLine.arguments
guard args.count >= 3 else { exit(1) }
let pdfURL = URL(fileURLWithPath: args[1])
let outDir = args[2]
guard let doc = CGPDFDocument(pdfURL as CFURL) else { exit(1) }
let maxPages = min(doc.numberOfPages, 12)
let cs = CGColorSpaceCreateDeviceRGB()
for idx in 1...maxPages {
    guard let page = doc.page(at: idx) else { continue }
    let box = page.getBoxRect(.mediaBox)
    let scale: CGFloat = 3200.0 / max(box.width, 1.0)
    let w = max(Int(box.width * scale), 1)
    let h = max(Int(box.height * scale), 1)
    guard let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0, space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) else { continue }
    ctx.interpolationQuality = .high
    ctx.setAllowsAntialiasing(true)
    ctx.setShouldAntialias(true)
    ctx.setFillColor(CGColor(red: 1, green: 1, blue: 1, alpha: 1))
    ctx.fill(CGRect(x: 0, y: 0, width: w, height: h))
    ctx.scaleBy(x: scale, y: scale)
    ctx.drawPDFPage(page)
    guard let img = ctx.makeImage() else { continue }
    let fileURL = URL(fileURLWithPath: String(format: "%@/page_%02d.png", outDir, idx))
    guard let dest = CGImageDestinationCreateWithURL(fileURL as CFURL, UTType.png.identifier as CFString, 1, nil) else { continue }
    CGImageDestinationAddImage(dest, img, nil)
    CGImageDestinationFinalize(dest)
}
`
	rCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(rCtx, "swift", "-e", swiftPages, pdfPath, outDir)
	if err := cmd.Run(); err == nil {
		logFn("[input] 已将 PDF 论文页面渲染为高清图集，便于提取原图与视觉核对")
	}
}
