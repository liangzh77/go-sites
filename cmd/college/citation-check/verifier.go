package citation

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/liangzh77/go-sites/internal/aiprovider"
)

const (
	citationWorkerCount        = 3
	citationAcademicReqTimeout = 12 * time.Second
	citationPerItemTimeout     = 40 * time.Second // hard ceiling for a single citation
	citationAbstractMaxRunes   = 1200
	citationPoliteEmail        = "liangz77@qq.com"
	citationUserAgent          = "liangz77-ai-demo/1.1 (https://liangz77.cn/ai-demo/; mailto:liangz77@qq.com)"
	citationCacheTTL           = 30 * time.Minute
	citationCacheMaxEntries    = 512
)

const (
	verdictVerified         = "verified"
	verdictHighRisk         = "high_risk"
	verdictMetadataMismatch = "metadata_mismatch"
	verdictManualCheck      = "manual_check"
)

// --- API types --------------------------------------------------------------

type Submission struct {
	TotalDetected int                 `json:"totalDetected"`
	Items         []extractedCitation `json:"items"`
}

type extractedCitation struct {
	ID          string   `json:"id"`
	Marker      string   `json:"marker"`
	RawCitation string   `json:"rawCitation"`
	Title       string   `json:"title"`
	Authors     []string `json:"authors"`
	Year        int      `json:"year"`
	Venue       string   `json:"venue"`
	Volume      string   `json:"volume,omitempty"`
	Issue       string   `json:"issue,omitempty"`
	Pages       string   `json:"pages,omitempty"`
	DOI         string   `json:"doi,omitempty"`
	ArxivID     string   `json:"arxivId,omitempty"`
	PMID        string   `json:"pmid,omitempty"`
	Lang        string   `json:"lang"`
	DocType     string   `json:"docType"`
}

type citationParsedView struct {
	Title   string   `json:"title"`
	Authors []string `json:"authors"`
	Year    int      `json:"year"`
	Venue   string   `json:"venue"`
	DOI     string   `json:"doi,omitempty"`
	ArxivID string   `json:"arxivId,omitempty"`
	PMID    string   `json:"pmid,omitempty"`
	Lang    string   `json:"lang"`
	DocType string   `json:"docType"`
}

type academicWork struct {
	Title    string   `json:"title"`
	Authors  []string `json:"authors"`
	Year     int      `json:"year"`
	Venue    string   `json:"venue"`
	DOI      string   `json:"doi,omitempty"`
	URL      string   `json:"url,omitempty"`
	Abstract string   `json:"-"`
	Source   string   `json:"-"`
}

type citationDiff struct {
	Field   string `json:"field"`
	Claimed string `json:"claimed"`
	Actual  string `json:"actual"`
}

type Result struct {
	ID              string             `json:"id"`
	WebEvidence     []webEvidence      `json:"webEvidence,omitempty"`
	WebSearchCount  int                `json:"webSearchCount,omitempty"`
	Marker          string             `json:"marker"`
	RawCitation     string             `json:"rawCitation"`
	Parsed          citationParsedView `json:"parsed"`
	Verdict         string             `json:"verdict"`
	VerdictLabel    string             `json:"verdictLabel"`
	ReasonTag       string             `json:"reasonTag"`
	EvidenceSummary string             `json:"evidenceSummary"`
	SourcesChecked  []string           `json:"sourcesChecked"`
	MatchedWork     *academicWork      `json:"matchedWork"`
	DOIActualWork   *academicWork      `json:"doiActualWork,omitempty"`
	Diffs           []citationDiff     `json:"diffs"`
	TeacherQuestion string             `json:"teacherQuestion"`
	SearchQuery     string             `json:"searchQuery"`
}

type Summary struct {
	Total            int `json:"total"`
	Verified         int `json:"verified"`
	MetadataMismatch int `json:"metadataMismatch"`
	HighRisk         int `json:"highRisk"`
	ManualCheck      int `json:"manualCheck"`
}

// --- Stage 2: Authoritative open academic database verifier -----------------

// hostPacer caps in-flight requests and enforces minimum spacing between
// request starts to respect external academic API rate limits (e.g. Crossref
// polite-array 3 req/s and NCBI PubMed 3 req/s). Loopback test servers bypass
// pacing automatically so unit tests remain instant.
type hostPacer struct {
	sem         chan struct{}
	minInterval time.Duration
	mu          sync.Mutex
	nextAt      time.Time
}

func newHostPacer(maxInFlight int, minInterval time.Duration) *hostPacer {
	if maxInFlight <= 0 {
		maxInFlight = 2
	}
	return &hostPacer{
		sem:         make(chan struct{}, maxInFlight),
		minInterval: minInterval,
	}
}

func isLoopbackEndpoint(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	h := u.Hostname()
	if h == "localhost" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func (p *hostPacer) acquire(ctx context.Context, rawURL string) (func(), error) {
	if p == nil || isLoopbackEndpoint(rawURL) {
		return func() {}, nil
	}
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if p.minInterval > 0 {
		p.mu.Lock()
		now := time.Now()
		wait := time.Duration(0)
		if p.nextAt.After(now) {
			wait = p.nextAt.Sub(now)
			p.nextAt = p.nextAt.Add(p.minInterval)
		} else {
			p.nextAt = now.Add(p.minInterval)
		}
		p.mu.Unlock()

		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				<-p.sem
				return nil, ctx.Err()
			}
		}
	}
	return func() { <-p.sem }, nil
}

type cachedHTTPResponse struct {
	statusCode int
	body       []byte
	expiresAt  time.Time
}

type Verifier struct {
	http          *http.Client
	crossrefBase  string
	openalexBase  string
	openalexKey   string
	doiBase       string
	arxivBase     string
	pubmedBase    string
	europepmcBase string
	wanfangBase   string
	wanfangKey    string
	baiduBase     string
	baiduKey      string
	userAgent     string

	crossrefPacer  *hostPacer
	openalexPacer  *hostPacer
	arxivPacer     *hostPacer
	pubmedPacer    *hostPacer
	europepmcPacer *hostPacer
	wanfangPacer   *hostPacer
	baiduPacer     *hostPacer

	baiduMu           sync.Mutex
	baiduBlockedUntil time.Time

	cacheMu sync.Mutex
	cache   map[string]cachedHTTPResponse
}

func (v *Verifier) WanfangEnabled() bool {
	return v.wanfangKey != ""
}

func NewVerifierFromEnv() *Verifier {
	envOr := func(key, fallback string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		return fallback
	}
	return &Verifier{
		http:           &http.Client{Timeout: citationAcademicReqTimeout},
		crossrefBase:   strings.TrimRight(envOr("CITATION_CROSSREF_BASE", "https://api.crossref.org"), "/"),
		openalexBase:   strings.TrimRight(envOr("CITATION_OPENALEX_BASE", "https://api.openalex.org"), "/"),
		openalexKey:    strings.TrimSpace(os.Getenv("OPENALEX_API_KEY")),
		doiBase:        strings.TrimRight(envOr("CITATION_DOI_BASE", "https://doi.org"), "/"),
		arxivBase:      strings.TrimRight(envOr("CITATION_ARXIV_BASE", "https://export.arxiv.org/api"), "/"),
		pubmedBase:     strings.TrimRight(envOr("CITATION_PUBMED_BASE", "https://eutils.ncbi.nlm.nih.gov/entrez/eutils"), "/"),
		europepmcBase:  strings.TrimRight(envOr("CITATION_EUROPEPMC_BASE", "https://www.ebi.ac.uk/europepmc/webservices/rest"), "/"),
		wanfangBase:    strings.TrimSpace(envOr("CITATION_WANFANG_BASE", "https://api.wfdata.com/openwanfang/getQuery")),
		wanfangKey:     strings.TrimSpace(os.Getenv("WFDATA_APP_KEY")),
		baiduBase:      strings.TrimSpace(envOr("CITATION_BAIDU_BASE", "https://qianfan.baidubce.com/v2/ai_search")),
		baiduKey:       strings.TrimSpace(os.Getenv("BAIDU_QIANFAN_API_KEY")),
		userAgent:      citationUserAgent,
		crossrefPacer:  newHostPacer(2, 380*time.Millisecond),
		openalexPacer:  newHostPacer(3, 150*time.Millisecond),
		arxivPacer:     newHostPacer(2, 350*time.Millisecond),
		pubmedPacer:    newHostPacer(2, 380*time.Millisecond),
		europepmcPacer: newHostPacer(3, 120*time.Millisecond),
		wanfangPacer:   newHostPacer(3, 120*time.Millisecond),
		baiduPacer:     newHostPacer(2, 200*time.Millisecond),
		cache:          make(map[string]cachedHTTPResponse),
	}
}

func (v *Verifier) client() *http.Client {
	if v != nil && v.http != nil {
		return v.http
	}
	return &http.Client{Timeout: citationAcademicReqTimeout}
}

func (v *Verifier) ua() string {
	if v != nil && v.userAgent != "" {
		return v.userAgent
	}
	return citationUserAgent
}

func (v *Verifier) pacerForURL(rawURL string) *hostPacer {
	if v == nil {
		return nil
	}
	switch {
	case v.crossrefBase != "" && strings.HasPrefix(rawURL, v.crossrefBase):
		return v.crossrefPacer
	case v.openalexBase != "" && strings.HasPrefix(rawURL, v.openalexBase):
		return v.openalexPacer
	case v.arxivBase != "" && strings.HasPrefix(rawURL, v.arxivBase):
		return v.arxivPacer
	case v.pubmedBase != "" && strings.HasPrefix(rawURL, v.pubmedBase):
		return v.pubmedPacer
	case v.europepmcBase != "" && strings.HasPrefix(rawURL, v.europepmcBase):
		return v.europepmcPacer
	case v.wanfangBase != "" && strings.HasPrefix(rawURL, v.wanfangBase):
		return v.wanfangPacer
	case v.baiduBase != "" && strings.HasPrefix(rawURL, v.baiduBase):
		return v.baiduPacer
	default:
		return nil
	}
}

func (v *Verifier) cacheGet(rawURL string) (int, []byte, bool) {
	if v == nil || isLoopbackEndpoint(rawURL) {
		return 0, nil, false
	}
	v.cacheMu.Lock()
	defer v.cacheMu.Unlock()
	if v.cache == nil {
		return 0, nil, false
	}
	entry, ok := v.cache[rawURL]
	if !ok {
		return 0, nil, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(v.cache, rawURL)
		return 0, nil, false
	}
	return entry.statusCode, entry.body, true
}

func (v *Verifier) cachePut(rawURL string, statusCode int, body []byte) {
	if v == nil || isLoopbackEndpoint(rawURL) || len(body) > 512<<10 {
		return
	}
	v.cacheMu.Lock()
	defer v.cacheMu.Unlock()
	if v.cache == nil {
		v.cache = make(map[string]cachedHTTPResponse)
	}
	now := time.Now()
	if len(v.cache) >= citationCacheMaxEntries {
		for k, ent := range v.cache {
			if now.After(ent.expiresAt) {
				delete(v.cache, k)
			}
		}
		if len(v.cache) >= citationCacheMaxEntries {
			// Evict one arbitrary old entry to stay bounded.
			for k := range v.cache {
				delete(v.cache, k)
				break
			}
		}
	}
	copied := make([]byte, len(body))
	copy(copied, body)
	v.cache[rawURL] = cachedHTTPResponse{
		statusCode: statusCode,
		body:       copied,
		expiresAt:  now.Add(citationCacheTTL),
	}
}

func appendQueryParam(rawURL, key, val string) string {
	if val == "" || isLoopbackEndpoint(rawURL) {
		return rawURL
	}
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return rawURL + sep + url.QueryEscape(key) + "=" + url.QueryEscape(val)
}

func isRetryableAcademicStatus(code int) bool {
	return code == http.StatusTooManyRequests ||
		code == http.StatusInternalServerError ||
		code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable ||
		code == http.StatusGatewayTimeout
}

func retryDelayFromHeader(resp *http.Response, attempt int, loopback bool) time.Duration {
	if loopback {
		return 15 * time.Millisecond
	}
	if resp != nil {
		if ra := strings.TrimSpace(resp.Header.Get("Retry-After")); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil && secs > 0 {
				d := time.Duration(secs) * time.Second
				if d > 3*time.Second {
					d = 3 * time.Second
				}
				return d
			}
		}
	}
	if attempt == 0 {
		return 700 * time.Millisecond
	}
	return 1500 * time.Millisecond
}

func (v *Verifier) getBytes(ctx context.Context, rawURL, accept string) (statusCode int, body []byte, err error) {
	if cachedCode, cachedBody, ok := v.cacheGet(rawURL); ok {
		return cachedCode, cachedBody, nil
	}

	loopback := isLoopbackEndpoint(rawURL)
	pacer := v.pacerForURL(rawURL)
	const maxAttempts = 3
	var lastCode int
	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if ctx.Err() != nil {
			if lastErr != nil {
				return lastCode, nil, lastErr
			}
			return 0, nil, ctx.Err()
		}

		release, acqErr := pacer.acquire(ctx, rawURL)
		if acqErr != nil {
			return 0, nil, acqErr
		}

		reqCtx, cancel := context.WithTimeout(ctx, citationAcademicReqTimeout)
		req, reqErr := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
		if reqErr != nil {
			cancel()
			release()
			return 0, nil, reqErr
		}
		req.Header.Set("User-Agent", v.ua())
		if accept != "" {
			req.Header.Set("Accept", accept)
		}

		resp, doErr := v.client().Do(req)
		if doErr != nil {
			cancel()
			release()
			lastCode = 0
			lastErr = doErr
			if attempt+1 < maxAttempts && ctx.Err() == nil {
				delay := retryDelayFromHeader(nil, attempt, loopback)
				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					return 0, nil, lastErr
				}
			}
			return 0, nil, lastErr
		}

		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		cancel()
		release()

		if readErr != nil {
			lastCode = resp.StatusCode
			lastErr = readErr
			if attempt+1 < maxAttempts && ctx.Err() == nil {
				delay := retryDelayFromHeader(resp, attempt, loopback)
				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					return lastCode, nil, lastErr
				}
			}
			return lastCode, nil, lastErr
		}

		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusBadRequest {
			v.cachePut(rawURL, resp.StatusCode, raw)
			return resp.StatusCode, raw, nil
		}

		if isRetryableAcademicStatus(resp.StatusCode) {
			lastCode = resp.StatusCode
			lastErr = fmt.Errorf("upstream status %d", resp.StatusCode)
			if attempt+1 < maxAttempts && ctx.Err() == nil {
				delay := retryDelayFromHeader(resp, attempt, loopback)
				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					return lastCode, nil, lastErr
				}
			}
			return lastCode, nil, lastErr
		}

		if resp.StatusCode != http.StatusOK {
			return resp.StatusCode, nil, fmt.Errorf("upstream status %d", resp.StatusCode)
		}

		v.cachePut(rawURL, http.StatusOK, raw)
		return http.StatusOK, raw, nil
	}

	return lastCode, nil, lastErr
}

func (v *Verifier) getJSON(ctx context.Context, rawURL string, dst any) (statusCode int, err error) {
	code, body, err := v.getBytes(ctx, rawURL, "application/json")
	if err != nil {
		return code, err
	}
	if code == http.StatusNotFound {
		return http.StatusNotFound, nil
	}
	if code != http.StatusOK {
		return code, fmt.Errorf("upstream status %d", code)
	}
	if dst != nil {
		if err := json.Unmarshal(body, dst); err != nil {
			return code, err
		}
	}
	return code, nil
}

// Crossref parsing

type crossrefWork struct {
	Title          []string `json:"title"`
	Subtitle       []string `json:"subtitle"`
	ContainerTitle []string `json:"container-title"`
	ShortContainer []string `json:"short-container-title"`
	Publisher      string   `json:"publisher"`
	DOI            string   `json:"DOI"`
	URL            string   `json:"URL"`
	Author         []struct {
		Given  string `json:"given"`
		Family string `json:"family"`
		Name   string `json:"name"`
	} `json:"author"`
	Issued          crossrefDate `json:"issued"`
	PublishedPrint  crossrefDate `json:"published-print"`
	PublishedOnline crossrefDate `json:"published-online"`
	Created         crossrefDate `json:"created"`
}

type crossrefDate struct {
	DateParts [][]int `json:"date-parts"`
}

func (d crossrefDate) year() int {
	if len(d.DateParts) > 0 && len(d.DateParts[0]) > 0 {
		return d.DateParts[0][0]
	}
	return 0
}

func parseCrossrefWork(w crossrefWork) *academicWork {
	title := ""
	if len(w.Title) > 0 {
		title = strings.TrimSpace(w.Title[0])
	}
	if len(w.Subtitle) > 0 {
		sub := strings.TrimSpace(w.Subtitle[0])
		if sub != "" && title != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(sub)) {
			title = title + ": " + sub
		} else if title == "" {
			title = sub
		}
	}
	if title == "" {
		return nil
	}
	authors := make([]string, 0, len(w.Author))
	for _, a := range w.Author {
		name := strings.TrimSpace(strings.TrimSpace(a.Given) + " " + strings.TrimSpace(a.Family))
		if name == "" {
			name = strings.TrimSpace(a.Name)
		}
		if name != "" {
			authors = append(authors, name)
		}
	}
	year := w.Issued.year()
	if year == 0 {
		year = w.PublishedPrint.year()
	}
	if year == 0 {
		year = w.PublishedOnline.year()
	}
	if year == 0 {
		year = w.Created.year()
	}
	venue := ""
	if len(w.ContainerTitle) > 0 {
		venue = strings.TrimSpace(w.ContainerTitle[0])
	}
	if venue == "" && len(w.ShortContainer) > 0 {
		venue = strings.TrimSpace(w.ShortContainer[0])
	}
	if venue == "" {
		venue = strings.TrimSpace(w.Publisher)
	}
	doi := cleanDOI(w.DOI)
	link := ""
	if doi != "" {
		link = "https://doi.org/" + doi
	}
	return &academicWork{
		Title:   title,
		Authors: authors,
		Year:    year,
		Venue:   venue,
		DOI:     doi,
		URL:     link,
		Source:  "Crossref",
	}
}

func (v *Verifier) lookupCrossrefDOI(ctx context.Context, doi string) (*academicWork, int, error) {
	if v.crossrefBase == "" {
		return nil, 0, errors.New("crossref disabled")
	}
	u := appendQueryParam(v.crossrefBase+"/works/"+url.PathEscape(doi), "mailto", citationPoliteEmail)
	var resp struct {
		Message crossrefWork `json:"message"`
	}
	code, err := v.getJSON(ctx, u, &resp)
	if err != nil || code == http.StatusNotFound {
		return nil, code, err
	}
	return parseCrossrefWork(resp.Message), code, nil
}

func (v *Verifier) searchCrossref(ctx context.Context, query string) ([]*academicWork, error) {
	if v.crossrefBase == "" || strings.TrimSpace(query) == "" {
		return nil, nil
	}
	u := appendQueryParam(v.crossrefBase+"/works?query.bibliographic="+url.QueryEscape(query)+"&rows=3", "mailto", citationPoliteEmail)
	var resp struct {
		Message struct {
			Items []crossrefWork `json:"items"`
		} `json:"message"`
	}
	code, err := v.getJSON(ctx, u, &resp)
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, nil
	}
	out := make([]*academicWork, 0, len(resp.Message.Items))
	for _, it := range resp.Message.Items {
		if w := parseCrossrefWork(it); w != nil {
			out = append(out, w)
		}
	}
	return out, nil
}

// OpenAlex parsing

type openAlexWork struct {
	ID              string `json:"id"`
	DOI             string `json:"doi"`
	Title           string `json:"title"`
	DisplayName     string `json:"display_name"`
	PublicationYear int    `json:"publication_year"`
	PrimaryLocation struct {
		Source struct {
			DisplayName string `json:"display_name"`
		} `json:"source"`
	} `json:"primary_location"`
	Authorships []struct {
		Author struct {
			DisplayName string `json:"display_name"`
		} `json:"author"`
	} `json:"authorships"`
	AbstractInvertedIndex map[string][]int `json:"abstract_inverted_index"`
}

func reconstructOpenAlexAbstract(inv map[string][]int) string {
	if len(inv) == 0 {
		return ""
	}
	maxPos := -1
	for _, positions := range inv {
		for _, pos := range positions {
			if pos >= 0 && pos < 50000 && pos > maxPos {
				maxPos = pos
			}
		}
	}
	if maxPos < 0 {
		return ""
	}
	tokens := make([]string, maxPos+1)
	for word, positions := range inv {
		for _, pos := range positions {
			if pos >= 0 && pos <= maxPos {
				tokens[pos] = word
			}
		}
	}
	words := make([]string, 0, len(tokens))
	for _, w := range tokens {
		if w != "" {
			words = append(words, w)
		}
	}
	joined := strings.Join(words, " ")
	r := []rune(joined)
	if len(r) > citationAbstractMaxRunes {
		return string(r[:citationAbstractMaxRunes])
	}
	return joined
}

func parseOpenAlexWork(w openAlexWork) *academicWork {
	title := strings.TrimSpace(w.DisplayName)
	if title == "" {
		title = strings.TrimSpace(w.Title)
	}
	if title == "" {
		return nil
	}
	authors := make([]string, 0, len(w.Authorships))
	for _, a := range w.Authorships {
		if name := strings.TrimSpace(a.Author.DisplayName); name != "" {
			authors = append(authors, name)
		}
	}
	doi := cleanDOI(w.DOI)
	link := ""
	if doi != "" {
		link = "https://doi.org/" + doi
	} else if strings.HasPrefix(w.ID, "https://openalex.org/") {
		link = w.ID
	}
	return &academicWork{
		Title:    title,
		Authors:  authors,
		Year:     w.PublicationYear,
		Venue:    strings.TrimSpace(w.PrimaryLocation.Source.DisplayName),
		DOI:      doi,
		URL:      link,
		Abstract: reconstructOpenAlexAbstract(w.AbstractInvertedIndex),
		Source:   "OpenAlex",
	}
}

func escapeDOISegments(doi string) string {
	parts := strings.Split(doi, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func (v *Verifier) decorateOpenAlexURL(u string) string {
	u = appendQueryParam(u, "mailto", citationPoliteEmail)
	if v.openalexKey != "" {
		u = appendQueryParam(u, "api_key", v.openalexKey)
	}
	return u
}

func (v *Verifier) lookupOpenAlexDOI(ctx context.Context, doi string) (*academicWork, int, error) {
	if v.openalexBase == "" {
		return nil, 0, errors.New("openalex disabled")
	}
	u := v.decorateOpenAlexURL(v.openalexBase + "/works/https://doi.org/" + escapeDOISegments(doi))
	var w openAlexWork
	code, err := v.getJSON(ctx, u, &w)
	if err != nil || code == http.StatusNotFound {
		return nil, code, err
	}
	return parseOpenAlexWork(w), code, nil
}

func (v *Verifier) searchOpenAlex(ctx context.Context, title string) ([]*academicWork, error) {
	if v.openalexBase == "" || strings.TrimSpace(title) == "" {
		return nil, nil
	}
	u := v.decorateOpenAlexURL(v.openalexBase + "/works?search=" + url.QueryEscape(title) + "&per-page=3")
	var resp struct {
		Results []openAlexWork `json:"results"`
	}
	code, err := v.getJSON(ctx, u, &resp)
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, nil
	}
	out := make([]*academicWork, 0, len(resp.Results))
	for _, it := range resp.Results {
		if w := parseOpenAlexWork(it); w != nil {
			out = append(out, w)
		}
	}
	return out, nil
}

// DOI Handle API

func (v *Verifier) lookupDOIHandle(ctx context.Context, doi string) (exists bool, found404 bool, err error) {
	if v.doiBase == "" {
		return false, false, errors.New("doi handle disabled")
	}
	u := v.doiBase + "/api/handles/" + escapeDOISegments(doi)
	var resp struct {
		ResponseCode int `json:"responseCode"`
	}
	code, err := v.getJSON(ctx, u, &resp)
	if err != nil {
		return false, false, err
	}
	if code == http.StatusNotFound || resp.ResponseCode == 100 {
		return false, true, nil
	}
	if code == http.StatusOK && resp.ResponseCode == 1 {
		return true, false, nil
	}
	return false, false, fmt.Errorf("unexpected doi handle response %d/%d", code, resp.ResponseCode)
}

// arXiv Official Atom API (free, keyless, authoritative for arXiv:YYMM.NNNNN and legacy IDs)

type arxivAtomFeed struct {
	Entries []struct {
		ID         string `xml:"id"`
		Published  string `xml:"published"`
		Title      string `xml:"title"`
		Summary    string `xml:"summary"`
		JournalRef string `xml:"http://arxiv.org/schemas/atom journal_ref"`
		DOI        string `xml:"http://arxiv.org/schemas/atom doi"`
		Authors    []struct {
			Name string `xml:"name"`
		} `xml:"author"`
	} `xml:"entry"`
}

func (v *Verifier) lookupArxivID(ctx context.Context, arxivID string) (work *academicWork, found404 bool, err error) {
	if v == nil || v.arxivBase == "" || strings.TrimSpace(arxivID) == "" {
		return nil, false, errors.New("arxiv disabled")
	}
	id := cleanArxivID(arxivID)
	if id == "" {
		return nil, false, errors.New("invalid arxiv id")
	}
	u := v.arxivBase + "/query?id_list=" + url.QueryEscape(id)
	code, raw, err := v.getBytes(ctx, u, "application/atom+xml, application/xml, text/xml")
	if err != nil {
		return nil, false, err
	}
	if code == http.StatusNotFound || code == http.StatusBadRequest {
		return nil, true, nil
	}
	if code != http.StatusOK {
		return nil, false, fmt.Errorf("arxiv status %d", code)
	}
	var feed arxivAtomFeed
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, false, err
	}
	if len(feed.Entries) == 0 {
		return nil, true, nil
	}
	ent := feed.Entries[0]
	title := strings.Join(strings.Fields(ent.Title), " ")
	if title == "" || (strings.EqualFold(title, "Error") && len(ent.Authors) == 0) {
		return nil, true, nil
	}
	var authors []string
	for _, a := range ent.Authors {
		if n := strings.Join(strings.Fields(a.Name), " "); n != "" {
			authors = append(authors, n)
		}
	}
	year := 0
	if m := yearFourRe.FindString(ent.Published); m != "" {
		year, _ = strconv.Atoi(m)
	}
	abs := strings.Join(strings.Fields(ent.Summary), " ")
	if r := []rune(abs); len(r) > citationAbstractMaxRunes {
		abs = string(r[:citationAbstractMaxRunes])
	}
	doi := cleanDOI(ent.DOI)
	venue := "arXiv"
	if jr := strings.Join(strings.Fields(ent.JournalRef), " "); jr != "" {
		venue = "arXiv (" + jr + ")"
	}
	return &academicWork{
		Title:    title,
		Authors:  authors,
		Year:     year,
		Venue:    venue,
		DOI:      doi,
		URL:      "https://arxiv.org/abs/" + id,
		Abstract: abs,
		Source:   "arXiv",
	}, false, nil
}

// PubMed E-utilities

var yearFourRe = regexp.MustCompile(`\b(19|20)\d{2}\b`)

func (v *Verifier) searchPubMed(ctx context.Context, title, pmid string) ([]*academicWork, error) {
	if v.pubmedBase == "" {
		return nil, nil
	}
	var ids []string
	if strings.TrimSpace(pmid) != "" {
		ids = []string{strings.TrimSpace(pmid)}
	} else if strings.TrimSpace(title) != "" {
		searchURL := v.pubmedBase + "/esearch.fcgi?db=pubmed&term=" + url.QueryEscape(title) + "&retmax=3&retmode=json"
		var es struct {
			ESearchResult struct {
				IDList []string `json:"idlist"`
			} `json:"esearchresult"`
		}
		code, err := v.getJSON(ctx, searchURL, &es)
		if err != nil {
			return nil, err
		}
		if code == http.StatusNotFound || len(es.ESearchResult.IDList) == 0 {
			return nil, nil
		}
		ids = es.ESearchResult.IDList
	}
	if len(ids) == 0 {
		return nil, nil
	}
	sumURL := v.pubmedBase + "/esummary.fcgi?db=pubmed&id=" + url.QueryEscape(strings.Join(ids, ",")) + "&retmode=json"
	var raw struct {
		Result map[string]json.RawMessage `json:"result"`
	}
	code, err := v.getJSON(ctx, sumURL, &raw)
	if err != nil || code == http.StatusNotFound {
		return nil, err
	}
	out := make([]*academicWork, 0, len(ids))
	for _, uid := range ids {
		msg, ok := raw.Result[uid]
		if !ok {
			continue
		}
		var doc struct {
			Title           string `json:"title"`
			PubDate         string `json:"pubdate"`
			FullJournalName string `json:"fulljournalname"`
			Source          string `json:"source"`
			Authors         []struct {
				Name string `json:"name"`
			} `json:"authors"`
			ArticleIDs []struct {
				IDType string `json:"idtype"`
				Value  string `json:"value"`
			} `json:"articleids"`
		}
		if err := json.Unmarshal(msg, &doc); err != nil || strings.TrimSpace(doc.Title) == "" {
			continue
		}
		authors := make([]string, 0, len(doc.Authors))
		for _, a := range doc.Authors {
			if n := strings.TrimSpace(a.Name); n != "" {
				authors = append(authors, n)
			}
		}
		year := 0
		if m := yearFourRe.FindString(doc.PubDate); m != "" {
			year, _ = strconv.Atoi(m)
		}
		doi := ""
		for _, aid := range doc.ArticleIDs {
			if strings.EqualFold(aid.IDType, "doi") {
				doi = cleanDOI(aid.Value)
				break
			}
		}
		link := "https://pubmed.ncbi.nlm.nih.gov/" + uid + "/"
		if doi != "" {
			link = "https://doi.org/" + doi
		}
		venue := nonEmpty(strings.TrimSpace(doc.FullJournalName), strings.TrimSpace(doc.Source))
		out = append(out, &academicWork{
			Title:   strings.TrimRight(strings.TrimSpace(doc.Title), "."),
			Authors: authors,
			Year:    year,
			Venue:   venue,
			DOI:     doi,
			URL:     link,
			Source:  "PubMed",
		})
	}
	return out, nil
}

// Europe PMC Core REST API (open scientific index covering 45M+ biomedical,
// life-science, preprint, and 4,400+ Chinese medical journal articles, with full abstracts).

var htmlTagStripRe = regexp.MustCompile(`<[^>]+>`)

func stripSimpleHTML(s string) string {
	s = htmlTagStripRe.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

func (v *Verifier) searchEuropePMC(ctx context.Context, title string) ([]*academicWork, error) {
	if v.europepmcBase == "" || strings.TrimSpace(title) == "" {
		return nil, nil
	}
	// CJK title queries on EuropePMC occasionally stall past 10s; cap them so a
	// single citation cannot dominate the whole batch.
	if isMostlyCJK(title) {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
	}
	u := v.europepmcBase + "/search?query=" + url.QueryEscape(`TITLE:"`+title+`"`) + "&resultType=core&format=json&pageSize=3"
	var resp struct {
		ResultList struct {
			Result []struct {
				ID           string `json:"id"`
				PMID         string `json:"pmid"`
				DOI          string `json:"doi"`
				Title        string `json:"title"`
				AuthorString string `json:"authorString"`
				PubYear      string `json:"pubYear"`
				JournalTitle string `json:"journalTitle"`
				AbstractText string `json:"abstractText"`
				JournalInfo  struct {
					Journal struct {
						Title string `json:"title"`
					} `json:"journal"`
				} `json:"journalInfo"`
			} `json:"result"`
		} `json:"resultList"`
	}
	code, err := v.getJSON(ctx, u, &resp)
	if err != nil || code == http.StatusNotFound {
		return nil, err
	}
	out := make([]*academicWork, 0, len(resp.ResultList.Result))
	for _, it := range resp.ResultList.Result {
		t := strings.TrimRight(strings.TrimSpace(stripSimpleHTML(it.Title)), ".")
		if t == "" {
			continue
		}
		var authors []string
		for _, part := range strings.Split(strings.TrimRight(it.AuthorString, "."), ",") {
			if a := strings.TrimSpace(part); a != "" {
				authors = append(authors, a)
			}
		}
		year, _ := strconv.Atoi(strings.TrimSpace(it.PubYear))
		doi := cleanDOI(it.DOI)
		link := ""
		if doi != "" {
			link = "https://doi.org/" + doi
		} else if strings.TrimSpace(it.PMID) != "" {
			link = "https://pubmed.ncbi.nlm.nih.gov/" + strings.TrimSpace(it.PMID) + "/"
		}
		venue := nonEmpty(strings.TrimSpace(it.JournalInfo.Journal.Title), strings.TrimSpace(it.JournalTitle))
		abs := stripSimpleHTML(it.AbstractText)
		if r := []rune(abs); len(r) > citationAbstractMaxRunes {
			abs = string(r[:citationAbstractMaxRunes])
		}
		out = append(out, &academicWork{
			Title:    t,
			Authors:  authors,
			Year:     year,
			Venue:    venue,
			DOI:      doi,
			URL:      link,
			Abstract: abs,
			Source:   "EuropePMC",
		})
	}
	return out, nil
}

// Wanfang Open Academic Search API (万方文献检索, https://api.wfdata.com/openwanfang/getQuery)
// Provides authoritative structured metadata for Chinese journals, theses,
// conference papers, standards, patents, and technical reports.

var wanfangDefaultCollections = []string{
	"OpenPeriodical",
	"OpenThesis",
	"OpenConference",
	"OpenStandard",
	"OpenPatent",
	"OpenNstr",
}

var wanfangPQEscapeRe = regexp.MustCompile(`["\\:()\[\]{}^~*?!&|]+`)

func escapeWanfangPQ(s string) string {
	s = wanfangPQEscapeRe.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

type wanfangQueryRequest struct {
	Collections []string `json:"collections"`
	Query       string   `json:"query"`
	Rows        int      `json:"rows"`
}

type wanfangDocPayload struct {
	Id              string   `json:"Id"`
	Title           []string `json:"Title"`
	Creator         []string `json:"Creator"`
	ForeignCreator  []string `json:"ForeignCreator"`
	PeriodicalTitle []string `json:"PeriodicalTitle"`
	DegreeGrantor   []string `json:"DegreeGrantor"`
	ConferenceName  []string `json:"ConferenceName"`
	MeetingName     []string `json:"MeetingName"`
	Publisher       []string `json:"Publisher"`
	PublishYear     int      `json:"PublishYear"`
	DOI             any      `json:"DOI"`
	Abstract        []string `json:"Abstract"`
}

type wanfangQueryResponse struct {
	Documents []struct {
		ResourceType string             `json:"resourceType"`
		Periodical   *wanfangDocPayload `json:"Periodical"`
		Thesis       *wanfangDocPayload `json:"Thesis"`
		Conference   *wanfangDocPayload `json:"Conference"`
		Standard     *wanfangDocPayload `json:"Standard"`
		Patent       *wanfangDocPayload `json:"Patent"`
		Nstr         *wanfangDocPayload `json:"Nstr"`
	} `json:"documents"`
}

func firstNonEmptyStr(ss []string) string {
	for _, s := range ss {
		if t := strings.TrimSpace(s); t != "" {
			return t
		}
	}
	return ""
}

func extractWanfangDOI(raw any) string {
	switch v := raw.(type) {
	case string:
		return strings.TrimSpace(v)
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func parseWanfangWork(rType string, p *wanfangDocPayload) *academicWork {
	if p == nil {
		return nil
	}
	title := firstNonEmptyStr(p.Title)
	if title == "" {
		return nil
	}
	authors := make([]string, 0, len(p.Creator)+len(p.ForeignCreator))
	for _, a := range p.Creator {
		if t := strings.TrimSpace(a); t != "" {
			authors = append(authors, t)
		}
	}
	if len(authors) == 0 {
		for _, a := range p.ForeignCreator {
			if t := strings.TrimSpace(a); t != "" {
				authors = append(authors, t)
			}
		}
	}
	venue := firstNonEmptyStr(p.PeriodicalTitle)
	if venue == "" {
		venue = firstNonEmptyStr(p.DegreeGrantor)
	}
	if venue == "" {
		venue = firstNonEmptyStr(p.ConferenceName)
	}
	if venue == "" {
		venue = firstNonEmptyStr(p.MeetingName)
	}
	if venue == "" {
		venue = firstNonEmptyStr(p.Publisher)
	}
	workURL := ""
	if id := strings.TrimSpace(p.Id); id != "" {
		switch rType {
		case "Thesis":
			workURL = "https://d.wanfangdata.com.cn/thesis/" + url.PathEscape(id)
		case "Conference":
			workURL = "https://d.wanfangdata.com.cn/conference/" + url.PathEscape(id)
		case "Standard":
			workURL = "https://d.wanfangdata.com.cn/standard/" + url.PathEscape(id)
		case "Patent":
			workURL = "https://d.wanfangdata.com.cn/patent/" + url.PathEscape(id)
		default:
			workURL = "https://d.wanfangdata.com.cn/periodical/" + url.PathEscape(id)
		}
	}
	abstract := firstNonEmptyStr(p.Abstract)
	if utf8.RuneCountInString(abstract) > citationAbstractMaxRunes {
		abstract = string([]rune(abstract)[:citationAbstractMaxRunes])
	}
	return &academicWork{
		Title:    title,
		Authors:  authors,
		Year:     p.PublishYear,
		Venue:    venue,
		DOI:      extractWanfangDOI(p.DOI),
		URL:      workURL,
		Abstract: abstract,
		Source:   "万方数据",
	}
}

func (v *Verifier) queryWanfangOnce(ctx context.Context, pq string, rows int) ([]*academicWork, error) {
	if v == nil || v.wanfangBase == "" || v.wanfangKey == "" {
		return nil, errors.New("wanfang not configured")
	}
	pq = strings.TrimSpace(pq)
	if pq == "" {
		return nil, nil
	}
	cacheKey := "wanfang:" + v.wanfangBase + ":" + pq
	if !isLoopbackEndpoint(v.wanfangBase) {
		if status, cached, ok := v.cacheGet(cacheKey); ok && status == http.StatusOK {
			var parsed wanfangQueryResponse
			if json.Unmarshal(cached, &parsed) == nil {
				return parseWanfangResponse(&parsed), nil
			}
		}
	}
	if pacer := v.pacerForURL(v.wanfangBase); pacer != nil {
		release, err := pacer.acquire(ctx, v.wanfangBase)
		if err != nil {
			return nil, err
		}
		defer release()
	}
	payloadBytes, err := json.Marshal(wanfangQueryRequest{
		Collections: wanfangDefaultCollections,
		Query:       pq,
		Rows:        rows,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.wanfangBase, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Ca-AppKey", v.wanfangKey)
	req.Header.Set("User-Agent", v.ua())

	resp, err := v.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wanfang http %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var parsed wanfangQueryResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if !isLoopbackEndpoint(v.wanfangBase) {
		v.cachePut(cacheKey, http.StatusOK, body)
	}
	return parseWanfangResponse(&parsed), nil
}

func parseWanfangResponse(resp *wanfangQueryResponse) []*academicWork {
	if resp == nil || len(resp.Documents) == 0 {
		return nil
	}
	out := make([]*academicWork, 0, len(resp.Documents))
	for _, doc := range resp.Documents {
		p := doc.Periodical
		if p == nil {
			p = doc.Thesis
		}
		if p == nil {
			p = doc.Conference
		}
		if p == nil {
			p = doc.Standard
		}
		if p == nil {
			p = doc.Patent
		}
		if p == nil {
			p = doc.Nstr
		}
		if w := parseWanfangWork(doc.ResourceType, p); w != nil {
			out = append(out, w)
		}
	}
	return out
}

func (v *Verifier) searchWanfang(ctx context.Context, item extractedCitation) ([]*academicWork, error) {
	cleanTitle := escapeWanfangPQ(item.Title)
	if cleanTitle == "" {
		return nil, nil
	}
	// Pass 1: exact title match against Wanfang index.
	works, err := v.queryWanfangOnce(ctx, fmt.Sprintf(`标题:"%s"`, cleanTitle), 5)
	if err != nil {
		return nil, err
	}
	if len(works) > 0 {
		return works, nil
	}
	// Pass 2: fuzzy keyword fallback (catches minor typos / missing subtitles).
	if utf8.RuneCountInString(cleanTitle) >= 4 {
		fuzzy := cleanTitle
		if len(item.Authors) > 0 {
			if a := escapeWanfangPQ(item.Authors[0]); a != "" {
				fuzzy = cleanTitle + " " + a
			}
		}
		if fuzzyWorks, fErr := v.queryWanfangOnce(ctx, fuzzy, 5); fErr == nil && len(fuzzyWorks) > 0 {
			return fuzzyWorks, nil
		}
	}
	return nil, nil
}

// Baidu Qianfan AI Search (official 百度搜索 OpenAPI) — used only as a
// conservative public-title-record cross-check for Chinese-language citations
// that the international open indexes cannot cover. A hit can only *upgrade*
// the verdict; a miss never proves the citation false.

type webEvidence struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Snippet  string `json:"snippet,omitempty"`
	FullText string `json:"-"`
	Source   string `json:"source"`
}

type baiduSearchResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Refs    []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Content string `json:"content"`
	} `json:"references"`
}

// searchBaiduWeb runs one web search through the Baidu Qianfan AI Search API.
// Returns nil without error when the feature is not configured.
func (v *Verifier) searchBaiduWeb(ctx context.Context, query string) ([]webEvidence, error) {
	return v.searchBaiduWebWithSites(ctx, query, nil)
}

// searchBaiduWebWithSites runs one Baidu search, optionally restricted to a
// whitelist of sites (search_filter.match.site) — the API equivalent of typing
// a title into 百度学术 / 万方, but callable from the server.
func (v *Verifier) searchBaiduWebWithSites(ctx context.Context, query string, sites []string) ([]webEvidence, error) {
	if v == nil || v.baiduKey == "" || v.baiduBase == "" {
		return nil, nil
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if blocked := v.baiduQuotaBlocked(); blocked {
		return nil, errors.New("baidu daily free quota already exhausted")
	}
	cacheKey := "baidu-web:" + query + strings.Join(sites, ",")
	if code, body, ok := v.cacheGet(cacheKey); ok {
		if code == http.StatusOK {
			return parseBaiduWebEvidence(body)
		}
		return nil, nil
	}

	topK := 8
	if len(sites) > 0 {
		topK = 10
	}
	payload := map[string]any{
		"messages":             []map[string]string{{"role": "user", "content": query}},
		"search_source":        "baidu_search_v2",
		"resource_type_filter": []map[string]any{{"type": "web", "top_k": topK}},
		"stream":               false,
	}
	if len(sites) > 0 {
		payload["search_filter"] = map[string]any{"match": map[string]any{"site": sites}}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	release, err := v.pacerForURL(v.baiduBase).acquire(ctx, v.baiduBase)
	if err != nil {
		return nil, err
	}
	defer release()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.baiduBase, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+v.baiduKey)
	req.Header.Set("User-Agent", v.ua())
	resp, err := v.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusTooManyRequests || bytes.Contains(body, []byte("QUOTA_USER_DAILY_FREE")) {
			v.blockBaiduUntilTomorrow()
		}
		return nil, fmt.Errorf("baidu ai_search status %d", resp.StatusCode)
	}
	v.cachePut(cacheKey, resp.StatusCode, body)
	return parseBaiduWebEvidence(body)
}

func parseBaiduWebEvidence(body []byte) ([]webEvidence, error) {
	var parsed baiduSearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Code != 0 {
		return nil, fmt.Errorf("baidu ai_search code %d: %s", parsed.Code, parsed.Message)
	}
	out := make([]webEvidence, 0, len(parsed.Refs))
	for _, r := range parsed.Refs {
		title := strings.TrimSpace(stripSimpleHTML(r.Title))
		link := strings.TrimSpace(r.URL)
		if title == "" || link == "" {
			continue
		}
		full := stripSimpleHTML(r.Content)
		if runes := []rune(full); len(runes) > 1200 {
			full = string(runes[:1200])
		}
		snippet := full
		if runes := []rune(snippet); len(runes) > 200 {
			snippet = string(runes[:200])
		}
		out = append(out, webEvidence{Title: title, URL: link, Snippet: snippet, FullText: full, Source: "百度搜索"})
	}
	return out, nil
}

// baiduQuotaBlocked reports whether the daily free quota was already exhausted;
// the Baidu search API returns 429 QUOTA_USER_DAILY_FREE until midnight Beijing.
func (v *Verifier) baiduQuotaBlocked() bool {
	v.baiduMu.Lock()
	defer v.baiduMu.Unlock()
	return time.Now().Before(v.baiduBlockedUntil)
}

func (v *Verifier) blockBaiduUntilTomorrow() {
	v.baiduMu.Lock()
	defer v.baiduMu.Unlock()
	if time.Now().Before(v.baiduBlockedUntil) {
		return
	}
	now := time.Now().In(aiprovider.Beijing)
	next := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, aiprovider.Beijing).AddDate(0, 0, 1)
	v.baiduBlockedUntil = next
	log.Printf("citation-check: Baidu search daily free quota exhausted; skipping web title checks until %s", next.Format(time.RFC3339))
}

// baiduScholarlySites is the site filter used for the first (academic) pass.
var baiduScholarlySites = []string{
	"xueshu.baidu.com", "d.wanfangdata.com.cn", "s.wanfangdata.com.cn", "wanfangdata.com.cn",
	"kns.cnki.net", "www.cnki.com.cn", "cnki.net", "qikan.cqvip.com", "cqvip.com",
	"medjournals.cn", "yiigle.com", "sinomed.ac.cn", "chinaxiv.org",
}

func baiduQueryUnits(s string) int {
	u := 0
	for _, r := range s {
		if r < 128 {
			u++
		} else {
			u += 2
		}
	}
	return u
}

// truncateBaiduUnits keeps a query inside Baidu ai_search's 72-unit limit
// (1 Chinese char = 2 units, 1 ASCII char = 1 unit), using a 70-unit budget.
func truncateBaiduUnits(s string, maxUnits int) string {
	s = strings.TrimSpace(s)
	if baiduQueryUnits(s) <= maxUnits {
		return s
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		w := 2
		if r < 128 {
			w = 1
		}
		if used+w > maxUnits {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return strings.TrimSpace(b.String())
}

// buildBaiduAcademicPassQuery builds Pass 1 query (restricted to scholarly sites):
// exact title first, plus first author when both fit cleanly within 70 units.
func buildBaiduAcademicPassQuery(item extractedCitation) string {
	title := truncateBaiduUnits(item.Title, 70)
	if title == "" {
		return ""
	}
	if len(item.Authors) > 0 {
		first := strings.TrimSpace(item.Authors[0])
		if first != "" && baiduQueryUnits(title)+1+baiduQueryUnits(first) <= 70 {
			return title + " " + first
		}
	}
	return title
}

// buildBaiduOpenPassQuery builds Pass 2 query (open-web fallback): pure exact
// title without claimed author/venue so that either university-hosted journal
// pages (.edu.cn / .ac.cn) or real papers with fabricated authors still surface.
func buildBaiduOpenPassQuery(item extractedCitation) string {
	return truncateBaiduUnits(item.Title, 70)
}

var chineseScholarlyDomains = []string{
	"cnki.net", "cnki.com.cn", "wanfangdata.com.cn", "wanfangdata.com", "cqvip.com", "cqvip.cn",
	"yiigle.com", "sinomed.ac.cn", "chinaxiv.org", "medjournals.cn", "xueshu.baidu.com",
	"scholar.google", "doi.org", "cstr.cn",
}

// isScholarlyDomain reports whether a web hit looks like an academic title record
// (journal platform, index, or DOI landing page) rather than generic news/blog copy.
func isScholarlyDomain(rawURL string) bool {
	lower := strings.ToLower(rawURL)
	for _, d := range chineseScholarlyDomains {
		if strings.Contains(lower, d) {
			return true
		}
	}
	// Chinese journal platforms hosted on their own domains, e.g.
	// <journal>.ac.cn/CN/10.xxxx/yyyy or *.cn/CN/abstract/1234.shtml
	if strings.Contains(lower, ".ac.cn") || strings.Contains(lower, "/cn/") {
		return true
	}
	return false
}

// filterRelevantWebEvidence drops search noise: a hit is kept only when it
// actually contains the citation title, or scores a decent fuzzy title match.
func filterRelevantWebEvidence(title string, evidence []webEvidence) []webEvidence {
	target := normalizeForTitleMatch(title)
	if target == "" {
		return nil
	}
	out := make([]webEvidence, 0, len(evidence))
	for _, e := range evidence {
		text := nonEmpty(e.FullText, e.Snippet)
		hay := normalizeForTitleMatch(e.Title + " " + text)
		if strings.Contains(hay, target) || titleSimilarity(title, e.Title) >= 0.45 {
			out = append(out, e)
		}
	}
	return out
}

// normalizeForTitleMatch strips punctuation and whitespace so that a web page
// title containing the same Chinese article title is detected reliably.
func normalizeForTitleMatch(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// bestWebTitleHit returns the best evidence whose title/snippet contains the
// full normalized citation title, preferring scholarly domains over generic web pages.
func bestWebTitleHit(title string, evidence []webEvidence) *webEvidence {
	target := normalizeForTitleMatch(title)
	if len([]rune(target)) < 6 || len(evidence) == 0 {
		return nil
	}
	var fallback *webEvidence
	for i := range evidence {
		e := &evidence[i]
		text := nonEmpty(e.FullText, e.Snippet)
		hay := normalizeForTitleMatch(e.Title + " " + text)
		if strings.Contains(hay, target) {
			if isScholarlyDomain(e.URL) {
				return e
			}
			if fallback == nil {
				fallback = e
			}
		}
	}
	return fallback
}

var (
	chineseSidebarCutRe    = regexp.MustCompile(`(?:相似文献|相关文献|引证文献|本文参考文献|参考文献\s*[:：\[]|相关推荐|为您推荐)`)
	zhWanfangLeadRe        = regexp.MustCompile(`^\s*([\p{Han}]{2,4}(?:\s*[,，;；、]\s*[\p{Han}]{2,4}){0,6})\s*[.．]\s*([\p{Han}A-Za-z0-9（）()]{2,26})\s*[,，]\s*((?:19|20)\d{2})\s*(?:[,，]\s*\d{1,3}\s*[(（]\s*\d{1,2}\s*[)）]|[(（]\s*\d{1,2}\s*[)）]|[,，:]\s*\d{1,4}\s*[-–—])`)
	zhPreTitleAuthorsRe    = regexp.MustCompile(`(?:^|[。；\n])\s*([\p{Han}]{2,4}(?:\s*[,，;；、]\s*[\p{Han}]{2,4}){0,6})\s*[.．]\s*$`)
	zhPostTitleVenueYearRe = regexp.MustCompile(`^\s*(?:\[[A-Z/]+\])?\s*[.．]\s*([\p{Han}A-Za-z0-9（）()]{2,26})\s*[,，]\s*((?:19|20)\d{2})\b`)
	zhAuthorLabelRe        = regexp.MustCompile(`(?:【作\s*者】|(?:^|[\s|｜;；。])作\s*者\s*[:：])\s*([^\n【|｜]{2,45})`)
	zhAuthorTrailStopRe    = regexp.MustCompile(`(?i)(?:作者单位|机构|单位|刊名|期刊|出处|来源期刊|摘要|Abstract|关键词|分类号|DOI|年\s*[,，]\s*卷).*$`)
	zhVenueLabelRe         = regexp.MustCompile(`(?:【(?:刊\s*名|出\s*处|期\s*刊)】|(?:^|[\s|｜;；。])(?:刊\s*名|期\s*刊|出\s*处|来源期刊)\s*[:：])\s*《?([^》\n【|｜,，;；:：(（]{2,28})》?`)
	zhYearLabelRe          = regexp.MustCompile(`(?:年\s*[,，]\s*卷\s*[(（]期[)）]\s*[:：]?|【年\s*[,，(（]?卷?期?[)）]?】|(?:出版年|发表年份|发表时间|年卷期)\s*[:：])\s*((?:19|20)\d{2})\b`)
	zhGuillemetIssueRe     = regexp.MustCompile(`《([\p{Han}A-Za-z0-9（）()]{2,26})》\s*[,，]?\s*((?:19|20)\d{2})\s*(?:年\s*第?\s*\d{1,2}\s*期|[,，]\s*\d{1,3}\s*[(（]\s*\d{1,2}\s*[)）]|[(（]\s*\d{1,2}\s*[)）]\s*期?)`)
	zhHanNameSplitRe       = regexp.MustCompile(`[,，;；、\s]+`)
)

var chinesePlatformKeywords = []string{
	"万方", "知网", "维普", "百度学术", "百度文库", "掌桥", "道客", "豆丁",
	"超星", "龙源", "钛学术", "爱学术", "读秀", "国家哲学社会科学", "sinomed",
	"中华医学期刊全文",
}

func isChinesePlatformName(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	if low == "" {
		return true
	}
	for _, kw := range chinesePlatformKeywords {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

func trimChineseSidebarNoise(s string) string {
	if loc := chineseSidebarCutRe.FindStringIndex(s); loc != nil {
		return strings.TrimSpace(s[:loc[0]])
	}
	return strings.TrimSpace(s)
}

func parseChineseSnippetAuthors(raw string) []string {
	cleaned := zhAuthorTrailStopRe.ReplaceAllString(strings.TrimSpace(raw), "")
	parts := zhHanNameSplitRe.Split(cleaned, -1)
	var out []string
	for _, p := range parts {
		p = strings.Trim(p, "[]()（）【】.．:：1234567890*†")
		if p == "" || p == "等" {
			continue
		}
		runes := []rune(p)
		if len(runes) < 2 || len(runes) > 4 {
			continue
		}
		allHan := true
		for _, r := range runes {
			if !unicode.Is(unicode.Han, r) {
				allHan = false
				break
			}
		}
		if !allHan {
			continue
		}
		if strings.ContainsAny(p, "院系部所科局室校") && (strings.Contains(p, "大学") || strings.Contains(p, "学院") || strings.Contains(p, "医院")) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// inspectChineseWebRecord cross-checks claimed author, venue, and year against
// structured bibliographic clues inside matching Chinese scholarly search hits.
// It flags a field mismatch only when an explicit bibliographic header/label
// shows a different value AND no matching scholarly hit confirms the student's value.
func inspectChineseWebRecord(item extractedCitation, evidence []webEvidence, primary *webEvidence) (diffs []citationDiff, confirmedFields []string) {
	target := normalizeForTitleMatch(item.Title)
	var hits []webEvidence
	if primary != nil {
		hits = append(hits, *primary)
	}
	for _, e := range evidence {
		if primary != nil && e.URL == primary.URL {
			continue
		}
		if !isScholarlyDomain(e.URL) {
			continue
		}
		hay := normalizeForTitleMatch(e.Title + " " + nonEmpty(e.FullText, e.Snippet))
		if target != "" && strings.Contains(hay, target) {
			hits = append(hits, e)
		}
	}

	authorConfirmed := false
	venueConfirmed := false
	yearConfirmed := false

	var actualAuthors []string
	var actualVenue string
	var actualYear int

	firstClaimedAuthor := ""
	if len(item.Authors) > 0 {
		firstClaimedAuthor = extractAuthorSurname(item.Authors[0])
	}
	normClaimedVenue := normalizeForTitleMatch(item.Venue)
	cleanTitle := strings.TrimSpace(item.Title)

	for _, e := range hits {
		body := trimChineseSidebarNoise(nonEmpty(e.FullText, e.Snippet))
		combined := e.Title + "\n" + body
		normCombined := normalizeForTitleMatch(combined)

		if utf8.RuneCountInString(firstClaimedAuthor) >= 2 && strings.Contains(combined, firstClaimedAuthor) {
			authorConfirmed = true
		}
		if utf8.RuneCountInString(normClaimedVenue) >= 2 && strings.Contains(normCombined, normClaimedVenue) {
			venueConfirmed = true
		}
		if item.Year > 0 {
			for _, y := range []int{item.Year, item.Year - 1, item.Year + 1} {
				if strings.Contains(combined, strconv.Itoa(y)) {
					yearConfirmed = true
					break
				}
			}
		}

		// 1. Wanfang leading header: "刘洋,周敏.中国数字医学,2024,19(4):31-37"
		if m := zhWanfangLeadRe.FindStringSubmatch(body); len(m) == 4 {
			if len(actualAuthors) == 0 {
				actualAuthors = parseChineseSnippetAuthors(m[1])
			}
			if actualVenue == "" && !isChinesePlatformName(m[2]) {
				actualVenue = strings.TrimSpace(m[2])
			}
			if actualYear == 0 {
				actualYear, _ = strconv.Atoi(m[3])
			}
		}

		// 2. CNKI / GB/T 7714 inline header around the exact title
		if cleanTitle != "" {
			if idx := strings.Index(body, cleanTitle); idx >= 0 {
				pre := body[:idx]
				suf := body[idx+len(cleanTitle):]
				if len(actualAuthors) == 0 {
					if m := zhPreTitleAuthorsRe.FindStringSubmatch(pre); len(m) == 2 {
						actualAuthors = parseChineseSnippetAuthors(m[1])
					}
				}
				if m := zhPostTitleVenueYearRe.FindStringSubmatch(suf); len(m) == 3 {
					if actualVenue == "" && !isChinesePlatformName(m[1]) {
						actualVenue = strings.TrimSpace(m[1])
					}
					if actualYear == 0 {
						actualYear, _ = strconv.Atoi(m[2])
					}
				}
			}
		}

		// 3. Explicit labeled fields (【作者】/ 作者：, 【刊名】/ 期刊：, 年,卷(期)：)
		if len(actualAuthors) == 0 {
			if m := zhAuthorLabelRe.FindStringSubmatch(body); len(m) == 2 {
				actualAuthors = parseChineseSnippetAuthors(m[1])
			}
		}
		if actualVenue == "" {
			if m := zhVenueLabelRe.FindStringSubmatch(body); len(m) == 2 && !isChinesePlatformName(m[1]) {
				actualVenue = strings.TrimSpace(m[1])
			}
		}
		if actualYear == 0 {
			if m := zhYearLabelRe.FindStringSubmatch(body); len(m) == 2 {
				actualYear, _ = strconv.Atoi(m[1])
			}
		}

		// 4. Guillemet journal + year/issue: "《现代教育技术》2022年第5期"
		if actualVenue == "" || actualYear == 0 {
			if m := zhGuillemetIssueRe.FindStringSubmatch(combined); len(m) == 3 && !isChinesePlatformName(m[1]) {
				if actualVenue == "" {
					actualVenue = strings.TrimSpace(m[1])
				}
				if actualYear == 0 {
					actualYear, _ = strconv.Atoi(m[2])
				}
			}
		}
	}

	if !venueConfirmed && item.Venue != "" && actualVenue != "" && !venueConflict(item.Venue, actualVenue) {
		venueConfirmed = true
	}
	if !yearConfirmed && item.Year > 0 && actualYear > 0 && absInt(item.Year-actualYear) <= 1 {
		yearConfirmed = true
	}
	if !authorConfirmed && len(item.Authors) > 0 && len(actualAuthors) > 0 {
		actualSet := make(map[string]bool, len(actualAuthors))
		for _, a := range actualAuthors {
			if sn := extractAuthorSurname(a); sn != "" {
				actualSet[sn] = true
			}
		}
		for _, c := range item.Authors {
			if sn := extractAuthorSurname(c); sn != "" && actualSet[sn] {
				authorConfirmed = true
				break
			}
		}
	}

	if authorConfirmed && len(item.Authors) > 0 {
		confirmedFields = append(confirmedFields, "作者")
	} else if len(item.Authors) > 0 && len(actualAuthors) > 0 {
		diffs = append(diffs, citationDiff{
			Field:   "作者",
			Claimed: strings.Join(item.Authors, ", "),
			Actual:  formatAuthorPreview(actualAuthors),
		})
	}

	if yearConfirmed && item.Year > 0 {
		confirmedFields = append(confirmedFields, "年份")
	} else if item.Year > 0 && actualYear >= 1900 && absInt(item.Year-actualYear) >= 2 {
		diffs = append(diffs, citationDiff{
			Field:   "年份",
			Claimed: strconv.Itoa(item.Year),
			Actual:  strconv.Itoa(actualYear),
		})
	}

	if venueConfirmed && item.Venue != "" {
		confirmedFields = append(confirmedFields, "期刊")
	} else if item.Venue != "" && actualVenue != "" && venueConflict(item.Venue, actualVenue) {
		diffs = append(diffs, citationDiff{
			Field:   "发表载体",
			Claimed: item.Venue,
			Actual:  actualVenue,
		})
	}

	if pageErr := detectInvertedPages(item.Pages); pageErr != "" {
		diffs = append(diffs, citationDiff{
			Field:   "页码范围",
			Claimed: item.Pages,
			Actual:  pageErr,
		})
	}

	return diffs, confirmedFields
}

// Worker pool & single item verification

func (v *Verifier) verifyAll(ctx context.Context, items []extractedCitation) []Result {
	return v.VerifyAllStream(ctx, items, nil)
}

// VerifyAllStream verifies citations in parallel and calls onItem as soon as a
// single citation is finished, so callers can stream progress to the browser.
func (v *Verifier) VerifyAllStream(ctx context.Context, items []extractedCitation, onItem func(index int, res Result)) []Result {
	results := make([]Result, len(items))
	if len(items) == 0 {
		return results
	}
	workers := citationWorkerCount
	if len(items) < workers {
		workers = len(items)
	}
	jobs := make(chan int, len(items))
	for i := range items {
		jobs <- i
	}
	close(jobs)

	var cbMu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				// Per-citation ceiling: one slow upstream can only cost this item,
				// never the whole batch.
				itemCtx, cancel := context.WithTimeout(ctx, citationPerItemTimeout)
				res := v.verifyBibliographicItem(itemCtx, items[idx])
				cancel()
				results[idx] = res
				if onItem != nil {
					cbMu.Lock()
					onItem(idx, res)
					cbMu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return results
}

func mergeAcademicWorks(primary, secondary *academicWork) *academicWork {
	if primary == nil {
		return secondary
	}
	if secondary == nil {
		return primary
	}
	out := *primary
	if out.Title == "" {
		out.Title = secondary.Title
	}
	if len(out.Authors) == 0 {
		out.Authors = secondary.Authors
	}
	if out.Year == 0 {
		out.Year = secondary.Year
	}
	if out.Venue == "" {
		out.Venue = secondary.Venue
	}
	if out.DOI == "" {
		out.DOI = secondary.DOI
	}
	if out.URL == "" {
		out.URL = secondary.URL
	}
	if out.Abstract == "" {
		out.Abstract = secondary.Abstract
	}
	return &out
}

func (v *Verifier) verifyBibliographicItem(ctx context.Context, item extractedCitation) Result {
	res := v.verifyBibliographicItemRaw(ctx, item)
	res.EvidenceSummary = sanitizeCitationCopy(res.EvidenceSummary)
	if res.TeacherQuestion == "" {
		res.TeacherQuestion = defaultTeacherQuestion(&res)
	}
	res.TeacherQuestion = sanitizeCitationCopy(res.TeacherQuestion)
	return res
}

func (v *Verifier) verifyBibliographicItemRaw(ctx context.Context, item extractedCitation) Result {
	res := Result{
		ID:          item.ID,
		Marker:      item.Marker,
		RawCitation: item.RawCitation,
		Parsed: citationParsedView{
			Title:   item.Title,
			Authors: nonNilSlice(item.Authors),
			Year:    item.Year,
			Venue:   item.Venue,
			DOI:     item.DOI,
			ArxivID: item.ArxivID,
			PMID:    item.PMID,
			Lang:    item.Lang,
			DocType: item.DocType,
		},
		SourcesChecked: []string{},
		Diffs:          []citationDiff{},
		SearchQuery:    buildSearchQuery(item),
	}

	sourcesSet := map[string]bool{}
	addSource := func(name string) {
		if !sourcesSet[name] {
			sourcesSet[name] = true
			res.SourcesChecked = append(res.SourcesChecked, name)
		}
	}

	var doiWork *academicWork
	doiStatus := "" // "found", "not_found", "handle_only", "error"
	doiNetErr := false

	// Step A: Fault-tolerant DOI multi-source resolution (Crossref + OpenAlex,
	// with unconditional DOI.org Handle fallback whenever metadata is not resolved).
	if item.DOI != "" {
		var crWork, oaWork *academicWork
		var crErr, oaErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			crWork, _, crErr = v.lookupCrossrefDOI(ctx, item.DOI)
		}()
		go func() {
			defer wg.Done()
			oaWork, _, oaErr = v.lookupOpenAlexDOI(ctx, item.DOI)
		}()
		wg.Wait()

		if crErr == nil {
			addSource("Crossref")
		}
		if oaErr == nil {
			addSource("OpenAlex")
		}

		doiWork = mergeAcademicWorks(crWork, oaWork)
		if doiWork != nil {
			doiStatus = "found"
		} else {
			// Always query the authoritative global DOI Handle root whenever
			// neither Crossref nor OpenAlex resolved metadata — even if one of
			// them suffered a transient error — so a definitive 404 or valid
			// non-Crossref handle is never masked by a single upstream hiccup.
			exists, found404, hErr := v.lookupDOIHandle(ctx, item.DOI)
			if hErr == nil {
				addSource("DOI.org")
				if exists {
					doiStatus = "handle_only"
				} else if found404 {
					doiStatus = "not_found"
				}
			} else if crErr != nil && oaErr != nil {
				doiNetErr = true
				doiStatus = "error"
			}
		}
	}

	doiTitleSim := 0.0
	if doiWork != nil && item.Title != "" {
		doiTitleSim = titleSimilarity(item.Title, doiWork.Title)
	}

	// Step A2: Direct arXiv ID resolution via the official arXiv Atom API.
	var arxivWork *academicWork
	arxivStatus := "" // "found", "not_found", "error"
	arxivNetErr := false
	if item.ArxivID != "" && v.arxivBase != "" {
		aw, notFound, aErr := v.lookupArxivID(ctx, item.ArxivID)
		if aErr == nil {
			addSource("arXiv")
			if aw != nil {
				arxivWork = aw
				arxivStatus = "found"
			} else if notFound {
				arxivStatus = "not_found"
			}
		} else {
			arxivNetErr = true
			arxivStatus = "error"
		}
	}
	arxivTitleSim := 0.0
	if arxivWork != nil && item.Title != "" {
		arxivTitleSim = titleSimilarity(item.Title, arxivWork.Title)
	}

	// Step B: Fault-tolerant Title / bibliographic search when DOI / arXiv ID
	// didn't already confirm the exact paper and venue.
	var bestWork *academicWork
	bestSim := 0.0
	okSearchDBs := 0

	confirmedByDOI := doiWork != nil && doiTitleSim >= 0.82
	confirmedByArxiv := item.DOI == "" && arxivWork != nil && arxivTitleSim >= 0.82 &&
		(item.Venue == "" || !venueConflict(item.Venue, arxivWork.Venue))
	needTitleSearch := !confirmedByDOI && !confirmedByArxiv
	skipLatinIndexes := false
	if needTitleSearch && (item.Title != "" || item.PMID != "") {
		// Crossref / OpenAlex barely index Chinese-language titles; searching them
		// with a pure-Chinese title only burns a request (and occasionally a 12s
		// timeout) per citation. EuropePMC and the Baidu record check still run.
		skipLatinIndexes = item.DOI == "" && isMostlyCJK(item.Title)
		var oaList, crList []*academicWork
		var oaErr, crErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			if skipLatinIndexes {
				oaErr = errors.New("skipped for Chinese title")
				return
			}
			oaList, oaErr = v.searchOpenAlex(ctx, item.Title)
		}()
		go func() {
			defer wg.Done()
			if skipLatinIndexes {
				crErr = errors.New("skipped for Chinese title")
				return
			}
			crList, crErr = v.searchCrossref(ctx, buildBibliographicQuery(item))
		}()
		wg.Wait()

		if oaErr == nil {
			addSource("OpenAlex")
			okSearchDBs++
		}
		if crErr == nil {
			addSource("Crossref")
			okSearchDBs++
		}

		allCands := append([]*academicWork{}, oaList...)
		allCands = append(allCands, crList...)
		bestWork, bestSim = pickBestCandidate(item, allCands)

		// Authoritative Chinese scholarly lookup via Wanfang Open Academic Search
		// (万方文献检索): covers 360M+ Chinese/international journals, theses,
		// conferences, standards, and patents with structured metadata & abstracts.
		if v.wanfangKey != "" && item.Title != "" && (item.Lang != "en" || isMostlyCJK(item.Title)) && bestSim < 0.82 {
			wfList, wfErr := v.searchWanfang(ctx, item)
			if wfErr == nil {
				addSource("万方数据")
				okSearchDBs++
				if len(wfList) > 0 {
					allCands = append(allCands, wfList...)
					bestWork, bestSim = pickBestCandidate(item, allCands)
				}
			}
		}

		// Supplement with EuropePMC when Crossref/OpenAlex didn't find >= 0.82
		// (covers 4,400+ Chinese medical journals + 45M+ English works, and serves
		// as an independent tie-breaker if either Crossref or OpenAlex had a hiccup).
		// Skip when a pure-Chinese title was already confirmed by Wanfang.
		if item.Title != "" && (!skipLatinIndexes || bestSim < 0.82) && (bestSim < 0.82 || okSearchDBs < 2) && v.europepmcBase != "" {
			epList, epErr := v.searchEuropePMC(ctx, item.Title)
			if epErr == nil {
				addSource("EuropePMC")
				okSearchDBs++
				if len(epList) > 0 {
					allCands = append(allCands, epList...)
					bestWork, bestSim = pickBestCandidate(item, allCands)
				}
			}
		}

		// Supplement with PubMed for English papers when bestSim < 0.78 or PMID given.
		if item.Lang == "en" && (bestSim < 0.78 || item.PMID != "") {
			pmList, pmErr := v.searchPubMed(ctx, item.Title, item.PMID)
			if pmErr == nil {
				addSource("PubMed")
				okSearchDBs++
				if len(pmList) > 0 {
					allCands = append(allCands, pmList...)
					bestWork, bestSim = pickBestCandidate(item, allCands)
				}
			} else if strings.TrimSpace(item.PMID) != "" && okSearchDBs == 0 {
				addSource("PubMed")
			}
		}

		if bestWork != nil && bestSim >= 0.82 {
			bestWork = enrichMatchedCandidate(bestWork, allCands)
		}
	}

	// Step C: Chinese-language public title-record waterfall via the official
	// Baidu search OpenAPI:
	//   Pass 1 — restricted to academic sites (知网/万方/维普/百度学术/中华医学期刊)
	//            using "exact title + first author": 1-call hit for standard papers,
	//            never shadowed by blog/news reposts, saves 50% daily search quota.
	//   Pass 2 — open-web fallback with pure exact title only when Pass 1 did not
	//            land an academic-site title hit (catches .edu.cn/.ac.cn journal
	//            sites and real papers whose authors were altered).
	var baiduHit *webEvidence
	var baiduEvidence []webEvidence
	baiduSearched := false
	baiduPasses := 0
	baiduHitCount := 0
	if v.baiduKey != "" && item.Title != "" && item.Lang != "en" &&
		!confirmedByDOI && !confirmedByArxiv && bestSim < 0.82 {
		acadQ := buildBaiduAcademicPassQuery(item)
		if acadQ != "" {
			siteHits, sErr := v.searchBaiduWebWithSites(ctx, acadQ, baiduScholarlySites)
			if sErr == nil {
				baiduSearched = true
				baiduPasses++
				baiduEvidence = append(baiduEvidence, siteHits...)
				baiduHitCount = len(baiduEvidence)
				addSource("百度搜索")
				baiduHit = bestWebTitleHit(item.Title, baiduEvidence)
			}

			if baiduHit == nil || !isScholarlyDomain(baiduHit.URL) {
				openQ := buildBaiduOpenPassQuery(item)
				if openQ != "" {
					if openHits, oErr := v.searchBaiduWeb(ctx, openQ); oErr == nil {
						baiduSearched = true
						baiduPasses++
						addSource("百度搜索")
						seenURL := make(map[string]bool, len(baiduEvidence))
						for _, e := range baiduEvidence {
							seenURL[e.URL] = true
						}
						for _, e := range openHits {
							if !seenURL[e.URL] {
								baiduEvidence = append(baiduEvidence, e)
								seenURL[e.URL] = true
							}
						}
						baiduHitCount = len(baiduEvidence)
						baiduHit = bestWebTitleHit(item.Title, baiduEvidence)
					}
				}
			}

			if baiduSearched {
				relevant := filterRelevantWebEvidence(item.Title, baiduEvidence)
				if len(relevant) > 4 {
					relevant = relevant[:4]
				}
				res.WebEvidence = relevant
				res.WebSearchCount = baiduHitCount
			}
		}
	}

	// --- Deterministic 4-state decision tree ---

	// Rule 1: Claimed DOI definitively 404 (HANDLE NOT FOUND) & no title match.
	if item.DOI != "" && doiStatus == "not_found" && bestSim < 0.75 && arxivTitleSim < 0.75 {
		if needTitleSearch && item.Title != "" && okSearchDBs == 0 {
			setManualCheck(&res, "外部学术库网络波动",
				fmt.Sprintf("所附 DOI（%s）在 DOI.org 返回未找到，但标题检索时外部开放学术库均未响应，未能完成全库排除；建议稍后重试或人工核对原文。", item.DOI))
			return res
		}
		res.Verdict = verdictHighRisk
		res.VerdictLabel = verdictLabelFor(verdictHighRisk)
		res.ReasonTag = "DOI 不存在 · 全库未检出"
		res.EvidenceSummary = fmt.Sprintf("所附 DOI（%s）在 DOI.org 全球注册库返回 404 不存在，且在已响应的开放学术库（%s）按标题检索均未发现匹配记录。",
			item.DOI, strings.Join(res.SourcesChecked, " / "))
		return res
	}

	// Rule 1b: Claimed arXiv ID definitively not found on arXiv & no title match.
	if item.ArxivID != "" && arxivStatus == "not_found" && doiWork == nil && bestSim < 0.75 {
		if needTitleSearch && item.Title != "" && okSearchDBs == 0 {
			setManualCheck(&res, "外部学术库网络波动",
				fmt.Sprintf("所附 arXiv 编号（%s）在 arXiv 官方库返回未找到，但标题检索时其他开放学术库未响应；建议稍后重试或人工核对。", item.ArxivID))
			return res
		}
		res.Verdict = verdictHighRisk
		res.VerdictLabel = verdictLabelFor(verdictHighRisk)
		res.ReasonTag = "arXiv 编号不存在 · 全库未检出"
		res.EvidenceSummary = fmt.Sprintf("所附 arXiv 编号（%s）在 arXiv 官方库返回不存在，且在已响应的开放学术库（%s）按标题检索均未发现匹配记录。",
			item.ArxivID, strings.Join(res.SourcesChecked, " / "))
		return res
	}

	// Rule 2: Claimed DOI resolves to a completely different paper (Hijacked / Mismatched DOI).
	if item.DOI != "" && doiWork != nil && item.Title != "" && doiTitleSim < 0.45 {
		res.DOIActualWork = doiWork
		if bestWork != nil && bestSim >= 0.82 {
			// The paper itself exists, only the DOI (and possibly other fields) was wrong.
			diffs := computeMetadataDiffs(item, bestWork)
			diffs = append(diffs, citationDiff{
				Field:   "DOI",
				Claimed: item.DOI,
				Actual:  nonEmpty(bestWork.DOI, "该 DOI 实际指向《"+doiWork.Title+"》"),
			})
			res.Verdict = verdictMetadataMismatch
			res.VerdictLabel = verdictLabelFor(verdictMetadataMismatch)
			res.ReasonTag = "DOI 填写错误"
			res.MatchedWork = bestWork
			res.Diffs = diffs
			res.EvidenceSummary = fmt.Sprintf("按标题检索到真实论文《%s》（%d），但引文所附 DOI（%s）实际指向另一篇文献《%s》（%d）。",
				bestWork.Title, bestWork.Year, item.DOI, doiWork.Title, doiWork.Year)
			return res
		}
		if okSearchDBs == 0 {
			setManualCheck(&res, "DOI 指向不符 · 标题检索未响应",
				fmt.Sprintf("所附 DOI（%s）实际指向《%s》（%s, %d），与引文标题明显不符；因标题检索接口暂时未响应，建议重试或核对原文。",
					item.DOI, doiWork.Title, nonEmpty(doiWork.Venue, "未知载体"), doiWork.Year))
			return res
		}
		res.Verdict = verdictHighRisk
		res.VerdictLabel = verdictLabelFor(verdictHighRisk)
		res.ReasonTag = "DOI 张冠李戴"
		res.EvidenceSummary = fmt.Sprintf("引文所附 DOI（%s）实际指向 %d 年发表的《%s》（%s），与所写标题完全不符，且按标题在开放学术库中未检索到该论文。",
			item.DOI, doiWork.Year, doiWork.Title, nonEmpty(doiWork.Venue, "未知载体"))
		return res
	}

	// Rule 2b: Claimed arXiv ID resolves to a completely different paper (Hijacked arXiv ID).
	if item.ArxivID != "" && arxivWork != nil && item.Title != "" && arxivTitleSim < 0.45 {
		res.DOIActualWork = arxivWork
		if bestWork != nil && bestSim >= 0.82 {
			diffs := computeMetadataDiffs(item, bestWork)
			diffs = append(diffs, citationDiff{
				Field:   "arXiv 编号",
				Claimed: item.ArxivID,
				Actual:  "该编号实际指向《" + arxivWork.Title + "》",
			})
			res.Verdict = verdictMetadataMismatch
			res.VerdictLabel = verdictLabelFor(verdictMetadataMismatch)
			res.ReasonTag = "arXiv 编号填写错误"
			res.MatchedWork = bestWork
			res.Diffs = diffs
			res.EvidenceSummary = fmt.Sprintf("按标题检索到真实论文《%s》（%d），但引文所附 arXiv 编号（%s）实际指向另一篇文献《%s》（%d）。",
				bestWork.Title, bestWork.Year, item.ArxivID, arxivWork.Title, arxivWork.Year)
			return res
		}
		if needTitleSearch && okSearchDBs == 0 {
			setManualCheck(&res, "arXiv 指向不符 · 标题检索未响应",
				fmt.Sprintf("所附 arXiv 编号（%s）实际指向《%s》（%d），与引文标题明显不符；因标题检索接口暂时未响应，建议重试或核对原文。",
					item.ArxivID, arxivWork.Title, arxivWork.Year))
			return res
		}
		res.Verdict = verdictHighRisk
		res.VerdictLabel = verdictLabelFor(verdictHighRisk)
		res.ReasonTag = "arXiv 编号张冠李戴"
		res.EvidenceSummary = fmt.Sprintf("引文所附 arXiv 编号（%s）实际指向 %d 年预印本《%s》，与所写标题完全不符，且按标题在开放学术库中未检索到该论文。",
			item.ArxivID, arxivWork.Year, arxivWork.Title)
		return res
	}

	// Rule 3: Strong title match found (via DOI, arXiv ID, or title search).
	var matched *academicWork
	if doiWork != nil && (item.Title == "" || doiTitleSim >= 0.82) {
		matched = mergeAcademicWorks(doiWork, arxivWork)
	} else if bestWork != nil && bestSim >= 0.82 {
		if arxivWork != nil && arxivTitleSim >= 0.82 {
			matched = mergeAcademicWorks(bestWork, arxivWork)
		} else {
			matched = bestWork
		}
	} else if arxivWork != nil && (item.Title == "" || arxivTitleSim >= 0.82) {
		matched = arxivWork
	}
	if matched != nil {
		res.MatchedWork = matched
		diffs := computeMetadataDiffs(item, matched)
		if item.DOI != "" && doiStatus == "not_found" {
			diffs = append(diffs, citationDiff{
				Field:   "DOI",
				Claimed: item.DOI + "（DOI.org 返回不存在）",
				Actual:  nonEmpty(matched.DOI, "权威库未登记该 DOI"),
			})
		} else if item.DOI != "" && matched.DOI != "" && !strings.EqualFold(item.DOI, matched.DOI) {
			diffs = append(diffs, citationDiff{
				Field:   "DOI",
				Claimed: item.DOI,
				Actual:  matched.DOI,
			})
		}
		if item.ArxivID != "" && arxivStatus == "not_found" {
			diffs = append(diffs, citationDiff{
				Field:   "arXiv 编号",
				Claimed: item.ArxivID + "（arXiv 官方库返回不存在）",
				Actual:  "arXiv 无此编号",
			})
		}
		if pageErr := detectInvertedPages(item.Pages); pageErr != "" {
			diffs = append(diffs, citationDiff{
				Field:   "页码范围",
				Claimed: item.Pages,
				Actual:  pageErr,
			})
		}

		if len(diffs) == 0 {
			res.Verdict = verdictVerified
			res.VerdictLabel = verdictLabelFor(verdictVerified)
			res.ReasonTag = ""
			yearNote := ""
			if item.Year > 0 && matched.Year > 0 && absInt(item.Year-matched.Year) == 1 {
				yearNote = fmt.Sprintf("（年份相差 1 年：%d vs %d，属 Online First/正式出版常见跨年浮动，未计为错误）", item.Year, matched.Year)
			}
			res.EvidenceSummary = fmt.Sprintf("在权威开放学术库（%s）检索到对应记录，标题、作者、年份与发表载体均吻合%s。",
				strings.Join(res.SourcesChecked, " / "), yearNote)
			return res
		}

		res.Verdict = verdictMetadataMismatch
		res.VerdictLabel = verdictLabelFor(verdictMetadataMismatch)
		res.Diffs = diffs
		res.ReasonTag = summarizeDiffTag(diffs)
		res.EvidenceSummary = fmt.Sprintf("权威开放学术库命中同名真实文献《%s》（%d），但与引文所写信息存在 %d 处字段出入，详见下方对照。",
			matched.Title, matched.Year, len(diffs))
		return res
	}

	// Rule 3b: Chinese scholarly title-record hit via Baidu search — cross-check
	// author, venue, and year against the returned scholarly record snippet so
	// stitched citations ("real Chinese title + wrong author/year/journal") are caught.
	if item.Lang == "zh" && baiduHit != nil && isScholarlyDomain(baiduHit.URL) {
		diffs, confirmedFields := inspectChineseWebRecord(item, baiduEvidence, baiduHit)
		if len(diffs) > 0 {
			res.Verdict = verdictMetadataMismatch
			res.VerdictLabel = verdictLabelFor(verdictMetadataMismatch)
			res.Diffs = diffs
			res.ReasonTag = summarizeDiffTag(diffs)
			res.EvidenceSummary = fmt.Sprintf("百度题录检索在学术站点命中同名中文文献《%s》（%s），但公开题录摘要中的书目信息与引文所写存在 %d 处出入，详见下方对照。",
				nonEmpty(baiduHit.Title, item.Title), baiduHit.URL, len(diffs))
			return res
		}
		res.Verdict = verdictVerified
		res.VerdictLabel = verdictLabelFor(verdictVerified)
		if len(confirmedFields) >= 2 {
			res.ReasonTag = "中文题录命中 · 字段吻合"
			res.EvidenceSummary = fmt.Sprintf("百度题录检索在学术站点命中《%s》（%s），公开摘要中的%s均与引文吻合；卷期与起止页码可点开题录链接进一步确认。",
				nonEmpty(baiduHit.Title, item.Title), baiduHit.URL, strings.Join(confirmedFields, "、"))
		} else {
			res.ReasonTag = "中文题录命中 · 百度搜索"
			res.EvidenceSummary = fmt.Sprintf("百度题录检索在学术站点命中题目一致的公开题录页《%s》（%s）；公开摘要片段未完整呈现作者/刊期字段，建议点开题录链接核对作者与卷期页码。",
				nonEmpty(baiduHit.Title, item.Title), baiduHit.URL)
		}
		return res
	}

	// Intrinsic metadata sanity checks (future year / inverted pages) before open-DB fallback.
	currentYear := time.Now().In(aiprovider.Beijing).Year()
	if item.Year > currentYear+1 {
		res.Verdict = verdictHighRisk
		res.VerdictLabel = verdictLabelFor(verdictHighRisk)
		res.ReasonTag = "发表年份超前异常"
		res.EvidenceSummary = fmt.Sprintf("引文标注发表年份为 %d 年（超出当前年份），且开放学术库未检索到匹配记录。", item.Year)
		return res
	}
	if pageErr := detectInvertedPages(item.Pages); pageErr != "" {
		res.Verdict = verdictMetadataMismatch
		res.VerdictLabel = verdictLabelFor(verdictMetadataMismatch)
		res.ReasonTag = "起止页码倒挂"
		res.Diffs = []citationDiff{{Field: "页码范围", Claimed: item.Pages, Actual: pageErr}}
		res.EvidenceSummary = fmt.Sprintf("引文页码范围（%s）存在起止倒挂异常，且开放学术库暂未检索到对应标题，请重点核实原刊页码。", item.Pages)
		return res
	}

	// Rule 4: No high-confidence title match (< 0.82). Strictly enforce Fail-Safe boundaries.
	// A pure-Chinese title intentionally skips Crossref/OpenAlex, so "no source
	// answered" is not a network problem there — the Chinese branch below handles it.
	if doiNetErr || (arxivNetErr && okSearchDBs == 0) || (needTitleSearch && okSearchDBs == 0 && !skipLatinIndexes) {
		setManualCheck(&res, "外部学术库网络波动",
			"本次连接外部开放学术数据库时全部请求均超时或受限，未能完成自动查证；未检出不代表文献有问题，建议稍后重试或点击下方学术检索链接核对。")
		return res
	}

	if item.Lang == "zh" {
		if baiduHit != nil {
			setManualCheck(&res, "公开网页题录吻合 · 建议核对原刊",
				fmt.Sprintf("百度搜索命中题目一致的公开网页《%s》，但该页不属于知网/万方/维普等学术题录站，无法据此确认期刊卷期与页码，请对照原刊核对。", nonEmpty(baiduHit.Title, item.Title)))
			return res
		}
		if v.baiduKey != "" && v.baiduQuotaBlocked() {
			setManualCheck(&res, "百度题录额度用尽 · 一键跳转核对",
				fmt.Sprintf("本服务使用的百度联网题录检索今日免费额度（约 50 次/天）已用完，暂时无法自动做中文题录比对；已检索的国际开放库（%s）未命中该中文期刊。下方可直接一键到百度学术或万方核对，明日 00:00 额度自动恢复。",
					strings.Join(res.SourcesChecked, " / ")))
			return res
		}
		if baiduSearched {
			// Both passes (academic sites first, then open web) came back with
			// plenty of results and zero title match: report that decisively.
			if baiduPasses >= 2 && baiduHitCount >= 5 && utf8.RuneCountInString(strings.TrimSpace(item.Title)) >= 8 {
				res.Verdict = verdictHighRisk
				res.VerdictLabel = verdictLabelFor(verdictHighRisk)
				res.ReasonTag = "全库题录未匹配 · 标题未检出"
				res.EvidenceSummary = fmt.Sprintf("已检索国际开放库，并通过百度搜索做了两轮题录核对：第一轮限定在百度学术 / 万方 / 知网 / 维普等学术站点按「标题 + 第一作者」检索，第二轮放开全网按标题检索。两轮共返回 %d 条结果，均未出现与本条题目一致的题录页。正规收录的中文期刊论文通常至少有公开题录页，建议核对原文 PDF 首页或数据库检索记录；若查无原文，可视为该标题无法核实。",
					baiduHitCount)
				return res
			}
			setManualCheck(&res, "中文题录未命中 · 一键跳转核对",
				fmt.Sprintf("已检索国际开放库（%s），并通过百度搜索题录核对（限定百度学术/万方/知网/维普 + 全网兜底），共返回 %d 条结果，均未出现与本条题目一致的题录页；因检索返回结果偏少不足以定论，仍建议人工核对一次。",
					strings.Join(res.SourcesChecked, " / "), baiduHitCount))
			return res
		}
		setManualCheck(&res, "知网/万方闭源库 · 一键跳转核对",
			"已检索国际开放库（"+strings.Join(res.SourcesChecked, " / ")+"）未命中，且本次未启用联网题录检索（百度搜索额度或配置不可用），因此还不能判断该标题是否存在。可用下方按钮到百度学术或万方自查一次。")
		return res
	}

	if doiStatus == "handle_only" {
		setManualCheck(&res, "DOI 有效 · 开放库未收录",
			fmt.Sprintf("DOI Handle 官方接口确认 DOI（%s）真实存在，但 Crossref / OpenAlex 开放元数据暂未收录该条目，建议直接点击 DOI 链接人工核对。", item.DOI))
		return res
	}

	if item.DocType == "book" || item.DocType == "thesis" || item.DocType == "web" || item.DocType == "other" {
		setManualCheck(&res, "非期刊文献 · 需人工核对",
			"图书、学位论文、报告或网页类文献在国际期刊开放索引中覆盖不全，未检出不代表不存在，请通过图书馆目录或原始网址核对。")
		return res
	}

	// For unfound English journal/conference/preprint without DOI, require at least
	// 2 independent open databases to have responded 200 OK before calling high_risk.
	if item.Lang == "en" && significantWordCount(item.Title) >= 4 && bestSim < 0.65 {
		if okSearchDBs < 2 {
			setManualCheck(&res, "单库未检出 · 建议二次核对",
				fmt.Sprintf("已在 %s 检索未发现匹配，但其余开放学术库本次响应受限，为避免单库漏收误判，建议点击下方检索链接二次确认。",
					strings.Join(res.SourcesChecked, " / ")))
			return res
		}
		res.Verdict = verdictHighRisk
		res.VerdictLabel = verdictLabelFor(verdictHighRisk)
		res.ReasonTag = "全库未检出"
		res.EvidenceSummary = fmt.Sprintf("已检索 %s（均正常响应），未发现与该英文标题匹配的学术记录，建议重点核实该文献是否真实存在。",
			strings.Join(res.SourcesChecked, " / "))
		return res
	}

	// Borderline similarity (0.65..0.81) or very short title: present closest candidate for manual review.
	if bestWork != nil && bestSim >= 0.65 {
		res.MatchedWork = bestWork
		setManualCheck(&res, "存在近似记录 · 需人工比对",
			fmt.Sprintf("未找到完全一致的记录，但开放学术库中存在标题较接近的文献《%s》（%d），建议人工比对是否为同一篇文献。",
				bestWork.Title, bestWork.Year))
		return res
	}

	setManualCheck(&res, "信息不足 · 需人工核对",
		"提供的标题较短或书目要素不完整，无法在开放学术库中自动确认，请人工检索核实。")
	return res
}

func setManualCheck(res *Result, reasonTag, summary string) {
	res.Verdict = verdictManualCheck
	res.VerdictLabel = verdictLabelFor(verdictManualCheck)
	res.ReasonTag = reasonTag
	res.EvidenceSummary = summary
}

func pickBestCandidate(item extractedCitation, cands []*academicWork) (*academicWork, float64) {
	var best *academicWork
	bestSim := 0.0
	bestRank := -1.0
	for _, c := range cands {
		if c == nil || c.Title == "" {
			continue
		}
		sim := titleSimilarity(item.Title, c.Title)
		rank := sim
		// Disambiguate namesake titles (e.g. "Attention Is All You Need" 2017 Vaswani
		// vs unrelated 2025 preprints sharing the exact same title) without inflating
		// bestSim itself.
		if sim >= 0.75 {
			if len(item.Authors) > 0 && len(c.Authors) > 0 && authorsMatch(item.Authors, c.Authors) {
				rank += 0.08
			}
			if item.Year > 0 && c.Year > 0 && absInt(item.Year-c.Year) <= 1 {
				rank += 0.04
			}
			if c.Abstract != "" {
				rank += 0.01
			}
		}
		if rank > bestRank {
			bestRank = rank
			bestSim = sim
			best = c
		}
	}
	return best, bestSim
}

func enrichMatchedCandidate(best *academicWork, cands []*academicWork) *academicWork {
	out := best
	for _, c := range cands {
		if c == nil || c == best {
			continue
		}
		sameDOI := out.DOI != "" && c.DOI != "" && strings.EqualFold(out.DOI, c.DOI)
		yearCompatible := out.Year == 0 || c.Year == 0 || absInt(out.Year-c.Year) <= 1
		authorCompatible := len(out.Authors) == 0 || len(c.Authors) == 0 || authorsMatch(out.Authors, c.Authors)
		sameTitle := titleSimilarity(out.Title, c.Title) >= 0.90 && yearCompatible && authorCompatible
		if sameDOI || sameTitle {
			out = mergeAcademicWorks(out, c)
		}
	}
	return out
}

func computeMetadataDiffs(item extractedCitation, actual *academicWork) []citationDiff {
	var diffs []citationDiff
	if len(item.Authors) > 0 && len(actual.Authors) > 0 && !authorsMatch(item.Authors, actual.Authors) {
		diffs = append(diffs, citationDiff{
			Field:   "作者",
			Claimed: strings.Join(item.Authors, ", "),
			Actual:  formatAuthorPreview(actual.Authors),
		})
	}
	if item.Year > 0 && actual.Year > 0 && absInt(item.Year-actual.Year) >= 2 {
		diffs = append(diffs, citationDiff{
			Field:   "年份",
			Claimed: strconv.Itoa(item.Year),
			Actual:  strconv.Itoa(actual.Year),
		})
	}
	if item.Venue != "" && actual.Venue != "" && venueConflict(item.Venue, actual.Venue) {
		diffs = append(diffs, citationDiff{
			Field:   "发表载体",
			Claimed: item.Venue,
			Actual:  actual.Venue,
		})
	}
	return diffs
}

func summarizeDiffTag(diffs []citationDiff) string {
	var names []string
	for _, d := range diffs {
		names = append(names, d.Field)
	}
	if len(names) == 0 {
		return "书目信息出入"
	}
	if len(names) == 1 {
		return names[0] + "不符"
	}
	return strings.Join(names[:min(2, len(names))], "与") + "不符"
}

// --- Feedback generation & result summary ----------------------------------

func defaultTeacherQuestion(r *Result) string {
	switch r.Verdict {
	case verdictVerified:
		return ""
	case verdictHighRisk:
		if strings.Contains(r.ReasonTag, "题录未匹配") {
			return fmt.Sprintf("第 %s 条文献按标题在开放学术库和百度学术 / 万方 / 知网 / 维普两轮题录检索中都没有匹配记录；建议核对原文 PDF 首页或数据库检索记录，若无原文请删除该引用并补充真实来源。",
				r.Marker)
		}
		if r.DOIActualWork != nil {
			if r.Parsed.DOI == "" && r.Parsed.ArxivID != "" {
				return fmt.Sprintf("第 %s 条参考文献所附 arXiv 编号（%s）实际指向 %d 年文献《%s》，且开放学术库未检索到所写标题；请核对引文来源并补充原文 PDF 首页或数据库检索截图。",
					r.Marker, r.Parsed.ArxivID, r.DOIActualWork.Year, r.DOIActualWork.Title)
			}
			return fmt.Sprintf("第 %s 条参考文献所附 DOI（%s）实际指向 %d 年文献《%s》，且开放学术库未检索到所写标题；请核对引文来源并补充原文 PDF 首页或数据库检索截图。",
				r.Marker, r.Parsed.DOI, r.DOIActualWork.Year, r.DOIActualWork.Title)
		}
		if r.Parsed.DOI != "" {
			return fmt.Sprintf("第 %s 条参考文献所附 DOI（%s）在 DOI.org 返回不存在，且开放学术库未检索到对应标题；请核对引文信息并补充原文链接、PDF 首页或数据库检索截图。",
				r.Marker, r.Parsed.DOI)
		}
		if r.Parsed.ArxivID != "" && strings.Contains(r.ReasonTag, "arXiv") {
			return fmt.Sprintf("第 %s 条参考文献所附 arXiv 编号（%s）在 arXiv 官方库返回不存在，且开放学术库未检索到对应标题；请核对编号与标题并补充原文链接或 PDF 首页。",
				r.Marker, r.Parsed.ArxivID)
		}
		return fmt.Sprintf("第 %s 条参考文献在 Crossref / OpenAlex 等开放学术库中暂未检索到对应记录；请核对标题、作者与刊物拼写，并补充原文 PDF 首页或检索截图。",
			r.Marker)
	case verdictMetadataMismatch:
		var parts []string
		for _, d := range r.Diffs {
			parts = append(parts, fmt.Sprintf("%s（所写 %s / 权威库记录 %s）", d.Field, d.Claimed, d.Actual))
		}
		return fmt.Sprintf("第 %s 条文献真实存在，但存在书目信息出入：%s；请核对原始文献导出记录并更正。",
			r.Marker, strings.Join(parts, "；"))
	case verdictManualCheck:
		if r.Parsed.Lang == "zh" {
			return fmt.Sprintf("第 %s 条为中文文献，国际开放学术库覆盖有限，暂无法自动核验；请通过知网/万方核对书目信息，必要时补充原文首页。",
				r.Marker)
		}
		return fmt.Sprintf("第 %s 条暂未能通过开放学术库自动确认（%s）；请结合原始数据库页面或 PDF 首页进一步核对。",
			r.Marker, nonEmpty(r.ReasonTag, "需人工复核"))
	default:
		return ""
	}
}

func FeedbackDraft(results []Result) string {
	var issueLines []string
	for _, r := range results {
		if r.Verdict == verdictVerified {
			continue
		}
		line := fmt.Sprintf("%s（%s）%s", r.Marker, r.VerdictLabel, r.TeacherQuestion)
		issueLines = append(issueLines, sanitizeCitationCopy(line))
	}
	if len(issueLines) == 0 {
		return "【参考文献核查结果说明】\n本次自动核对的参考文献均在学术数据库中检索到一致记录，暂未发现明显书目出入。最终结果建议结合原文复核。"
	}
	var b strings.Builder
	b.WriteString("【参考文献核查待确认清单】\n")
	b.WriteString("以下条目在学术数据库比对中存在信息出入或暂未检出，建议结合原始文献核实，并核对原文 PDF 首页或数据库检索记录：\n\n")
	for _, line := range issueLines {
		b.WriteString("- ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func Summarize(results []Result) Summary {
	var s Summary
	s.Total = len(results)
	for _, r := range results {
		switch r.Verdict {
		case verdictVerified:
			s.Verified++
		case verdictMetadataMismatch:
			s.MetadataMismatch++
		case verdictHighRisk:
			s.HighRisk++
		case verdictManualCheck:
			s.ManualCheck++
		}
	}
	return s
}

func verdictLabelFor(v string) string {
	switch v {
	case verdictVerified:
		return "已核实"
	case verdictHighRisk:
		return "高度可疑"
	case verdictMetadataMismatch:
		return "信息有误"
	default:
		return "待人工复核"
	}
}

var bannedAccusationReplacer = strings.NewReplacer(
	"学术不端", "引文核查疑点",
	"剽窃", "引述待核实",
	"作弊", "引文异常",
	"造假", "与检索记录不符",
	"实锤", "检索显示",
)

func sanitizeCitationCopy(s string) string {
	return bannedAccusationReplacer.Replace(s)
}

// --- Matching, normalization & helper functions -----------------------------

var doiExtractRe = regexp.MustCompile(`(?i)10\.\d{4,9}/[^\s"'<>]+`)

func cleanDOI(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for _, prefix := range []string{
		"https://doi.org/", "http://doi.org/",
		"https://dx.doi.org/", "http://dx.doi.org/",
		"doi:", "DOI:",
	} {
		if strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix)) {
			s = strings.TrimSpace(s[len(prefix):])
		}
	}
	match := doiExtractRe.FindString(s)
	if match == "" {
		return ""
	}
	for len(match) > 0 {
		last := match[len(match)-1]
		switch last {
		case '.', ',', ';', ':', ']', '}':
			match = match[:len(match)-1]
		case ')':
			if strings.Count(match, "(") < strings.Count(match, ")") {
				match = match[:len(match)-1]
			} else {
				return match
			}
		default:
			// Also trim trailing Chinese punctuation if present.
			r, size := utf8.DecodeLastRuneInString(match)
			if r == '。' || r == '，' || r == '；' || r == '）' || r == '】' {
				match = match[:len(match)-size]
			} else {
				return match
			}
		}
	}
	return match
}

var (
	arxivModernIDRe   = regexp.MustCompile(`(?i)\b(\d{4}\.\d{4,5})(?:v\d+)?\b`)
	arxivLegacyIDRe   = regexp.MustCompile(`(?i)\b([a-z-]+(?:\.[a-z]{2})?/\d{7})(?:v\d+)?\b`)
	arxivExplicitCite = regexp.MustCompile(`(?i)(?:arxiv(?:\s*[:：]\s*|\.org/(?:abs|pdf)/)|10\.48550/arxiv\.)([a-z-]+(?:\.[a-z]{2})?/\d{7}|\d{4}\.\d{4,5})(?:v\d+)?`)
)

func cleanArxivID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if m := arxivExplicitCite.FindStringSubmatch(s); len(m) == 2 {
		return strings.ToLower(m[1])
	}
	if m := arxivModernIDRe.FindStringSubmatch(s); len(m) == 2 {
		return m[1]
	}
	if m := arxivLegacyIDRe.FindStringSubmatch(s); len(m) == 2 {
		return strings.ToLower(m[1])
	}
	return ""
}

// extractArxivIDFromCitation pulls an arXiv ID from a raw citation line only
// when an explicit "arXiv:" / "arxiv.org/abs/" / "10.48550/arXiv." prefix is present,
// avoiding false matches on journal volume/issue numbers.
func extractArxivIDFromCitation(raw string) string {
	if m := arxivExplicitCite.FindStringSubmatch(raw); len(m) == 2 {
		return strings.ToLower(m[1])
	}
	return ""
}

var docTypeTagRe = regexp.MustCompile(`\[(?:J|D|M|C|N|S|R|A|P|EB/OL|J/OL|DB/OL|CP/OL)\]`)

func normalizeTitle(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = docTypeTagRe.ReplaceAllString(s, " ")
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func titleSimilarity(a, b string) float64 {
	na := normalizeTitle(a)
	nb := normalizeTitle(b)
	if na == "" || nb == "" {
		return 0
	}
	if na == nb {
		return 1.0
	}
	if hasCJK(na) || hasCJK(nb) {
		ca := strings.ReplaceAll(na, " ", "")
		cb := strings.ReplaceAll(nb, " ", "")
		return charBigramDice(ca, cb)
	}

	sim := combinedEnglishSim(na, nb)

	// Handle subtitle truncation: e.g. student omits subtitle after ":" or "–".
	if idx := strings.IndexAny(a, ":：—–"); idx > 0 {
		if pre := normalizeTitle(a[:idx]); len(strings.Fields(pre)) >= 4 {
			if s := combinedEnglishSim(pre, nb); s > sim {
				sim = s * 0.96
			}
		}
	}
	if idx := strings.IndexAny(b, ":：—–"); idx > 0 {
		if pre := normalizeTitle(b[:idx]); len(strings.Fields(pre)) >= 4 {
			if s := combinedEnglishSim(na, pre); s > sim {
				sim = s * 0.96
			}
		}
	}
	return sim
}

func combinedEnglishSim(na, nb string) float64 {
	ta := strings.Fields(na)
	tb := strings.Fields(nb)
	tokenSim := sliceDice(ta, tb)
	charSim := charBigramDice(na, nb)
	return 0.6*tokenSim + 0.4*charSim
}

func sliceDice(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	countA := make(map[string]int, len(a))
	for _, w := range a {
		countA[w]++
	}
	inter := 0
	for _, w := range b {
		if countA[w] > 0 {
			inter++
			countA[w]--
		}
	}
	return 2.0 * float64(inter) / float64(len(a)+len(b))
}

func charBigramDice(a, b string) float64 {
	ra := []rune(a)
	rb := []rune(b)
	if len(ra) < 2 || len(rb) < 2 {
		if a == b {
			return 1
		}
		return 0
	}
	ba := make([]string, 0, len(ra)-1)
	for i := 0; i < len(ra)-1; i++ {
		ba = append(ba, string(ra[i:i+2]))
	}
	bb := make([]string, 0, len(rb)-1)
	for i := 0; i < len(rb)-1; i++ {
		bb = append(bb, string(rb[i:i+2]))
	}
	return sliceDice(ba, bb)
}

var englishStopWords = map[string]bool{
	"a": true, "an": true, "the": true, "of": true, "in": true, "on": true,
	"for": true, "to": true, "and": true, "or": true, "with": true, "by": true,
	"at": true, "from": true, "as": true, "is": true, "are": true, "be": true,
}

func significantWordCount(title string) int {
	words := strings.Fields(normalizeTitle(title))
	n := 0
	for _, w := range words {
		if len(w) <= 1 || englishStopWords[w] {
			continue
		}
		n++
	}
	return n
}

func extractAuthorSurname(name string) string {
	s := strings.TrimSpace(name)
	s = strings.TrimRight(s, ".,;")
	lower := strings.ToLower(s)
	if s == "" || lower == "et al" || lower == "et al." || s == "等" {
		return ""
	}
	if hasCJK(s) {
		var b strings.Builder
		for _, r := range s {
			if unicode.Is(unicode.Han, r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	// Format: "Kasneci, E." or "Zawacki-Richter, Olaf"
	if comma := strings.IndexByte(s, ','); comma > 0 {
		left := normalizeTitle(s[:comma])
		parts := strings.Fields(left)
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
	}
	// Format: "Li M", "Zawacki-Richter O", "Bender E M" vs "Enkelejda Kasneci", "Tom B. Brown"
	rawParts := strings.Fields(s)
	if len(rawParts) == 0 {
		return ""
	}
	if len(rawParts) == 1 {
		return normalizeTitle(rawParts[0])
	}
	// If all tokens after the first look like initials (1-2 letters, e.g. "M", "E.", "V I", "E M"),
	// then the first token is the surname (GB/T 7714 / Vancouver style).
	tailAllInitials := true
	for _, p := range rawParts[1:] {
		cleanP := strings.ReplaceAll(p, ".", "")
		if len(cleanP) == 0 || len(cleanP) > 2 {
			tailAllInitials = false
			break
		}
	}
	if tailAllInitials {
		first := normalizeTitle(rawParts[0])
		parts := strings.Fields(first)
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
		return first
	}
	// Default Western "First Middle Last" -> last token.
	last := normalizeTitle(rawParts[len(rawParts)-1])
	parts := strings.Fields(last)
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return last
}

func authorsMatch(claimed, actual []string) bool {
	if len(claimed) == 0 || len(actual) == 0 {
		return true
	}
	actualSet := make(map[string]bool, len(actual)*2)
	for _, a := range actual {
		if sn := extractAuthorSurname(a); sn != "" {
			actualSet[sn] = true
		}
		// Also register hyphen-split parts (e.g. "Zawacki-Richter" -> "zawacki", "richter")
		for _, tok := range strings.Fields(normalizeTitle(a)) {
			if len(tok) >= 2 {
				actualSet[tok] = true
			}
		}
	}
	var claimedSurnames []string
	for _, c := range claimed {
		if sn := extractAuthorSurname(c); sn != "" {
			claimedSurnames = append(claimedSurnames, sn)
		}
	}
	if len(claimedSurnames) == 0 {
		return true
	}
	matched := 0
	firstMatched := false
	for i, sn := range claimedSurnames {
		hit := actualSet[sn]
		if !hit {
			for _, tok := range strings.Fields(sn) {
				if actualSet[tok] {
					hit = true
					break
				}
			}
		}
		if hit {
			matched++
			if i == 0 {
				firstMatched = true
			}
		}
	}
	if matched == 0 {
		return false
	}
	// If only 1-2 authors are listed, require the first author to match and all listed to exist.
	if len(claimedSurnames) <= 2 {
		return firstMatched && matched == len(claimedSurnames)
	}
	return firstMatched && float64(matched)/float64(len(claimedSurnames)) >= 0.5
}

var venueAliases = map[string][]string{
	"neurips": {"advances in neural information processing systems", "neural information processing systems", "nips"},
	"nips":    {"advances in neural information processing systems", "neural information processing systems", "neurips"},
	"jmlr":    {"journal of machine learning research"},
	"icml":    {"international conference on machine learning"},
	"iclr":    {"international conference on learning representations"},
	"cvpr":    {"computer vision and pattern recognition"},
	"acl":     {"association for computational linguistics"},
	"emnlp":   {"empirical methods in natural language processing"},
	"facct":   {"fairness accountability and transparency"},
	"pnas":    {"proceedings of the national academy of sciences"},
	"arxiv":   {"arxiv", "corr"},
}

func venueConflict(claimed, actual string) bool {
	nc := normalizeTitle(claimed)
	na := normalizeTitle(actual)
	if nc == "" || na == "" {
		return false
	}
	if nc == na || strings.Contains(na, nc) || strings.Contains(nc, na) {
		return false
	}
	// Check known venue aliases (e.g. NeurIPS <-> Advances in Neural Information Processing Systems).
	for alias, expansions := range venueAliases {
		cHas := strings.Contains(" "+nc+" ", " "+alias+" ")
		aHas := strings.Contains(" "+na+" ", " "+alias+" ")
		for _, exp := range expansions {
			if strings.Contains(nc, exp) {
				cHas = true
			}
			if strings.Contains(na, exp) {
				aHas = true
			}
		}
		if cHas && aHas {
			return false
		}
	}
	// Prefix-sequence match for standard ISO-4 journal abbreviations (e.g. "Int J Educ Technol High Educ").
	if isAbbrevMatch(strings.Fields(nc), strings.Fields(na)) || isAbbrevMatch(strings.Fields(na), strings.Fields(nc)) {
		return false
	}
	if hasCJK(nc) || hasCJK(na) {
		return charBigramDice(strings.ReplaceAll(nc, " ", ""), strings.ReplaceAll(na, " ", "")) < 0.45
	}
	return sliceDice(strings.Fields(nc), strings.Fields(na)) < 0.45
}

func isAbbrevMatch(shortTokens, longTokens []string) bool {
	if len(shortTokens) == 0 || len(longTokens) == 0 || len(shortTokens) > len(longTokens) {
		return false
	}
	matched := 0
	j := 0
	for _, st := range shortTokens {
		if englishStopWords[st] {
			continue
		}
		found := false
		for k := j; k < len(longTokens); k++ {
			if strings.HasPrefix(longTokens[k], st) {
				matched++
				j = k + 1
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return matched >= 2 || (len(shortTokens) == 1 && matched == 1)
}

func buildBibliographicQuery(item extractedCitation) string {
	var parts []string
	if item.Title != "" {
		parts = append(parts, item.Title)
	}
	if len(item.Authors) > 0 {
		parts = append(parts, item.Authors[0])
	}
	if item.Year > 0 {
		parts = append(parts, strconv.Itoa(item.Year))
	}
	return strings.Join(parts, " ")
}

// isMostlyCJK reports whether a title is predominantly Chinese characters.
func isMostlyCJK(title string) bool {
	var cjk, other int
	for _, r := range title {
		switch {
		case unicode.Is(unicode.Han, r):
			cjk++
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			other++
		}
	}
	if cjk < 4 {
		return false
	}
	return cjk*2 > other*3
}

func buildSearchQuery(item extractedCitation) string {
	if item.Lang == "zh" {
		var parts []string
		if len(item.Authors) > 0 {
			parts = append(parts, item.Authors[0])
		}
		if item.Title != "" {
			parts = append(parts, item.Title)
		}
		if item.Venue != "" {
			parts = append(parts, item.Venue)
		}
		if item.Year > 0 {
			parts = append(parts, strconv.Itoa(item.Year))
		}
		return strings.Join(parts, " ")
	}
	var parts []string
	if item.Title != "" {
		parts = append(parts, `"`+item.Title+`"`)
	}
	if len(item.Authors) > 0 {
		if sn := extractAuthorSurname(item.Authors[0]); sn != "" {
			parts = append(parts, sn)
		}
	}
	if item.Year > 0 {
		parts = append(parts, strconv.Itoa(item.Year))
	}
	return strings.Join(parts, " ")
}

func formatAuthorPreview(authors []string) string {
	if len(authors) <= 4 {
		return strings.Join(authors, ", ")
	}
	return strings.Join(authors[:4], ", ") + " et al."
}

var pageRangeRe = regexp.MustCompile(`^\s*(\d+)\s*[-–—]\s*(\d+)\s*$`)

// detectInvertedPages returns an explanation string when a numeric page range
// like "95-88" is strictly inverted (ignoring abbreviated ranges like "124-8").
func detectInvertedPages(pages string) string {
	m := pageRangeRe.FindStringSubmatch(strings.TrimSpace(pages))
	if len(m) != 3 {
		return ""
	}
	if len(m[2]) < len(m[1]) {
		return "" // e.g. "124-8" shorthand for 124-128
	}
	start, err1 := strconv.Atoi(m[1])
	end, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil || start <= 0 || end <= 0 {
		return ""
	}
	if start > end {
		return fmt.Sprintf("起始页 %d 大于终止页 %d（页码倒挂）", start, end)
	}
	return ""
}

// --- small generic conversion helpers ---------------------------------------

func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func nonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

func nonNilSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if math.Trunc(x) == x {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return ""
	}
}

func asInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	default:
		return 0
	}
}

func asYear(v any) int {
	n := asInt(v)
	if n >= 1800 && n <= 2100 {
		return n
	}
	if s, ok := v.(string); ok {
		if m := yearFourRe.FindString(s); m != "" {
			y, _ := strconv.Atoi(m)
			return y
		}
	}
	return 0
}

func asStringSlice(v any) []string {
	switch x := v.(type) {
	case []any:
		out := make([]string, 0, len(x))
		for _, elem := range x {
			if s := strings.TrimSpace(asString(elem)); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if s := strings.TrimSpace(x); s != "" {
			return []string{s}
		}
	}
	return []string{}
}

func cleanAuthorSlice(in []string) []string {
	out := make([]string, 0, len(in))
	for _, a := range in {
		s := strings.TrimSpace(a)
		low := strings.ToLower(strings.TrimRight(s, "."))
		if s == "" || low == "et al" || s == "等" {
			continue
		}
		out = append(out, s)
	}
	return out
}
