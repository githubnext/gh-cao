package enterprise

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	owner          = "contoso"
	catalog        = owner + "/automation-catalog"
	runHistoryDays = 21
	// Version identifies the generated sample; bump it whenever output changes so
	// browsers discard previously synthesized demo databases.
	Version = 14
	// Repositories is the size of the synthetic enterprise fleet.
	Repositories = 1_000
	// Runs is the default number of synthesized workflow runs.
	Runs = 5_000
)

var vocabulary = strings.Fields(`
acorn alder almond amber anchor apple apricot arch aspen aster atlas autumn bamboo banana barley basin
basket bay beacon bean beech bell berry birch biscuit blossom bluebonnet blueberry board book bottle boulder
bowl branch breeze brick bridge brook brush bubble bucket buckle bud butter button cabin cactus calendar
camellia candle canopy canyon canvas caramel card carpet carrot carton cascade cedar celery chalk cherry chestnut
chime cinnamon circle citrine clay clover cloud cobalt cocoa coconut comet compass coral cork corn cosmos
cotton cove crane crescent crocus crystal cup current daffodil dahlia daisy dawn dew diamond dimple dish
dock dome dune elm emerald evening fern field fig finch fir flannel flax fleece flint flora
flower flute forest fountain frame freesia frost garden garnet gate gazebo gem ginger glacier glass glen
globe glow gold granite grape grass grove guava harbor harvest hazel hearth heather hill holly honey
horizon hyacinth iceberg iris island ink ivy jade jasmine jasper jelly jewel juniper kale kettle key
lagoon lake lantern larch laurel lavender leaf lemon lentil lilac lily lime linen lotus magnolia maple
marble meadow melon mesa mint mist moon moss mug mulberry mushroom nectar nutmeg oak oat ocean
olive onyx opal orange orchard orchid oregano paper paprika parsley pastel path peach pear pebble pecan
petal pine pistachio plum pond poplar poppy porcelain prism pumpkin quartz quilt radish rain rainbow reed
reef ribbon rice ridge river robin rock rose rosemary ruby rye saffron sage sail sand sapling
satin sea seed shell shore silk sky slate snow spruce star stone summit sunflower thyme willow
`)

var blockedDomains = func() []string {
	domains := make([]string, 128)
	for index := range domains {
		domains[index] = "unapproved-" + vocabulary[index] + ".contoso.invalid"
	}
	return domains
}()

// Public identifiers observed in bounded live usage; volumes remain illustrative.
var approvedDomains = []choice[string]{
	{"api.githubcopilot.com", 2},
	{"github.com", 0.6},
	{"packagefeedproxy.microsoft.io", 1.5},
	{"proxy.golang.org", 1},
	{"sum.golang.org", 0.5},
	{"storage.googleapis.com", 0.2},
}

type mcpTool struct{ server, tool string }

var observedMcpTools = []mcpTool{
	{"github", "issue_read"}, {"github", "pull_request_read"}, {"github", "search_repositories"},
	{"github", "actions_list"}, {"github", "actions_get"}, {"github", "get_commit"},
	{"github", "list_commits"}, {"github", "list_pull_requests"}, {"github", "get_job_logs"},
	{"github", "get_global_security_advisory"}, {"agenticworkflows", "health"}, {"agenticworkflows", "audit"},
}

var (
	revision         = digest("synthetic-enterprise-catalog-v2")[:40]
	previousRevision = digest("synthetic-enterprise-catalog-v1")[:40]
)

type workflow struct {
	ID, Name, Campaign, Role, Goal, Metric string
}

var workflows = []workflow{
	{"dependency-review", "Dependency review", "dependency-health", "orchestrator", "Keep dependencies supported and patched", "Dependency repairs"},
	{"repository-assistant", "Repository assistant", "dependency-health", "worker", "Resolve actionable repository maintenance", "Maintenance repairs"},
	{"security-review", "Security review", "secure-delivery", "orchestrator", "Reduce verified security findings", "Security repairs"},
	{"documentation", "Documentation maintenance", "knowledge-care", "orchestrator", "Keep service runbooks current", "Runbook updates"},
}

var workflowNames = [][]string{
	{
		"Dependency review", "Dependency health check", "Package version review", "Package support check",
		"Library update review", "Dependency catalog check", "Package freshness review", "Library compatibility check",
		"Dependency inventory review", "Package manifest check", "Dependency planning review", "Library support review",
		"Package alignment check", "Dependency baseline review", "Package maintenance review", "Library version check",
	},
	{
		"Repository assistant", "Repository upkeep", "Build health review", "Test maintenance",
		"Workspace cleanup", "Configuration review", "Code organization", "Service maintenance",
		"Repository hygiene", "Build configuration check", "Test reliability review", "Maintenance planning",
		"Workspace health check", "Service readiness review", "Repository baseline check", "Project upkeep",
	},
	{
		"Security review", "Access policy review", "Permission baseline check", "Dependency safety review",
		"Configuration safety check", "Network policy review", "Artifact integrity check", "Release safety review",
		"Supply chain review", "Policy alignment check", "Repository safeguards", "Trust boundary review",
		"Secret handling review", "Build safety check", "Service protection review", "Security baseline check",
	},
	{
		"Documentation maintenance", "Runbook refresh", "Guide consistency check", "Reference update review",
		"Project notes review", "Service handbook refresh", "Documentation link check", "Readme maintenance",
		"Knowledge base review", "Setup guide refresh", "Example catalog review", "Documentation coverage check",
		"Operations guide review", "Reference consistency check", "Handbook maintenance", "Getting started review",
	},
}

func workflowsFor(repository string) []workflow {
	installed := make([]workflow, len(workflows))
	for index, definition := range workflows {
		selector, _ := strconv.ParseUint(digest(repository + ":" + definition.ID + ":name")[:2], 16, 8)
		names := workflowNames[index]
		definition.Name = names[int(selector)%len(names)]
		installed[index] = definition
	}
	return installed
}

type campaign struct{ ID, Name, Description, Icon string }

var campaigns = []campaign{
	{"dependency-health", "Dependency health", "Synthetic coordinated dependency upgrades across the enterprise.", "package"},
	{"secure-delivery", "Secure delivery", "Synthetic security reviews and verified operational runbooks.", "shield-check"},
	{"knowledge-care", "Knowledge care", "Synthetic maintenance of enterprise service runbooks.", "book"},
}

// RangeError reports an argument outside the simulator's domain.
type RangeError struct{ Message string }

func (e RangeError) Error() string { return e.Message }

// TypeError reports an argument of the wrong shape.
type TypeError struct{ Message string }

func (e TypeError) Error() string { return e.Message }

// SimulationError mirrors a JavaScript Error raised by the simulator.
type SimulationError struct{ Message string }

func (e SimulationError) Error() string { return e.Message }

// Repository names the fleet member at index with a bijective 32-bit mix, so
// every index has a distinct four-word name.
func Repository(index float64) (string, error) {
	if index != math.Trunc(index) || index < 0 || index > 0xffff_ffff {
		return "", RangeError{"Synthetic repository index must be an unsigned 32-bit integer."}
	}
	return repositoryName(uint32(index)), nil
}

func repositoryName(index uint32) string {
	value := index ^ 0xa511e9b3
	value = (value ^ value>>16) * 0x7feb352d
	value = (value ^ value>>15) * 0x846ca68b
	value ^= value >> 16
	return fmt.Sprintf("%s/%s-%s-%s-%s", owner, vocabulary[value>>24&255], vocabulary[value>>16&255],
		vocabulary[value>>8&255], vocabulary[value&255])
}

type profile struct {
	activity, complexity, failureRate, acceptanceRate      float64
	outputRate, batchSize, pullRequestRate, resolutionDays float64
	toolIntensity, skillRate, evaluationRate               float64
}

var (
	departments = []string{"commerce", "platform", "analytics", "workplace"}
	services    = []string{"api", "web", "infrastructure"}
)

func repositoryProfile(repository, department, service string) profile {
	sample := distributionFor(repository)
	departmentWeight := map[string]float64{"commerce": 1.5, "platform": 1.2, "analytics": 0.8, "workplace": 0.55}[department]
	serviceWeight := map[string]float64{"api": 1.4, "web": 1, "infrastructure": 0.65}[service]
	var result profile
	result.activity = departmentWeight * serviceWeight * math.Min(20, sample.lognormal(1, 1))
	median := 1.0
	if service == "infrastructure" {
		median = 1.5
	}
	result.complexity = sample.lognormal(median, 0.3)
	result.failureRate = 0.035 + sample.random()*0.09
	result.acceptanceRate = 0.45 + sample.random()*0.4
	return result
}

type workflowTraits struct {
	activity, outputRate, batchSize, pullRequestRate, resolutionDays, complexity float64
}

var traits = map[string]workflowTraits{
	"dependency-review":    {1.5, 0.8, 2.5, 0.12, 5, 0.8},
	"repository-assistant": {1, 0.65, 0.3, 0.9, 2, 1.4},
	"security-review":      {0.8, 0.45, 1.8, 0.08, 7, 1.6},
	"documentation":        {0.6, 0.3, 0.15, 0.95, 1, 0.6},
}

func workflowProfile(repository string, definition workflow, base profile) profile {
	sample := distributionFor(repository + ":" + definition.ID + ":behavior")
	trait := traits[definition.ID]
	quiet := sample.random() < 0.18
	result := base
	result.activity = base.activity * trait.activity * math.Min(3, sample.lognormal(1, 0.65))
	result.complexity = base.complexity * trait.complexity
	result.failureRate = math.Min(0.25, base.failureRate*sample.lognormal(1, 0.45))
	if quiet {
		result.outputRate = 0.015
	} else {
		result.outputRate = math.Min(0.95, trait.outputRate*sample.lognormal(1, 0.45))
	}
	result.batchSize = trait.batchSize * math.Min(3, sample.lognormal(1, 0.65))
	result.pullRequestRate = math.Min(0.99, trait.pullRequestRate*sample.lognormal(1, 0.2))
	result.resolutionDays = trait.resolutionDays * sample.lognormal(1, 0.5)
	result.acceptanceRate = math.Min(0.95, base.acceptanceRate*sample.lognormal(1, 0.3))
	result.toolIntensity = sample.lognormal(1, 0.45)
	result.skillRate = 0.35 + sample.random()*0.6
	result.evaluationRate = 0.3 + sample.random()*0.65
	return result
}

// Constants describes the fleet shape shared with the browser wrapper.
func Constants() map[string]any {
	names := make([]string, 0, 64)
	for _, group := range workflowNames {
		names = append(names, group...)
	}
	return map[string]any{
		"vocabulary": vocabulary, "blockedDomains": blockedDomains, "workflowNames": names,
		"demo": map[string]any{
			"version": Version, "repositories": Repositories, "runs": Runs, "campaigns": len(campaigns),
			"installedWorkflows": Repositories * len(workflows), "activeRepositories": Repositories,
			"installedRepositories": Repositories,
		},
	}
}
