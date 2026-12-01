package actor

import (
	"context"
	"errors"
	"net/netip"
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// validationUpstream stands in for the system DNS servers when a profile is
// checked without a network: the check is about the config, not the network.
var validationUpstream = netip.MustParseAddr("192.0.2.53")

// reloadProfiles publishes the stored profiles with their active flag.
func (a *Actor) reloadProfiles() {
	list, err := a.opts.Profiles.List()
	if err != nil {
		a.logger.Error("cannot read the profiles", "error", err)
		return
	}
	out := make(apiv1.List[apiv1.ProfileInfo], len(list))
	for i, p := range list {
		p.Active = p.ID == a.st.settings.ActiveProfileID
		out[i] = p
	}
	a.profiles.Store(&apiv1.ProfileList{Profiles: out})
}

func (a *Actor) announceProfiles() {
	a.reloadProfiles()
	a.opts.Bus.Publish(apiv1.EventProfilesChanged, *a.profiles.Load())
	a.publishStatus(true)
}

func (a *Actor) profileExists(id string) bool {
	return slices.ContainsFunc(a.profiles.Load().Profiles, func(p apiv1.ProfileInfo) bool { return p.ID == id })
}

// validateContent runs "citrus -t" on content with the runtime overrides of
// the current settings applied. It runs outside the loop: it reads only
// published state.
func (a *Actor) validateContent(ctx context.Context, content []byte) (apiv1.ValidationResult, error) {
	plain, err := a.opts.Tool.Decrypt(ctx, content)
	if err != nil {
		// A missing key or a wrong one is a property of the profile here.
		return apiv1.ValidationResult{OK: false, Output: err.Error()}, nil
	}
	settings := a.Settings()
	mode, err := netengine.EffectiveMode(engineMode(settings.Mode), a.opts.Capabilities, a.opts.Backend)
	if err != nil {
		mode = netengine.ModeRedirect // the check does not depend on the kernel
	}
	input := a.runtimeInput(plain, settings, mode, a.opts.Network.Snapshot())
	if !hasUpstreams(a.opts.Network.Snapshot()) {
		input.UpstreamDNS = []netip.Addr{validationUpstream}
	}
	runtime, err := core.GenerateRuntime(input)
	if err != nil {
		return apiv1.ValidationResult{OK: false, Output: err.Error()}, nil
	}
	return a.opts.Tool.Validate(ctx, runtime)
}

// putProfile stores a validated profile; a change of the active one is
// applied to the running proxy.
func (a *Actor) putProfile(ctx context.Context, params apiv1.ProfilePutParams) (apiv1.ProfileInfo, error) {
	info, err := a.opts.Profiles.Put(params.ID, params.Name, []byte(params.Content))
	if errors.Is(err, config.ErrProfileNotFound) {
		return apiv1.ProfileInfo{}, errNotFound("no profile " + params.ID)
	}
	if err != nil {
		return apiv1.ProfileInfo{}, err
	}
	a.announceProfiles()
	info.Active = info.ID == a.st.settings.ActiveProfileID
	if info.Active {
		if err := a.reconcile(ctx); err != nil {
			return info, err
		}
	}
	return info, nil
}

func (a *Actor) deleteProfile(id string) error {
	if id == a.st.settings.ActiveProfileID {
		return errInvalidState("the active profile cannot be deleted")
	}
	if err := a.opts.Profiles.Delete(id); errors.Is(err, config.ErrProfileNotFound) {
		return errNotFound("no profile " + id)
	} else if err != nil {
		return err
	}
	a.announceProfiles()
	return nil
}

// activateProfile makes id the active profile (a settings change) and
// switches a running proxy to it.
func (a *Actor) activateProfile(ctx context.Context, id string) error {
	if !a.profileExists(id) {
		return errNotFound("no profile " + id)
	}
	if a.st.settings.ActiveProfileID == id {
		return nil
	}
	next := a.st.settings
	next.ActiveProfileID = id
	stored, err := config.NextRevision(a.st.settings, next)
	if err != nil {
		return err
	}
	if err := a.commitSettings(stored); err != nil {
		return err
	}
	a.announceProfiles()
	return a.reconcile(ctx)
}
