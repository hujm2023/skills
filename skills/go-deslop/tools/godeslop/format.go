package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Report 汇总单次 godeslop 扫描的元信息与激活诊断列表。
type Report struct {
	Root         string       `json:"root"`
	ModulePath   string       `json:"module_path"`
	ScannedPkgs  int          `json:"scanned_packages"`
	TotalFound   int          `json:"total_found"`
	ActiveCount  int          `json:"active_count"`
	Suppressed   int          `json:"suppressed_count"`
	FixedAllowed int          `json:"fixed_allowed_count"`
	Diagnostics  []Diagnostic `json:"diagnostics"`
}

func formatText(w io.Writer, r Report) {
	for i, d := range r.Diagnostics {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "error[%s]: %s\n", d.Rule, d.Message)
		if d.Location != nil {
			fmt.Fprintf(w, "  --> %s:%d:1\n", d.Location.File, d.Location.Line)
		}
		for _, note := range d.Notes {
			fmt.Fprintf(w, "  = note: %s\n", note)
		}
		renderPicture(w, d.Picture)
	}
	if len(r.Diagnostics) > 0 {
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%s: %d errors (%d suppressed, %d fixed allowlist entries) across %d packages\n",
		toolName, r.ActiveCount, r.Suppressed, r.FixedAllowed, r.ScannedPkgs)
}

func renderPicture(w io.Writer, p Picture) {
	switch p.Kind {
	case PictureCircle:
		if len(p.Steps) == 0 {
			return
		}
		for i, step := range p.Steps {
			prefix := "    │   "
			if i == 0 {
				prefix = "    ┌─▶ "
			}
			fmt.Fprintf(w, "%s%s\n", prefix, step.Member)
			arrow := "    │     "
			if i == len(p.Steps)-1 {
				arrow = "    └─── "
			}
			fmt.Fprintf(w, "%s%s (%s:%d)\n", arrow, step.Uses, step.Site.File, step.Site.Line)
		}
		if p.Rest != "" {
			fmt.Fprintf(w, "    (%s)\n", p.Rest)
		}
	case PictureSpread:
		fmt.Fprintf(w, "    %s\n", p.Owner)
		indent := strings.Repeat(" ", len(p.Field)+5)
		for i, mod := range p.Modules {
			branch := "┣━"
			if len(p.Modules) == 1 {
				branch = "━━"
			} else if i == 0 {
				branch = "┳━"
			} else if i == len(p.Modules)-1 {
				branch = "┗━"
			}
			if i == 0 {
				fmt.Fprintf(w, "      %s ◀━%s %d  %s\n", p.Field, branch, mod.Count, mod.Module)
			} else {
				fmt.Fprintf(w, "    %s%s %d  %s\n", indent, branch, mod.Count, mod.Module)
			}
		}
		for _, other := range p.Others {
			fmt.Fprintf(w, "      %s\n", other)
		}
	case PictureLists:
		fmt.Fprintf(w, "    shown %d / hidden %d (ratio %.2f)\n", p.Shown, p.Hidden, safeRatio(p.Hidden, p.Shown))
		for _, l := range p.Lists {
			bar := renderBarString(l.Length, HeldInMind, 24)
			fmt.Fprintf(w, "      %-24s %s %d/%d\n", truncateLabel(l.Label, 24), bar, l.Length, HeldInMind)
		}
	case PictureBar:
		bar := renderBarString(p.Length, p.Most, 28)
		fmt.Fprintf(w, "    %-10s %s %d/%d\n", p.Label, bar, p.Length, p.Most)
	}
}

func renderBarString(length, most, width int) string {
	if most <= 0 {
		return ""
	}
	filled := min(length*width/(most*2), width)
	if filled < 1 && length > 0 {
		filled = 1
	}
	mark := width / 2
	var b strings.Builder
	b.WriteByte('[')
	for i := range width {
		if i == mark {
			b.WriteByte('|')
		} else if i < filled {
			b.WriteByte('#')
		} else {
			b.WriteByte('.')
		}
	}
	b.WriteByte(']')
	return b.String()
}

func safeRatio(hidden, shown int) float64 {
	if shown == 0 {
		return 0
	}
	return float64(hidden) / float64(shown)
}

func truncateLabel(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func formatJSON(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func formatSARIF(w io.Writer, r Report) error {
	type sarifRegion struct {
		StartLine int `json:"startLine"`
	}
	type sarifArtifact struct {
		URI string `json:"uri"`
	}
	type sarifPhysical struct {
		ArtifactLocation sarifArtifact `json:"artifactLocation"`
		Region           sarifRegion   `json:"region"`
	}
	type sarifLocation struct {
		PhysicalLocation sarifPhysical `json:"physicalLocation"`
	}
	type sarifMessage struct {
		Text string `json:"text"`
	}
	type sarifResult struct {
		RuleID    string          `json:"ruleId"`
		Level     string          `json:"level"`
		Message   sarifMessage    `json:"message"`
		Locations []sarifLocation `json:"locations,omitempty"`
	}
	type sarifDriver struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	type sarifTool struct {
		Driver sarifDriver `json:"driver"`
	}
	type sarifRun struct {
		Tool    sarifTool     `json:"tool"`
		Results []sarifResult `json:"results"`
	}
	type sarifDoc struct {
		Schema  string     `json:"$schema"`
		Version string     `json:"version"`
		Runs    []sarifRun `json:"runs"`
	}

	results := make([]sarifResult, 0, len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		res := sarifResult{
			RuleID:  string(d.Rule),
			Level:   "error",
			Message: sarifMessage{Text: d.Message},
		}
		if d.Location != nil {
			line := max(d.Location.Line, 1)
			res.Locations = []sarifLocation{{
				PhysicalLocation: sarifPhysical{
					ArtifactLocation: sarifArtifact{URI: d.Location.File},
					Region:           sarifRegion{StartLine: line},
				},
			}}
		}
		results = append(results, res)
	}

	doc := sarifDoc{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool: sarifTool{
				Driver: sarifDriver{Name: toolName, Version: "1.0.0"},
			},
			Results: results,
		}},
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
