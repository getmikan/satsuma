package ipc

import (
	"context"
	"maps"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// method is one entry of the registry: how to decode and check its params
// and what to call.
type method struct {
	// newParams is nil for methods without params.
	newParams func() any
	validate  func(params any) error
	call      func(ctx context.Context, d *Dispatcher, params any) (any, error)
}

func noParams(call func(ctx context.Context, d *Dispatcher) (any, error)) method {
	return method{call: func(ctx context.Context, d *Dispatcher, _ any) (any, error) { return call(ctx, d) }}
}

func withParams[P any](validate func(*P) error, call func(ctx context.Context, d *Dispatcher, p *P) (any, error)) method {
	return method{
		newParams: func() any { return new(P) },
		validate:  func(params any) error { return validate(params.(*P)) },
		call:      func(ctx context.Context, d *Dispatcher, params any) (any, error) { return call(ctx, d, params.(*P)) },
	}
}

var ok = apiv1.Ok{OK: true}

// App ids of AuthGrant.app_id.
const (
	appIDMin = 10000
	appIDMax = 99999
)

// registry maps every method of the contract to its handler.
func registry() map[string]method {
	all := map[string]method{}
	for _, group := range []map[string]method{proxyMethods(), profileMethods(), networkMethods(), coreMethods(), authMethods()} {
		maps.Copy(all, group)
	}
	return all
}

func proxyMethods() map[string]method {
	return map[string]method{
		apiv1.MethodDaemonStatus: noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.Status(), nil }),
		apiv1.MethodProxyStart:   noParams(func(ctx context.Context, d *Dispatcher) (any, error) { return d.service.ProxyStart(ctx) }),
		apiv1.MethodProxyStop:    noParams(func(ctx context.Context, d *Dispatcher) (any, error) { return d.service.ProxyStop(ctx) }),
		apiv1.MethodProxyRestart: noParams(func(ctx context.Context, d *Dispatcher) (any, error) { return d.service.ProxyRestart(ctx) }),
		apiv1.MethodSettingsGet:  noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.Settings(), nil }),
		apiv1.MethodSettingsUpdate: withParams(validateSettingsUpdate, func(ctx context.Context, d *Dispatcher, p *apiv1.SettingsUpdateParams) (any, error) {
			return d.service.UpdateSettings(ctx, p.Settings)
		}),
	}
}

func profileMethods() map[string]method {
	return map[string]method{
		apiv1.MethodProfilesList: noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.Profiles(), nil }),
		apiv1.MethodProfilesGet: withParams(validateID, func(_ context.Context, d *Dispatcher, p *apiv1.IDParams) (any, error) {
			return d.service.Profile(p.ID)
		}),
		apiv1.MethodProfilesPut: withParams(validateProfilePut, func(ctx context.Context, d *Dispatcher, p *apiv1.ProfilePutParams) (any, error) {
			return d.service.PutProfile(ctx, *p)
		}),
		apiv1.MethodProfilesDelete: withParams(validateID, func(ctx context.Context, d *Dispatcher, p *apiv1.IDParams) (any, error) {
			return ok, d.service.DeleteProfile(ctx, p.ID)
		}),
		apiv1.MethodProfilesActivate: withParams(validateID, func(ctx context.Context, d *Dispatcher, p *apiv1.IDParams) (any, error) {
			return d.service.ActivateProfile(ctx, p.ID)
		}),
		apiv1.MethodProfilesValidate: withParams(validateValidate, func(ctx context.Context, d *Dispatcher, p *apiv1.ValidateParams) (any, error) {
			return d.service.ValidateProfile(ctx, p.Content)
		}),
	}
}

func networkMethods() map[string]method {
	return map[string]method{
		apiv1.MethodAppsList:        noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.Apps(), nil }),
		apiv1.MethodNetworkSnapshot: noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.Network(), nil }),
		apiv1.MethodNetworkReport: withParams(validateNetworkReport, func(_ context.Context, d *Dispatcher, p *apiv1.NetworkReport) (any, error) {
			d.service.ReportNetwork(*p)
			return ok, nil
		}),
		apiv1.MethodGuardStatus: noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.Guard(), nil }),
	}
}

func coreMethods() map[string]method {
	return map[string]method{
		apiv1.MethodDNSFlush: noParams(func(ctx context.Context, d *Dispatcher) (any, error) {
			return ok, d.service.FlushDNS(ctx)
		}),
		apiv1.MethodConnectionsCloseAll: noParams(func(ctx context.Context, d *Dispatcher) (any, error) {
			return ok, d.service.CloseConnections(ctx)
		}),
		apiv1.MethodLogsTail: withParams(validateLogsTail, func(_ context.Context, d *Dispatcher, p *apiv1.LogsTailParams) (any, error) {
			return d.service.Logs(p.Source, p.Limit), nil
		}),
		apiv1.MethodCitrusCredentials: noParams(func(_ context.Context, d *Dispatcher) (any, error) { return d.service.CitrusCredentials() }),
		apiv1.MethodCoreUpdate: withParams(validateCoreUpdate, func(_ context.Context, d *Dispatcher, p *apiv1.CoreUpdateParams) (any, error) {
			return d.service.CoreUpdate(*p)
		}),
		apiv1.MethodSecretsSetAgeKey: withParams(validateAgeKey, func(ctx context.Context, d *Dispatcher, p *apiv1.AgeKeyParams) (any, error) {
			return d.service.SetAgeKey(ctx, p.Key)
		}),
	}
}

func authMethods() map[string]method {
	return map[string]method{
		apiv1.MethodAuthIssue: withParams(validateAuthIssue, authIssue),
		apiv1.MethodAuthRevokeAll: noParams(func(_ context.Context, d *Dispatcher) (any, error) {
			d.tokens.RevokeAll()
			return ok, nil
		}),
	}
}

// authIssue grants a token to an installed app; system packages (app id
// below 10000) cannot hold one.
func authIssue(_ context.Context, d *Dispatcher, p *apiv1.AuthIssueParams) (any, error) {
	appID, err := d.service.PackageAppID(p.Package)
	if err != nil {
		return nil, err
	}
	if appID < appIDMin || appID > appIDMax {
		return nil, apiv1.NewError(apiv1.CodeNotFound, "not_found", "package "+p.Package+" has no app uid")
	}
	token, expires, err := d.tokens.Issue(appID)
	if err != nil {
		return nil, err
	}
	return apiv1.AuthGrant{Port: d.appPort(), Token: token, AppID: appID, ExpiresAt: expires.UTC()}, nil
}
