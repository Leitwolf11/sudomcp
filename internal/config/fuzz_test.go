// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config_test

import (
	"testing"

	"github.com/leitwolf11/sudomcp/internal/config"
)

func FuzzParseJSON(f *testing.F) {
	f.Add([]byte(`{"password":"example"}`))
	f.Add([]byte(`{"password":"Environment(SUDO_PASSWORD)","sudo":"/usr/bin/sudo"}`))
	f.Add([]byte(`{"password":"a","password":"b"}`))
	f.Add([]byte(`{"unknown":"x"}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, err := config.ParseJSON(data)
		if len(data) == 0 && err == nil {
			t.Fatal("expected error for empty JSON payload")
		}
	})
}

func FuzzLoad(f *testing.F) {
	f.Add(`{"password":"Keyring(sudomcp)"}`)
	f.Add(`{"password":"Keyring("}`)
	f.Add(`{"password":"Environment(TEST_PASS)","timeout":"5m"}`)
	f.Add(`{"password":"Environment(INVALID-NAME)"}`)
	f.Add(`{"timeout":"-1s"}`)

	f.Fuzz(func(t *testing.T, payload string) {
		loaded, err := config.Load(fakeValidSystem(payload))
		if err == nil && (loaded.SudoPath == "" || len(loaded.Password.Bytes()) == 0) {
			t.Fatalf("incomplete configuration accepted for %q", payload)
		}
	})
}
