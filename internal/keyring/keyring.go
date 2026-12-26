// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package keyring keeps the password of the user in the keyring of the desktop, through the Secret
// Service that GNOME Keyring, KWallet and KeePassXC offer over D-Bus.
package keyring

import (
	"errors"
	"fmt"
	"time"

	"github.com/zalando/go-keyring"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrNotStored indicates that the keyring has no password under the name.
	ErrNotStored sentinelError = "no password is stored in the keyring; run: sudomcp password set"
	// ErrUnavailable indicates that the keyring is missing, locked or did not answer.
	ErrUnavailable sentinelError = "the keyring cannot be used"

	account = "sudo"
	// answerTimeout leaves time to unlock the keyring in the prompt of the desktop.
	answerTimeout = 60 * time.Second
)

// Get returns the password stored under name.
func Get(name string) (string, error) {
	return within(answerTimeout, func() (string, error) { return keyring.Get(name, account) })
}

// Set stores the password under name and replaces the one that was there.
func Set(name, password string) error {
	_, err := within(answerTimeout, func() (string, error) {
		return "", keyring.Set(name, account, password)
	})

	return err
}

// Delete removes the password stored under name.
func Delete(name string) error {
	_, err := within(answerTimeout, func() (string, error) {
		return "", keyring.Delete(name, account)
	})

	return err
}

type answer struct {
	err   error
	value string
}

// within gives up on a keyring that does not answer, such as one whose prompt nobody sees.
func within(limit time.Duration, ask func() (string, error)) (string, error) {
	answers := make(chan answer, 1)

	go func() {
		value, err := ask()
		answers <- answer{value: value, err: err}
	}()

	select {
	case got := <-answers:
		return got.value, classify(got.err)
	case <-time.After(limit):
		return "", fmt.Errorf("%w: no answer within %s", ErrUnavailable, limit)
	}
}

func classify(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, keyring.ErrNotFound) {
		return ErrNotStored
	}

	return fmt.Errorf("%w: %w", ErrUnavailable, err)
}
