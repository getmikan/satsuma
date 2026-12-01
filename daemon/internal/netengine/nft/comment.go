package nft

import (
	"bytes"

	"github.com/google/nftables/userdata"
)

const (
	// The kernel keeps at most 256 bytes of rule userdata; one comment TLV
	// spends two on its header and one on the terminating NUL.
	maxCommentLen    = 250
	truncationMarker = "..."
	tlvHeaderLen     = 2
)

// encodeComment stores the nft text of a rule as its comment, so Describe
// can show rules read back from the kernel without decompiling them.
func encodeComment(text string) []byte {
	return userdata.AppendString(nil, userdata.TypeComment, truncateComment(text))
}

func truncateComment(text string) string {
	if len(text) <= maxCommentLen {
		return text
	}
	return text[:maxCommentLen-len(truncationMarker)] + truncationMarker
}

// decodeComment reads the comment TLV without trusting the lengths: rules of
// a foreign table with the same name may carry anything.
func decodeComment(udata []byte) (string, bool) {
	for len(udata) >= tlvHeaderLen {
		typ, size := userdata.Type(udata[0]), int(udata[1])
		if len(udata) < tlvHeaderLen+size {
			return "", false
		}
		value := udata[tlvHeaderLen : tlvHeaderLen+size]
		if typ == userdata.TypeComment {
			return string(bytes.TrimSuffix(value, []byte{0})), true
		}
		udata = udata[tlvHeaderLen+size:]
	}
	return "", false
}
