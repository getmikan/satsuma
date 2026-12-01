package core

import (
	"strconv"

	"go.yaml.in/yaml/v3"
)

// Helpers over yaml.v3 nodes. The generator edits the profile as a node tree
// so everything it does not override (comments, anchors, key order, values it
// does not understand) reaches Citrus unchanged.

const (
	tagStr    = "!!str"
	tagInt    = "!!int"
	tagBool   = "!!bool"
	mergeKey  = "<<"
	mapPairSz = 2
)

func strNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tagStr, Value: s}
}

func intNode(i int) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tagInt, Value: strconv.Itoa(i)}
}

func boolNode(b bool) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tagBool, Value: strconv.FormatBool(b)}
}

func seqNode(items ...*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: items}
}

func strSeq(values []string) *yaml.Node {
	items := make([]*yaml.Node, len(values))
	for i, v := range values {
		items[i] = strNode(v)
	}
	return seqNode(items...)
}

func mapNode(pairs ...*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: pairs}
}

// resolve follows an alias to the node it names.
func resolve(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

// mapGet returns the value of key in mapping m, nil when absent.
func mapGet(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += mapPairSz {
		if m.Content[i].Value == key {
			return resolve(m.Content[i+1])
		}
	}
	return nil
}

// mapSet replaces the value of key in m, or appends the pair.
func mapSet(m *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += mapPairSz {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}
	m.Content = append(m.Content, strNode(key), value)
}

// mapDelete removes keys from m.
func mapDelete(m *yaml.Node, keys ...string) {
	drop := make(map[string]bool, len(keys))
	for _, k := range keys {
		drop[k] = true
	}
	kept := m.Content[:0]
	for i := 0; i+1 < len(m.Content); i += mapPairSz {
		if !drop[m.Content[i].Value] {
			kept = append(kept, m.Content[i], m.Content[i+1])
		}
	}
	m.Content = kept
}

// mapSection returns the mapping under key, creating it (or replacing a
// value of another kind) when needed. Merge keys of the section are expanded
// first so an override is never shadowed by a merged value.
func mapSection(m *yaml.Node, key string) *yaml.Node {
	section := mapGet(m, key)
	if section == nil || section.Kind != yaml.MappingNode {
		section = mapNode()
		mapSet(m, key, section)
		return section
	}
	flattenMerge(section)
	return section
}

// flattenMerge expands "<<: *anchor" in m into explicit keys; keys written
// in m win over merged ones, as in YAML merge semantics.
func flattenMerge(m *yaml.Node) {
	merged := mapGet(m, mergeKey)
	if merged == nil {
		return
	}
	mapDelete(m, mergeKey)
	sources := []*yaml.Node{merged}
	if merged.Kind == yaml.SequenceNode {
		sources = merged.Content
	}
	for _, source := range sources {
		source = resolve(source)
		if source == nil || source.Kind != yaml.MappingNode {
			continue
		}
		for i := 0; i+1 < len(source.Content); i += mapPairSz {
			if mapGet(m, source.Content[i].Value) == nil {
				m.Content = append(m.Content, source.Content[i], source.Content[i+1])
			}
		}
	}
}

// scalarValues returns the string values of a scalar or a sequence of
// scalars; ok is false for anything else.
func scalarValues(n *yaml.Node) (values []string, ok bool) {
	n = resolve(n)
	switch {
	case n == nil:
		return nil, true
	case n.Kind == yaml.ScalarNode:
		return []string{n.Value}, true
	case n.Kind != yaml.SequenceNode:
		return nil, false
	}
	for _, item := range n.Content {
		item = resolve(item)
		if item == nil || item.Kind != yaml.ScalarNode {
			return nil, false
		}
		values = append(values, item.Value)
	}
	return values, true
}
