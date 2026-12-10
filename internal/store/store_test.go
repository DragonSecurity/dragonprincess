package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/DragonSecurity/dragonprincess/internal/content"
)

func open(t *testing.T) *Store {
	t.Helper()
	st, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestDraftsAndScheduledPostsStayPrivate(t *testing.T) {
	ctx, st := context.Background(), open(t)
	future := time.Now().Add(48 * time.Hour)
	for _, in := range []content.PostInput{
		{Slug: "live", Title: "Live", Status: content.StatusPublished},
		{Slug: "draft", Title: "Draft", Status: content.StatusDraft},
		{Slug: "scheduled", Title: "Later", Status: content.StatusPublished, PublishedAt: &future},
	} {
		if _, err := st.CreatePost(ctx, in); err != nil {
			t.Fatal(err)
		}
	}

	public, err := st.ListPosts(ctx, Public, PostFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(public) != 1 || public[0].Slug != "live" {
		t.Fatalf("public list = %+v, want only 'live'", public)
	}
	for _, slug := range []string{"draft", "scheduled"} {
		if _, err := st.GetPostBySlug(ctx, Public, slug); !errors.Is(err, ErrNotFound) {
			t.Errorf("public get %q: err = %v, want ErrNotFound", slug, err)
		}
	}
	all, _ := st.ListPosts(ctx, Admin, PostFilter{})
	if len(all) != 3 {
		t.Fatalf("admin sees %d posts, want 3", len(all))
	}
}

func TestPublishStampsTimeOnceAndKeepsIt(t *testing.T) {
	ctx, st := context.Background(), open(t)
	p, err := st.CreateProject(ctx, content.ProjectInput{Slug: "x", Title: "X", Status: content.StatusDraft})
	if err != nil {
		t.Fatal(err)
	}
	if p.PublishedAt != nil {
		t.Fatal("draft has a publish time")
	}
	in := content.ProjectInput{Slug: "x", Title: "X", Status: content.StatusPublished}
	p, _ = st.UpdateProject(ctx, p.ID, in)
	if p.PublishedAt == nil {
		t.Fatal("publishing did not stamp publishedAt")
	}
	first := *p.PublishedAt
	in.Title = "X2"
	p, _ = st.UpdateProject(ctx, p.ID, in)
	if !p.PublishedAt.Equal(first) {
		t.Fatalf("re-saving moved publishedAt from %v to %v", first, p.PublishedAt)
	}
}

func TestSlugConflictAndBadMediaReference(t *testing.T) {
	ctx, st := context.Background(), open(t)
	in := content.ProjectInput{Slug: "dup", Title: "A", Status: content.StatusDraft}
	if _, err := st.CreateProject(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateProject(ctx, in); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate slug err = %v, want ErrConflict", err)
	}
	missing := "0000000000000000000000000000000000000000000000000000000000000000"
	in.Slug, in.CoverMediaID = "other", &missing
	if _, err := st.CreateProject(ctx, in); !errors.Is(err, ErrBadReference) {
		t.Fatalf("dangling cover err = %v, want ErrBadReference", err)
	}
}

func TestMediaDeleteClearsReferences(t *testing.T) {
	ctx, st := context.Background(), open(t)
	m, err := st.PutMedia(ctx, "image/png", "alt", "", []byte("png-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := st.CreateProject(ctx, content.ProjectInput{Slug: "c", Title: "C", Status: content.StatusDraft, CoverMediaID: &m.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteMedia(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	p, _ = st.GetProject(ctx, p.ID)
	if p.CoverMediaID != nil {
		t.Fatal("cover still points at deleted media")
	}
}

func TestCeremonyIsSingleUse(t *testing.T) {
	ctx, st := context.Background(), open(t)
	if err := st.SaveCeremony(ctx, "c1", "login", "{}", nil, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.TakeCeremony(ctx, "c1", "register"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong kind err = %v", err)
	}
	if _, _, err := st.TakeCeremony(ctx, "c1", "login"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.TakeCeremony(ctx, "c1", "login"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replayed ceremony err = %v, want ErrNotFound", err)
	}
}

func TestEnrollTokenProducesOnePasskey(t *testing.T) {
	ctx, st := context.Background(), open(t)
	if err := st.CreateEnrollToken(ctx, "h", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishEnrollment(ctx, "h", "cred-1", "k", "{}"); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishEnrollment(ctx, "h", "cred-2", "k", "{}"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reused token err = %v, want ErrNotFound", err)
	}
	if ok, _ := st.EnrollTokenUsable(ctx, "h"); ok {
		t.Fatal("burned token still usable")
	}
}

func TestCannotDeleteLastPasskeyButResetCan(t *testing.T) {
	ctx, st := context.Background(), open(t)
	_ = st.AddCredential(ctx, "a", "a", "{}")
	_ = st.AddCredential(ctx, "b", "b", "{}")
	if err := st.DeleteCredential(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteCredential(ctx, "b"); !errors.Is(err, ErrLastCredential) {
		t.Fatalf("err = %v, want ErrLastCredential", err)
	}
	_ = st.CreateSession(ctx, "s", "", time.Hour)
	if err := st.ResetAuth(ctx); err != nil {
		t.Fatal(err)
	}
	creds, _ := st.ListCredentials(ctx)
	ok, _ := st.SessionValid(ctx, "s")
	if len(creds) != 0 || ok {
		t.Fatalf("reset left %d passkeys, session valid=%v", len(creds), ok)
	}
}

func TestBackup(t *testing.T) {
	ctx, st := context.Background(), open(t)
	_, _ = st.PutProfile(ctx, content.ProfileInput{Name: "Dragon"})
	dest := filepath.Join(t.TempDir(), "backup.db")
	if err := st.Backup(ctx, dest); err != nil {
		t.Fatal(err)
	}
	cp, err := Open(ctx, dest)
	if err != nil {
		t.Fatal(err)
	}
	defer cp.Close()
	p, _ := cp.GetProfile(ctx)
	if p.Name != "Dragon" {
		t.Fatalf("backup profile name = %q", p.Name)
	}
}

func TestCornerstoneAndPinnedPosts(t *testing.T) {
	ctx, st := context.Background(), open(t)
	pub := content.StatusPublished
	future := time.Now().Add(48 * time.Hour)
	for _, in := range []content.PostInput{
		{Slug: "plain", Title: "Plain", Status: pub},
		{Slug: "corner", Title: "Corner", Status: pub, Cornerstone: true},
		{Slug: "pinned", Title: "Pinned", Status: pub, Cornerstone: true, Pinned: true},
		{Slug: "pinned-draft", Title: "Draft", Status: content.StatusDraft, Cornerstone: true, Pinned: true},
		{Slug: "pinned-later", Title: "Later", Status: pub, PublishedAt: &future, Cornerstone: true, Pinned: true},
	} {
		if _, err := st.CreatePost(ctx, in); err != nil {
			t.Fatal(err)
		}
	}

	slugs := func(f PostFilter) []string {
		t.Helper()
		ps, err := st.ListPosts(ctx, Public, f)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.Slug
		}
		return out
	}
	// A pin never bypasses the public filter: drafts and scheduled posts stay hidden.
	if got := slugs(PostFilter{Pinned: true}); len(got) != 1 || got[0] != "pinned" {
		t.Errorf("pinned = %v, want [pinned]", got)
	}
	if got := slugs(PostFilter{Cornerstone: true}); len(got) != 2 {
		t.Errorf("cornerstone = %v, want corner and pinned", got)
	}

	// Pinning needs the cornerstone flag, on create and on update.
	bad := content.PostInput{Slug: "bad", Title: "Bad", Status: pub, Pinned: true}
	if _, err := st.CreatePost(ctx, bad); !errors.Is(err, ErrPinNeedsCornerstone) {
		t.Errorf("create pinned without cornerstone: err = %v", err)
	}
	p, _ := st.GetPostBySlug(ctx, Admin, "pinned")
	if _, err := st.UpdatePost(ctx, p.ID, content.PostInput{
		Slug: p.Slug, Title: p.Title, Status: pub, Pinned: true,
	}); !errors.Is(err, ErrPinNeedsCornerstone) {
		t.Errorf("update dropping cornerstone but keeping pin: err = %v", err)
	}

	// The schema enforces it too, for any write that skips the store.
	if _, err := st.db.ExecContext(ctx, `UPDATE posts SET cornerstone = 0 WHERE slug = 'pinned'`); err == nil {
		t.Error("schema allowed a pinned post without cornerstone")
	}
}
