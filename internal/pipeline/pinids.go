package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/SteelCompendium/steel-etl/internal/content"
	ctx "github.com/SteelCompendium/steel-etl/internal/context"
	"github.com/SteelCompendium/steel-etl/internal/parser"
)

// PinIDsResult reports what PinIDs changed.
type PinIDsResult struct {
	Source []byte // the rewritten markdown
	Pinned int    // number of annotations that received an @id
}

// PinIDs writes into every typed annotation that lacks an @id the item id its
// parser currently derives (usually a slug of the heading), so the section keeps
// its SCC code once the heading is translated. Run it on the English source to
// seed a translation: headings, prose and links can then change freely while
// every code stays the same.
//
// The id comes from the registered parser itself, never from a reimplementation
// of its slug rules, so a pinned document classifies exactly like the original.
// Sections with an explicit @id or @scc override, @classify: false, or no parser
// are left untouched.
func PinIDs(source []byte) (*PinIDsResult, error) {
	doc, err := parser.ParseDocument(source)
	if err != nil {
		return nil, fmt.Errorf("parse document: %w", err)
	}

	registry := content.NewRegistry()
	contextStack := ctx.NewContextStack(frontmatterToMetadata(doc.Frontmatter))
	pins := map[int]string{} // heading line -> id

	var walk func(sections []*parser.Section)
	walk = func(sections []*parser.Section) {
		for _, section := range sections {
			if section.Annotation != nil {
				contextStack.Push(section.HeadingLevel, ctx.Metadata(section.Annotation))
			}
			typeName := section.Type()
			if typeName != "" && registry.Has(typeName) && section.ID() == "" &&
				section.Annotation["scc"] == "" && !section.NoClassify() && section.Line > 0 {
				p, _ := registry.Get(typeName)
				if parsed, err := p.Parse(contextStack, section); err == nil && parsed.ItemID != "" {
					pins[section.Line] = parsed.ItemID
				}
			}
			walk(section.Children)
		}
	}
	walk(doc.Sections)

	lines := strings.Split(string(source), "\n")
	headingLines := make([]int, 0, len(pins))
	for l := range pins {
		headingLines = append(headingLines, l)
	}
	// Bottom-up, so inserting a line never shifts a heading still to process.
	sort.Sort(sort.Reverse(sort.IntSlice(headingLines)))

	pinned := 0
	for _, hl := range headingLines {
		end := hl - 1 // 1-based line of the annotation's last line
		for end >= 1 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		if end < 1 {
			return nil, fmt.Errorf("line %d: no annotation above heading", hl)
		}
		line := lines[end-1]
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->"):
			body := strings.TrimRight(strings.TrimSuffix(strings.TrimRight(line, " \t"), "-->"), " \t")
			lines[end-1] = body + " | @id: " + pins[hl] + " -->"
		case trimmed == "-->":
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			if end >= 2 {
				prev := lines[end-2]
				indent = prev[:len(prev)-len(strings.TrimLeft(prev, " \t"))]
			}
			field := indent + "@id: " + pins[hl]
			lines = append(lines[:end-1], append([]string{field}, lines[end-1:]...)...)
		default:
			return nil, fmt.Errorf("line %d: unexpected annotation shape %q", end, trimmed)
		}
		pinned++
	}

	return &PinIDsResult{Source: []byte(strings.Join(lines, "\n")), Pinned: pinned}, nil
}
