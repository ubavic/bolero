// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types_test

import (
	"fmt"
	"go/constant"
	"go/token"
	"slices"
	"testing"

	. "go/types"
)

func TestProperties(t *testing.T) {
	pkg := checkBoleroFiles(t, map[string]string{
		"a.bo": `package p

type Status enum {
	Active { Label: "Active" }
	Archived { Hidden }
} { Label: "Status" }

type Person struct {
	Name  string { Required, MaxLength: 50 }
	State Status { Default: Status::Active }
} { Table: "people" }
`,
	})
	format := func(list []Property) []string {
		var out []string
		for _, p := range list {
			out = append(out, fmt.Sprintf("%d %s %s=%s %s", p.Target, p.Member, p.Name, p.Value, p.Type))
		}
		return out
	}
	for name, want := range map[string][]string{
		"Status": {
			`0  Label="Status" untyped string`,
			`2 Active Label="Active" untyped string`,
			`2 Archived Hidden=true untyped bool`,
		},
		"Person": {
			`0  Table="people" untyped string`,
			`1 Name Required=true untyped bool`,
			`1 Name MaxLength=50 untyped int`,
			`1 State Default=0 p.Status`,
		},
	} {
		got := format(Properties(pkg.Scope().Lookup(name).(*TypeName)))
		if !slices.Equal(got, want) {
			t.Errorf("Properties(%s) =\n%q\nwant\n%q", name, got, want)
		}
	}

	imported := NewPackage("q", "q")
	tn := NewTypeName(token.NoPos, imported, "Doc", nil)
	NewNamed(tn, NewStruct([]*Var{NewField(token.NoPos, imported, "Title", Typ[String], false)}, nil), nil)
	imported.Scope().Insert(tn)
	AddProperty(tn, Property{Target: FieldProperty, Member: "Title", Name: "MaxLength", Value: constant.MakeInt64(80), Type: Typ[UntypedInt]})
	AddProperty(tn, Property{Target: TypeProperty, Name: "Table", Value: constant.MakeString("docs"), Type: Typ[UntypedString]})
	if got, want := format(Properties(tn)), []string{`0  Table="docs" untyped string`, `1 Title MaxLength=80 untyped int`}; !slices.Equal(got, want) {
		t.Errorf("Properties(Doc) = %q, want %q", got, want)
	}
}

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
	if uses := identsNamed(f, "Red"); len(uses) != 2 || info.Uses[uses[1]] != red {
		t.Errorf("Uses[Red] in Color::Red@Label = %v, want %v", info.Uses[uses[len(uses)-1]], red)
	}
	field := pkg.Scope().Lookup("Person").Type().Underlying().(*Struct).Field(0)
	names := identsNamed(f, "Name")
	if len(names) != 3 {
		t.Fatalf("found %d identifiers Name, want 3", len(names))
	}
	for _, use := range names[1:] {
		if info.Uses[use] != field {
			t.Errorf("Uses[Name] at %v = %v, want %v", use.Pos(), info.Uses[use], field)
		}
	}
}
