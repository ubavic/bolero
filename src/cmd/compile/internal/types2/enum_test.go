// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types2_test

import (
	"cmd/compile/internal/syntax"
	"strings"
	"testing"

	. "cmd/compile/internal/types2"
)

// checkBoleroInfo type-checks src as the Bolero file a.bo and returns the
// package, its syntax and the recorded information.
func checkBoleroInfo(t *testing.T, src string) (*Package, *syntax.File, *Info) {
	t.Helper()
	f, err := syntax.Parse(syntax.NewFileBase("a.bo"), strings.NewReader(src), nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := Config{Importer: defaultImporter()}
	info := &Info{Defs: make(map[*syntax.Name]Object), Uses: make(map[*syntax.Name]Object)}
	pkg, err := conf.Check("p", []*syntax.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return pkg, f, info
}

// namesNamed returns the names with value name in f, in source order.
func namesNamed(f *syntax.File, name string) []*syntax.Name {
	var names []*syntax.Name
	syntax.Inspect(f, func(n syntax.Node) bool {
		if id, ok := n.(*syntax.Name); ok && id.Value == name {
			names = append(names, id)
		}
		return true
	})
	return names
}

func TestEnumConsts(t *testing.T) {
	pkg, f, info := checkBoleroInfo(t, `package p

type Color enum {
	Red
	Green
}

var c = Color::Green
`)
	color := pkg.Scope().Lookup("Color").(*TypeName)
	consts := EnumConsts(color)
	if len(consts) != 2 {
		t.Fatalf("EnumConsts(Color) = %v, want 2 constants", consts)
	}
	for i, name := range []string{"Red", "Green"} {
		c := consts[i]
		if c.Name() != name || c.Parent() != nil || !Identical(c.Type(), color.Type()) {
			t.Errorf("EnumConsts(Color)[%d] = %v, want const %s Color without parent", i, c, name)
		}
		if def := namesNamed(f, name)[0]; info.Defs[def] != c || c.Pos() != def.Pos() {
			t.Errorf("Defs[%s] = %v, want %v", name, info.Defs[def], c)
		}
	}
	green := namesNamed(f, "Green")
	if len(green) != 2 || info.Uses[green[1]] != consts[1] {
		t.Errorf("Uses[Green] in Color::Green = %v, want %v", info.Uses[green[len(green)-1]], consts[1])
	}
}
