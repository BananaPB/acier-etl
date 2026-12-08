package content

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/SteelCompendium/steel-etl/internal/context"
	"github.com/SteelCompendium/steel-etl/internal/parser"
)

// ClassParser handles @type: class sections.
type ClassParser struct{}

func (p *ClassParser) Type() string { return "class" }

func (p *ClassParser) Parse(ctx *context.ContextStack, section *parser.Section) (*ParsedContent, error) {
	id := section.ID()
	if id == "" {
		id = Slugify(section.Heading)
	}

	fm := map[string]any{
		"name": section.Heading,
		"type": "class",
	}

	body := section.FullBodySource()

	if f := firstFlavorParagraph(body); f != "" {
		fm["flavor"] = f
	}

	// Extract heroic resource from body
	if hr := extractHeroicResource(body); hr != "" {
		fm["heroic_resource"] = hr
	}

	// Extract primary characteristics
	if v := extractFieldAny(body, primaryCharLabels); v != "" {
		fm["primary_characteristics"] = splitCommaList(v)
	} else if v := extractFieldAny(body, startingCharLabels); v != "" {
		// Heroes 1.x phrasing: "You start with a Might of 2 and an Agility of
		// 2, and you can choose one of the following arrays…" — the named
		// begin-at-2 characteristics are the class's primaries.
		if names := findStartingCharNames(stripInlineMarkdown(v)); len(names) > 0 {
			fm["primary_characteristics"] = names
		}
	}

	// Base stats for the class landing card (schema fields exist since 2.0.0)
	if n, ok := extractIntFieldAny(body, startingStaminaLabels); ok {
		fm["starting_stamina"] = n
	}
	if n, ok := extractIntFieldAny(body, staminaPerLevelLabels); ok {
		fm["stamina_per_level"] = n
	}
	if n, ok := extractIntFieldAny(body, recoveriesLabels); ok {
		fm["recoveries"] = n
	}

	// Extract potency fields
	if v := extractFieldAny(body, weakPotencyLabels); v != "" {
		fm["weak_potency"] = v
	}
	if v := extractFieldAny(body, averagePotencyLabels); v != "" {
		fm["average_potency"] = v
	}
	if v := extractFieldAny(body, strongPotencyLabels); v != "" {
		fm["strong_potency"] = v
	}

	// Extract skills (natural language text, not a clean comma-separated list)
	if v := extractFieldAny(body, skillLabels); v != "" {
		fm["skills"] = []string{v}
	} else if v := extractFieldAny(body, skillsLabels); v != "" {
		fm["skills"] = []string{v}
	}

	return &ParsedContent{
		Frontmatter: fm,
		Body:        body,
		TypePath:    []string{"class"},
		ItemID:      id,
	}, nil
}

// startingCharRes pull the begin-at-2 characteristic names out of the
// "Starting Characteristics" prose (after link-stripping), one pattern per
// locale (startingCharNamePatterns).
var startingCharRes = func() []*regexp.Regexp {
	var res []*regexp.Regexp
	for _, p := range startingCharNamePatterns {
		res = append(res, regexp.MustCompile(p))
	}
	return res
}()

// findStartingCharNames returns the characteristic names of the first locale
// pattern that matches s.
func findStartingCharNames(s string) []string {
	for _, re := range startingCharRes {
		if ms := re.FindAllStringSubmatch(s, -1); len(ms) > 0 {
			var names []string
			for _, m := range ms {
				names = append(names, m[1])
			}
			return names
		}
	}
	return nil
}

// extractIntField reads a bold-labeled field expected to hold a bare integer.
func extractIntField(body, fieldName string) (int, bool) {
	v := extractField(body, fieldName)
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, false
	}
	return n, true
}

// extractHeroicResource looks for "Heroic Resource: X" in the body.
func extractHeroicResource(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		// Match **Heroic Resource: Ferocity** or similar
		line = strings.ReplaceAll(line, "**", "")
		for _, label := range heroicResourceLabels {
			if rest, ok := strings.CutPrefix(line, label); ok {
				if v, ok := strings.CutPrefix(strings.TrimSpace(rest), ":"); ok {
					return strings.TrimSpace(v)
				}
			}
		}
	}
	return ""
}
