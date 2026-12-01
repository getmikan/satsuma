package apiv1

import "time"

// DefaultAppPort is the loopback port of the app channel. Like every Satsuma
// listener it is below 1024: no app can bind it while satsumad restarts and
// pose as the daemon (SAT-002). The daemon never falls back to another port.
const DefaultAppPort = 956

// CitrusControllerAddr is the TCP controller of Citrus for the app and
// zashboard, below 1024 for the same reason (SAT-003).
const CitrusControllerAddr = "127.0.0.1:957"

// Ok is the result of methods without a value.
type Ok struct {
	OK bool `json:"ok"`
}

// LogSource is where a log line comes from.
type LogSource string

const (
	SourceDaemon LogSource = "daemon"
	SourceCitrus LogSource = "citrus"
)

type InstalledPackage struct {
	Package string    `json:"package"`
	AppID   int       `json:"app_id"`
	Users   List[int] `json:"users"`
	System  bool      `json:"system"`
}

type PackageList struct {
	Packages List[InstalledPackage] `json:"packages"`
}

type LogLine struct {
	Time    time.Time `json:"time"`
	Level   LogLevel  `json:"level"`
	Source  LogSource `json:"source"`
	Message string    `json:"message"`
}

type LogsTailParams struct {
	Source LogSource `json:"source"`
	Limit  int       `json:"limit"`
}

type LogsTailResult struct {
	Lines List[LogLine] `json:"lines"`
}

type CitrusCredentials struct {
	ControllerURL string `json:"controller_url"`
	Secret        string `json:"secret"`
	UIURL         string `json:"ui_url"`
}

// CoreUpdateTarget selects what core.update downloads.
type CoreUpdateTarget string

const (
	UpdateCore CoreUpdateTarget = "core"
	UpdateUI   CoreUpdateTarget = "ui"
	UpdateGeo  CoreUpdateTarget = "geo"
)

// CoreUpdateChannel is the Citrus release channel.
type CoreUpdateChannel string

const (
	ChannelRelease CoreUpdateChannel = "release"
	ChannelMain    CoreUpdateChannel = "main"
	ChannelDev     CoreUpdateChannel = "dev"
)

// CoreUpdateState is the progress of core.update.
type CoreUpdateState string

const (
	UpdateStarted CoreUpdateState = "started"
	UpdateDone    CoreUpdateState = "done"
	UpdateFailed  CoreUpdateState = "failed"
)

type CoreUpdateParams struct {
	Target  CoreUpdateTarget  `json:"target"`
	Channel CoreUpdateChannel `json:"channel"`
}

type CoreUpdateResult struct {
	Started bool   `json:"started"`
	Message string `json:"message"`
}

type CoreUpdateProgress struct {
	Target  CoreUpdateTarget `json:"target"`
	State   CoreUpdateState  `json:"state"`
	Message string           `json:"message"`
}

type AgeKeyParams struct {
	Key string `json:"key"`
}

type AgeKeyResult struct {
	Configured bool `json:"configured"`
}

type AuthIssueParams struct {
	Package string `json:"package"`
}

// AuthGrant is printed by "satsumad auth-issue" and returned by auth.issue.
type AuthGrant struct {
	Port      int       `json:"port"`
	Token     string    `json:"token"`
	AppID     int       `json:"app_id"`
	ExpiresAt time.Time `json:"expires_at"`
}
