// Package apiv1 holds the Go side of the Satsuma IPC contract,
// proto/satsuma/v1/ipc_schema.json. The Kotlin side lives in app/core/model.
// Both must round-trip the golden fixtures in proto/satsuma/v1/fixtures.
//
// Rules for producers: JSON names are snake_case; arrays are never null (use
// List, which encodes nil as []); optional objects are pointers encoded as
// null; timestamps are time.Time in UTC.
package apiv1

import "encoding/json"

// APIVersion is the contract version reported in DaemonInfo.api_version.
const APIVersion = 1

// List is a JSON array that encodes a nil slice as [] instead of null.
type List[T any] []T

// MarshalJSON implements json.Marshaler.
func (l List[T]) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]T(l))
}
