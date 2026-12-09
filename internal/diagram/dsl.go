// Package diagram draws simple flow diagrams without any external library or
// service (StR-14, ADR 0007). A small text format goes in; an SVG and a PNG
// come out, both generated on the user's machine.
//
// Format:
//
//	title: How an order travels
//	direction: LR            (LR = left to right, TB = top to bottom)
//	cust: Customer | places the order and pays
//	shop: Shop | prepares the candle
//	cust -> shop: order
//	shop -> cust: confirmation
package diagram

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Node struct {
	ID    string
	Label string
	Note  string
}

type Edge struct {
	From, To, Label string
}

type Spec struct {
	Title     string
	Direction string // LR | TB
	Nodes     []Node
	Edges     []Edge
}

var (
	edgeRe = regexp.MustCompile(`^([\w.-]+)\s*->\s*([\w.-]+)\s*(?::\s*(.*))?$`)
	nodeRe = regexp.MustCompile(`^([\w.-]+)\s*:\s*(.*)$`)
)

const MaxNodes = 40

// Parse reads the text format.
func Parse(src string) (*Spec, error) {
	sp := &Spec{Direction: "LR"}
	idx := map[string]int{}
	addNode := func(id, label, note string) {
		if i, ok := idx[id]; ok {
			if label != "" {
				sp.Nodes[i].Label = label
			}
			if note != "" {
				sp.Nodes[i].Note = note
			}
			return
		}
		if label == "" {
			label = id
		}
		idx[id] = len(sp.Nodes)
		sp.Nodes = append(sp.Nodes, Node{ID: id, Label: label, Note: note})
	}
	for n, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if m := edgeRe.FindStringSubmatch(line); m != nil {
			addNode(m[1], "", "")
			addNode(m[2], "", "")
			sp.Edges = append(sp.Edges, Edge{From: m[1], To: m[2], Label: strings.TrimSpace(m[3])})
			continue
		}
		if m := nodeRe.FindStringSubmatch(line); m != nil {
			key, val := m[1], strings.TrimSpace(m[2])
			switch strings.ToLower(key) {
			case "title":
				sp.Title = val
			case "direction":
				d := strings.ToUpper(val)
				if d != "LR" && d != "TB" {
					return nil, fmt.Errorf("line %d: direction must be LR or TB", n+1)
				}
				sp.Direction = d
			default:
				label, note, _ := strings.Cut(val, "|")
				addNode(key, strings.TrimSpace(label), strings.TrimSpace(note))
			}
			continue
		}
		return nil, fmt.Errorf("line %d: cannot read %q (expected `id: Label | note` or `a -> b: label`)", n+1, shortLine(line))
	}
	if len(sp.Nodes) == 0 {
		return nil, errors.New("the diagram has no nodes")
	}
	if len(sp.Nodes) > MaxNodes {
		return nil, fmt.Errorf("the diagram has %d nodes; keep it under %d so it stays readable", len(sp.Nodes), MaxNodes)
	}
	return sp, nil
}

func shortLine(s string) string {
	r := []rune(s)
	if len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}
