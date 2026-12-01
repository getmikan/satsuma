package apiv1

import "time"

// MaxProfileBytes is the largest profile the daemon accepts.
const MaxProfileBytes = 8 << 20

type ProfileInfo struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	SHA256    string    `json:"sha256"`
	SizeBytes int64     `json:"size_bytes"`
	UpdatedAt time.Time `json:"updated_at"`
	Active    bool      `json:"active"`
}

type ProfileList struct {
	Profiles List[ProfileInfo] `json:"profiles"`
}

type ProfileContent struct {
	Info    ProfileInfo `json:"info"`
	Content string      `json:"content"`
}

type ProfilePutParams struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

type IDParams struct {
	ID string `json:"id"`
}

type ValidateParams struct {
	Content string `json:"content"`
}

type ValidationResult struct {
	OK         bool   `json:"ok"`
	Output     string `json:"output"`
	DurationMS int64  `json:"duration_ms"`
}
