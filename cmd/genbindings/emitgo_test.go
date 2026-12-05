package main

import (
	"strings"
	"testing"
)

// TestQListNoFixedSizeCast verifies the fix for issue #365: QList conversions
// must not go via a fixed-size (*[0xffff]T) array, which panics for lists
// with more than 65535 elements.
func TestQListNoFixedSizeCast(t *testing.T) {
	gfs := goFileState{imports: map[string]struct{}{}}

	list := CppParameter{ParameterType: "QList<int>", ParameterName: "vals"}

	preamble, _ := gfs.emitParameterGo2CABIForwarding(list, true)
	afterword := gfs.emitCabiToGo("return ", list, "C.foo()")

	for _, src := range []string{preamble, afterword} {
		if strings.Contains(src, "0xffff") {
			t.Fatalf("QList conversion uses a fixed-size array cast:\n%s", src)
		}
		if !strings.Contains(src, "unsafe.Slice(") {
			t.Fatalf("QList conversion does not use unsafe.Slice:\n%s", src)
		}
	}
}

func TestQIODeviceWriteDataUsesLength(t *testing.T) {
	header := CppParsedHeader{Classes: []CppClass{{
		ClassName: "QIODevice",
		Ctors:     []CppMethod{{}},
		Methods: []CppMethod{{
			MethodName:    "writeData",
			ReturnType:    CppParameter{ParameterType: "qint64"},
			IsVirtual:     true,
			IsPureVirtual: true,
			IsProtected:   true,
			Parameters: []CppParameter{
				{ParameterName: "data", ParameterType: "char", Const: true, Pointer: true, PointerCount: 1},
				{ParameterName: "len", ParameterType: "qint64"},
			},
		}},
	}}}
	astTransformApplyQuirks("qt", &header)
	got, err := emitGo(&header, "qiodevice.h", "qt")
	if err != nil {
		t.Fatal(err)
	}
	want := "slotval1 := string(unsafe.Slice((*byte)(unsafe.Pointer(data)), int(lenVal)))"
	if !strings.Contains(got, want) {
		t.Fatal("writeData callback does not copy its explicit byte length; an embedded NUL truncates the data")
	}
}

// TestFreeFunctionIsCppMethod verifies that free functions are represented as
// CppMethods with an empty ClassName, and that they emit a plain Go function
// (no receiver) plus a matching CABI symbol.
func TestFreeFunctionIsCppMethod(t *testing.T) {
	fn := CppMethod{
		MethodName: "qPopulationCount",
		ReturnType: CppParameter{ParameterType: "uint"},
		IsStatic:   true,
		Parameters: []CppParameter{{ParameterName: "v", ParameterType: "uint"}},
	}

	if fn.ClassName != "" {
		t.Fatalf("free function has ClassName %q, want empty", fn.ClassName)
	}

	header := CppParsedHeader{Functions: []CppMethod{fn}}
	got, err := emitGo(&header, "qalgorithms.h", "qt6")
	if err != nil {
		t.Fatal(err)
	}

	// No receiver, and the CABI symbol is derived from the method name
	for _, want := range []string{
		"func QPopulationCount(v uint) uint {",
		"C.miqt_qPopulationCount((C.uint)(v))",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("free function output missing %q:\n%s", want, got)
		}
	}

	// Overload renaming must not treat the free function as a class method
	existing := map[string]struct{}{}
	astTransformOverloadFunctions(&header, existing)
	if header.Functions[0].MethodName != "qPopulationCount" {
		t.Fatalf("free function was renamed to %q without a collision", header.Functions[0].MethodName)
	}

	// A colliding free function is still renamed
	header.Functions = append(header.Functions, fn)
	astTransformOverloadFunctions(&header, existing)
	if header.Functions[1].MethodName != "QPopulationCount2" {
		t.Fatalf("colliding free function was renamed to %q, want QPopulationCount2", header.Functions[1].MethodName)
	}
	if header.Functions[1].CppCallTarget() != "qPopulationCount" {
		t.Fatalf("colliding free function calls %q, want the original qPopulationCount", header.Functions[1].CppCallTarget())
	}
}
