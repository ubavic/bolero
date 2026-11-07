// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

import "go/constant"

// A PropertyTarget tells what a static property is attached to.
type PropertyTarget int

const (
	TypeProperty  PropertyTarget = iota // the struct or enum type
	FieldProperty                       // a field of the struct type
	ValueProperty                       // a value of the enum type
)

// A Property is a static property declared in a Bolero source file, on
// a package-level struct or enum type, on one of its fields, or on one
// of its values.
type Property struct {
	Target PropertyTarget
	Member string         // the field or enum value; empty for a TypeProperty
	Name   string         // the property name
	Value  constant.Value // the property value
	Type   Type           // the type of the value; an untyped basic type for an untyped constant
}

// Properties returns the static properties of the type that tn declares,
// of its fields and of its values: first the properties of the type, then
// those of each field in field order, then those of each enum value in
// value order. The properties of one declaration are in declaration order.
func Properties(tn *TypeName) []Property {
	pkg := tn.Pkg()
	if pkg == nil || pkg.bolero == nil || pkg.bolero.props == nil {
		return nil
	}
	b := pkg.bolero
	var list []Property
	add := func(target PropertyTarget, on propOn, member string) {
		for _, p := range b.getProps(tn, on, member) {
			list = append(list, Property{target, member, p.name, p.val, p.typ})
		}
	}
	add(TypeProperty, propType, "")
	if s, ok := tn.Type().Underlying().(*Struct); ok {
		for f := range s.Fields() {
			add(FieldProperty, propField, f.Name())
		}
	}
	for _, v := range EnumValues(tn) {
		add(ValueProperty, propValue, v)
	}
	return list
}

// AddProperty records the static property p of the type that tn declares,
// after the properties already recorded for the same declaration.
//
// The type checker records properties for the packages it checks.
// Importers call AddProperty for the type names they create from export
// data, before the package is used; it must not be called concurrently
// with other uses of the package.
func AddProperty(tn *TypeName, p Property) {
	var on propOn
	switch p.Target {
	case TypeProperty:
		on = propType
	case FieldProperty:
		on = propField
	case ValueProperty:
		on = propValue
	default:
		panic("invalid PropertyTarget")
	}
	b := tn.Pkg().boleroInfo()
	b.setProps(tn, on, p.Member, append(b.getProps(tn, on, p.Member), property{p.Name, p.Value, p.Type}))
}
