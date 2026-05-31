package registries

import "errors"

// ErrUnknownApp is returned when a request targets an application type that
// is not registered on this node. This can happen if cluster metadata lists
// application types this process does not implement.
var ErrUnknownApp = errors.New("unknown application type")
