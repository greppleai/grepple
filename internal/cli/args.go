package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/alexflint/go-arg"
	searchcommand "github.com/greppleai/grepple/internal/cli/search"
	cliruntime "github.com/greppleai/grepple/internal/cliruntime"
	"github.com/greppleai/grepple/internal/clitelemetry"
	"github.com/greppleai/grepple/internal/config"
	"github.com/greppleai/grepple/internal/outputspill"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const DefaultResultLimit = searchcommand.DefaultResultLimit
const DefaultTextOutputBytes = searchcommand.DefaultTextOutputBytes

// Run parses one complete application argument tree, then executes the selected command.
func Run(args []string) error {
	configureProcessDefaults()
	if len(args) > 2 && args[0] == "help" && args[1] == "graph" {
		if err := validateCommandAvailability("graph", args[2:]); err != nil {
			return err
		}
	}
	if command, commandArgs := explicitApplicationCommand(args); command != "" {
		if err := validateCommandAvailability(command, commandArgs); err != nil {
			return err
		}
	}
	values, help, err := parseApplicationArgs(args)
	if err != nil || help {
		return err
	}
	if values.Setup != nil || values.Update != nil {
		return executeArguments(cliruntime.Environment{}, values)
	}
	repositoryOptions := values.repositoryOptions()
	spill := values.spillOptions()
	if values.Artifacts != nil && values.Artifacts.Clean != nil {
		spill.Disabled = true
	}
	exitState := &cliruntime.ExitState{}
	settings, err := config.LoadConfig(cliruntime.WorkingDirectory(), repositoryOptions.NoRepositoryConfig)
	if err != nil {
		return err
	}
	tracing, err := clitelemetry.New(settings.User.Telemetry)
	if err != nil {
		return err
	}
	invocation, root := tracing.Start(context.Background(), "cli.invocation")
	defer func() { root.End(); tracing.Close() }()
	descriptorArgs := normalizedApplicationArgs(args)
	var finalizeSpan trace.Span
	var observeOutput func(outputspill.OutputReport)
	if root.IsRecording() {
		observeOutput = func(report outputspill.OutputReport) {
			// The finalizer can return a command error. Export only measured bytes.
			finalizeSpan.SetAttributes(attribute.Int64("cli.output.stdout_bytes", report.StdoutBytes))
			if report.LogicalObserved {
				finalizeSpan.SetAttributes(attribute.Int64("cli.output.logical_bytes", report.LogicalBytes))
			}
			if report.Mode == outputspill.ModeInline || report.Mode == outputspill.ModeSpilled {
				finalizeSpan.SetAttributes(attribute.String("cli.output.mode", string(report.Mode)))
			}
			if report.Mode == outputspill.ModeSpilled {
				finalizeSpan.SetAttributes(attribute.Int64("cli.output.artifact_bytes", report.ArtifactBytes))
			}
		}
	}
	err = outputspill.RunWithFinalizerObserved(descriptorArgs, spill, settings.Repository.Output.SpillThresholdBytes, cliruntime.WorkingDirectory(), func(_ int) error {
		commandContext, commandSpan := tracing.Start(invocation, "cli.command")
		defer commandSpan.End()
		if commandSpan.IsRecording() {
			commandSpan.SetAttributes(values.traceCommandAttributes()...)
		}
		command := newCommandContextWithInvocation(repositoryOptions, exitState.Request, settings, commandContext)
		return executeArguments(command, values)
	}, func(finish func() error) error {
		_, finalizeSpan = tracing.Start(invocation, "cli.output_spill")
		defer finalizeSpan.End()
		// The returned error can include a command error even when the output
		// copy succeeded. Do not label finalization with that ambiguous outcome.
		return finish()
	}, observeOutput)
	if err != nil {
		return err
	}
	if code := exitState.Requested(); code != 0 {
		return cliruntime.NewExitError(code)
	}
	return nil
}

func parseApplicationArgs(args []string) (*Arguments, bool, error) {
	if len(args) > 1 && args[0] == "help" {
		if command, _ := explicitApplicationCommand(args[1:]); command == "" {
			return nil, false, fmt.Errorf("unknown help topic %q", args[1])
		}
	}
	values := &Arguments{}
	parser, err := arg.NewParser(arg.Config{Program: "grepple"}, values)
	if err != nil {
		return nil, false, err
	}
	if err := parser.Parse(normalizedApplicationArgs(args)); err != nil {
		if errors.Is(err, arg.ErrHelp) {
			if values.Search != nil {
				fmt.Fprintln(os.Stdout, values.Search.Description())
			} else if values.Metrics != nil {
				fmt.Fprintln(os.Stdout, values.Metrics.Description())
			} else if values.Hook != nil {
				fmt.Fprintln(os.Stdout, values.Hook.Description())
			} else if values.Memory != nil {
				fmt.Fprintln(os.Stdout, values.Memory.Description())
			}
			parser.WriteHelp(os.Stdout)
			return values, true, nil
		}
		return nil, false, err
	}
	if values.SpillThreshold < -1 {
		return nil, false, fmt.Errorf("--spill-threshold-bytes must be non-negative")
	}
	return values, false, nil
}

func normalizedApplicationArgs(args []string) []string {
	if len(args) > 0 && args[0] == "help" {
		if len(args) == 1 {
			args = []string{"--help"}
		} else {
			args = append(append([]string(nil), args[1:]...), "--help")
		}
	}
	normalized := append([]string(nil), args...)
	if !hasExplicitApplicationCommand(normalized) {
		normalized = append([]string{"search"}, normalized...)
	}
	for index, value := range normalized {
		switch value {
		case "grit":
			next := nextApplicationCommandToken(normalized, index+1)
			if next != "run" && next != "explain" {
				normalized = insertApplicationArgument(normalized, index+1, "run")
			}
			return normalized
		}
	}
	return normalized
}
func nextApplicationCommandToken(args []string, start int) string {
	for index := start; index < len(args); index++ {
		value := args[index]
		if value == "--artifact-dir" || value == "--spill-threshold-bytes" {
			index++
			continue
		}
		if strings.HasPrefix(value, "--artifact-dir=") || strings.HasPrefix(value, "--spill-threshold-bytes=") || value == "--no-spill" || value == "--no-repo-config" || value == "--no-config-ignore" || value == "--production-only" || value == "--daemon" {
			continue
		}
		return value
	}
	return ""
}

func insertApplicationArgument(args []string, index int, value string) []string {
	args = append(args, "")
	copy(args[index+1:], args[index:])
	args[index] = value
	return args
}

func explicitApplicationCommand(args []string) (string, []string) {
	commands := map[string]bool{"update": true, "setup": true, "search": true, "write": true, "grit": true, "hook": true, "graph": true, "anchors": true, "boundaries": true, "examples": true, "artifacts": true, "context": true, "extract": true, "architecture": true, "sources": true, "area": true, "start": true, "init": true, "verify": true, "overview": true, "languages": true, "memory": true, "metrics": true, "rules": true, "repos": true, "get": true, "tree": true, "refs": true, "ai-provider": true, "login": true, "logout": true, "version": true}
	for index := 0; index < len(args); index++ {
		value := args[index]
		if value == "--artifact-dir" || value == "--spill-threshold-bytes" {
			index++
			continue
		}
		if strings.HasPrefix(value, "--artifact-dir=") || strings.HasPrefix(value, "--spill-threshold-bytes=") || value == "--no-spill" || value == "--no-repo-config" || value == "--no-config-ignore" || value == "--production-only" || value == "--daemon" {
			continue
		}
		if commands[value] {
			return value, args[index+1:]
		}
		return "", nil
	}
	return "", nil
}

func hasExplicitApplicationCommand(args []string) bool {
	commands := map[string]bool{"update": true, "setup": true, "search": true, "write": true, "grit": true, "hook": true, "graph": true, "anchors": true, "boundaries": true, "examples": true, "artifacts": true, "context": true, "extract": true, "architecture": true, "sources": true, "area": true, "start": true, "init": true, "verify": true, "overview": true, "languages": true, "memory": true, "metrics": true, "rules": true, "repos": true, "get": true, "tree": true, "refs": true, "ai-provider": true, "login": true, "logout": true, "version": true}
	for index := 0; index < len(args); index++ {
		value := args[index]
		if value == "--help" || value == "-h" || value == "--version" {
			return true
		}
		if value == "--artifact-dir" || value == "--spill-threshold-bytes" {
			index++
			continue
		}
		if strings.HasPrefix(value, "--artifact-dir=") || strings.HasPrefix(value, "--spill-threshold-bytes=") || value == "--no-spill" || value == "--no-repo-config" || value == "--no-config-ignore" || value == "--production-only" || value == "--daemon" {
			continue
		}
		return commands[value]
	}
	return false
}

func validateCommandAvailability(command string, args []string) error {
	removed := map[string]bool{"area": true, "start": true, "boundaries": true, "extract": true}
	if removed[command] {
		return fmt.Errorf("%s has been removed; use tree, search, or a focused graph query", command)
	}
	if command == "graph" || command == "architecture" {
		subcommand := nextApplicationCommandToken(args, 0)
		if (command == "graph" && (map[string]bool{"build": true, "diff": true, "impact": true, "dependencies": true, "dependents": true})[subcommand]) ||
			(command == "architecture" && (map[string]bool{"resolve": true, "why": true, "responsibilities": true, "compare": true})[subcommand]) {
			return fmt.Errorf("%s %s has been removed", command, subcommand)
		}
	}
	availability := map[string]string{
		"write": "local-only", "hook": "local-only", "anchors": "local-only", "examples": "source-independent", "artifacts": "local-only", "context": "local-only",
		"languages": "source-independent", "sources": "local-only", "init": "local-only", "verify": "local-only", "overview": "local-only", "ai-provider": "source-independent", "metrics": "local-only",
	}
	remoteOnly := map[string]bool{"get": true, "repos": true, "refs": true, "rules": true, "login": true, "logout": true}
	for _, argument := range args {
		if argument == "--" {
			break
		}
		option := argument
		if equals := strings.IndexByte(option, '='); equals >= 0 {
			option = option[:equals]
		}
		if mode, unsupported := availability[command]; unsupported && (option == "--remote" || option == "-R" || option == "--repo" || option == "--server") {
			return fmt.Errorf("%s is %s; remote selector %s is not supported", command, mode, option)
		}
		if remoteOnly[command] && option == "--local" {
			return fmt.Errorf("%s uses the remote service; --local is not supported", command)
		}
	}
	return nil
}
