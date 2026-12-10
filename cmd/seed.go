package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

func init() {
	root.AddCommand(&cobra.Command{
		Use:   "seed",
		Short: "Fill an empty local database with placeholder content for development",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			_, st, err := openStore(ctx)
			if err != nil {
				return err
			}
			defer st.Close()
			if ps, _ := st.ListProjects(ctx, store.Admin, store.ProjectFilter{}); len(ps) > 0 {
				return errors.New("database already has content; seed only runs on an empty one")
			}

			if _, err := st.PutProfile(ctx, content.ProfileInput{
				Name:         "Dragon Princess",
				Headline:     "Security and platform engineer who builds the boring, load-bearing parts.",
				Location:     "Placeholder City",
				Availability: "Placeholder: open to interesting problems",
				BioMD: "This is **placeholder** profile text from `dragonprincess seed`. Replace it " +
					"in the admin under Profile.\n\nI design systems that are secure by construction: " +
					"generated contracts, small trusted cores, and tests that pin down the promises.",
				Links: []content.Link{
					{Label: "GitHub", URL: "https://github.com/"},
					{Label: "Email", URL: "mailto:hello@example.com"},
				},
				Skills: []content.SkillGroup{
					{Name: "Languages", Items: []string{"Go", "TypeScript", "SQL", "Bash"}},
					{Name: "Platform", Items: []string{"Kubernetes", "Terraform", "Linux", "Networking"}},
					{Name: "Security", Items: []string{"Threat modelling", "Code review", "WebAuthn"}},
				},
			}); err != nil {
				return err
			}

			projects := []content.ProjectInput{
				{Slug: "dragonprincess-info", Title: "dragonprincess.info", Featured: true,
					Summary: "This site: a Huma headless CMS, SQLite and an embedded React UI in one Go binary.",
					Stack:   []string{"Go", "Huma", "SQLite", "React", "TypeScript", "WebAuthn"},
					BodyMD:  "Placeholder write-up. See the [colophon](/colophon) for the real story.",
					BuildMD: "1. Model content as Go structs\n2. Expose it with Huma\n3. Generate the SDK\n\n" +
						"```go\nhuma.Register(api, op, handler)\n```"},
				{Slug: "example-platform", Title: "Example platform project", Featured: true,
					Summary: "Placeholder: a multi-tenant control plane with per-tenant databases.",
					Stack:   []string{"Go", "PostgreSQL", "River"}, BodyMD: "Placeholder."},
				{Slug: "example-tool", Title: "Example security tool",
					Summary: "Placeholder: a scanner that only reports what is actually reachable.",
					Stack:   []string{"Go", "OpenAPI"}, BodyMD: "Placeholder."},
			}
			for i, p := range projects {
				p.Status, p.SortOrder = content.StatusPublished, i
				if _, err := st.CreateProject(ctx, p); err != nil {
					return err
				}
			}

			for _, p := range []content.PostInput{
				{Slug: "generated-contracts", Title: "Let the compiler hold the contract",
					Summary: "Placeholder post about generating SDKs from the server's own types.",
					Tags:    []string{"api", "go"}, BodyMD: "Placeholder body.\n\n## A heading\n\nMore text."},
				{Slug: "passkeys-only", Title: "An admin with no password to steal",
					Summary: "Placeholder post on single-owner passkey auth.", Tags: []string{"security"},
					BodyMD: "Placeholder body."},
			} {
				p.Status = content.StatusPublished
				if _, err := st.CreatePost(ctx, p); err != nil {
					return err
				}
			}

			end := "2024-02"
			for _, e := range []content.ExperienceInput{
				{Organization: "Example Co", Role: "Principal Engineer (placeholder)", StartDate: "2024-03",
					Highlights: []string{"Placeholder highlight one", "Placeholder highlight two"},
					Stack:      []string{"Go", "Kubernetes"}},
				{Organization: "Earlier Co", Role: "Senior Engineer (placeholder)", StartDate: "2020-06",
					EndDate: &end, SummaryMD: "Placeholder summary.", Stack: []string{"Go", "Terraform"}},
			} {
				if _, err := st.CreateExperience(ctx, e); err != nil {
					return err
				}
			}
			fmt.Println("seeded placeholder content")
			return nil
		},
	})
}
