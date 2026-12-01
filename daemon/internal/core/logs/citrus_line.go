package logs

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// citrusJSONLine is a line of Citrus with log-format: json (logrus
// JSONFormatter).
type citrusJSONLine struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
	Time  string `json:"time"`
}

// ParseCitrusLine turns one line of Citrus output into a log line. Citrus
// prints JSON once the runtime config is applied, logrus text before that
// (and for "citrus -t"), and Go runtime panics as plain text on stderr; the
// fallback level is the one of the stream the line came from.
func ParseCitrusLine(raw string, fallback apiv1.LogLevel, now time.Time) apiv1.LogLine {
	line := apiv1.LogLine{Time: now.UTC(), Level: fallback, Source: apiv1.SourceCitrus, Message: raw}
	if strings.HasPrefix(raw, "{") {
		var parsed citrusJSONLine
		if json.Unmarshal([]byte(raw), &parsed) == nil && parsed.Msg != "" {
			return withFields(line, parsed.Level, parsed.Msg, parsed.Time)
		}
	}
	if fields := parseLogfmt(raw); fields["msg"] != "" {
		return withFields(line, fields["level"], fields["msg"], fields["time"])
	}
	return line
}

func withFields(line apiv1.LogLine, level, msg, stamp string) apiv1.LogLine {
	line.Message = msg
	if parsed, ok := mapLevel(level); ok {
		line.Level = parsed
	}
	if t, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
		line.Time = t.UTC()
	}
	return line
}

// mapLevel maps logrus level names to the contract's levels.
func mapLevel(level string) (apiv1.LogLevel, bool) {
	switch strings.ToLower(level) {
	case "trace", "debug":
		return apiv1.LogDebug, true
	case "info":
		return apiv1.LogInfo, true
	case "warn", "warning":
		return apiv1.LogWarning, true
	case "error", "fatal", "panic":
		return apiv1.LogError, true
	}
	return "", false
}

// parseLogfmt reads logrus text output: key=value pairs where a value with
// spaces or quotes is a Go-quoted string. Anything malformed ends the scan.
func parseLogfmt(raw string) map[string]string {
	fields := map[string]string{}
	rest := strings.TrimSpace(raw)
	for rest != "" {
		key, after, ok := strings.Cut(rest, "=")
		if !ok || key == "" || strings.ContainsAny(key, " \"") {
			return fields
		}
		value, remaining, ok := cutLogfmtValue(after)
		if !ok {
			return fields
		}
		fields[key] = value
		rest = strings.TrimLeft(remaining, " ")
	}
	return fields
}

func cutLogfmtValue(s string) (value, rest string, ok bool) {
	if !strings.HasPrefix(s, `"`) {
		value, rest, _ = strings.Cut(s, " ")
		return value, rest, true
	}
	quoted, err := strconv.QuotedPrefix(s)
	if err != nil {
		return "", "", false
	}
	value, err = strconv.Unquote(quoted)
	if err != nil {
		return "", "", false
	}
	return value, s[len(quoted):], true
}
