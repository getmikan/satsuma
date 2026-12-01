package actor

import (
	"context"
	"errors"
	"fmt"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core"
)

// The methods below implement the JSON-RPC service (ipc.Service). Reads come
// from published copies; changes run on the loop.

const (
	controllerURL = "http://" + apiv1.CitrusControllerAddr
	dashboardURL  = controllerURL + "/ui/"
)

// Status implements daemon.status.
func (a *Actor) Status() apiv1.DaemonStatus { return *a.status.Load() }

// ProxyStart implements proxy.start.
func (a *Actor) ProxyStart(ctx context.Context) (apiv1.DaemonStatus, error) {
	return a.statusCommand(ctx, a.startProxy)
}

// ProxyStop implements proxy.stop.
func (a *Actor) ProxyStop(ctx context.Context) (apiv1.DaemonStatus, error) {
	return a.statusCommand(ctx, a.stopProxy)
}

// ProxyRestart implements proxy.restart.
func (a *Actor) ProxyRestart(ctx context.Context) (apiv1.DaemonStatus, error) {
	return a.statusCommand(ctx, a.restartProxy)
}

// Settings implements settings.get.
func (a *Actor) Settings() apiv1.Settings { return *a.settings.Load() }

// UpdateSettings implements settings.update.
func (a *Actor) UpdateSettings(ctx context.Context, next apiv1.Settings) (apiv1.Settings, error) {
	value, err := a.submit(ctx, true, func(ctx context.Context) (any, error) {
		return a.updateSettings(ctx, next)
	})
	if err != nil {
		return apiv1.Settings{}, contractError(err)
	}
	return value.(apiv1.Settings), nil
}

// Profiles implements profiles.list.
func (a *Actor) Profiles() apiv1.ProfileList { return *a.profiles.Load() }

// Profile implements profiles.get.
func (a *Actor) Profile(id string) (apiv1.ProfileContent, error) {
	info, content, err := a.opts.Profiles.Get(id)
	if errors.Is(err, config.ErrProfileNotFound) {
		return apiv1.ProfileContent{}, errNotFound("no profile " + id)
	}
	if err != nil {
		return apiv1.ProfileContent{}, err
	}
	info.Active = info.ID == a.Settings().ActiveProfileID
	return apiv1.ProfileContent{Info: info, Content: string(content)}, nil
}

// PutProfile implements profiles.put: an empty id creates a profile, any
// other id must exist. The content is checked with citrus -t first, outside
// the loop, and stored only when the core accepts it.
func (a *Actor) PutProfile(ctx context.Context, params apiv1.ProfilePutParams) (apiv1.ProfileInfo, error) {
	if params.ID != "" && !a.profileExists(params.ID) {
		return apiv1.ProfileInfo{}, errNotFound("no profile " + params.ID)
	}
	result, err := a.validateContent(ctx, []byte(params.Content))
	if err != nil {
		return apiv1.ProfileInfo{}, contractError(err)
	}
	if !result.OK {
		return apiv1.ProfileInfo{}, errConfigInvalid(result.Output)
	}
	value, err := a.submit(ctx, true, func(ctx context.Context) (any, error) {
		return a.putProfile(ctx, params)
	})
	if err != nil {
		return apiv1.ProfileInfo{}, contractError(err)
	}
	return value.(apiv1.ProfileInfo), nil
}

// DeleteProfile implements profiles.delete.
func (a *Actor) DeleteProfile(ctx context.Context, id string) error {
	_, err := a.submit(ctx, true, func(context.Context) (any, error) {
		return nil, a.deleteProfile(id)
	})
	return contractError(err)
}

// ActivateProfile implements profiles.activate.
func (a *Actor) ActivateProfile(ctx context.Context, id string) (apiv1.DaemonStatus, error) {
	return a.statusCommand(ctx, func(ctx context.Context) error {
		return a.activateProfile(ctx, id)
	})
}

// ValidateProfile implements profiles.validate; nothing is saved.
func (a *Actor) ValidateProfile(ctx context.Context, content string) (apiv1.ValidationResult, error) {
	result, err := a.validateContent(ctx, []byte(content))
	return result, contractError(err)
}

// Apps implements apps.list.
func (a *Actor) Apps() apiv1.PackageList {
	if packages := a.currentPackages(); packages != nil {
		return packages.List()
	}
	return apiv1.PackageList{Packages: apiv1.List[apiv1.InstalledPackage]{}}
}

// PackageAppID resolves the app id of an installed package for auth.issue.
func (a *Actor) PackageAppID(pkg string) (int, error) {
	for _, p := range a.Apps().Packages {
		if p.Package == pkg {
			return p.AppID, nil
		}
	}
	return 0, errNotFound(fmt.Sprintf("package %s is not installed", pkg))
}

// Network implements network.snapshot.
func (a *Actor) Network() apiv1.NetworkSnapshot { return a.opts.Network.Snapshot() }

// ReportNetwork implements network.report.
func (a *Actor) ReportNetwork(report apiv1.NetworkReport) { a.opts.Network.Report(report) }

// Guard implements guard.status.
func (a *Actor) Guard() apiv1.GuardStatus { return a.Status().Guard }

// FlushDNS implements dns.flush.
func (a *Actor) FlushDNS(ctx context.Context) error {
	if err := a.requireCitrus(); err != nil {
		return err
	}
	if err := a.opts.Controller.FlushDNS(ctx); err != nil {
		return errCitrusUnavailable(err.Error())
	}
	return nil
}

// CloseConnections implements connections.close_all.
func (a *Actor) CloseConnections(ctx context.Context) error {
	if err := a.requireCitrus(); err != nil {
		return err
	}
	if err := a.opts.Controller.CloseConnections(ctx); err != nil {
		return errCitrusUnavailable(err.Error())
	}
	return nil
}

// Logs implements logs.tail.
func (a *Actor) Logs(source apiv1.LogSource, limit int) apiv1.LogsTailResult {
	tail := a.opts.DaemonLog
	if source == apiv1.SourceCitrus {
		tail = a.opts.CitrusLog
	}
	return apiv1.LogsTailResult{Lines: apiv1.List[apiv1.LogLine](tail.Tail(limit))}
}

// CitrusCredentials implements citrus.credentials.
func (a *Actor) CitrusCredentials() (apiv1.CitrusCredentials, error) {
	if err := a.requireCitrus(); err != nil {
		return apiv1.CitrusCredentials{}, err
	}
	return apiv1.CitrusCredentials{ControllerURL: controllerURL, Secret: a.opts.Controller.Secret(), UIURL: dashboardURL}, nil
}

// CoreUpdate implements core.update.
func (a *Actor) CoreUpdate(params apiv1.CoreUpdateParams) (apiv1.CoreUpdateResult, error) {
	if err := a.requireCitrus(); err != nil {
		return apiv1.CoreUpdateResult{}, err
	}
	result, err := a.opts.Updater.Start(params)
	if errors.Is(err, core.ErrUpdateBusy) {
		return apiv1.CoreUpdateResult{}, apiv1.NewError(apiv1.CodeBusy, "busy", err.Error())
	}
	return result, err
}

// SetAgeKey implements secrets.set_age_key. A running core is restarted so
// it reads the key for age-encrypted providers.
func (a *Actor) SetAgeKey(ctx context.Context, key string) (apiv1.AgeKeyResult, error) {
	value, err := a.submit(ctx, true, func(ctx context.Context) (any, error) {
		configured, err := a.opts.AgeKeys.Set(key)
		if err != nil {
			return nil, err
		}
		a.st.profileCache = decrypted{}
		a.st.ageKeyConfigured = configured
		a.announceStatus()
		if a.st.state == apiv1.StateRunning {
			if err := a.switchCore(ctx); err != nil {
				a.logger.Error("cannot restart citrus with the new age key", "error", err)
			}
		}
		return apiv1.AgeKeyResult{Configured: configured}, nil
	})
	if err != nil {
		return apiv1.AgeKeyResult{}, contractError(err)
	}
	return value.(apiv1.AgeKeyResult), nil
}

// Subscribe implements GET /events.
func (a *Actor) Subscribe(types []string) (<-chan apiv1.Event, func()) {
	return a.opts.Bus.Subscribe(types)
}

// RefreshCitrus re-reads the core's version after a self-update.
func (a *Actor) RefreshCitrus(version core.Version) {
	ctx := context.Background()
	if _, err := a.submit(ctx, false, func(context.Context) (any, error) {
		a.st.citrus.Version, a.st.citrus.Core = version.Version, version.Core
		a.publishStatus(true)
		return nil, nil
	}); err != nil {
		a.logger.Warn("cannot record the new core version", "error", err)
	}
}

// RestartCore runs the core binary now on disk, after the rollback of a core
// update. It waits for a transition in progress instead of failing with
// busy: no user is there to retry it.
func (a *Actor) RestartCore(ctx context.Context) error {
	_, err := a.submit(ctx, false, func(ctx context.Context) (any, error) {
		var err error
		a.transition(func() { err = a.restartCore(ctx) })
		return nil, err
	})
	return err
}

func (a *Actor) requireCitrus() error {
	if !a.Status().Citrus.Ready {
		return errCitrusUnavailable("citrus is not running")
	}
	return nil
}
