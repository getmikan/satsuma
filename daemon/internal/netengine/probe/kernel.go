package probe

import (
	"bytes"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// DefaultIPv6Path exists exactly when the kernel runs IPv6.
const DefaultIPv6Path = "/proc/net/if_inet6"

// defaultTunPaths are the TUN clone devices Citrus (sing-tun) opens: most
// Android 12-16 devices have /dev/tun, generic Linux has /dev/net/tun.
var defaultTunPaths = []string{"/dev/tun", "/dev/net/tun"}

// HasIPv6 reports whether the kernel has IPv6 (the file exists).
func HasIPv6(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// tunUsable opens the TUN clone devices the way Citrus will, which also
// catches a device node SELinux or permissions keep out of reach. One that
// opens is enough; a missing one is an answer, not an error.
func tunUsable(paths []string) bool {
	for _, path := range paths {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			continue
		}
		if f.Close() == nil {
			return true
		}
	}
	return false
}

func kernelRelease() (string, error) {
	var uts unix.Utsname
	if err := unix.Uname(&uts); err != nil {
		return "", fmt.Errorf("uname: %w", err)
	}
	return string(bytes.TrimRight(uts.Release[:], "\x00")), nil
}
