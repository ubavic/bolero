// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

// IsBoleroDecl reports whether obj, a package-level object or a method,
// is declared in a Bolero source file. Go source files cannot use such
// objects.
func IsBoleroDecl(obj Object) bool {
	return isBolero(obj)
}

// MarkBoleroDecl records that obj, a package-level object or a method of
// a package-level type, is declared in a Bolero source file.
//
// The type checker records this for the packages it checks. Importers
// call MarkBoleroDecl for the objects they create from export data,
// before the package is used; it must not be called concurrently with
// other uses of the package.
func MarkBoleroDecl(obj Object) {
	markBolero(obj)
}
