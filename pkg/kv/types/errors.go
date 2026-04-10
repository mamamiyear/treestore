package types

import "errors"

var (
	ErrStoreClosed      = errors.New("store is closed")
	ErrInvalidKey       = errors.New("invalid key")
	ErrNodeNotFound     = errors.New("node not found")
	ErrVersionNotFound  = errors.New("version not found")
	ErrNoCurrentVersion = errors.New("no current version")
	ErrNodeHasChildren  = errors.New("node has children")
	ErrWriteConflict    = errors.New("write conflict")
)
