// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

import "slices"

// EnumValues returns the names of the values of the enum type that tn
// declares, in declaration order. The value with index i is the constant
// i of the enum type. EnumValues returns nil if tn does not declare an
// enum type.
func EnumValues(tn *TypeName) []string {
	pkg := tn.Pkg()
	if pkg == nil || pkg.bolero == nil {
		return nil
	}
	if info := pkg.bolero.enums[tn]; info != nil {
		return slices.Clone(info.names)
	}
	return nil
}

// SetEnumValues records that tn, whose underlying type is int, declares
// an enum type with the given values. Their constants (see [EnumConsts])
// are at tn's position; [SetEnumConsts] records where they are declared.
//
// The type checker records this for the packages it checks. Importers
// call SetEnumValues for the type names they create from export data,
// before the package is used; it must not be called concurrently with
// other uses of the package.
func SetEnumValues(tn *TypeName, names []string) {
	setEnumValues(tn, slices.Clone(names))
}

// EnumConsts returns the constants denoting the values of the enum type
// that tn declares, in declaration order: the constant with index i has
// the value i. EnumConsts returns nil if tn does not declare an enum type.
//
// The constants belong to no scope: they are only accessible through
// their type, as in Color::Red. In a checked package, [Info.Defs] maps the
// identifiers declaring them to the constants, and [Info.Uses] the
// identifiers denoting them, such as Red in Color::Red.
func EnumConsts(tn *TypeName) []*Const {
	pkg := tn.Pkg()
	if pkg == nil || pkg.bolero == nil {
		return nil
	}
	if info := pkg.bolero.enums[tn]; info != nil {
		return slices.Clone(info.consts)
	}
	return nil
}

// SetEnumConsts is like [SetEnumValues], for importers that know where
// the values are declared. The constant consts[i] must have the type of
// tn and the value i, and must not be in any scope.
func SetEnumConsts(tn *TypeName, consts []*Const) {
	setEnumConsts(tn, slices.Clone(consts))
}
