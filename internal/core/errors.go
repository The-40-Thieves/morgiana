package core

import "errors"

// Sentinel errors returned across store, policy, executor, and HTTP/MCP layers.
var (
	ErrNotFound         = errors.New("not found")
	ErrPolicyDenied     = errors.New("policy denied")
	ErrApprovalRequired = errors.New("approval required")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrInvalidInput     = errors.New("invalid input")
	ErrNodeOffline      = errors.New("node offline")
	ErrLockdownActive   = errors.New("global kill switch lockdown active")
)
