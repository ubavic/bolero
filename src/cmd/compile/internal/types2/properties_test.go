// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types2_test

import (
	"testing"

	. "cmd/compile/internal/types2"
)

func TestPropertyUses(t *testing.T) {
	pkg, f, info := checkBoleroInfo(t, `package p

import "bolero/meta"

type Color enum {
	Red { Label: "red" }
}

type Person struct {
	Name string { MaxLength: 50 }
}

const (
	label = Color::Red@Label
	max   = Person::Name@MaxLength
)

var name meta.Field[Person, string] = Person::Name
`)
	red := EnumConsts(pkg.Scope().Lookup("Color").(*TypeName))[0]
	if uses := namesNamed(f, "Red"); len(uses) != 2 || info.Uses[uses[1]] != red {
		t.Errorf("Uses[Red] in Color::Red@Label = %v, want %v", info.Uses[uses[len(uses)-1]], red)
	}
	field := pkg.Scope().Lookup("Person").Type().Underlying().(*Struct).Field(0)
	names := namesNamed(f, "Name")
	if len(names) != 3 {
		t.Fatalf("found %d names Name, want 3", len(names))
	}
	for _, use := range names[1:] {
		if info.Uses[use] != field {
			t.Errorf("Uses[Name] at %v = %v, want %v", use.Pos(), info.Uses[use], field)
		}
	}
}
