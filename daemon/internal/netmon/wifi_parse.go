package netmon

import (
	"bufio"
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// WifiIdentity is the network the Wi-Fi station is connected to.
type WifiIdentity struct {
	SSID  string
	BSSID string
}

const (
	primaryHeader   = "==== Primary ClientModeManager instance ===="
	instanceHeader  = "==== "
	statusInfoLine  = "WifiInfo: "
	dumpsysInfoLine = "mWifiInfo "
	completedState  = "COMPLETED"
	unknownSSID     = "<unknown ssid>"
	// redactedBSSID is what the framework prints instead of a real BSSID to
	// callers without location access.
	redactedBSSID = "02:00:00:00:00:00"
	zeroBSSID     = "00:00:00:00:00:00"
)

// parseWifiStatus reads "cmd wifi status" (Android 12+): the WifiInfo line of
// the primary client mode manager while its supplicant is COMPLETED.
func parseWifiStatus(output string) (WifiIdentity, bool) {
	inPrimary := !strings.Contains(output, primaryHeader)
	scanner := bufio.NewScanner(strings.NewReader(output))
	scanner.Buffer(nil, maxOutputLine)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, instanceHeader) {
			inPrimary = line == primaryHeader
			continue
		}
		if inPrimary && strings.HasPrefix(line, statusInfoLine) {
			return parseWifiInfo(strings.TrimPrefix(line, statusInfoLine))
		}
	}
	return WifiIdentity{}, false
}

// parseDumpsysWifi reads "dumpsys wifi": the first mWifiInfo line of a
// connected client mode manager.
func parseDumpsysWifi(output string) (WifiIdentity, bool) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	scanner.Buffer(nil, maxOutputLine)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, dumpsysInfoLine) {
			continue
		}
		if identity, ok := parseWifiInfo(strings.TrimPrefix(line, dumpsysInfoLine)); ok {
			return identity, true
		}
	}
	return WifiIdentity{}, false
}

const (
	ssidField     = "SSID: "
	bssidField    = ", BSSID: "
	quotedSSIDEnd = `"` + bssidField
	stateField    = ", Supplicant state: "
)

// parseWifiInfo reads WifiInfo.toString(): "SSID: <ssid>, BSSID: <mac>, ...,
// Supplicant state: COMPLETED, ...". The SSID is chosen by whoever runs the
// access point and may itself hold `", BSSID: ` with a MAC, or a fake
// supplicant state, so the BSSID is taken where a real SSID can end and the
// state from its own field after the BSSID.
func parseWifiInfo(info string) (WifiIdentity, bool) {
	rest, ok := strings.CutPrefix(info, ssidField)
	if !ok {
		return WifiIdentity{}, false
	}
	ssid, rest, ok := cutSSID(rest)
	if !ok {
		return WifiIdentity{}, false
	}
	bssid, afterBSSID, _ := strings.Cut(rest, ",")
	bssid = strings.ToLower(strings.TrimSpace(bssid))
	if !apiv1.BSSIDRE.MatchString(bssid) || bssid == redactedBSSID || bssid == zeroBSSID {
		return WifiIdentity{}, false
	}
	if supplicantState(afterBSSID) != completedState {
		return WifiIdentity{}, false
	}
	return WifiIdentity{SSID: ssid, BSSID: bssid}, true
}

// supplicantState is the value of the first state field after the BSSID;
// the SSID, which comes before it, cannot fake one.
func supplicantState(afterBSSID string) string {
	_, value, found := strings.Cut(","+afterBSSID, stateField)
	if !found {
		return ""
	}
	state, _, _ := strings.Cut(value, ",")
	return strings.TrimSpace(state)
}

// cutSSID returns the SSID and the text after `, BSSID: `. A quoted SSID
// ends at the last `", BSSID: ` that can still close it: an SSID has at most
// 32 bytes, so a separator further on belongs to later fields, such as the
// SSID that some releases print again at the end of the line.
func cutSSID(s string) (ssid, rest string, ok bool) {
	if strings.HasPrefix(s, `"`) {
		window := s[:min(len(s), 1+apiv1.MaxSSIDBytes+len(quotedSSIDEnd))]
		end := strings.LastIndex(window, quotedSSIDEnd)
		if end < 1 {
			return "", "", false
		}
		return s[1:end], s[end+len(quotedSSIDEnd):], true
	}
	raw, rest, ok := strings.Cut(s, bssidField)
	if !ok {
		return "", "", false
	}
	if raw == unknownSSID {
		return "", rest, true
	}
	decoded, err := hex.DecodeString(raw)
	if err != nil || !utf8.Valid(decoded) {
		// Not representable in the contract's UTF-8 field.
		return "", rest, true
	}
	return string(decoded), rest, true
}
