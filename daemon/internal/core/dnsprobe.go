package core

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"
)

// The probe asks for localhost, which Citrus answers from its built-in hosts
// entry: the probe proves the listener works without needing an upstream.
const (
	probeName        = "localhost."
	dnsHeaderLen     = 12
	dnsFlagRD        = 0x0100
	dnsFlagQR        = 0x8000
	dnsTypeA         = 1
	dnsClassIN       = 1
	probeTimeout     = time.Second
	maxDNSPacketSize = 512
)

var errBadDNSAnswer = errors.New("not an answer to the probe")

// probeDNS sends one query to addr over UDP and accepts any well-formed
// answer to it, whatever its rcode.
func probeDNS(ctx context.Context, addr string) error {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "udp", addr)
	if err != nil {
		return fmt.Errorf("dial dns %s: %w", addr, err)
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return fmt.Errorf("dns deadline: %w", err)
		}
	}
	id, query, err := newProbeQuery()
	if err != nil {
		return err
	}
	if _, err := conn.Write(query); err != nil {
		return fmt.Errorf("send dns probe: %w", err)
	}
	buf := make([]byte, maxDNSPacketSize)
	n, err := conn.Read(buf)
	if err != nil {
		return fmt.Errorf("read dns probe answer: %w", err)
	}
	return checkProbeAnswer(buf[:n], id)
}

// newProbeQuery builds an A query for probeName with a random id.
func newProbeQuery() (uint16, []byte, error) {
	var idBytes [2]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return 0, nil, fmt.Errorf("dns probe id: %w", err)
	}
	id := binary.BigEndian.Uint16(idBytes[:])
	packet := make([]byte, dnsHeaderLen)
	binary.BigEndian.PutUint16(packet[0:], id)
	binary.BigEndian.PutUint16(packet[2:], dnsFlagRD)
	binary.BigEndian.PutUint16(packet[4:], 1) // one question
	packet = appendName(packet, probeName)
	packet = binary.BigEndian.AppendUint16(packet, dnsTypeA)
	packet = binary.BigEndian.AppendUint16(packet, dnsClassIN)
	return id, packet, nil
}

// appendName encodes a dot-terminated name as DNS labels.
func appendName(packet []byte, name string) []byte {
	start := 0
	for i := 0; i < len(name); i++ {
		if name[i] != '.' {
			continue
		}
		if i > start {
			packet = append(packet, byte(i-start))
			packet = append(packet, name[start:i]...)
		}
		start = i + 1
	}
	return append(packet, 0)
}

func checkProbeAnswer(answer []byte, id uint16) error {
	if len(answer) < dnsHeaderLen {
		return errBadDNSAnswer
	}
	if binary.BigEndian.Uint16(answer[0:]) != id || binary.BigEndian.Uint16(answer[2:])&dnsFlagQR == 0 {
		return errBadDNSAnswer
	}
	return nil
}
