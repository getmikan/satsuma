package apiv1

import "regexp"

// Patterns of the schema, shared by the daemon's boundary validation.
var (
	PackageNameRE      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)
	ProfileIDRE        = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	BSSIDRE            = regexp.MustCompile(`^([0-9a-f]{2}:){5}[0-9a-f]{2}$`)
	InterfacePatternRE = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,15}\*?$`)
	DomainRE           = regexp.MustCompile(`^([A-Za-z0-9-]{1,63}\.)*[A-Za-z0-9-]{1,63}$`)
	TokenRE            = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	AgeKeyRE           = regexp.MustCompile(`^AGE-SECRET-KEY-1[0-9A-Z]{58}$`)
)

// Limits of the schema.
const (
	MaxUserID          = 999
	MaxPackageNameLen  = 255
	MaxSSIDBytes       = 32
	MaxLabelLen        = 64
	MaxDomainLen       = 253
	MaxSplitApps       = 4096
	MaxLockedApps      = 4096
	MaxTrustedWifi     = 64
	MaxExcludeIfaces   = 64
	MaxDesyncDomains   = 1024
	MaxProfileNameLen  = 128
	MaxLogsTail        = 1000
	MaxReportDNSServer = 16
)
