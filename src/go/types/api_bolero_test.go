// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	. "go/types"
)

// checkBoleroFiles type-checks the named sources as package p.
func checkBoleroFiles(t *testing.T, sources map[string]string) *Package {
	t.Helper()
	fset := token.NewFileSet()
	var files []*ast.File
	for name, src := range sources {
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	var conf Config
	pkg, err := conf.Check("p", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func TestIsBoleroDecl(t *testing.T) {
	pkg := checkBoleroFiles(t, map[string]string{
		"a.go": "package p; type T int; func G() {}",
		"b.bo": "package p; func B() {}; func (T) M() {}",
	})
	scope := pkg.Scope()
	for name, want := range map[string]bool{"T": false, "G": false, "B": true} {
		if got := IsBoleroDecl(scope.Lookup(name)); got != want {
			t.Errorf("IsBoleroDecl(%s) = %v, want %v", name, got, want)
		}
	}
	m, _, _ := LookupFieldOrMethod(scope.Lookup("T").Type(), false, pkg, "M")
	if !IsBoleroDecl(m) {
		t.Errorf("IsBoleroDecl(T.M) = false, want true")
	}

	imported := NewPackage("q", "q")
	f := NewFunc(token.NoPos, imported, "F", NewSignatureType(nil, nil, nil, nil, nil, false))
	imported.Scope().Insert(f)
	if IsBoleroDecl(f) {
		t.Errorf("IsBoleroDecl(F) = true before MarkBoleroDecl")
	}
	MarkBoleroDecl(f)
	if !IsBoleroDecl(f) {
		t.Errorf("IsBoleroDecl(F) = false after MarkBoleroDecl")
	}
}
