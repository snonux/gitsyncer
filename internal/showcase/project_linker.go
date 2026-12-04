package showcase

import (
	"fmt"
	"strings"

	"git.buetow.org/gitsyncer/internal/config"
)

// ProjectLinker builds the project links shown alongside each project in the
// showcase. It owns URL construction so Generator does not need to know about
// the organization configuration format.
type ProjectLinker struct {
	config *config.Config
}

// NewProjectLinker creates a ProjectLinker for the given config. A nil
// config is replaced with a zero-value one so callers and tests can construct
// a linker without a fully populated configuration.
func NewProjectLinker(cfg *config.Config) *ProjectLinker {
	if cfg == nil {
		cfg = &config.Config{}
	}
	return &ProjectLinker{config: cfg}
}

// BuildLink returns the link for repoName. A configured showcase_link_base
// wins (<base>/<repoName>): it lets the showcase point at a forge-neutral
// redirector such as https://git.buetow.org, so the generated page does not
// name the forge and survives a move. Otherwise it is the GitHub URL when a
// GitHub organization is configured, else "".
func (l *ProjectLinker) BuildLink(repoName string) string {
	if base := strings.TrimRight(strings.TrimSpace(l.config.ShowcaseLinkBase), "/"); base != "" {
		return base + "/" + repoName
	}
	githubOrg := l.config.FindGitHubOrg()
	if githubOrg == nil {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s/%s", githubOrg.Name, repoName)
}
