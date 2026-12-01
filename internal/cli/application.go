package cli

import (
	"context"
	"fmt"
	anchorscommand "github.com/greppleai/grepple/internal/cli/anchors"
	architecturecommand "github.com/greppleai/grepple/internal/cli/architecture"
	artifactscommand "github.com/greppleai/grepple/internal/cli/artifacts"
	authcommand "github.com/greppleai/grepple/internal/cli/auth"
	examplescommand "github.com/greppleai/grepple/internal/cli/examples"
	getcommand "github.com/greppleai/grepple/internal/cli/get"
	graphcommand "github.com/greppleai/grepple/internal/cli/graph"
	gritcommand "github.com/greppleai/grepple/internal/cli/grit"
	hookcommand "github.com/greppleai/grepple/internal/cli/hook"
	initcommand "github.com/greppleai/grepple/internal/cli/init"
	languagescommand "github.com/greppleai/grepple/internal/cli/languages"
	memorycommand "github.com/greppleai/grepple/internal/cli/memory"
	metricscommand "github.com/greppleai/grepple/internal/cli/metrics"
	overviewcommand "github.com/greppleai/grepple/internal/cli/overview"
	refscommand "github.com/greppleai/grepple/internal/cli/refs"
	reposcommand "github.com/greppleai/grepple/internal/cli/repos"
	rulescommand "github.com/greppleai/grepple/internal/cli/rules"
	searchcommand "github.com/greppleai/grepple/internal/cli/search"
	setupcommand "github.com/greppleai/grepple/internal/cli/setup"
	sourcescommand "github.com/greppleai/grepple/internal/cli/sources"
	treecommand "github.com/greppleai/grepple/internal/cli/tree"
	updatecommand "github.com/greppleai/grepple/internal/cli/update"
	verifycommand "github.com/greppleai/grepple/internal/cli/verify"
	versioncommand "github.com/greppleai/grepple/internal/cli/version"
	writecommand "github.com/greppleai/grepple/internal/cli/write"
	cliruntime "github.com/greppleai/grepple/internal/cliruntime"
	"github.com/greppleai/grepple/internal/config"
	"github.com/greppleai/grepple/internal/outputspill"
)

// Arguments is the complete application command tree. go-arg populates one
// command pointer and all process-level controls in a single parse.
type Arguments struct {
	NoSpill            bool   `arg:"--no-spill" help:"keep complete output on stdout regardless of size"`
	SpillThreshold     int    `arg:"--spill-threshold-bytes" default:"-1" placeholder:"N" help:"spill output above N bytes"`
	ArtifactDirectory  string `arg:"--artifact-dir" placeholder:"PATH" help:"store spilled artifacts here"`
	NoRepositoryConfig bool   `arg:"--no-repo-config" help:"ignore repository-owned .grepple/grepple.json behavior"`
	NoConfigIgnore     bool   `arg:"--no-config-ignore" help:"load .grepple/grepple.json but ignore ignore.paths"`
	ProductionOnly     bool   `arg:"--production-only" help:"recursively select production-classified sources"`
	VersionFlag        bool   `arg:"--version" help:"print build and source version information"`
	Daemon             bool   `arg:"--daemon" help:"use a running greppled for local architecture or focused graph commands (fallback to direct)"`

	Search       *searchcommand.Args         `arg:"subcommand:search" help:"search local or explicitly selected remote code"`
	Write        *writecommand.Args          `arg:"subcommand:write" help:"apply local transactional anchored writes"`
	Grit         *gritcommand.Args           `arg:"subcommand:grit" help:"run native structural queries"`
	Hook         *hookcommand.Args           `arg:"subcommand:hook" help:"run repository-owned local GritQL hooks"`
	Graph        *graphcommand.Args          `arg:"subcommand:graph" help:"query navigation graphs"`
	Anchors      *anchorscommand.Args        `arg:"subcommand:anchors" help:"diagnose edit-anchor providers"`
	Setup        *setupcommand.Args          `arg:"subcommand:setup" help:"install version-matched skills for grip, pi, claude, opencode, or codex"`
	Examples     *examplescommand.Args       `arg:"subcommand:examples" help:"print task-oriented CLI workflows"`
	Artifacts    *artifactscommand.Args      `arg:"subcommand:artifacts" help:"manage spilled output artifacts"`
	Architecture *architecturecommand.Args   `arg:"subcommand:architecture" help:"inspect directory architecture"`
	Sources      *sourcescommand.Args        `arg:"subcommand:sources" help:"explain source selection"`
	Init         *initcommand.Args           `arg:"subcommand:init" help:"generate directory metadata"`
	Verify       *verifycommand.Args         `arg:"subcommand:verify" help:"verify directory metadata"`
	Overview     *overviewcommand.Args       `arg:"subcommand:overview" help:"summarize current local metadata vocabulary and coverage"`
	Languages    *languagescommand.Args      `arg:"subcommand:languages" help:"show language capabilities"`
	Memory       *memorycommand.Args         `arg:"subcommand:memory" help:"manage repository-local memories"`
	Metrics      *metricscommand.Args        `arg:"subcommand:metrics" help:"analyze explicit agent utility journals"`
	Rules        *rulescommand.Args          `arg:"subcommand:rules" help:"manage saved remote rules"`
	Repos        *reposcommand.Args          `arg:"subcommand:repos" help:"list indexed repositories"`
	Get          *getcommand.Args            `arg:"subcommand:get" help:"read one indexed repository file"`
	Tree         *treecommand.Request        `arg:"subcommand:tree" help:"show a local or indexed repository tree"`
	Refs         *refscommand.Args           `arg:"subcommand:refs" help:"list indexed repository refs"`
	AIProvider   *authcommand.AIProviderArgs `arg:"subcommand:ai-provider" help:"authenticate AI model providers"`
	Login        *authcommand.LoginArgs      `arg:"subcommand:login" help:"authenticate with the remote service"`
	Logout       *authcommand.LogoutArgs     `arg:"subcommand:logout" help:"remove remote authentication"`
	Version      *versioncommand.Args        `arg:"subcommand:version" help:"print version information"`
	Update       *updatecommand.Args         `arg:"subcommand:update" help:"install a newer stable GitHub release (Linux/macOS)"`
}

func (values *Arguments) repositoryOptions() cliruntime.RepositoryInvocationOptions {
	return cliruntime.RepositoryInvocationOptions{NoRepositoryConfig: values.NoRepositoryConfig, NoConfigIgnore: values.NoConfigIgnore, ProductionOnly: values.ProductionOnly}
}

func (values *Arguments) spillOptions() outputspill.Options {
	return outputspill.Options{Disabled: values.NoSpill, Threshold: values.SpillThreshold, Directory: values.ArtifactDirectory}
}

// traceCommandName derives a fixed category from the parsed dispatch tree.
// Version wins over any other pointer, exactly as executeArguments does.
func (values *Arguments) traceCommandName() string {
	switch {
	case values.VersionFlag || values.Version != nil:
		return "version"
	case values.Search != nil:
		return "search"
	case values.Write != nil:
		return "write"
	case values.Grit != nil:
		return "grit"
	case values.Hook != nil:
		return "hook"
	case values.Graph != nil:
		switch {
		case values.Graph.Resolve != nil:
			return "graph.resolve"
		case values.Graph.Callers != nil:
			return "graph.callers"
		case values.Graph.Callees != nil:
			return "graph.callees"
		default:
			return "graph"
		}
	case values.Anchors != nil:
		return "anchors"
	case values.Examples != nil:
		return "examples"
	case values.Artifacts != nil:
		return "artifacts"
	case values.Architecture != nil:
		return "architecture"
	case values.Sources != nil:
		return "sources"
	case values.Init != nil:
		return "init"
	case values.Verify != nil:
		return "verify"
	case values.Overview != nil:
		return "overview"
	case values.Languages != nil:
		return "languages"
	case values.Memory != nil:
		switch {
		case values.Memory.Store != nil:
			return "memory.store"
		case values.Memory.Recall != nil:
			return "memory.recall"
		case values.Memory.Update != nil:
			return "memory.update"
		case values.Memory.Delete != nil:
			return "memory.delete"
		default:
			return "memory"
		}
	case values.Metrics != nil:
		return "metrics"
	case values.Rules != nil:
		return "rules"
	case values.Repos != nil:
		return "repos"
	case values.Get != nil:
		return "get"
	case values.Tree != nil:
		return "tree"
	case values.Refs != nil:
		return "refs"
	case values.AIProvider != nil:
		return "ai-provider"
	case values.Login != nil:
		return "login"
	case values.Logout != nil:
		return "logout"
	default:
		return "search"
	}
}

func executeArguments(context cliruntime.Context, values *Arguments) error {
	if values.Daemon && values.Architecture == nil && values.Graph == nil {
		return fmt.Errorf("--daemon supports only architecture and focused graph commands")
	}
	switch {
	case values.VersionFlag || values.Version != nil:
		return versioncommand.Execute(context, &versioncommand.Args{})
	case values.Setup != nil:
		return setupcommand.Execute(context, values.Setup, versioncommand.BuildVersion())
	case values.Update != nil:
		return updatecommand.Execute(context, values.Update, versioncommand.BuildVersion())
	case values.Search != nil:
		return searchcommand.Execute(context, values.Search)
	case values.Write != nil:
		return writecommand.Execute(context, values.Write)
	case values.Grit != nil:
		return gritcommand.Execute(context, values.Grit)
	case values.Hook != nil:
		return hookcommand.Execute(context, values.Hook)
	case values.Graph != nil:
		return graphcommand.ExecuteWithDaemon(context, values.Graph, values.Daemon)
	case values.Anchors != nil:
		return anchorscommand.Execute(context, values.Anchors)
	case values.Examples != nil:
		return examplescommand.Execute(context, values.Examples)
	case values.Artifacts != nil:
		return artifactscommand.Execute(context, values.Artifacts)
	case values.Architecture != nil:
		return architecturecommand.ExecuteWithDaemon(context, values.Architecture, values.Daemon)
	case values.Sources != nil:
		return sourcescommand.Execute(context, values.Sources)
	case values.Init != nil:
		return initcommand.Execute(context, values.Init)
	case values.Verify != nil:
		return verifycommand.Execute(context, values.Verify)
	case values.Overview != nil:
		return overviewcommand.Execute(context, values.Overview)
	case values.Languages != nil:
		return languagescommand.Execute(context, values.Languages)
	case values.Metrics != nil:
		return metricscommand.Execute(context, values.Metrics)
	case values.Memory != nil:
		return memorycommand.Execute(context, values.Memory)
	case values.Rules != nil:
		return rulescommand.Execute(context, values.Rules)
	case values.Repos != nil:
		return reposcommand.Execute(context, values.Repos)
	case values.Get != nil:
		return getcommand.Execute(context, values.Get)
	case values.Tree != nil:
		return treecommand.Execute(context, values.Tree)
	case values.Refs != nil:
		return refscommand.Execute(context, values.Refs)
	case values.AIProvider != nil:
		return authcommand.ExecuteAIProvider(context, values.AIProvider)
	case values.Login != nil:
		return authcommand.ExecuteLogin(context, values.Login)
	case values.Logout != nil:
		return authcommand.ExecuteLogout(context, values.Logout)
	default:
		return searchcommand.Execute(context, &searchcommand.Args{})
	}
}

func newCommandContextWith(repository cliruntime.RepositoryInvocationOptions, exit func(int)) cliruntime.Context {
	return newCommandContextWithConfig(repository, exit, nil)
}

func newCommandContextWithConfig(repository cliruntime.RepositoryInvocationOptions, exit func(int), settings *config.Config) cliruntime.Context {
	return newCommandContextWithInvocation(repository, exit, settings, nil)
}

func newCommandContextWithInvocation(repository cliruntime.RepositoryInvocationOptions, exit func(int), settings *config.Config, invocation context.Context) cliruntime.Context {
	return cliruntime.NewContext(cliruntime.ContextOptions{Repository: repository, Config: settings, Exit: exit, Invocation: invocation})
}
