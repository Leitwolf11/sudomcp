// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package validation_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

func TestValidateKeyringName(t *testing.T) {
	t.Parallel()

	longest := strings.Repeat("a", validation.MaxKeyringNameBytes)
	for _, name := range []string{"sudomcp", "Work.laptop_2-a", longest} {
		if err := validation.ValidateKeyringName(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}

	for _, name := range []string{"", "a b", "a/b", "ş", "a\n", longest + "a"} {
		if err := validation.ValidateKeyringName(name); !errors.Is(
			err, validation.ErrInvalidKeyringName,
		) {
			t.Errorf("%q was accepted: %v", name, err)
		}
	}
}
