package ipc

import (
	"context"
	"net"
	"sync"
	"sync/atomic"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// fakeService answers from canned values and records what it was given.
type fakeService struct {
	mu        sync.Mutex
	settings  apiv1.Settings
	reports   []apiv1.NetworkReport
	panicking atomic.Bool
	events    chan apiv1.Event
}

func newFakeService() *fakeService {
	return &fakeService{settings: apiv1.DefaultSettings(), events: make(chan apiv1.Event, 8)}
}

func (s *fakeService) Status() apiv1.DaemonStatus {
	return apiv1.DaemonStatus{State: apiv1.StateStopped, Mode: apiv1.ModeTProxy}
}

func (s *fakeService) ProxyStart(context.Context) (apiv1.DaemonStatus, error) {
	return apiv1.DaemonStatus{State: apiv1.StateRunning}, nil
}

func (s *fakeService) ProxyStop(context.Context) (apiv1.DaemonStatus, error) {
	return apiv1.DaemonStatus{}, apiv1.NewError(apiv1.CodeBusy, "busy", "another state transition is running")
}

func (s *fakeService) ProxyRestart(context.Context) (apiv1.DaemonStatus, error) {
	return apiv1.DaemonStatus{}, context.DeadlineExceeded
}

func (s *fakeService) Settings() apiv1.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *fakeService) UpdateSettings(_ context.Context, next apiv1.Settings) (apiv1.Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next.Revision++
	s.settings = next
	return next, nil
}

func (s *fakeService) Profiles() apiv1.ProfileList {
	return apiv1.ProfileList{}
}

func (s *fakeService) Profile(id string) (apiv1.ProfileContent, error) {
	return apiv1.ProfileContent{}, apiv1.NewError(apiv1.CodeNotFound, "not_found", "no profile "+id)
}

func (s *fakeService) PutProfile(context.Context, apiv1.ProfilePutParams) (apiv1.ProfileInfo, error) {
	return apiv1.ProfileInfo{ID: "p-1"}, nil
}

func (s *fakeService) DeleteProfile(context.Context, string) error { return nil }

func (s *fakeService) ActivateProfile(context.Context, string) (apiv1.DaemonStatus, error) {
	return apiv1.DaemonStatus{}, nil
}

func (s *fakeService) ValidateProfile(context.Context, string) (apiv1.ValidationResult, error) {
	return apiv1.ValidationResult{OK: true}, nil
}

func (s *fakeService) Apps() apiv1.PackageList { return apiv1.PackageList{} }

func (s *fakeService) PackageAppID(pkg string) (int, error) {
	switch pkg {
	case "org.getmikan.satsuma":
		return 10321, nil
	case "com.android.phone":
		return 1001, nil
	}
	return 0, apiv1.NewError(apiv1.CodeNotFound, "not_found", "package "+pkg+" is not installed")
}

func (s *fakeService) Network() apiv1.NetworkSnapshot { return apiv1.NetworkSnapshot{} }

func (s *fakeService) ReportNetwork(report apiv1.NetworkReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports = append(s.reports, report)
}

func (s *fakeService) Guard() apiv1.GuardStatus {
	if s.panicking.Load() {
		panic("secret request data")
	}
	return apiv1.GuardStatus{}
}

func (s *fakeService) FlushDNS(context.Context) error         { return nil }
func (s *fakeService) CloseConnections(context.Context) error { return nil }

func (s *fakeService) Logs(apiv1.LogSource, int) apiv1.LogsTailResult {
	return apiv1.LogsTailResult{}
}

func (s *fakeService) CitrusCredentials() (apiv1.CitrusCredentials, error) {
	return apiv1.CitrusCredentials{}, apiv1.NewError(apiv1.CodeCitrusUnavailable, "citrus_unavailable", "citrus is not running")
}

func (s *fakeService) CoreUpdate(apiv1.CoreUpdateParams) (apiv1.CoreUpdateResult, error) {
	return apiv1.CoreUpdateResult{Started: true}, nil
}

func (s *fakeService) SetAgeKey(_ context.Context, key string) (apiv1.AgeKeyResult, error) {
	return apiv1.AgeKeyResult{Configured: key != ""}, nil
}

func (s *fakeService) Subscribe([]string) (<-chan apiv1.Event, func()) {
	return s.events, func() {}
}

// fakeCreds reports a fixed uid for every admin connection.
type fakeCreds struct{ uid uint32 }

func (c fakeCreds) PeerUID(net.Conn) (uint32, error) { return c.uid, nil }

// fakeResolver reports a fixed owner for every app connection.
type fakeResolver struct{ uid atomic.Uint32 }

func (r *fakeResolver) PeerUID(net.Addr, net.Addr) (uint32, error) { return r.uid.Load(), nil }
