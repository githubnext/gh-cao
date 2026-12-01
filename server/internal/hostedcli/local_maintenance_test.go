package hostedcli

import (
	"strings"
	"testing"
)

func TestLocalMaintenanceExactTargetsAndHostedSeparation(t *testing.T) {
	for _, command := range []string{
		"gh cao setup --repository octo/service",
		"gh cao setup --repository 'octo/service-*'",
		"gh aw update review.md --repo octo/service --create-pull-request",
		"gh aw update review.v2.md --repo octo/service --create-pull-request",
		"gh aw update .github/workflows/review.md --repo octo/service --create-pull-request",
		"gh aw update --repo octo/service --create-pull-request",
		"gh aw disable review.md --repo octo/service",
		"gh aw disable review.v2.md --repo octo/service",
		"gh aw disable .github/workflows/review.md --repo octo/service",
		"gh aw disable --repo octo/service",
		"gh aw enable review.md --repo octo/service",
		"gh aw enable .github/workflows/review.md --repo octo/service",
		"gh aw enable --repo octo/service",
	} {
		plan, err := PlanLocalMaintenance(command)
		if err != nil || (!strings.Contains(command, "*") && plan.Repository != "octo/service") {
			t.Fatalf("exact local maintenance rejected: %s: %v", command, err)
		}
		if strings.HasPrefix(command, "gh cao setup") && plan.Kind != KindCaoSetup {
			t.Fatalf("CAO setup lost its local command kind: %+v", plan)
		}
		if strings.Contains(command, "disable review.md") || strings.Contains(command, "disable .github") {
			if strings.Join(plan.Args, " ") != "disable review --repo octo/service" {
				t.Fatalf("disable widened the exact workflow: %v", plan.Args)
			}
		}
		if _, err := PlanCommand(command, "octo/control"); err == nil {
			t.Fatalf("local maintenance expanded hosted authority: %s", command)
		}
		for _, target := range []string{"review.md", "review.v2.md", ".github/workflows/review.md"} {
			plan, err := PlanCommand("gh aw update "+target+" --repo octo/control --create-pull-request", "octo/control")
			if err != nil || plan.Kind != KindGhAwUpdate || plan.Repository != "octo/control" {
				t.Fatalf("exact hosted control-repository update unavailable: %v", err)
			}
		}
	}
	for _, command := range []string{
		"gh aw disable", "gh aw disable --org octo", "gh aw disable review* --repo octo/service",
		"gh aw disable review.md other.md --repo octo/service",
		"gh aw disable review.md --repo octo/service --repo octo/other",
		"gh aw disable ../review.md --repo octo/service",
		"gh aw disable review..v2.md --repo octo/service",
		"gh aw enable", "gh aw enable review* --repo octo/service",
		"gh aw enable ../review.md --repo octo/service",
		"gh aw enable review.md other.md --repo octo/service",
		"gh aw enable review.md --repo octo/service --create-pull-request",
		"gh aw enable --repo octo/service --repo octo/other",
		"gh aw update review.md --repo octo/service",
		"gh aw upgrade review.md --repo octo/service --create-pull-request",
		"gh aw update https://evil.example/package --repo octo/service --create-pull-request",
		"gh cao setup", "gh cao setup --repo octo/service", "gh cao setup --repository octo/../other",
	} {
		if _, err := PlanLocalMaintenance(command); err == nil {
			t.Fatalf("unsafe local maintenance accepted: %s", command)
		}
	}
}

func TestLocalPackageInstallationIsPinnedAndNeverHosted(t *testing.T) {
	source := "octo/catalog/reports@" + strings.Repeat("a", 40)
	workflow := "octo/catalog/workflows/report.md@" + strings.Repeat("b", 40)
	for _, command := range []string{"gh cao add " + source, "gh aw add " + workflow} {
		plan, err := PlanLocalMaintenance(command)
		if err != nil || plan.Kind != KindLocalPackageAdd || plan.Repository != "" {
			t.Fatalf("local install rejected: %+v %v", plan, err)
		}
		if _, err := PlanCommand(command, "octo/control"); err == nil {
			t.Fatalf("local installation expanded hosted execution: %s", command)
		}
	}
	for _, command := range []string{
		"gh cao add octo/catalog/reports@main", "gh cao add " + source + " --force",
		"gh cao add " + source + " --create-pull-request", "gh cao add " + source + " " + source,
		"gh cao add octo/catalog/../reports@" + strings.Repeat("a", 40),
		"gh aw add " + source, "gh aw add " + workflow + " --dir /tmp", "gh aw add ./report.md",
	} {
		if _, err := PlanLocalMaintenance(command); err == nil {
			t.Fatalf("unsafe local installation admitted: %s", command)
		}
	}
}

func TestLocalCampaignControlAcceptsOneDeclaredCampaign(t *testing.T) {
	for command, kind := range map[string]Kind{
		"gh cao campaigns mode live security":    KindCaoCampaignMode,
		"gh cao campaigns mode preview security": KindCaoCampaignMode,
		"gh cao campaigns enable security":       KindCaoCampaignWorkflows,
		"gh cao campaigns disable repo-assist":   KindCaoCampaignWorkflows,
	} {
		plan, err := PlanLocalMaintenance(command)
		if err != nil || plan.Kind != kind || plan.Repository != "" || "gh cao "+strings.Join(plan.Args, " ") != command {
			t.Fatalf("campaign control rejected or rewritten: %s: %+v %v", command, plan, err)
		}
		if _, err := PlanCommand(command, "octo/control"); err == nil {
			t.Fatalf("local campaign control expanded hosted authority: %s", command)
		}
	}
	for _, command := range []string{
		"gh cao campaigns mode live security other",
		"gh cao campaigns mode review security",
		"gh cao campaigns mode live Security",
		"gh cao campaigns enable",
		"gh cao campaigns enable security --repo octo/x",
		"gh cao campaigns remove security",
	} {
		if _, err := PlanLocalMaintenance(command); err == nil {
			t.Fatalf("invalid campaign control admitted: %s", command)
		}
	}
}
