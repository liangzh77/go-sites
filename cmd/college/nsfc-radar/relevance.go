package main

import "strings"

// Relevance describes the evidence for a match, not research quality.
type Relevance struct {
	Stars int      `json:"stars"`
	Label string   `json:"label"`
	Terms []string `json:"terms,omitempty"`
}

type titleRanker struct {
	query       string
	words       []string
	groups      [][]string
	cellSpatial bool
}

func newTitleRanker(query string, groups [][]string) titleRanker {
	q := strings.ToLower(strings.TrimSpace(query))
	r := titleRanker{query: q, words: strings.Fields(q), groups: groups}
	// Keep the two concepts separate for ranking even when the search engine
	// retrieves their union. Additional terms must still affect relevance.
	if a, b, ok := strings.Cut(strings.NewReplacer("和", "与", "及", "与").Replace(q), "与"); ok {
		a, b = strings.TrimSpace(a), strings.TrimSpace(b)
		if len([]rune(a)) >= 2 && len([]rune(b)) >= 2 && !strings.Contains(b, "与") {
			r.words = []string{a, b}
		}
	}
	if len(r.words) == 2 {
		a, b := r.words[0], r.words[1]
		r.cellSpatial = a == "单细胞" && b == "空间多组学" || a == "空间多组学" && b == "单细胞"
	}
	return r
}

func containsAny(s string, terms ...string) bool {
	for _, t := range terms {
		if strings.Contains(s, t) {
			return true
		}
	}
	return false
}

// Distinguish spatial transcriptomics and single-nucleus data from an
// explicit single-cell + spatial multi-omics title. Never infer a project
// title from a paper's funding acknowledgement.
func cellSpatialRank(title string) (int, string) {
	cell := containsAny(title, "单细胞", "single-cell", "single cell", "scrna-seq", "scrnaseq")
	spatialMulti := containsAny(title, "空间多组学", "spatial multi-omic", "spatial multiomic")
	multi := containsAny(title, "多组学", "multi-omic", "multiomic", "rna–atac", "rna-atac", "rna–seq and atac", "transcriptome-proteome") ||
		strings.Contains(title, "atac-seq") && strings.Contains(title, "rna-seq")
	switch {
	case cell && (spatialMulti || containsAny(title, "spatial and single-cell multiomic", "spatial and single-cell multi-omic")):
		return 5, "两个方向直接相关"
	case cell && containsAny(title, "空间转录组", "空间组学", "空间定位", "空间重建", "spatial omics", "spatial transcript", "spatial and single-cell transcript", "spatial positioning", "spatial reconstruction") ||
		spatialMulti && containsAny(title, "单核测序", "single-nucleus", "single nucleus"):
		return 4, "交叉邻近"
	case spatialMulti:
		return 3, "空间多组学方向"
	case cell && multi:
		return 2, "单细胞与多组学"
	default:
		return 1, "单细胞方向"
	}
}

func (r titleRanker) rank(title string) *Relevance {
	if r.query == "" {
		return nil
	}
	lower := strings.ToLower(title)
	var terms []string
	matchedGroups := 0
	for _, group := range r.groups {
		before := len(terms)
		for _, term := range group {
			if strings.Contains(lower, term) {
				terms = append(terms, term)
			}
		}
		if len(terms) > before {
			matchedGroups++
		}
	}
	if len(terms) == 0 {
		return &Relevance{Stars: 1, Label: "题名外命中"}
	}
	match := &Relevance{Terms: terms}
	if r.cellSpatial {
		match.Stars, match.Label = cellSpatialRank(lower)
		return match
	}
	literal := 0
	for _, word := range r.words {
		if strings.Contains(lower, word) {
			literal++
			if len(r.groups) == 1 && len(r.words) > 1 {
				match.Terms = append(match.Terms, word)
			}
		}
	}
	switch {
	case strings.Contains(lower, r.query) || literal == len(r.words):
		match.Stars, match.Label = 5, "题名直接命中"
	case literal > 0 && len(r.groups) > 1 && matchedGroups == len(r.groups):
		match.Stars, match.Label = 4, "原词与扩展词命中"
	case literal > 0:
		match.Stars, match.Label = 3, "部分关键词命中"
	case matchedGroups == len(r.groups):
		match.Stars, match.Label = 2, "扩展词命中"
	default:
		match.Stars, match.Label = 1, "部分扩展词命中"
	}
	return match
}

// Keep source order within each star level. Limit storage but never page
// before ranking: a five-star hit may be last in the source.
type rankedHits[T any] [6][]T

func (h *rankedHits[T]) add(row T, rank *Relevance, rq RadarQuery) {
	level := 0
	if rank != nil {
		level = rank.Stars
	}
	// Subtract offset first so even an oversized offset cannot overflow.
	if len(h[level])-rq.Offset < rq.Limit {
		h[level] = append(h[level], row)
	}
}

func (h *rankedHits[T]) page(rq RadarQuery) []T {
	out := make([]T, 0)
	skip := rq.Offset
	for level := 5; level >= 0; level-- {
		bucket := h[level]
		if skip >= len(bucket) {
			skip -= len(bucket)
			continue
		}
		bucket = bucket[skip:]
		skip = 0
		out = append(out, bucket[:min(len(bucket), rq.Limit-len(out))]...)
		if len(out) == rq.Limit {
			break
		}
	}
	return out
}
