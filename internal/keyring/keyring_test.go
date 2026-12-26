// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package keyring_test

import (
	"errors"
	"testing"

	mock "github.com/zalando/go-keyring"

	"github.com/leitwolf11/sudomcp/internal/keyring"
)

//nolint:paralleltest // The mock replaces the keyring of the whole process.
func TestStoreReadAndDelete(t *testing.T) {
	mock.MockInit()
	t.Cleanup(mock.MockRestore)

	if _, err := keyring.Get("sudomcp"); !errors.Is(err, keyring.ErrNotStored) {
		t.Fatalf("empty keyring: %v", err)
	}

	if err := keyring.Set("sudomcp", "placeholder"); err != nil {
		t.Fatalf("set: %v", err)
	}

	if got, err := keyring.Get("sudomcp"); err != nil || got != "placeholder" {
		t.Fatalf("get: %v", err)
	}

	if err := keyring.Delete("sudomcp"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

//nolint:paralleltest // The mock replaces the keyring of the whole process.
func TestBrokenKeyring(t *testing.T) {
	mock.MockInitWithError(errors.New("no bus")) //nolint:err113 // A made-up cause.
	t.Cleanup(mock.MockRestore)

	if _, err := keyring.Get("sudomcp"); !errors.Is(err, keyring.ErrUnavailable) {
		t.Fatalf("broken keyring: %v", err)
	}
}
