package registry

import (
	"math"
	"sort"
	"strings"
)

// Skill search (35): BM25 over a skill's four text fields — the name
// weighs most, the description next, the two semantic fields (35's
// background writer fills them) least but enough to find a skill its name
// and description never mention. Pure stdlib, no vector lane yet; a
// person-only or shadowed skill never matches.

// RowsMax is how many skill rows the first prompt lists; the rest are
// found with `karta skill search`.
const RowsMax = 16

// fieldWeights are the BM25 field weights: name, description, meaning, usecases.
var fieldWeights = [4]float64{3, 2, 1, 1}

// Search ranks the entries a query matches, best first; an empty query or
// no match is an empty result.
func Search(entries []SkillEntry, query string) []SkillEntry {
	q := terms(query)
	if len(q) == 0 {
		return nil
	}
	var docs [][]string
	var offered []SkillEntry
	for _, e := range entries {
		if e.Disabled || e.ShadowedBy != "" {
			continue
		}
		docs = append(docs, terms(e.Name+" "+e.Description+" "+e.SemanticMeaning+" "+strings.Join(e.UseCases, " ")))
		offered = append(offered, e)
	}
	if len(offered) == 0 {
		return nil
	}
	// document frequencies over the offered set
	df := map[string]int{}
	for _, d := range docs {
		seen := map[string]bool{}
		for _, t := range d {
			if !seen[t] {
				seen[t] = true
				df[t]++
			}
		}
	}
	type hit struct {
		e     SkillEntry
		score float64
	}
	var hits []hit
	for _, e := range offered {
		score := 0.0
		for _, t := range q {
			tf := termFreq(fields(e), t)
			if tf == 0 {
				continue
			}
			idf := math.Log(1 + (float64(len(offered))-float64(df[t])+0.5)/(float64(df[t])+0.5))
			score += weightedFreq(e, t) * idf
		}
		if score > 0 {
			hits = append(hits, hit{e, score})
		}
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].score > hits[b].score })
	out := make([]SkillEntry, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.e)
	}
	return out
}

// fields is a skill's four text fields in weight order.
func fields(e SkillEntry) [4]string {
	return [4]string{e.Name, e.Description, e.SemanticMeaning, strings.Join(e.UseCases, " ")}
}

// weightedFreq sums a term's weighted frequency over the four fields.
func weightedFreq(e SkillEntry, t string) float64 {
	var v float64
	for i, f := range fields(e) {
		n := 0
		for _, x := range terms(f) {
			if x == t {
				n++
			}
		}
		v += fieldWeights[i] * float64(n)
	}
	return v
}

func termFreq(fs [4]string, t string) int {
	n := 0
	for _, f := range fs {
		for _, x := range terms(f) {
			if x == t {
				n++
			}
		}
	}
	return n
}

// terms lowercases and splits on anything that is not a letter or a digit.
func terms(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127 {
			return false
		}
		return r < '0' || r > '9'
	})
}

// CarrySemantic copies the semantic fields from a previous index into a
// fresh scan where source, location and content hash all match — a skill
// edited since starts empty. The input is never mutated.
func CarrySemantic(prev, next []SkillEntry) []SkillEntry {
	type key struct{ source, location, hash string }
	have := map[key]SkillEntry{}
	for _, p := range prev {
		have[key{p.Source, p.Location, p.ContentHash}] = p
	}
	out := make([]SkillEntry, len(next))
	copy(out, next)
	for i := range out {
		if p, ok := have[key{out[i].Source, out[i].Location, out[i].ContentHash}]; ok {
			out[i].SemanticMeaning = p.SemanticMeaning
			out[i].UseCases = append([]string(nil), p.UseCases...)
		}
	}
	return out
}

// PlainRows is the rows alone — search results, the ward packet's list —
// with no introduction and no cap.
func PlainRows(entries []SkillEntry) string {
	var b strings.Builder
	for _, e := range entries {
		if !e.Disabled && e.ShadowedBy == "" {
			b.WriteString(e.Row() + "\n")
		}
	}
	return b.String()
}
