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
		"gh cao setup runtime --repository octo/service", "gh cao setup runtime --publish",
	} {
		if _, err := PlanLocalMaintenance(command); err == nil {
			t.Fatalf("unsafe local maintenance accepted: %s", command)
		}
	}
}

func TestLocalRuntimePreparationNeverPlansForHostedExecution(t *testing.T) {
	command := "gh cao setup runtime"
	plan, err := PlanLocalMaintenance(command)
	if err != nil || plan.Kind != KindLocalRuntimeSetup || plan.Repository != "" ||
		plan.Program != "gh-cao" || strings.Join(plan.Args, " ") != "setup runtime" {
		t.Fatalf("local runtime preparation planned incorrectly: %+v %v", plan, err)
	}
	if _, err := PlanCommand(command, "octo/control"); err == nil {
		t.Fatal("local runtime preparation expanded hosted execution")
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

func TestLocalWorkflowPublishAndReviewRunAreExact(t *testing.T) {
	for command, want := range map[string]Plan{
		"gh cao add daily-repo-status --publish":             {Kind: KindLocalWorkflowPublish, Args: []string{"add", "daily-repo-status", "--publish"}},
		"gh cao run daily-repo-status --target Octo/Service": {Kind: KindCaoWorkflowRun, Args: []string{"run", "daily-repo-status", "--target", "Octo/Service"}, Repository: "octo/service"},
	} {
		plan, err := PlanLocalMaintenance(command)
		if err != nil || plan.Kind != want.Kind || plan.Repository != want.Repository || strings.Join(plan.Args, " ") != strings.Join(want.Args, " ") {
			t.Fatalf("%s planned %+v, %v", command, plan, err)
		}
		if _, err := PlanCommand(command, "octo/control"); err == nil {
			t.Fatalf("local publish or run expanded hosted execution: %s", command)
		}
	}
	workflow := "octo/catalog/workflows/report.md@" + strings.Repeat("b", 40)
	for _, command := range []string{
		"gh cao add " + workflow + " --publish", "gh cao add report --publish",
		"gh cao add daily-repo-status --publish --force", "gh cao add daily-repo-status --review-run octo/web",
		"gh cao run daily-repo-status", "gh cao run daily-repo-status --target octo/*",
		"gh cao run daily-repo-status --target octo/../web", "gh cao run report --target octo/web",
		"gh cao run daily-repo-status --target octo/web --live", "gh cao run " + workflow + " --target octo/web",
	} {
		if _, err := PlanLocalMaintenance(command); err == nil {
			t.Fatalf("unsafe publish or run admitted: %s", command)
		}
	}
}

func TestLocalCAOInitIsASetupAction(t *testing.T) {
	plan, err := PlanLocalMaintenance("gh cao init")
	if err != nil || plan.Kind != KindCaoSetup || plan.Program != "gh-cao" || strings.Join(plan.Args, " ") != "init" {
		t.Fatalf("local initialization was not routed to the canonical CAO command: %+v %v", plan, err)
	}
	if _, err := PlanLocalMaintenance("gh cao init --repository octo/service"); err == nil {
		t.Fatal("CAO init accepted unsupported scope arguments")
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
