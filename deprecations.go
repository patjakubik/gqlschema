package gqlschema

// FixInterfaceDeprecations moves a field's deprecation warning into its
// description if any interface it implements still has that field active.
// This makes the field valid under the September 2025 GraphQL rules without
// deprecating the interface field for every other implementation.
// It modifies the schema in place and is safe to call more than once.
func (s *Schema) FixInterfaceDeprecations() {
	type coordinate struct{ owner, field string }
	active := make(map[coordinate]bool)
	for i := range s.Types {
		t := &s.Types[i]
		if t.Kind != "INTERFACE" {
			continue
		}
		for _, f := range t.Fields {
			if !f.IsDeprecated {
				active[coordinate{t.Name, f.Name}] = true
			}
		}
	}

	hasActiveParent := func(parents []TypeRef, field string) bool {
		for _, parent := range parents {
			if active[coordinate{deref(parent.Name), field}] {
				return true
			}
		}
		return false
	}

	// A child interface can itself become active. Repeat only when that
	// happens so the result is independent of introspection order.
	for {
		changed := false
		for i := range s.Types {
			t := &s.Types[i]
			if len(t.Interfaces) == 0 {
				continue
			}
			for j := range t.Fields {
				f := &t.Fields[j]
				if !f.IsDeprecated || !hasActiveParent(t.Interfaces, f.Name) {
					continue
				}
				moveDeprecationToDescription(f)
				if t.Kind == "INTERFACE" {
					active[coordinate{t.Name, f.Name}] = true
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}

func moveDeprecationToDescription(f *Field) {
	note := "Deprecated."
	if reason := deref(f.DeprecationReason); reason != "" {
		note = "Deprecated: " + reason
	}
	if desc := deref(f.Description); desc != "" {
		note = desc + "\n\n" + note
	}
	f.Description = &note
	f.IsDeprecated = false
	f.DeprecationReason = nil
}
