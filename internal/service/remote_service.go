package service

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"agentsync/internal/apperr"
	"agentsync/internal/backup"
	"agentsync/internal/config"
	"agentsync/internal/githistory"
	"agentsync/internal/gitops"
	"agentsync/internal/orchestrator"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/subscriptions"
)

const (
	subscriptionTreeMaxDepth = 6
	binarySniffBytes         = 8000
	diffModeWorking          = "working"
	diffModeIncoming         = "incoming"
	diffModeConflict         = "conflict"
	headRev                  = "HEAD"
	upstreamRev              = "@{u}"
	diffLabelRepo            = "repository"
	diffLabelThisPC          = "this_pc"
	diffLabelServer          = "server"
)

// SubscriptionInfo is a subscription plus its latest known update status.
type SubscriptionInfo struct {
	config.Subscription
	Update    *subscriptions.UpdateInfo `json:"update,omitempty"`
	RuleCount int                       `json:"ruleCount"`
	// SuggestionsPending counts suggested rules (see rules.SuggestionsFileName) not applied yet.
	SuggestionsPending int `json:"suggestionsPending"`
}

// SubscriptionUpdateResult summarizes an update: files changed in the clone and what the rules applied.
type SubscriptionUpdateResult struct {
	ChangedFiles []string             `json:"changedFiles"`
	Applied      rulesync.ApplyResult `json:"applied"`
}

func subscriptionsRoot(id string) string {
	return subscriptions.Root(id)
}

func (s *Service) hasSubscriptionLocked(id string) bool {
	return s.subscriptionIndexLocked(id) >= 0
}

func (s *Service) subscriptionIndexLocked(id string) int {
	for i := range s.cfg.Subscriptions {
		if s.cfg.Subscriptions[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Service) subscriptionRuleCountsLocked() map[string]int {
	counts := make(map[string]int)
	all, err := s.allRulesLocked()
	if err != nil {
		return counts
	}
	for _, r := range all {
		if r.Source.Origin == rules.OriginSubscription {
			counts[r.Source.Subscription]++
		}
	}
	return counts
}

// ListSubscriptions returns subscriptions with the last known update check.
func (s *Service) ListSubscriptions() ([]SubscriptionInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	counts := s.subscriptionRuleCountsLocked()
	existing, _ := s.allRulesLocked()
	result := make([]SubscriptionInfo, 0, len(s.cfg.Subscriptions))
	for _, sub := range s.cfg.Subscriptions {
		info := SubscriptionInfo{Subscription: sub, RuleCount: counts[sub.ID], SuggestionsPending: s.pendingSuggestionsLocked(sub.ID, existing)}
		if upd, ok := s.subUpdates[sub.ID]; ok {
			copied := upd
			info.Update = &copied
		}
		result = append(result, info)
	}
	return result, nil
}

// AddSubscription clones a remote repository (read-only) so its files can feed rules.
func (s *Service) AddSubscription(url, name string) (*config.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sub, err := subscriptions.Add(strings.TrimSpace(url), strings.TrimSpace(name))
	if err != nil {
		return nil, err
	}
	s.cfg.Subscriptions = append(s.cfg.Subscriptions, sub)
	if err := config.Save(s.cfg); err != nil {
		_ = subscriptions.Remove(sub.ID)
		return nil, err
	}
	s.emitRulesChangedLocked()
	return &sub, nil
}

// RemoveSubscription deletes the clone and every local rule fed by it. Files already copied stay in place.
func (s *Service) RemoveSubscription(id string) error {
	// Wait for a running fetch, which keeps files of the clone open.
	defer s.lockRepo(subscriptionsRoot(id))()
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.subscriptionIndexLocked(id)
	if idx < 0 {
		return apperr.New(apperr.SubscriptionNotFound).WithParam("subscription", id)
	}
	if err := subscriptions.EnsureCanRemove(id); err != nil {
		return err
	}

	localFile, err := rules.LoadLocalRules()
	if err != nil {
		return err
	}
	// Remove the clone before changing its rules or configuration: removal can
	// still be refused if a file changed after the initial check.
	if err := subscriptions.Remove(id); err != nil {
		return err
	}
	kept := make([]rules.Rule, 0, len(localFile.Rules))
	for _, r := range localFile.Rules {
		if r.Source.Origin == rules.OriginSubscription && r.Source.Subscription == id {
			for _, d := range r.Destinations {
				s.st.RemoveBaselines(rulesync.BaselineKey(r.ID, d.ID))
				s.st.RemoveBaselines(rulesync.ManagedKey(r.ID, d.ID))
			}
			continue
		}
		kept = append(kept, r)
	}
	localFile.Rules = kept
	if err := rules.SaveLocalRules(localFile); err != nil {
		return err
	}
	if err := s.st.Save(); err != nil {
		return err
	}

	s.cfg.Subscriptions = append(s.cfg.Subscriptions[:idx], s.cfg.Subscriptions[idx+1:]...)
	if err := config.Save(s.cfg); err != nil {
		return err
	}
	delete(s.subUpdates, id)
	s.emitRulesChangedLocked()
	return nil
}

// subscription returns a configured subscription.
func (s *Service) subscription(id string) (config.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.subscriptionIndexLocked(id)
	if idx < 0 {
		return config.Subscription{}, subscriptionNotFound(id)
	}
	return s.cfg.Subscriptions[idx], nil
}

func subscriptionNotFound(id string) error {
	return apperr.New(apperr.SubscriptionNotFound).WithParam("subscription", id)
}

// recordSubscriptionCheckLocked stores the latest update status of a subscription and its check time.
func (s *Service) recordSubscriptionCheckLocked(idx int, info subscriptions.UpdateInfo) {
	s.subUpdates[s.cfg.Subscriptions[idx].ID] = info
	s.cfg.Subscriptions[idx].LastCheckedAt = config.FormatRFC3339(time.Now())
	_ = config.Save(s.cfg)
}

// CheckSubscription fetches the remote and reports incoming changes without touching any file.
// The fetch runs without the service lock.
func (s *Service) CheckSubscription(id string) (*subscriptions.UpdateInfo, error) {
	sub, err := s.subscription(id)
	if err != nil {
		return nil, err
	}
	defer s.lockRepo(subscriptionsRoot(id))()
	offline, err := subscriptions.FetchRemote(sub)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.subscriptionIndexLocked(id)
	if idx < 0 {
		return nil, subscriptionNotFound(id)
	}
	info, err := subscriptions.Inspect(s.cfg.Subscriptions[idx], offline)
	if err != nil {
		return nil, err
	}
	s.recordSubscriptionCheckLocked(idx, info)
	return &info, nil
}

// applySubscriptionUpdateLocked advances the clone to the fetched commits and applies the
// subscription's rules (conflicts are left for the user).
func (s *Service) applySubscriptionUpdateLocked(idx int) (*SubscriptionUpdateResult, error) {
	sub := s.cfg.Subscriptions[idx]
	changed, err := subscriptions.UpdateFromFetched(sub)
	if err != nil {
		return nil, err
	}
	s.cfg.Subscriptions[idx].LastUpdatedAt = config.FormatRFC3339(time.Now())
	if err := config.Save(s.cfg); err != nil {
		return nil, err
	}
	delete(s.subUpdates, sub.ID)

	all, err := s.allRulesLocked()
	if err != nil {
		return nil, err
	}
	subRules := make([]rules.Rule, 0)
	for _, r := range all {
		if r.Source.Origin == rules.OriginSubscription && r.Source.Subscription == sub.ID {
			subRules = append(subRules, r)
		}
	}
	applied := rulesync.ApplyResult{}
	if len(subRules) > 0 {
		applied, err = s.engineLocked().Sync(subRules)
		if err != nil {
			return nil, err
		}
	}
	if changed == nil {
		changed = []string{}
	}
	return &SubscriptionUpdateResult{ChangedFiles: changed, Applied: applied}, nil
}

// UpdateSubscription downloads the latest remote content, without holding the service lock, and
// applies the subscription's rules.
func (s *Service) UpdateSubscription(id string) (*SubscriptionUpdateResult, error) {
	sub, err := s.subscription(id)
	if err != nil {
		return nil, err
	}
	defer s.lockRepo(subscriptionsRoot(id))()
	offline, err := subscriptions.FetchRemote(sub)
	if err != nil {
		return nil, err
	}
	if offline {
		return nil, apperr.New(apperr.GitNetwork)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.subscriptionIndexLocked(id)
	if idx < 0 {
		return nil, subscriptionNotFound(id)
	}
	res, err := s.applySubscriptionUpdateLocked(idx)
	if err != nil {
		return nil, err
	}
	s.emitRulesChangedLocked()
	return res, nil
}

// SetSubscriptionAutoUpdate toggles automatic update + apply during periodic checks.
func (s *Service) SetSubscriptionAutoUpdate(id string, enabled bool) (*config.Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.subscriptionIndexLocked(id)
	if idx < 0 {
		return nil, apperr.New(apperr.SubscriptionNotFound).WithParam("subscription", id)
	}
	s.cfg.Subscriptions[idx].AutoUpdate = enabled
	if err := config.Save(s.cfg); err != nil {
		return nil, err
	}
	return cloneConfig(s.cfg), nil
}

// GetSubscriptionTree lists the subscription's files/folders with detected kinds for selection.
func (s *Service) GetSubscriptionTree(id string) ([]SourceTreeEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.hasSubscriptionLocked(id) {
		return nil, apperr.New(apperr.SubscriptionNotFound).WithParam("subscription", id)
	}
	entries, err := listSourceTree(subscriptionsRoot(id), subscriptionTreeMaxDepth, s.recognizersLocked())
	if err != nil {
		return nil, err
	}
	return withoutOwnerRulesFile(entries), nil
}

// withoutOwnerRulesFile drops the repository owner's rules file and suggestions file from a subscription
// root listing: the first holds the rules of the owner's machine, the second is offered through the
// suggestions modal, and subscribers never pick either as a source.
func withoutOwnerRulesFile(entries []SourceTreeEntry) []SourceTreeEntry {
	kept := make([]SourceTreeEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Path != rules.RulesFileName && entry.Path != rules.SuggestionsFileName {
			kept = append(kept, entry)
		}
	}
	return kept
}

// GetSubscriptionIncomingDiff compares a file between the local clone and the fetched remote.
func (s *Service) GetSubscriptionIncomingDiff(id, relPath string) (*rulesync.Diff, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.hasSubscriptionLocked(id) {
		return nil, apperr.New(apperr.SubscriptionNotFound).WithParam("subscription", id)
	}
	before, after, err := subscriptions.IncomingDiff(id, relPath)
	if err != nil {
		return nil, err
	}
	root := subscriptionsRoot(id)
	name := s.cfg.Subscriptions[s.subscriptionIndexLocked(id)].Name
	left := committedSide(rulesync.RoleRepository, root, headRev, relPath, before, before != nil)
	right := committedSide(rulesync.RoleServer, root, upstreamRev, relPath, after, after != nil)
	left.Name, right.Name = name, name
	diff := buildDiff(diffLabelRepo, diffLabelServer, before, after, left, right)
	diff.Changed = incomingChangedSide(root, relPath)
	return diff, nil
}

// subscriptionFetch is the outcome of fetching one subscription clone.
type subscriptionFetch struct {
	offline bool
	err     error
}

// fetchSubscriptions fetches every subscription clone under its own lock. Periodic checks run it
// without the service lock and keep the app responsive while the network is slow.
func (s *Service) fetchSubscriptions(subs []config.Subscription) map[string]subscriptionFetch {
	fetched := make(map[string]subscriptionFetch, len(subs))
	for _, sub := range subs {
		unlock := s.lockRepo(subscriptionsRoot(sub.ID))
		offline, err := subscriptions.FetchRemote(sub)
		unlock()
		fetched[sub.ID] = subscriptionFetch{offline: offline, err: err}
	}
	return fetched
}

// checkFetchedSubscriptionsLocked runs after a periodic check fetched the clones: it records the
// status of every subscription still configured and auto-updates opted-in ones from the fetched refs.
// Subscriptions removed or added while fetching are ignored.
// Files written by those auto-updates are added to applied.
func (s *Service) checkFetchedSubscriptionsLocked(fetched map[string]subscriptionFetch, applied *autoApplied) {
	for idx := range s.cfg.Subscriptions {
		sub := s.cfg.Subscriptions[idx]
		outcome, ok := fetched[sub.ID]
		if !ok || outcome.err != nil {
			continue
		}
		info, err := subscriptions.Inspect(sub, outcome.offline)
		if err != nil {
			continue
		}
		s.recordSubscriptionCheckLocked(idx, info)
		if info.Offline || info.Behind == 0 || !sub.AutoUpdate {
			continue
		}
		result, err := s.applySubscriptionUpdateLocked(idx)
		if err == nil {
			applied.add(sub.Name, result.Applied.Written+result.Applied.Deleted)
		}
		if apperr.HasCode(err, apperr.SubscriptionDirty) && s.emitFunc != nil {
			s.emitFunc("subscription:blocked", sub.Name)
		}
	}
}

// ---- Repository remote ----

// ConnectRemote attaches the root folder to a remote repository without losing local files.
// Local differences are left uncommitted so the user can review them before syncing.
func (s *Service) ConnectRemote(url string) (*gitops.ConnectRemoteResult, error) {
	defer s.lockRootRepo()()

	if s.cfg.RootPath == "" {
		return nil, apperr.New(apperr.RootNotFound)
	}
	res, err := gitops.ConnectRemote(s.cfg.RootPath, strings.TrimSpace(url))
	if err != nil {
		return nil, err
	}
	s.emitStatusLocked()
	s.emitRulesChangedLocked()
	return res, nil
}

// GetRepoFileDiff compares a repo file: "working" = HEAD vs working tree, "incoming" = HEAD vs upstream,
// "conflict" = working tree vs upstream, the two versions a sync conflict chooses between.
func (s *Service) GetRepoFileDiff(relPath, mode string) (*rulesync.Diff, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cfg.RootPath == "" {
		return nil, apperr.New(apperr.RootNotFound)
	}
	if !gitops.IsRepo(s.cfg.RootPath) {
		return nil, apperr.New(apperr.RootNotRepo)
	}
	abs, err := safeJoin(s.cfg.RootPath, filepath.FromSlash(relPath))
	if err != nil {
		return nil, err
	}
	runner := gitops.NewRunner(s.cfg.RootPath)
	head, inHead, err := runner.ShowFile(headRev, relPath)
	if err != nil {
		return nil, err
	}
	committedHead := committedSide(rulesync.RoleRepository, s.cfg.RootPath, headRev, relPath, head, inHead)

	switch mode {
	case diffModeWorking:
		working, side, err := workingVersion(abs)
		if err != nil {
			return nil, err
		}
		diff := buildDiff(diffLabelRepo, diffLabelThisPC, head, working, committedHead, side)
		diff.Changed = rulesync.ChangedSide(false, committedHead.Hash != side.Hash)
		return diff, nil
	case diffModeIncoming:
		upstream, inUpstream, err := runner.ShowFile(upstreamRev, relPath)
		if err != nil {
			return nil, err
		}
		server := committedSide(rulesync.RoleServer, s.cfg.RootPath, upstreamRev, relPath, upstream, inUpstream)
		diff := buildDiff(diffLabelRepo, diffLabelServer, head, upstream, committedHead, server)
		diff.Changed = incomingChangedSide(s.cfg.RootPath, relPath)
		return diff, nil
	case diffModeConflict:
		working, side, err := workingVersion(abs)
		if err != nil {
			return nil, err
		}
		upstream, inUpstream, err := runner.ShowFile(upstreamRev, relPath)
		if err != nil {
			return nil, err
		}
		incoming := committedSide(rulesync.RoleRepository, s.cfg.RootPath, upstreamRev, relPath, upstream, inUpstream)
		diff := buildDiff(diffLabelThisPC, diffLabelRepo, working, upstream, side, incoming)
		diff.Changed = rulesync.ChangedBoth
		return diff, nil
	}
	return nil, apperr.New(apperr.Unknown).WithParam("mode", mode)
}

// workingVersion reads a repository file as it is on disk; a missing file reads as empty.
func workingVersion(abs string) ([]byte, rulesync.DiffSide, error) {
	content, err := os.ReadFile(abs)
	if err != nil && !os.IsNotExist(err) {
		return nil, rulesync.DiffSide{}, apperr.Wrap(apperr.Unknown, err)
	}
	side, err := rulesync.DescribeFile(rulesync.RoleThisPC, "", abs)
	return content, side, err
}

// DiscardRepoFile reverts a local repo change to the committed version (backup first).
// Files that do not exist in HEAD are removed after the backup.
func (s *Service) DiscardRepoFile(relPath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cfg.RootPath == "" {
		return apperr.New(apperr.RootNotFound)
	}
	abs, err := safeJoin(s.cfg.RootPath, filepath.FromSlash(relPath))
	if err != nil {
		return err
	}
	if _, statErr := os.Stat(abs); statErr == nil {
		if _, err := backup.CreateRepoBackup(s.cfg.BackupPath, s.cfg.RootPath, []string{relPath}, backup.ReasonDiscardRepoEdit, s.cfg.BackupRetention); err != nil {
			return err
		}
	}
	runner := gitops.NewRunner(s.cfg.RootPath)
	if _, err := runner.DiscardPath(relPath); err != nil {
		return err
	}
	s.emitStatusLocked()
	return nil
}

// committedSide describes a version stored in git, as opposed to a file on disk.
func committedSide(role, root, rev, relPath string, content []byte, exists bool) rulesync.DiffSide {
	side := rulesync.DiffSide{Role: role, Path: filepath.ToSlash(relPath), Exists: exists}
	if exists {
		side.Hash = editorHash(content)
		side.ModTime = githistory.LastChange(root, rev, relPath)
	}
	return side
}

// incomingChangedSide tells which side has commits for relPath that the other one lacks.
func incomingChangedSide(root, relPath string) string {
	return rulesync.ChangedSide(
		githistory.ChangedBetween(root, upstreamRev, headRev, relPath),
		githistory.ChangedBetween(root, headRev, upstreamRev, relPath),
	)
}

// buildDiff packages two file versions for the UI, flagging binary or oversized content.
func buildDiff(leftLabel, rightLabel string, left, right []byte, leftSide, rightSide rulesync.DiffSide) *rulesync.Diff {
	diff := &rulesync.Diff{
		LeftLabel: leftLabel, RightLabel: rightLabel,
		LeftSide: leftSide, RightSide: rightSide, Changed: rulesync.ChangedUnknown,
	}
	if isBinaryContent(left) || isBinaryContent(right) || len(left) > rulesync.MaxDiffBytes || len(right) > rulesync.MaxDiffBytes {
		diff.Binary = true
		return diff
	}
	diff.Left = string(left)
	diff.Right = string(right)
	return diff
}

func isBinaryContent(data []byte) bool {
	sniff := data
	if len(sniff) > binarySniffBytes {
		sniff = sniff[:binarySniffBytes]
	}
	for _, b := range sniff {
		if b == 0 {
			return true
		}
	}
	return !utf8.Valid(data)
}

// syncRulesAfterGitLocked applies rules after the git sync and commits/pushes captured repo files.
func (s *Service) syncRulesAfterGitLocked(res *orchestrator.SyncResult) error {
	all, err := s.allRulesLocked()
	if err != nil {
		return err
	}
	if len(all) == 0 {
		return nil
	}
	applied, err := s.engineLocked().Sync(all)
	if err != nil {
		return err
	}
	res.RulesWritten = applied.Written + applied.Deleted
	res.RulesCaptured = applied.Captured
	res.RulesSkipped = applied.Skipped
	res.BackupSessions = append(res.BackupSessions, applied.Backups...)

	if err := s.pushCapturedLocked(applied.CapturedRepoPaths, res); err != nil {
		return err
	}
	return applied.PartialError()
}

// pushCapturedLocked commits and pushes the repo files changed by captures.
func (s *Service) pushCapturedLocked(captured []string, res *orchestrator.SyncResult) error {
	if len(captured) == 0 || !gitops.IsRepo(s.cfg.RootPath) {
		return nil
	}
	runner := gitops.NewRunner(s.cfg.RootPath)
	runner.OnBeforePush = s.orch.OnBeforePush
	if err := runner.EnsureIdentity(); err != nil {
		return err
	}
	hostname, hostErr := os.Hostname()
	if hostErr != nil || hostname == "" {
		hostname = "local"
	}
	if err := runner.CommitPaths(captured, "chore(sync): update rule sources from "+hostname); err != nil {
		return err
	}
	if !runner.HasUpstream() {
		return nil
	}
	if err := runner.Push(); err != nil {
		return err
	}
	res.Pushed++
	return nil
}
