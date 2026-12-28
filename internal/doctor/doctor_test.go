package doctor

import (
	"strings"
	"testing"
)

func TestReportFormatsMultilineFixes(t *testing.T) {
	report := Report{
		OS: "darwin", Architecture: "arm64", ModelsRoot: "/tmp/Models",
		Checks: []Check{{
			Name: "Inferrax", Detail: "/tmp/inferrax", OK: false,
			Fix: "No compiler required:\n1. Reinstall CyberMLX\n2. Run doctor again",
		}},
	}
	output := report.String()
	for _, expected := range []string{
		"MISSING Inferrax",
		"-> No compiler required:",
		"   1. Reinstall CyberMLX",
		"   2. Run doctor again",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("report %q does not contain %q", output, expected)
		}
	}
}
