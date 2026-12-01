package actor

import (
	"context"
	"fmt"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// updateSettings is settings.update: a full replacement with
// compare-and-swap on the revision, applied to the running proxy without a
// restart where possible. A failure to apply leaves the new settings stored
// and the reason in the status.
func (a *Actor) updateSettings(ctx context.Context, next apiv1.Settings) (apiv1.Settings, error) {
	stored, err := config.NextRevision(a.st.settings, next)
	if err != nil {
		return apiv1.Settings{}, err
	}
	if stored.ActiveProfileID != "" && !a.profileExists(stored.ActiveProfileID) {
		return apiv1.Settings{}, errInvalidParams(fmt.Sprintf("active_profile_id: no profile %q", stored.ActiveProfileID))
	}
	if stored.Mode == apiv1.ModeTUN {
		// settings.update reports a mode the kernel cannot run as a bad field
		// (its contract lists no -32040).
		if _, err := netengine.EffectiveMode(netengine.ModeTUN, a.opts.Capabilities, a.opts.Backend); err != nil {
			return apiv1.Settings{}, errInvalidParams("mode: " + err.Error())
		}
	}
	if err := a.commitSettings(stored); err != nil {
		return apiv1.Settings{}, err
	}
	a.announceProfiles()
	a.applyGuard(ctx)
	if err := a.reconcile(ctx); err != nil {
		a.logger.Error("cannot apply the new settings", "error", err)
		a.setState(a.st.state, "settings not applied: "+err.Error())
	}
	return a.st.settings, nil
}

// commitSettings persists settings that passed NextRevision and publishes
// them.
func (a *Actor) commitSettings(stored apiv1.Settings) error {
	if err := a.opts.SettingsStore.Save(stored); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	a.st.settings = stored
	a.publishSettings()
	if a.opts.LogLevel != nil {
		a.opts.LogLevel.Set(logs.SlogLevel(stored.Core.LogLevel))
	}
	a.opts.Bus.Publish(apiv1.EventSettingsChanged, stored)
	return nil
}
