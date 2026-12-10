package buildinfo

import "testing"

func TestProvenanceOnlyForCompleteReleaseBuilds(t *testing.T) {
	set := func(repo, image, run string) {
		Repository, Image, RunID = repo, image, run
	}
	t.Cleanup(func() { set("", "", "") })
	commit := "0123456789abcdef0123456789abcdef01234567"
	ok := BuildInfo{Version: "v1.2.3", Commit: commit}

	set("owner/site", "ghcr.io/owner/site", "42")
	p := provenance(ok)
	if p == nil || p.VerifyCommand != "gh attestation verify oci://ghcr.io/owner/site:v1.2.3 --repo owner/site" ||
		p.CommitURL != "https://github.com/owner/site/commit/"+commit {
		t.Fatalf("got %+v", p)
	}

	for name, info := range map[string]BuildInfo{
		"dev version":  {Version: "dev", Commit: commit},
		"short commit": {Version: "v1.2.3", Commit: "abc123"},
		"dirty tree":   {Version: "v1.2.3", Commit: commit, Modified: true},
	} {
		if provenance(info) != nil {
			t.Errorf("%s: got provenance", name)
		}
	}
	for name, vals := range map[string][3]string{
		"no repo":         {"", "ghcr.io/owner/site", "42"},
		"other registry":  {"owner/site", "evil.example/owner/site", "42"},
		"injected run id": {"owner/site", "ghcr.io/owner/site", "42/../x"},
	} {
		set(vals[0], vals[1], vals[2])
		if provenance(ok) != nil {
			t.Errorf("%s: got provenance", name)
		}
	}
}
