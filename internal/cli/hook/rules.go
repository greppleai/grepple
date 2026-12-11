package hook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/greppleai/grepple/internal/cliruntime"
	"github.com/greppleai/grepple/internal/config"
)

func ruleSources(start string) (string, []string, error) {
	shared, err := config.UserRulesDirectory()
	if err != nil {
		return "", nil, err
	}
	return ruleSourcesFrom(shared, start)
}

func ruleSourcesFrom(shared, start string) (string, []string, error) {
	if err := validateRulesDirectory(shared); err != nil {
		return "", nil, err
	}
	root, rootErr := hookRoot(start)
	if rootErr != nil && !errors.Is(rootErr, errNoHookDirectory) {
		return "", nil, rootErr
	}
	if rootErr == nil {
		repository := filepath.Join(root, ".grepple", "hooks")
		sharedIsRepository := shared != "" && sameDirectory(shared, repository)
		if !sharedIsRepository || insideCheckout(start, root) {
			directories := []string{repository}
			if shared != "" && !sharedIsRepository {
				directories = append(directories, shared)
			}
			return root, directories, nil
		}
	}
	if shared == "" {
		return "", nil, rootErr
	}
	scanned, err := scanRoot(start)
	if err != nil {
		return "", nil, err
	}
	return scanned, []string{shared}, nil
}

func hookRuleSources(application cliruntime.Context) (string, []string, error) {
	shared, err := sharedRulesSetting(application)
	if err != nil {
		return "", nil, err
	}
	return ruleSourcesFrom(shared, application.Repository().WorkingDirectory())
}

func sharedRulesSetting(application cliruntime.Context) (string, error) {
	settings, err := application.Configuration().UserSettings()
	if err != nil {
		return "", err
	}
	if directory := settings.RulesDirectory(); directory != "" {
		return directory, nil
	}
	return config.UserRulesDirectory()
}

func validateRulesDirectory(directory string) error {
	if directory == "" {
		return nil
	}
	if !filepath.IsAbs(directory) {
		return fmt.Errorf("hooks.rules_dir must be an absolute path")
	}
	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("hooks.rules_dir: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("hooks.rules_dir %s is not a directory", directory)
	}
	return nil
}

func insideCheckout(start, root string) bool {
	toplevel, err := gitToplevel(start)
	if err != nil {
		return true
	}
	relative, err := filepath.Rel(toplevel, root)
	if err != nil {
		return true
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func scanRoot(start string) (string, error) {
	absolute, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", start)
	}
	toplevel, err := gitToplevel(absolute)
	if err == nil {
		return toplevel, nil
	}
	if !outsideGitRepository(err) {
		return "", fmt.Errorf("resolve Git root of %s: %w", absolute, err)
	}
	return absolute, nil
}

func gitToplevel(directory string) (string, error) {
	output, err := gitOutput(context.Background(), directory, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root := filepath.Clean(strings.TrimSpace(string(output)))
	if root == "" || root == "." {
		return "", fmt.Errorf("git reported no root for %s", directory)
	}
	return root, nil
}

func outsideGitRepository(err error) bool {
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		return false
	}
	return bytes.Contains(exitError.Stderr, []byte("not a git repository"))
}

func sameDirectory(left, right string) bool {
	leftInfo, leftErr := os.Stat(left)
	rightInfo, rightErr := os.Stat(right)
	if leftErr != nil || rightErr != nil {
		return filepath.Clean(left) == filepath.Clean(right)
	}
	return os.SameFile(leftInfo, rightInfo)
}
