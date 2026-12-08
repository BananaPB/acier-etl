package content

import (
	"regexp"
	"strings"
)

// Structural labels the parsers recognise in source text, with every accepted
// spelling across locales.
//
// A translated source (input/i18n/<locale>/…) keeps the English document
// structure (headings, annotations, tables, bold "**Label:**" paragraphs) but
// translates the label words themselves. Listing each label's spellings here
// lets the same parsers read every locale without threading the locale through
// the pipeline: the spellings never collide across languages.
//
// To support a new locale, add its spellings to the lists below (French terms
// follow the community glossary used by the French translation; see
// TRANSLATION.md). English stays first in each list.
var (
	// Header of a power-roll block: "**Power Roll + Might:**".
	powerRollLabels = []string{"Power Roll", "Jet de puissance"}
	// Trigger paragraph of a triggered ability: "**Trigger:** …".
	triggerLabels = []string{"Trigger", "Déclencheur"}
	// Prefix of a resource-spend paragraph label: "**Spend 1 Wrath:** …".
	spendPrefixes = []string{"Spend ", "Dépensez "}
	// Tier-outcome keys besides the symbolic ≤11 / 12-16 / 17+ forms.
	tier1Spellings = []string{"≤11", "11 or lower", "11 ou moins"}
	tier2Spellings = []string{"12-16", "12–16"}
	tier3Spellings = []string{"17+", "17 or higher", "17 ou plus"}

	// Signature-ability keywords that make a kit Psionic or Magic (kit_type).
	psionicKeywords = []string{"Psionic", "Psionique"}
	magicKeywords   = []string{"Magic", "Magie"}

	// Ancestry signature trait label: "**Signature Trait:** Name".
	signatureTraitLabels = []string{"Signature Trait", "Trait emblématique"}

	// Class landing-page fields.
	heroicResourceLabels     = []string{"Heroic Resource", "Ressource héroïque"}
	primaryCharLabels        = []string{"Primary Characteristics", "Caractéristiques principales"}
	startingCharLabels       = []string{"Starting Characteristics", "Caractéristiques de départ"}
	startingStaminaLabels    = []string{"Starting Stamina at 1st Level", "Vitalité de départ au niveau 1"}
	staminaPerLevelLabels    = []string{"Stamina Gained at 2nd and Higher Levels", "Vitalité gagnée aux niveaux 2 et supérieurs"}
	recoveriesLabels         = []string{"Recoveries", "Récupérations"}
	weakPotencyLabels        = []string{"Weak Potency", "Intensité faible"}
	averagePotencyLabels     = []string{"Average Potency", "Intensité moyenne"}
	strongPotencyLabels      = []string{"Strong Potency", "Intensité forte"}
	skillLabels              = []string{"Skill", "Compétence"}
	skillsLabels             = []string{"Skills", "Compétences"}
	startingCharNamePatterns = []string{`(Might|Agility|Reason|Intuition|Presence) of 2`, `(Force|Agilité|Raison|Intuition|Présence) de 2`}
)

// labelSpace matches the optional space a locale's typography puts before a
// colon ("Effet :"), including no-break spaces, which Go's \s does not cover.
const labelSpace = `[\s\x{00A0}\x{202F}]*`

// labelAlternation renders labels as a regexp alternation group body.
func labelAlternation(labels []string) string {
	quoted := make([]string, len(labels))
	for i, l := range labels {
		quoted[i] = regexp.QuoteMeta(l)
	}
	return strings.Join(quoted, "|")
}

// isLabel reports whether label (already trimmed) is one of labels.
func isLabel(label string, labels []string) bool {
	for _, l := range labels {
		if label == l {
			return true
		}
	}
	return false
}

// hasAnyPrefix reports whether s starts with one of prefixes.
func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// containsAny reports whether s contains one of subs.
func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// extractFieldAny returns the first non-empty extractField value among the
// label's spellings.
func extractFieldAny(body string, labels []string) string {
	for _, l := range labels {
		if v := extractField(body, l); v != "" {
			return v
		}
	}
	return ""
}

// extractIntFieldAny is extractIntField over every spelling of a label.
func extractIntFieldAny(body string, labels []string) (int, bool) {
	for _, l := range labels {
		if n, ok := extractIntField(body, l); ok {
			return n, true
		}
	}
	return 0, false
}
