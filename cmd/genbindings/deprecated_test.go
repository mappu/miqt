package main

import (
	"strings"
	"testing"
)

func TestParseMethodDeprecatedAttr(t *testing.T) {
	node := &AstNode{
		Kind: "CXXMethodDecl",
		Fields: map[string]interface{}{
			"type": "void ()",
		},
		Inner: []*AstNode{{
			Kind: "DeprecatedAttr",
			Fields: map[string]interface{}{
				"message": "use NewMethod instead",
			},
		}},
	}
	method := CppMethod{MethodName: "OldMethod"}
	if err := parseMethod(node, &method); err != nil {
		t.Fatal(err)
	}
	if !method.IsDeprecated {
		t.Fatal("DeprecatedAttr did not mark the method as deprecated")
	}
	if method.DeprecatedMessage != "use NewMethod instead" {
		t.Fatalf("unexpected deprecation message %q", method.DeprecatedMessage)
	}
}

func TestEmitGoDeprecatedComment(t *testing.T) {
	header := CppParsedHeader{Classes: []CppClass{{
		ClassName: "QFoo",
		Methods: []CppMethod{{
			MethodName:        "oldMethod",
			ReturnType:        CppParameter{ParameterType: "void"},
			Parameters:        []CppParameter{},
			IsDeprecated:      true,
			DeprecatedMessage: "use NewMethod instead",
		}},
	}}}
	got, err := emitGo(&header, "qfoo.h", "qt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "// Deprecated: use NewMethod instead\nfunc (this *QFoo) OldMethod()") {
		t.Fatalf("generated method does not have the deprecation doc comment:\n%s", got)
	}
}

func TestDeprecatedCommentWithoutMessage(t *testing.T) {
	method := CppMethod{IsDeprecated: true}
	if got := method.goDeprecatedComment(); got != "// Deprecated: do not use\n" {
		t.Fatalf("unexpected fallback comment %q", got)
	}
}
