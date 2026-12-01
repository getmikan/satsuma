// Package ipc serves the Satsuma JSON-RPC contract: the root-only admin
// socket (SO_PEERCRED uid 0) and the app's loopback port (bearer token plus
// the socket owner's uid through NETLINK_SOCK_DIAG).
package ipc

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Service is what the JSON-RPC methods call; the actor implements it and the
// tests use a fake. A returned *apiv1.Error reaches the client as is; any
// other error becomes -32603 internal_error.
type Service interface {
	Status() apiv1.DaemonStatus
	ProxyStart(ctx context.Context) (apiv1.DaemonStatus, error)
	ProxyStop(ctx context.Context) (apiv1.DaemonStatus, error)
	ProxyRestart(ctx context.Context) (apiv1.DaemonStatus, error)

	Settings() apiv1.Settings
	UpdateSettings(ctx context.Context, next apiv1.Settings) (apiv1.Settings, error)

	Profiles() apiv1.ProfileList
	Profile(id string) (apiv1.ProfileContent, error)
	PutProfile(ctx context.Context, params apiv1.ProfilePutParams) (apiv1.ProfileInfo, error)
	DeleteProfile(ctx context.Context, id string) error
	ActivateProfile(ctx context.Context, id string) (apiv1.DaemonStatus, error)
	ValidateProfile(ctx context.Context, content string) (apiv1.ValidationResult, error)

	Apps() apiv1.PackageList
	// PackageAppID resolves the app id (uid % 100000) of an installed
	// package for auth.issue; a -32030 *apiv1.Error when it is not installed.
	PackageAppID(pkg string) (int, error)
	Network() apiv1.NetworkSnapshot
	ReportNetwork(report apiv1.NetworkReport)
	Guard() apiv1.GuardStatus

	FlushDNS(ctx context.Context) error
	CloseConnections(ctx context.Context) error
	Logs(source apiv1.LogSource, limit int) apiv1.LogsTailResult
	CitrusCredentials() (apiv1.CitrusCredentials, error)
	CoreUpdate(params apiv1.CoreUpdateParams) (apiv1.CoreUpdateResult, error)
	SetAgeKey(ctx context.Context, key string) (apiv1.AgeKeyResult, error)

	// Subscribe returns a stream of events of the given types (all when
	// empty) and a cancel function. A slow subscriber loses events and
	// receives apiv1.EventDropped with the count.
	Subscribe(types []string) (<-chan apiv1.Event, func())
}
