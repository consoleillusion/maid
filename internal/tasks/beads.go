package tasks

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/steveyegge/beads"
	"github.com/steveyegge/beads/issueops"
)

// Beads is the task port adapter for the Beads Go library.
//
// Each operation opens the embedded store and closes it again. Embedded Dolt
// holds a file lock while it is open, and maid runs as many processes as there
// are agents, so no process keeps the store open between calls.
type Beads struct {
	Dir string // project root
}

// actor is the provenance maid records for changes it makes on its own behalf.
const actor = "maid"

var prefixPart = regexp.MustCompile(`[^a-z0-9_]+`)

// Init provisions a Beads workspace in the project without writing AGENTS.md,
// git hooks or any of the files that belong to the project's own tooling.
func (b *Beads) Init(ctx context.Context) error {
	// Purpose: create .beads/ and seed the identity that bd also reads.
	dir := filepath.Join(b.Dir, ".beads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := prefixPart.ReplaceAllString(strings.ToLower(filepath.Base(b.Dir)), "_")
	name = strings.Trim(name, "_")
	if name == "" {
		name = "maid"
	} else if name[0] < 'a' || name[0] > 'z' {
		// Dolt database names must start with a letter.
		name = "maid_" + name
	}
	id, err := projectID()
	if err != nil {
		return err
	}
	meta := map[string]string{
		"database":      "dolt",
		"backend":       "dolt",
		"dolt_mode":     "embedded",
		"dolt_database": name,
		"project_id":    id,
	}
	if err := writeJSON(filepath.Join(dir, "metadata.json"), meta); err != nil {
		return err
	}
	config := "# Beads configuration for this project.\nissue-prefix: " + name + "\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(config), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(beadsGitignore), 0o644); err != nil {
		return err
	}
	store, err := b.open(ctx)
	if err != nil {
		return err
	}
	defer store.Close()
	verifier, err := store.InitVerifier()
	if err != nil {
		return err
	}
	identity, err := verifier.VerifyIdentity(ctx, issueops.VerifyIdentityRequest{})
	if err != nil {
		return err
	}
	if identity.Prefix != "" && identity.ProjectID != "" {
		return nil
	}
	bootstrapper, err := store.Bootstrapper()
	if err != nil {
		return err
	}
	_, err = bootstrapper.Bootstrap(ctx, issueops.BootstrapRequest{Prefix: name, ProjectID: id})
	return err
}

// Initialised reports whether the project has a Beads database.
func (b *Beads) Initialised() bool {
	// Purpose: check for the metadata file that makes .beads a workspace.
	st, err := os.Stat(filepath.Join(b.Dir, ".beads", "metadata.json"))
	return err == nil && !st.IsDir()
}

// Create adds a work item and returns its ID.
func (c *Beads) Create(ctx context.Context, n NewItem) (string, error) {
	// Purpose: create one issue with maid metadata and blocking dependencies.
	md, err := json.Marshal(map[string]Meta{"maid": n.Maid})
	if err != nil {
		return "", err
	}
	issue := &beads.Issue{
		Title:              n.Title,
		IssueType:          beads.TypeTask,
		AcceptanceCriteria: n.Maid.Criteria,
		Metadata:           md,
	}
	if len(n.Maid.Implements) > 0 {
		issue.SpecID = n.Maid.Implements[0]
	}
	req := issueops.CreateRequest{
		Actor:           actor,
		DefaultPriority: true,
		Issue:           issue,
	}
	for _, dep := range n.DependsOn {
		req.Dependencies = append(req.Dependencies, issueops.CreateDependency{
			TargetID: dep,
			Type:     beads.DepBlocks,
		})
	}
	store, err := c.open(ctx)
	if err != nil {
		return "", err
	}
	defer store.Close()
	life, err := store.IssueLifecycle()
	if err != nil {
		return "", err
	}
	res, err := life.Create(ctx, req)
	if err != nil {
		return "", err
	}
	return res.Issue.ID, nil
}

// Get returns one work item.
func (c *Beads) Get(ctx context.Context, id string) (WorkItem, error) {
	// Purpose: read one issue through the guarded reader.
	store, err := c.open(ctx)
	if err != nil {
		return WorkItem{}, err
	}
	defer store.Close()
	return get(ctx, store, id)
}

func get(ctx context.Context, store beads.Storage, id string) (WorkItem, error) {
	reader, err := store.IssueReader()
	if err != nil {
		return WorkItem{}, err
	}
	detail, err := reader.Get(ctx, issueops.GetRequest{ID: id})
	if errors.Is(err, beads.ErrNotFound) {
		return WorkItem{}, ErrNotFound
	}
	if err != nil {
		return WorkItem{}, err
	}
	w := item(&detail.Issue)
	for _, d := range detail.Dependencies {
		if d == nil {
			continue
		}
		if d.DependencyType == "" || d.DependencyType == beads.DepBlocks {
			w.DependsOn = append(w.DependsOn, d.ID)
		}
	}
	return w, nil
}

// List returns open work, or all work when all is set.
func (c *Beads) List(ctx context.Context, all bool) ([]WorkItem, error) {
	// Purpose: list issues through the guarded reader.
	store, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	defer store.Close()
	reader, err := store.IssueReader()
	if err != nil {
		return nil, err
	}
	page, err := reader.List(ctx, issueops.ListRequest{Limit: intPtr(0), AllFlag: all})
	if err != nil {
		return nil, err
	}
	return items(page.Items), nil
}

// Ready returns items with no open blocker.
func (c *Beads) Ready(ctx context.Context) ([]WorkItem, error) {
	// Purpose: list unblocked work through the guarded reader.
	store, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	defer store.Close()
	reader, err := store.IssueReader()
	if err != nil {
		return nil, err
	}
	page, err := reader.Ready(ctx, issueops.ReadyRequest{
		Limit: intPtr(0),
		Sort:  string(beads.SortPolicyHybrid),
	})
	if err != nil {
		return nil, err
	}
	return items(page.Items), nil
}

// Claim atomically claims an item for agent.
func (c *Beads) Claim(ctx context.Context, id, who string) (WorkItem, error) {
	// Purpose: claim with a compare-and-set and map a lost race to ErrConflict.
	store, err := c.open(ctx)
	if err != nil {
		return WorkItem{}, err
	}
	defer store.Close()
	claimer, err := store.IssueClaimer()
	if err != nil {
		return WorkItem{}, err
	}
	_, err = claimer.Claim(ctx, issueops.ClaimRequest{Actor: who, IssueID: id})
	if errors.Is(err, beads.ErrAlreadyClaimed) || errors.Is(err, beads.ErrNotClaimable) {
		return WorkItem{}, ErrConflict
	}
	if err != nil {
		return WorkItem{}, err
	}
	return get(ctx, store, id)
}

// Heartbeat renews the lease.
func (c *Beads) Heartbeat(ctx context.Context, id, who string) error {
	// Purpose: renew the claim lease as the claiming agent.
	store, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer store.Close()
	heartbeater, err := store.Heartbeater()
	if err != nil {
		return err
	}
	_, err = heartbeater.Heartbeat(ctx, issueops.HeartbeatRequest{Actor: who, IssueID: id})
	if errors.Is(err, beads.ErrAlreadyClaimed) || errors.Is(err, beads.ErrNotClaimable) {
		return ErrConflict
	}
	return err
}

// Release gives up a claim.
func (c *Beads) Release(ctx context.Context, id, who string) error {
	// Purpose: unclaim an item as the claiming agent.
	store, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer store.Close()
	releaser, err := store.Releaser()
	if err != nil {
		return err
	}
	_, err = releaser.Release(ctx, issueops.ReleaseRequest{Actor: who, IssueID: id})
	if errors.Is(err, issueops.ErrNotOwner) {
		return ErrConflict
	}
	return err
}

// Close closes an item as its current assignee, so Beads accepts the close.
func (c *Beads) Close(ctx context.Context, id, reason string) error {
	// Purpose: close an item on behalf of the agent that holds it.
	store, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer store.Close()
	it, err := get(ctx, store, id)
	if err != nil {
		return err
	}
	life, err := store.IssueLifecycle()
	if err != nil {
		return err
	}
	who := it.Assignee
	if who == "" {
		who = actor
	}
	_, err = life.Close(ctx, issueops.CloseRequest{Actor: who, IssueID: id, Reason: reason})
	return err
}

// SetMeta replaces the maid metadata of an item.
func (c *Beads) SetMeta(ctx context.Context, id string, m Meta) error {
	// Purpose: store updated maid metadata, such as attempt counts.
	md, err := json.Marshal(map[string]Meta{"maid": m})
	if err != nil {
		return err
	}
	store, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer store.Close()
	it, err := get(ctx, store, id)
	if err != nil {
		return err
	}
	life, err := store.IssueLifecycle()
	if err != nil {
		return err
	}
	who := it.Assignee
	if who == "" {
		who = actor
	}
	patch := issueops.IssuePatch{
		Metadata: issueops.MetadataPatch{
			Replace: issueops.Field[json.RawMessage]{Set: true, Value: md},
		},
	}
	_, err = life.Update(ctx, issueops.UpdateRequest{Actor: who, IssueID: id, Patch: patch})
	return err
}

func (c *Beads) open(ctx context.Context) (beads.Storage, error) {
	// Purpose: open the project's embedded Beads store for one operation.
	return beads.OpenBestAvailable(ctx, filepath.Join(c.Dir, ".beads"))
}

func item(i *beads.Issue) WorkItem {
	// Purpose: convert a Beads issue into a WorkItem.
	w := WorkItem{ID: i.ID, Title: i.Title, Status: string(i.Status), Assignee: i.Assignee}
	if i.LeaseExpiresAt != nil {
		w.LeaseExpires = *i.LeaseExpiresAt
	}
	for _, d := range i.Dependencies {
		if d == nil {
			continue
		}
		if d.Type == "" || d.Type == beads.DepBlocks {
			w.DependsOn = append(w.DependsOn, d.DependsOnID)
		}
	}
	var md struct {
		Maid Meta `json:"maid"`
	}
	if len(i.Metadata) > 0 {
		_ = json.Unmarshal(i.Metadata, &md)
	}
	w.Maid = md.Maid
	return w
}

func items(issues []*beads.IssueWithCounts) []WorkItem {
	// Purpose: convert a page of issues into work items.
	out := make([]WorkItem, 0, len(issues))
	for _, i := range issues {
		if i != nil && i.Issue != nil {
			out = append(out, item(i.Issue))
		}
	}
	return out
}

func intPtr(i int) *int { return &i }

func projectID() (string, error) {
	// Purpose: mint a v4 UUID for the Beads project identity.
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func writeJSON(path string, v any) error {
	// Purpose: write one JSON file with stable formatting.
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

const beadsGitignore = `# Dolt database and runtime files managed by Beads.
dolt/
embeddeddolt/
proxieddb/
bd.sock
bd.sock.startlock
sync-state.json
last-touched
.exclusive-lock
daemon.*
push-state.json
*.lock
*.gate.lock*
.local_version
export-state/
ephemeral.sqlite3*
dolt-server.*
# Config and metadata are tracked; the database is not.
`
