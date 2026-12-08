package content

import (
	"testing"

	"github.com/SteelCompendium/steel-etl/internal/context"
	"github.com/SteelCompendium/steel-etl/internal/parser"
)

// French sources (gen --locale fr) use translated structural labels, a space
// (often a non-breaking one) before the colon, and accented resource names.

func TestClassParserBaseStatsFrench(t *testing.T) {
	body := "Le tacticien mène ses alliés au combat.\n\n" +
		"**[Caractéristiques](scc.v1:x) de départ :** Vous commencez avec une [Force](scc.v1:m) de 2 et une [Raison](scc.v1:r) de 2, et vous pouvez choisir l'une des séries suivantes :\n\n" +
		"- 2, −1, −1\n\n" +
		"**[Intensité](scc.v1:p) faible :** [Raison](scc.v1:r) − 2\n\n" +
		"**[Vitalité](scc.v1:s) de départ au niveau 1 :** 21\n\n" +
		"**[Vitalité](scc.v1:s) gagnée aux niveaux 2 et supérieurs :** 9\n\n" +
		"**[Récupérations](scc.v1:rec) :** 10\n"
	section := &parser.Section{
		Heading:      "Tacticien",
		HeadingLevel: 2,
		Annotation:   map[string]string{"type": "class", "id": "tactician"},
		BodySource:   body,
	}
	ctx := context.NewContextStack(context.Metadata{"book": "mcdm.heroes.v1"})
	result, err := (&ClassParser{}).Parse(ctx, section)
	if err != nil {
		t.Fatalf("ClassParser.Parse failed: %v", err)
	}
	fm := result.Frontmatter
	if fm["starting_stamina"] != 21 || fm["stamina_per_level"] != 9 || fm["recoveries"] != 10 {
		t.Errorf("base stats: got stamina=%v per_level=%v recoveries=%v",
			fm["starting_stamina"], fm["stamina_per_level"], fm["recoveries"])
	}
	if fm["weak_potency"] != "[Raison](scc.v1:r) − 2" {
		t.Errorf("weak_potency: got %v", fm["weak_potency"])
	}
	chars, _ := fm["primary_characteristics"].([]string)
	if len(chars) != 2 || chars[0] != "Force" || chars[1] != "Raison" {
		t.Errorf("primary_characteristics: got %v", fm["primary_characteristics"])
	}
}

func TestAbilityParserFrench(t *testing.T) {
	body := `*Votre attaque redonne espoir à un allié.*

**Déclencheur :** Une créature inflige des dégâts à la cible.

**[Jet de puissance](scc:mcdm.heroes.v1/rule.dice/power-roll) + [Force](scc:mcdm.heroes.v1/rule.character/might) :**
- **≤11 :** 3 + F dégâts
- **12-16 :** 5 + F dégâts
- **17+ :** 8 + F dégâts

**Dépensez 1 Concentration :** La portée augmente.`

	section := &parser.Section{
		Heading:      "Frappe inspirante (3 Concentration)",
		HeadingLevel: 4,
		Annotation:   map[string]string{"type": "ability", "id": "inspiring-strike", "cost": "3 Concentration"},
		BodySource:   body,
	}
	ctx := context.NewContextStack(context.Metadata{"book": "mcdm.heroes.v1"})
	ctx.Push(2, context.Metadata{"type": "class", "id": "tactician"})

	result, err := (&AbilityParser{}).Parse(ctx, section)
	if err != nil {
		t.Fatalf("AbilityParser.Parse failed: %v", err)
	}
	fm := result.Frontmatter
	if fm["name"] != "Frappe inspirante" || fm["cost"] != "3 Concentration" {
		t.Errorf("name/cost: got %v / %v", fm["name"], fm["cost"])
	}
	effects, _ := fm["effects"].([]map[string]any)
	if len(effects) == 0 || effects[len(effects)-1]["cost"] != "Dépensez 1 Concentration" {
		t.Errorf("spend effect: got %v", fm["effects"])
	}
	if fm["trigger"] != "Une créature inflige des dégâts à la cible." {
		t.Errorf("trigger: got %v", fm["trigger"])
	}
	if fm["power_roll_characteristic"] != "[Force](scc:mcdm.heroes.v1/rule.character/might)" {
		t.Errorf("power_roll_characteristic: got %v", fm["power_roll_characteristic"])
	}
	if fm["tier1"] != "3 + F dégâts" || fm["tier2"] != "5 + F dégâts" || fm["tier3"] != "8 + F dégâts" {
		t.Errorf("tiers: got %v / %v / %v", fm["tier1"], fm["tier2"], fm["tier3"])
	}
}

func TestDeriveKitTypeFrench(t *testing.T) {
	if got := deriveKitType([]string{"Corps à corps", "Psionique", "Frappe"}); got != "Psionic" {
		t.Errorf("Psionique: got %q", got)
	}
	if got := deriveKitType([]string{"Magie", "À distance"}); got != "Magic" {
		t.Errorf("Magie: got %q", got)
	}
}
