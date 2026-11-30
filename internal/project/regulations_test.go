package project

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// regulationPoints to punkty przepisów z kryterium K1 (ADR 0001): każdy musi mieć wiersz w
// requirements/regulations.md. Zmiana listy to zmiana kryterium, czyli decyzja w ADR.
var regulationPoints = []string{
	"Part 11 §11.10(e)", "Part 11 §11.10(g)", "Part 11 §11.10(j)", "Part 11 §11.10(k)(2)",
	"Part 11 §11.50(a)", "Part 11 §11.50(b)",
	"Part 11 §11.70",
	"Part 11 §11.100(a)", "Part 11 §11.100(b)", "Part 11 §11.100(c)",
	"Part 11 §11.200(a)(1)", "Part 11 §11.200(a)(1)(i)", "Part 11 §11.200(a)(1)(ii)", "Part 11 §11.200(a)(2)",
	"Part 11 §11.200(a)(3)", "Part 11 §11.200(b)",
	"Part 11 §11.300(a)", "Part 11 §11.300(b)", "Part 11 §11.300(c)", "Part 11 §11.300(d)", "Part 11 §11.300(e)",
	"Aneks 11 pkt 9", "Aneks 11 pkt 12.4", "Aneks 11 pkt 14(a)", "Aneks 11 pkt 14(b)", "Aneks 11 pkt 14(c)", "Aneks 11 pkt 15",
}

var (
	regulationRow     = regexp.MustCompile(`^\| (REG-\d{3}) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|$`)
	responsibilityRow = regexp.MustCompile(`^\| (CR-\d{3}) \| ([^|]+) \| ([^|]+) \|$`)
	requirementRow    = regexp.MustCompile(`^\| ([A-Z]{2,5}-\d{3}) \|`)
	referenceID       = regexp.MustCompile(`^(?:[A-Z]{2,5}|CR)-\d{3}$`)
)

// TestRegulationCoverage mierzy kryterium K1: każdy punkt przepisów z listy regulationPoints ma dokładnie jeden wiersz
// w requirements/regulations.md; każdy wiersz wskazuje co najmniej jedno istniejące wymaganie albo obowiązek
// wywołującego CR-nnn; każdy wskazany CR jest opisany w docs/caller-responsibilities.md, a każdy opisany jest
// wskazany. Gdy plik przepisów ma „Status: przyjęte”, każde wskazane wymaganie musi być przyjęte, czyli mieć test
// (TestRequirementsCovered).
// REQ: API-003
func TestRegulationCoverage(t *testing.T) {
	lines := func(path string) []string {
		return strings.Split(strings.ReplaceAll(readFile(t, path), "\r\n", "\n"), "\n")
	}

	// wymagania: identyfikator → czy przyjęte
	accepted := map[string]bool{}
	for _, doc := range requirementDocs(t) {
		status := ""
		for _, line := range lines(doc) {
			if s, ok := strings.CutPrefix(line, "Status: "); ok {
				status = strings.TrimSpace(s)
				continue
			}
			if m := requirementRow.FindStringSubmatch(line); m != nil {
				accepted[m[1]] = status == "przyjęte"
			}
		}
	}

	responsibilities := map[string]bool{} // CR → czy wskazany przez jakiś wiersz przepisów
	for _, line := range lines("docs/caller-responsibilities.md") {
		if m := responsibilityRow.FindStringSubmatch(line); m != nil {
			if _, dup := responsibilities[m[1]]; dup {
				t.Errorf("docs/caller-responsibilities.md defines %s twice", m[1])
			}
			responsibilities[m[1]] = false
		}
	}
	if len(responsibilities) == 0 {
		t.Fatal("no CR rows in docs/caller-responsibilities.md")
	}

	regulationsAccepted := false
	points := map[string]string{} // punkt → REG
	ids := map[string]bool{}
	withRequirement, callerOnly := 0, 0
	for _, line := range lines("requirements/regulations.md") {
		if s, ok := strings.CutPrefix(line, "Status: "); ok {
			switch strings.TrimSpace(s) {
			case "przyjęte":
				regulationsAccepted = true
			case "szkic":
				regulationsAccepted = false
			default:
				t.Errorf("requirements/regulations.md: unknown status %q", s)
			}
			continue
		}
		if !strings.HasPrefix(line, "| REG-") {
			continue
		}
		m := regulationRow.FindStringSubmatch(line)
		if m == nil {
			t.Errorf("requirements/regulations.md: malformed row %q", line)
			continue
		}
		id, point, refs := m[1], strings.TrimSpace(m[2]), strings.TrimSpace(m[4])
		if ids[id] {
			t.Errorf("%s is defined twice", id)
		}
		ids[id] = true
		if other, dup := points[point]; dup {
			t.Errorf("%s and %s both cover %q", other, id, point)
		}
		points[point] = id
		hasRequirement := false
		for _, ref := range strings.Split(refs, ",") {
			ref = strings.TrimSpace(ref)
			switch {
			case !referenceID.MatchString(ref):
				t.Errorf("%s (%s): %q is not a requirement or CR identifier", id, point, ref)
			case strings.HasPrefix(ref, "CR-"):
				if _, ok := responsibilities[ref]; !ok {
					t.Errorf("%s (%s): %s is not in docs/caller-responsibilities.md", id, point, ref)
				} else {
					responsibilities[ref] = true
				}
			default:
				isAccepted, ok := accepted[ref]
				if !ok {
					t.Errorf("%s (%s): unknown requirement %s", id, point, ref)
				} else if regulationsAccepted && !isAccepted {
					t.Errorf("%s (%s): regulations are accepted, requirement %s is still a draft", id, point, ref)
				}
				hasRequirement = true
			}
		}
		if hasRequirement {
			withRequirement++
		} else {
			callerOnly++
		}
	}

	for _, p := range regulationPoints {
		if points[p] == "" {
			t.Errorf("no row in requirements/regulations.md for %s", p)
		}
	}
	var unused []string
	for cr, used := range responsibilities {
		if !used {
			unused = append(unused, cr)
		}
	}
	sort.Strings(unused)
	for _, cr := range unused {
		t.Errorf("%s is in docs/caller-responsibilities.md, no regulation row refers to it", cr)
	}
	state := "draft"
	if regulationsAccepted {
		state = "accepted"
	}
	t.Logf("regulations (%s): %d points, %d required by K1; %d with a library requirement, %d assigned to the caller only; %d caller responsibilities",
		state, len(points), len(regulationPoints), withRequirement, callerOnly, len(responsibilities))
}
