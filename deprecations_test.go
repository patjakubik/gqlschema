package gqlschema

import (
	"strings"
	"testing"
)

func TestFixInterfaceDeprecations(t *testing.T) {
	id := TypeRef{Kind: "SCALAR", Name: ptr("ID")}
	node := TypeRef{Kind: "INTERFACE", Name: ptr("Node")}
	legacy := TypeRef{Kind: "INTERFACE", Name: ptr("Legacy")}
	s := &Schema{QueryType: &RootType{"Query"}, Types: []Type{
		{Kind: "OBJECT", Name: "ChannelDefinition", Interfaces: []TypeRef{legacy, node}, Fields: []Field{
			{Name: "id", Type: id, Description: ptr("The channel ID."), IsDeprecated: true, DeprecationReason: ptr("Use key.")},
			{Name: "old", Type: id, IsDeprecated: true},
			{Name: "other", Type: id, IsDeprecated: true, DeprecationReason: ptr("Use another field.")},
		}},
		{Kind: "INTERFACE", Name: "Legacy", Fields: []Field{
			{Name: "id", Type: id, IsDeprecated: true},
			{Name: "old", Type: id, IsDeprecated: true},
		}},
		{Kind: "INTERFACE", Name: "Node", Fields: []Field{{Name: "id", Type: id}}},
		{Kind: "OBJECT", Name: "Query", Fields: []Field{{Name: "id", Type: id, IsDeprecated: true}}},
	}}

	plain := &SDLOptions{OmitDescriptions: true}
	before := s.SDL(plain)
	const original = `id: ID @deprecated(reason: "Use key.")`
	if !strings.Contains(before, original) {
		t.Fatalf("default SDL lost the deprecation:\n%s", before)
	}
	s.FixInterfaceDeprecations()
	want := strings.Replace(before, original, "id: ID", 1)
	if got := s.SDL(plain); got != want {
		t.Fatalf("unexpected SDL:\n%s\nwant:\n%s", got, want)
	}
	f := s.Types[0].Fields[0]
	if f.IsDeprecated || f.DeprecationReason != nil || deref(f.Description) != "The channel ID.\n\nDeprecated: Use key." {
		t.Errorf("expected deprecation only in the description, got %+v", f)
	}
	fixed := s.SDL(nil)
	s.FixInterfaceDeprecations()
	if got := s.SDL(nil); got != fixed {
		t.Errorf("second pass changed SDL:\n%s", got)
	}
}

func TestFixInterfaceDeprecationsThroughChildInterface(t *testing.T) {
	// The implementation appears first. Its parent only becomes active
	// after the parent itself has been checked against Node.
	id := Field{Name: "id", Type: TypeRef{Kind: "SCALAR", Name: ptr("ID")}}
	deprecated := id
	deprecated.IsDeprecated = true
	s := &Schema{Types: []Type{
		{Kind: "OBJECT", Name: "Item", Interfaces: []TypeRef{{Name: ptr("Child")}}, Fields: []Field{deprecated}},
		{Kind: "INTERFACE", Name: "Child", Interfaces: []TypeRef{{Name: ptr("Node")}}, Fields: []Field{deprecated}},
		{Kind: "INTERFACE", Name: "Node", Fields: []Field{id}},
	}}
	s.FixInterfaceDeprecations()
	for _, typ := range s.Types[:2] {
		f := typ.Fields[0]
		if f.IsDeprecated || f.DeprecationReason != nil || deref(f.Description) != "Deprecated." {
			t.Errorf("%s.id should retain a warning without a directive, got %+v", typ.Name, f)
		}
	}
}
