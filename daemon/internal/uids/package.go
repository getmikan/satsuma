// Package uids maps Android packages to uids: it parses
// /data/system/packages.list and finds the users each package is installed
// for from the device-encrypted storage (/data/user_de), which is readable
// before the first unlock, unlike /data/user.
package uids

// Package is one line of packages.list.
type Package struct {
	Name string
	// AppID is the per-user app id (the uid in user 0); shared system ids
	// such as 1000 are kept as they are.
	AppID      uint32
	Debuggable bool
	DataDir    string
	SEInfo     string
	// Installer is the installer column of Android 11 and later: a package
	// name, "@system", "@product", "@vendor" or "@null". Empty when the
	// release does not write it.
	Installer string
	// System is true for packages that came with the image (installer
	// "@system", "@product", "@vendor", ...), never for "@null".
	System bool
}
