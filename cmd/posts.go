package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

func init() {
	posts := &cobra.Command{Use: "posts", Short: "Manage writing from the command line"}

	var update bool
	imp := &cobra.Command{
		Use:   "import FILE.md...",
		Short: "Import markdown files as draft posts",
		Long: `Import markdown files as draft posts. Each file starts with front matter:

  ---
  slug: omada-deployment-checklist
  title: The Omada deployment checklist
  summary: One line for listings, link previews and RSS.
  tags: omada, networking
  ---
  Body markdown...

New posts are created as drafts: review and publish them in the admin.
An existing slug is skipped unless --update is given; an update replaces the
title, summary, tags and body but keeps the post's status, publish date,
cover, and cornerstone and pin settings.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, files []string) error {
			ctx := cmd.Context()
			_, st, err := openStore(ctx)
			if err != nil {
				return err
			}
			defer st.Close()

			for _, f := range files {
				in, err := readPostFile(f)
				if err != nil {
					return fmt.Errorf("%s: %w", f, err)
				}
				existing, err := st.GetPostBySlug(ctx, store.Admin, in.Slug)
				switch {
				case errors.Is(err, store.ErrNotFound):
					in.Status = content.StatusDraft
					if _, err := st.CreatePost(ctx, in); err != nil {
						return fmt.Errorf("%s: %w", f, err)
					}
					fmt.Fprintf(cmd.OutOrStdout(), "created draft  %s\n", in.Slug)
				case err != nil:
					return err
				case !update:
					fmt.Fprintf(cmd.OutOrStdout(), "skipped (exists) %s; pass --update to replace it\n", in.Slug)
				default:
					in.Status, in.PublishedAt, in.CoverMediaID = existing.Status, existing.PublishedAt, existing.CoverMediaID
					in.Cornerstone, in.Pinned = existing.Cornerstone, existing.Pinned
					if _, err := st.UpdatePost(ctx, existing.ID, in); err != nil {
						return fmt.Errorf("%s: %w", f, err)
					}
					fmt.Fprintf(cmd.OutOrStdout(), "updated %-6s %s\n", existing.Status, in.Slug)
				}
			}
			return nil
		},
	}
	imp.Flags().BoolVar(&update, "update", false, "replace posts whose slug already exists")
	posts.AddCommand(imp)
	root.AddCommand(posts)
}

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// readPostFile parses front matter and body, and applies the same limits the
// API enforces: the store trusts its callers, so this path must check too.
func readPostFile(path string) (content.PostInput, error) {
	var in content.PostInput
	raw, err := os.ReadFile(path)
	if err != nil {
		return in, err
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return in, errors.New("missing front matter (the file must start with ---)")
	}
	front, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return in, errors.New("front matter is not closed with ---")
	}
	sc := bufio.NewScanner(strings.NewReader(front))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return in, fmt.Errorf("front matter line %q is not key: value", line)
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "slug":
			in.Slug = v
		case "title":
			in.Title = v
		case "summary":
			in.Summary = v
		case "tags":
			for _, t := range strings.Split(v, ",") {
				if t = strings.TrimSpace(t); t != "" {
					in.Tags = append(in.Tags, t)
				}
			}
		default:
			return in, fmt.Errorf("unknown front matter key %q", k)
		}
	}
	in.BodyMD = strings.TrimSpace(body) + "\n"

	switch {
	case !slugRe.MatchString(in.Slug) || len(in.Slug) > 80:
		return in, fmt.Errorf("slug %q must be lowercase words joined by hyphens, at most 80 characters", in.Slug)
	case in.Title == "" || utf8.RuneCountInString(in.Title) > 140:
		return in, errors.New("title is required and must be at most 140 characters")
	case utf8.RuneCountInString(in.Summary) > 400:
		return in, errors.New("summary must be at most 400 characters")
	case len(in.Tags) > 12:
		return in, errors.New("at most 12 tags")
	case utf8.RuneCountInString(in.BodyMD) > 200000:
		return in, errors.New("body must be at most 200000 characters")
	}
	return in, nil
}
