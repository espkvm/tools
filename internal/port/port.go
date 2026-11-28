// SPDX-FileCopyrightText: 2026 Evgenij Spitsyn and ESP-KVM contributors
// SPDX-License-Identifier: Apache-2.0

// Package port finds ESP-KVM's serial port and opens it.
package port

import (
	"errors"
	"io"
	"strings"
	"time"

	"go.bug.st/serial"
)

// The USB IDs ESP-KVM uses when its serial port is on: 4013, or 4033 with the
// USB speaker on too.
const VID = "303A"

var PIDs = []string{"4013", "4033"}

// With a gamepad on, the whole device takes the pad's IDs, because Windows and
// Linux only drive the pad under them: a wired Xbox 360 pad, or HORI's Pokken
// pad. The real pads have no serial port, so a serial port under these IDs is
// ESP-KVM's.
var padIDs = [][2]string{{"045E", "028E"}, {"0F0D", "0092"}}

// ErrNotFound is returned when no ESP-KVM port is attached.
var ErrNotFound = errors.New("no ESP-KVM serial port found: in ESP-KVM's settings set \"Serial port over USB\" to \"ESP-KVM Tools\"")

// Find returns the name of ESP-KVM's port, like /dev/ttyACM0 or COM5.
func Find() (string, error) {
	ports, err := list()
	if err != nil {
		return "", err
	}
	for _, p := range ports {
		if ours(p.vid, p.pid) {
			return p.name, nil
		}
	}
	return "", ErrNotFound
}

func ours(vid, pid string) bool {
	if strings.EqualFold(vid, VID) {
		for _, p := range PIDs {
			if strings.EqualFold(pid, p) {
				return true
			}
		}
	}
	for _, id := range padIDs {
		if strings.EqualFold(vid, id[0]) && strings.EqualFold(pid, id[1]) {
			return true
		}
	}
	return false
}

type found struct{ name, vid, pid string }

// Open opens the port raw. The baud rate means nothing on a USB port, but
// some drivers want one.
func Open(name string) (io.ReadWriteCloser, error) {
	p, err := serial.Open(name, &serial.Mode{BaudRate: 115200})
	if err != nil {
		return nil, err
	}
	// DTR tells the device somebody is listening.
	_ = p.SetDTR(true)
	return p, nil
}

// Wait polls Find until a port turns up or stop is closed.
func Wait(stop <-chan struct{}, every time.Duration) (string, bool) {
	for {
		if name, err := Find(); err == nil {
			return name, true
		}
		select {
		case <-stop:
			return "", false
		case <-time.After(every):
		}
	}
}
