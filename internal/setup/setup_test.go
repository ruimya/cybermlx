package setup

import (
	"strings"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func TestInklingPlanUsesFriendlyModelSpecificInstructions(t *testing.T) {
	r, err := recipe.ByName("inkling")
	if err != nil {
		t.Fatal(err)
	}
	paths, err := r.Resolve(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	plan := Plan(r, paths)
	for _, expected := range []string{
		"Inkling-2-Mini-Cyber",
		"(recommended)",
		"build the optimized mixed-precision Cyber model",
		"verify model integrity and Cyber tensor hashes",
		"Nothing has been changed yet",
	} {
		if !strings.Contains(plan, expected) {
			t.Errorf("plan does not contain %q:\n%s", expected, plan)
		}
	}
	if strings.Contains(plan, "252") {
		t.Fatalf("Inkling plan contains Qwen's entry count:\n%s", plan)
	}
	for _, jargon := range []string{"DFlash2", "pinned entries", "APFS-clone"} {
		if strings.Contains(plan, jargon) {
			t.Errorf("plan exposes implementation detail %q:\n%s", jargon, plan)
		}
	}
}
