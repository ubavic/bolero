// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types_test

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"slices"
	"testing"

	. "go/types"
)

func TestEnumValues(t *testing.T) {
	pkg := checkBoleroFiles(t, map[string]string{
		"a.bo": "package p; type Color enum { Red; Green; Blue }; type Plain int",
	})
	color := pkg.Scope().Lookup("Color").(*TypeName)
	if got, want := EnumValues(color), []string{"Red", "Green", "Blue"}; !slices.Equal(got, want) {
		t.Errorf("EnumValues(Color) = %v, want %v", got, want)
	}
	if got := EnumValues(pkg.Scope().Lookup("Plain").(*TypeName)); got != nil {
		t.Errorf("EnumValues(Plain) = %v, want nil", got)
	}

	imported := NewPackage("q", "q")
	tn := NewTypeName(token.NoPos, imported, "Size", nil)
	NewNamed(tn, Typ[Int], nil)
	imported.Scope().Insert(tn)
	SetEnumValues(tn, []string{"Small", "Large"})
	if got, want := EnumValues(tn), []string{"Small", "Large"}; !slices.Equal(got, want) {
		t.Errorf("EnumValues(Size) = %v, want %v", got, want)
	}
}

// checkBoleroInfo type-checks src as the Bolero file a.bo and returns the
// package, its syntax and the recorded information.
func checkBoleroInfo(t *testing.T, src string) (*Package, *ast.File, *Info) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.bo", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := Config{Importer: importer.Default()}
	info := &Info{Defs: make(map[*ast.Ident]Object), Uses: make(map[*ast.Ident]Object)}
	pkg, err := conf.Check("p", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return pkg, f, info
}

// identsNamed returns the identifiers named name in f, in source order.
func identsNamed(f *ast.File, name string) []*ast.Ident {
	var idents []*ast.Ident
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			idents = append(idents, id)
		}
		return true
	})
	return idents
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
		if c.Name() != name || c.Pkg() != pkg || c.Parent() != nil || !Identical(c.Type(), color.Type()) || c.Val().String() != fmt.Sprint(i) {
			t.Errorf("EnumConsts(Color)[%d] = %v (parent %v), want const %s Color = %d without parent", i, c, c.Parent(), name, i)
		}
		if def := identsNamed(f, name)[0]; info.Defs[def] != c || c.Pos() != def.Pos() {
			t.Errorf("Defs[%s] = %v at %v, want the constant at %v", name, info.Defs[def], c.Pos(), def.Pos())
		}
	}
	green := identsNamed(f, "Green")
	if len(green) != 2 || info.Uses[green[1]] != consts[1] {
		t.Errorf("Uses[Green] in Color::Green = %v, want %v", info.Uses[green[len(green)-1]], consts[1])
	}

	imported := NewPackage("q", "q")
	tn := NewTypeName(token.NoPos, imported, "Size", nil)
	NewNamed(tn, Typ[Int], nil)
	imported.Scope().Insert(tn)
	small := NewConst(token.Pos(10), imported, "Small", tn.Type(), constant.MakeInt64(0))
	SetEnumConsts(tn, []*Const{small})
	if got := EnumConsts(tn); len(got) != 1 || got[0] != small {
		t.Errorf("EnumConsts(Size) = %v, want [%v]", got, small)
	}
	if got, want := EnumValues(tn), []string{"Small"}; !slices.Equal(got, want) {
		t.Errorf("EnumValues(Size) = %v, want %v", got, want)
	}
}
