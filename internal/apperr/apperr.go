package apperr

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Standard error codes.
const (
	RootNotFound         = "root_not_found"
	RootNotRepo          = "root_not_repo"
	GitNotInstalled      = "git_not_installed"
	GitNoRemote          = "git_no_remote"
	GitAuthFailed        = "git_auth_failed"
	GitNetwork           = "git_network"
	GitNotFastForward    = "git_not_fast_forward"
	GitRebaseConflict    = "git_rebase_conflict"
	GitDirtyWorktree     = "git_dirty_worktree"
	GitIdentityMissing   = "git_identity_missing"
	GitPushRejected      = "git_push_rejected"
	TargetNotFound       = "target_not_found"
	PlanChanged          = "plan_changed"
	FileChanged          = "file_changed"
	UnresolvedConflicts  = "unresolved_conflicts"
	BackupFailed         = "backup_failed"
	BackupNotFound       = "backup_not_found"
	BackupNotRestorable  = "backup_not_restorable"
	BackupUnsafePath     = "backup_unsafe_path"
	WriteFailed          = "write_failed"
	ConfigUnreadable     = "config_unreadable"
	SyncPartial          = "sync_partial"
	StateUnreadable      = "state_unreadable"
	OperationInProgress  = "operation_in_progress"
	InvalidFolderName    = "invalid_folder_name"
	FolderExists         = "folder_exists"
	PathNotAbsolute      = "path_not_absolute"
	CloneFailed          = "clone_failed"
	RuleNotFound         = "rule_not_found"
	InvalidRule          = "invalid_rule"
	SourceNotFound       = "source_not_found"
	SourceReadOnly       = "source_read_only"
	LocationUnmapped     = "location_unmapped"
	LocationInvalid      = "location_invalid"
	CollisionDetected    = "collision_detected"
	TransformFailed      = "transform_failed"
	InvalidRemoteURL     = "invalid_remote_url"
	SubscriptionNotFound = "subscription_not_found"
	SubscriptionDirty    = "subscription_dirty"
	RemoteBranchNotFound = "remote_branch_not_found"
	RecognizersInvalid   = "recognizers_invalid"
	ConfirmationRequired = "confirmation_required"
	DestinationNotFound  = "destination_not_found"
	InvalidArgument      = "invalid_argument"
	InvalidSuggestions   = "invalid_suggestions"
	UpdateCheckFailed    = "update_check_failed"
	UpdateUnavailable    = "update_unavailable"
	UpdateDownloadFailed = "update_download_failed"
	UpdateVerifyFailed   = "update_verify_failed"
	UpdateManualRequired = "update_manual_required"
	StartupUnsupported   = "startup_unsupported"
	StartupFailed        = "startup_failed"
	AgentSetupFailed     = "agent_setup_failed"
	Unknown              = "unknown"
)

// Error represents a structured domain error passed to the frontend.
type Error struct {
	Code   string            `json:"code"`
	Params map[string]string `json:"params,omitempty"`
	Cause  error             `json:"-"`
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %v", e.Code, e.Cause)
	}
	if len(e.Params) > 0 {
		paramsJSON, _ := json.Marshal(e.Params)
		return fmt.Sprintf("[%s] %s", e.Code, string(paramsJSON))
	}
	return fmt.Sprintf("[%s]", e.Code)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

// New creates a new Error with the given code.
func New(code string) *Error {
	return &Error{
		Code:   code,
		Params: make(map[string]string),
	}
}

// Wrap creates a new Error wrapping an underlying cause.
func Wrap(code string, cause error) *Error {
	return &Error{
		Code:   code,
		Params: make(map[string]string),
		Cause:  cause,
	}
}

// WithParam adds a key-value parameter to the error.
func (e *Error) WithParam(key, value string) *Error {
	if e.Params == nil {
		e.Params = make(map[string]string)
	}
	e.Params[key] = value
	return e
}

// HasCode reports whether err (or an error it wraps) is an *Error with the given code.
func HasCode(err error, code string) bool {
	var target *Error
	return errors.As(err, &target) && target.Code == code
}
