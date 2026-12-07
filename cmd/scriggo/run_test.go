// Copyright 2021 The Scriggo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"reflect"
	"sort"
	"testing"

	"github.com/open2b/scriggo/native"
)

var parseConstantsTests = []struct {
	constants    string
	declarations native.Declarations
	err          string
}{
	{"", nil, ""},
	{`t1=false`, native.Declarations{"t1": native.UntypedBooleanConst(false)}, ""},
	{`t2=true`, native.Declarations{"t2": native.UntypedBooleanConst(true)}, ""},
	{` t3 = true `, native.Declarations{"t3": native.UntypedBooleanConst(true)}, ""},
	{"t4=true\tt5=false", native.Declarations{
		"t4": native.UntypedBooleanConst(true),
		"t5": native.UntypedBooleanConst(false),
	}, ""},
	{`t6=false t7=true`, native.Declarations{
		"t6": native.UntypedBooleanConst(false),
		"t7": native.UntypedBooleanConst(true),
	}, ""},
	{`s1=""`, native.Declarations{"s1": native.UntypedStringConst("")}, ""},
	{`s2="foo boo"`, native.Declarations{"s2": native.UntypedStringConst(`foo boo`)}, ""},
	{`s3="\"foo boo\" \\"`, native.Declarations{"s3": native.UntypedStringConst(`"foo boo" \`)}, ""},
	{"s4=``", native.Declarations{"s4": native.UntypedStringConst("")}, ""},
	{"s5=`foo boo`", native.Declarations{"s5": native.UntypedStringConst("foo boo")}, ""},
	{`s6="true"`, native.Declarations{"s6": native.UntypedStringConst("true")}, ""},
	{`n1=5`, native.Declarations{"n1": native.UntypedNumericConst(`5`)}, ""},
	{`n2=23.89`, native.Declarations{"n2": native.UntypedNumericConst(`23.89`)}, ""},
	{` a =  1 `, native.Declarations{"a": native.UntypedNumericConst(`1`)}, ""},
	{` b  = "foo" `, native.Declarations{"b": native.UntypedStringConst(`foo`)}, ""},
	{"c = \"foo\" d= `boo` e =6 f= false g=true", native.Declarations{
		"c": native.UntypedStringConst(`foo`),
		"d": native.UntypedStringConst(`boo`),
		"e": native.UntypedNumericConst("6"),
		"f": native.UntypedBooleanConst(false),
		"g": native.UntypedBooleanConst(true),
	}, ""},
	{`h=1 h=true`, native.Declarations{"h": native.UntypedBooleanConst(true)}, ""},
	{`a`, nil, "missing constant value"},
	{`a=`, nil, "constant a has no value"},
	{`a= `, nil, "constant a has no value"},
	{`a=1 b=`, nil, "constant b has no value"},
	{`a=truex`, nil, "constant a has an invalid value"},
	{`a="foo`, nil, "constant a has an invalid value"},
	{`a=foo`, nil, "constant a has an invalid value"},
	{`=1`, nil, "constant name  cannot be used as identifier"},
	{`_=1`, nil, "constant name _ cannot be used as identifier"},
	{`1a=1`, nil, "constant name 1a cannot be used as identifier"},
	{`true=1`, nil, "constant name true cannot be used as identifier"},
	{`func=1`, nil, "constant name func cannot be used as identifier"},
}

// TestParseConstants tests the parseConstants function.
func TestParseConstants(t *testing.T) {
	for _, test := range parseConstantsTests {
		t.Run(test.constants, func(t *testing.T) {
			decls := native.Declarations{}
			err := parseConstants(test.constants, decls)
			if err != nil {
				if test.err == "" {
					t.Fatalf("unexpected error: %s", err)
				}
				if err.Error() != test.err {
					t.Fatalf("expected error %q, got %q", test.err, err)
				}
				return
			}
			if test.err != "" {
				t.Fatalf("expected error %q, got no error", test.err)
			}
			checkDeclarations(t, test.declarations, decls)
		})
	}
}

// TestParseConstantsMultipleFlags tests that, as with the build, run and serve
// commands, constants passed with multiple -const flags are all collected.
func TestParseConstantsMultipleFlags(t *testing.T) {
	flags := []string{`a=1 e=2`, `b="foo" c=true`, `d=false`, `a=true`}
	decls := native.Declarations{}
	for _, f := range flags {
		if err := parseConstants(f, decls); err != nil {
			t.Fatalf("unexpected error parsing %q: %s", f, err)
		}
	}
	checkDeclarations(t, native.Declarations{
		"a": native.UntypedBooleanConst(true),
		"b": native.UntypedStringConst("foo"),
		"c": native.UntypedBooleanConst(true),
		"d": native.UntypedBooleanConst(false),
		"e": native.UntypedNumericConst("2"),
	}, decls)
}

// checkDeclarations checks that got contains exactly the declarations in
// expected, with the same types and values.
func checkDeclarations(t *testing.T, expected, got native.Declarations) {
	t.Helper()
	for name, e := range expected {
		g, ok := got[name]
		if !ok {
			t.Fatalf("missing constant %s", name)
		}
		if et, gt := reflect.TypeOf(e), reflect.TypeOf(g); et != gt {
			t.Fatalf("expected type %s for constant %s, got %s", et, name, gt)
		}
		if !reflect.DeepEqual(e, g) {
			t.Fatalf("expected %#v for constant %s, got %#v", e, name, g)
		}
	}
	if len(got) > len(expected) {
		var names []string
		for name := range got {
			if _, ok := expected[name]; !ok {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		t.Fatalf("unexpected constant %s", names[0])
	}
}
