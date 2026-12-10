// Package buildinfo reports what this binary was built from, for the
// colophon page: the site shows the commit it is running.
package buildinfo

import (
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
)

// Set at link time, e.g. -ldflags "-X .../buildinfo.Version=v1.2.3". Commit
// is for builds without a .git directory (Docker); otherwise Go's own VCS
// stamping is used.
var (
	Version = "dev"
	Commit  = ""

	// Set only by the release workflow (.github/workflows/release.yml), which
	// also publishes a signed build provenance attestation for the image.
	Repository = "" // owner/name on GitHub
	Image      = "" // registry reference without tag, e.g. ghcr.io/owner/name
	RunID      = "" // GitHub Actions run that built this binary
)

// Provenance says where a release build came from. It is a claim, not a
// proof: the proof is the attestation, which anyone can check with the
// command in VerifyCommand.
type Provenance struct {
	Repository    string `json:"repository" doc:"GitHub repository, owner/name"`
	CommitURL     string `json:"commitUrl"`
	RunURL        string `json:"runUrl" doc:"The GitHub Actions run that built this binary"`
	VerifyCommand string `json:"verifyCommand" doc:"Checks the image's signed build provenance"`
}

type BuildInfo struct {
	Version   string            `json:"version"`
	Commit    string            `json:"commit"`
	BuiltAt   string            `json:"builtAt"`
	Modified  bool              `json:"modified"`
	GoVersion string            `json:"goVersion"`
	Modules   map[string]string `json:"modules" doc:"Versions of the notable Go dependencies"`
	// Present only on release builds made by CI from a clean checkout.
	Provenance *Provenance `json:"provenance,omitempty"`
}

var notable = []string{
	"github.com/danielgtaylor/huma/v2",
	"github.com/go-chi/chi/v5",
	"modernc.org/sqlite",
	"github.com/go-webauthn/webauthn",
	"github.com/yuin/goldmark",
}

func Get() BuildInfo {
	info := BuildInfo{Version: Version, GoVersion: runtime.Version(), Modules: map[string]string{}}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		info.Commit = Commit
		return info
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			info.Commit = s.Value
		case "vcs.time":
			info.BuiltAt = s.Value
		case "vcs.modified":
			info.Modified = s.Value == "true"
		}
	}
	for _, d := range bi.Deps {
		for _, n := range notable {
			if d.Path == n {
				info.Modules[strings.TrimPrefix(n, "github.com/")] = d.Version
			}
		}
	}
	if Commit != "" {
		info.Commit = Commit
	}
	info.Provenance = provenance(info)
	return info
}

var (
	repoRe   = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	commitRe = regexp.MustCompile(`^[0-9a-f]{40}$`)
	imageRe  = regexp.MustCompile(`^ghcr\.io/[a-z0-9_.-]+/[a-z0-9_.-]+$`)
	runRe    = regexp.MustCompile(`^[0-9]+$`)
	tagRe    = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
)

// provenance is reported only when every piece is present and well formed,
// so a local or hand-rolled build never shows the seal by accident.
func provenance(info BuildInfo) *Provenance {
	if info.Modified || !repoRe.MatchString(Repository) || !commitRe.MatchString(info.Commit) ||
		!imageRe.MatchString(Image) || !runRe.MatchString(RunID) || !tagRe.MatchString(info.Version) {
		return nil
	}
	gh := "https://github.com/" + Repository
	return &Provenance{
		Repository:    Repository,
		CommitURL:     gh + "/commit/" + info.Commit,
		RunURL:        gh + "/actions/runs/" + RunID,
		VerifyCommand: "gh attestation verify oci://" + Image + ":" + info.Version + " --repo " + Repository,
	}
}
