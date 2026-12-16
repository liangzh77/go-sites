package main

import (
	"fmt"
	"regexp"
	"strings"
)

var sectionNumber = regexp.MustCompile(`^\s*[0-9]{1,2}[.、:：)）]\s*`)

var latexEscapes = strings.NewReplacer(
	"\\", "\\textbackslash{}", "{", "\\{", "}", "\\}", "$", "\\$",
	"%", "\\%", "&", "\\&", "#", "\\#", "_", "\\_", "^", "\\textasciicircum{}", "~", "\\textasciitilde{}",
)

func plainTeX(s string) string {
	return latexEscapes.Replace(strings.Join(strings.Fields(s), " "))
}

// Place all panels in physical millimetres. Each text box is measured before
// placement to keep long titles, figure captions and dense sections in bounds.
func posterTeX(o PosterOptions, p posterPlan, assets map[string]string) string {
	o = NormalizePosterOptions(o)
	w, h := 1189., 841.
	switch o.PaperSize {
	case "a1":
		w, h = 841, 594
	case "36x48":
		w, h = 1219.2, 914.4
	}
	if o.Orientation == "portrait" {
		w, h = h, w
	}
	colors := map[string][3]string{
		"academic-blue": {"0F3460", "1F6FB2", "D97706"},
		"emerald-slate": {"0F5257", "148287", "B45309"},
		"burgundy-warm": {"721C24", "A63A42", "B4690E"},
		"minimal-mono":  {"18181B", "3F3F46", "2563EB"},
	}[o.Palette]
	var out strings.Builder
	write := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }
	if o.Engine == "beamerposter" {
		write("\\documentclass{beamer}\n\\usepackage[size=custom,width=%.2f,height=%.2f,scale=1.0]{beamerposter}\n\\usepackage{tikz}\n\\setbeamertemplate{navigation symbols}{}\n\\setbeamersize{text margin left=0pt,text margin right=0pt}\n", w/10, h/10)
	} else {
		write("\\documentclass[25pt,portrait,margin=0mm]{tikzposter}\n\\geometry{paperwidth=%.2fmm,paperheight=%.2fmm,margin=0mm}\n\\tikzposterlatexaffectionproofoff\n", w, h)
	}
	write(`\usepackage{fontspec,xeCJK}
\IfFontExistsTF{Helvetica Neue}{\setsansfont{Helvetica Neue}}{\setsansfont{Latin Modern Sans}}
\IfFontExistsTF{PingFang SC}{\setCJKsansfont{PingFang SC}}{\setCJKsansfont{Noto Sans CJK SC}}
\renewcommand{\familydefault}{\sfdefault}
\definecolor{deep}{HTML}{%s}
\definecolor{accent}{HTML}{%s}
\definecolor{markcolor}{HTML}{%s}
\definecolor{ink}{HTML}{172538}
\newsavebox{\textbox}
\newcommand{\paneltext}[5]{\sbox{\textbox}{\begin{minipage}{#1mm}\raggedright\sloppy\sffamily\fontsize{#3pt}{#4pt}\selectfont #5\end{minipage}}%%
\ifdim\dimexpr\ht\textbox+\dp\textbox\relax>#2mm\resizebox*{!}{#2mm}{\usebox{\textbox}}\else\usebox{\textbox}\fi}
\begin{document}
`, colors[0], colors[1], colors[2])
	if o.Engine == "beamerposter" {
		out.WriteString("\\begin{frame}[plain]\n\\centering\\begin{tikzpicture}\n")
	}
	write("\\begin{scope}[x=1mm,y=-1mm,shift={(%.2f,%.2f)}]\n", -w/2, -h/2)
	rect := func(x, y, width, height float64, color string) {
		write("\\fill[%s] (%.2f,%.2f) rectangle +(%.2f,%.2f);\n", color, x, y, width, height)
	}
	label := func(x, y, width, height, size float64, color, s string) {
		write("\\node[anchor=north west,inner sep=0pt,text=%s] at (%.2f,%.2f) {\\paneltext{%.2f}{%.2f}{%.2f}{%.2f}{%s}};\n", color, x, y, width, height, size, size*1.38, s)
	}
	scale := min(w, h) / 841
	margin := 26 * scale
	gap := 14 * scale
	header := h * .16
	footer := h * .09
	rect(0, 0, w, h, "deep!5!white")
	rect(0, 0, w, header, "deep")
	rect(0, header-3*scale, w, 3*scale, "markcolor")
	label(margin, header*.12, w-2*margin, header*.48, 90*scale, "white", "\\bfseries "+plainTeX(p.Title))
	byline := strings.Join([]string{o.VenueBadge, p.Authors}, "   ")
	label(margin, header*.63, w-2*margin, header*.30, 36*scale, "white", plainTeX(byline))
	colWidth := (w - 2*margin - gap*float64(o.Columns-1)) / float64(o.Columns)
	rowHeight := (h - header - footer - 3*gap) / 2
	pad := 14 * scale
	font := map[string]float64{"balanced": 32, "visual": 38, "detailed": 28}[o.Density] * scale
	for i, s := range p.Sections {
		x := margin + float64(i%o.Columns)*(colWidth+gap)
		y := header + gap + float64(i/o.Columns)*(rowHeight+gap)
		rect(x, y, colWidth, rowHeight, "white")
		rect(x, y, 3*scale, 38*scale, "accent")
		width := colWidth - 2*pad
		label(x+pad, y+pad, width, 31*scale, 42*scale, "deep", fmt.Sprintf("\\bfseries {\\color{accent}%02d}\\quad %s", i+1, plainTeX(sectionNumber.ReplaceAllString(s.Heading, ""))))
		top := y + 50*scale
		avail := rowHeight - 50*scale - pad
		bodyHeight := avail
		if path := assets[s.Image]; path != "" {
			bodyHeight = avail * .39
			write("\\node[anchor=center,inner sep=0pt] at (%.2f,%.2f) {\\includegraphics[width=%.2fmm,height=%.2fmm,keepaspectratio]{%s}};\n", x+colWidth/2, top+avail*.66, width, avail*.48, path)
			label(x+pad, top+avail*.92, width, avail*.09, 20*scale, "deep", plainTeX(s.Caption))
		}
		bodyFont := font
		if bodyHeight == avail {
			bodyFont *= 1.15
		}
		label(x+pad, top, width, bodyHeight, bodyFont, "ink", plainTeX(s.Body))
	}
	rect(0, h-footer, w, footer, "deep")
	rect(margin, h-footer*.78, 4*scale, footer*.56, "markcolor")
	label(margin+pad, h-footer*.78, w-2*margin-pad, footer*.62, 42*scale, "white", "\\bfseries "+plainTeX(p.Takeaway))
	out.WriteString("\\end{scope}\n")
	if o.Engine == "beamerposter" {
		out.WriteString("\\end{tikzpicture}\\end{frame}\n")
	}
	out.WriteString("\\end{document}\n")
	return out.String()
}
