package work

import (
	"context"
	"fmt"
	"strings"

	"github.com/consoleillusion/maid/internal/design"
	"github.com/consoleillusion/maid/internal/gitx"
	"github.com/consoleillusion/maid/internal/state"
)

// DesignOp runs one change to design/ under the design lock, then commits
// the changed file so the change is recorded and visible to new worktrees.
func (s *Service) DesignOp(ctx context.Context, agent, action, reason string, op func(*design.Store) (design.WriteResult, error)) (design.WriteResult, error) {
	// Purpose: serialise design writes across processes and commit each one.
	lock, err := s.State.Lock("design")
	if err != nil {
		return design.WriteResult{}, err
	}
	defer lock.Unlock()
	if err := s.OnMaidBranch(ctx); err != nil {
		return design.WriteResult{}, err
	}
	ds, err := s.Design()
	if err != nil {
		return design.WriteResult{}, err
	}
	res, err := op(ds)
	if err != nil {
		return res, err
	}
	if strings.TrimSpace(reason) == "" {
		reason = action + " " + res.Ref
	}
	msg := fmt.Sprintf("design(%s): %s\n\n%s by %s through maid.", res.Ref, firstLine(reason), action, agent)
	paths := append([]string{res.Path}, res.Also...) // the chapter and the index files
	if changed, _ := gitx.Run(ctx, s.Root, append([]string{"status", "--porcelain", "--"}, paths...)...); changed == "" {
		return res, nil // nothing changed
	}
	if _, err := gitx.Run(ctx, s.Root, append([]string{"add", "--"}, paths...)...); err == nil {
		if _, err := gitx.Run(ctx, s.Root, append([]string{"commit", "-q", "-m", msg, "--"}, paths...)...); err != nil {
			res.Findings = append(res.Findings, design.Finding{Path: res.Path, Rule: "git", Severity: "advice",
				Message: "the change is saved but not committed: " + err.Error()})
		}
	}
	_ = s.State.Log(state.Event{Agent: agent, Action: action, Detail: res.Ref + ": " + firstLine(reason)})
	return res, nil
}

// OnMaidBranch switches a clean checkout to the maid branch, so design
// commits land there.
func (s *Service) OnMaidBranch(ctx context.Context) error {
	// Purpose: keep every maid commit on one branch.
	if err := s.Git.EnsureBranch(ctx, s.Cfg.Branch); err != nil {
		return err
	}
	cur, _ := gitx.Run(ctx, s.Root, "symbolic-ref", "--short", "-q", "HEAD")
	if cur == s.Cfg.Branch {
		return nil
	}
	if dirty, _ := gitx.Run(ctx, s.Root, "status", "--porcelain", "--untracked-files=no"); dirty != "" {
		return fmt.Errorf("maid commits design changes to %s, but the checkout is on %q and has uncommitted changes; commit or stash them, then run: git switch %s",
			s.Cfg.Branch, cur, s.Cfg.Branch)
	}
	_, err := gitx.Run(ctx, s.Root, "switch", "-q", s.Cfg.Branch)
	return err
}

func firstLine(s string) string {
	// Purpose: keep a commit subject to one line.
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 72 {
		s = s[:69] + "..."
	}
	return s
}
