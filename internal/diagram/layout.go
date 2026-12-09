package diagram

import (
	"sort"
	"strings"
)

// Metrics in logical pixels. One character is 12 px wide; a text line is 24 px.
const (
	cw       = 12.0
	lh       = 24.0
	padX     = 16.0
	padY     = 12.0
	nodeMinW = 120.0
	wrapLbl  = 22
	wrapNote = 26
	wrapEdge = 12
	margin   = 28.0
	crossGap = 30.0
)

type Pt struct{ X, Y float64 }

type placed struct {
	id       string
	virtual  bool
	label    []string
	note     []string
	w, h     float64
	x, y     float64 // top-left
	rank     int
	order    int
	mainSize float64
	cross    float64 // size across the rank axis
}

type edgeDraw struct {
	pts   []Pt
	label []string
	lpos  Pt
	back  bool
}

// Layout is the result of positioning a diagram.
type Layout struct {
	W, H   float64
	Title  []string
	TitleY float64
	Nodes  []placed
	Edges  []edgeDraw
}

func wrap(s string, n int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := ""
	for _, w := range words {
		for len([]rune(w)) > n { // very long word: cut it
			if cur != "" {
				lines = append(lines, cur)
				cur = ""
			}
			r := []rune(w)
			lines = append(lines, string(r[:n]))
			w = string(r[n:])
		}
		switch {
		case cur == "":
			cur = w
		case len([]rune(cur))+1+len([]rune(w)) <= n:
			cur += " " + w
		default:
			lines = append(lines, cur)
			cur = w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func maxLen(lines []string) int {
	m := 0
	for _, l := range lines {
		if n := len([]rune(l)); n > m {
			m = n
		}
	}
	return m
}

// Compute positions every node and routes every edge.
func Compute(sp *Spec) *Layout {
	lr := sp.Direction != "TB"
	idx := map[string]int{}
	var ns []*placed
	for i, n := range sp.Nodes {
		p := &placed{id: n.ID, label: wrap(n.Label, wrapLbl), note: wrap(n.Note, wrapNote)}
		lines := len(p.label) + len(p.note)
		wchars := maxLen(p.label)
		if m := maxLen(p.note); m > wchars {
			wchars = m
		}
		p.w = float64(wchars)*cw + 2*padX
		if p.w < nodeMinW {
			p.w = nodeMinW
		}
		p.h = float64(lines)*lh + 2*padY
		if len(p.note) > 0 {
			p.h += 6
		}
		idx[n.ID] = i
		ns = append(ns, p)
	}

	// ranks by longest path; back edges (cycles) are found by DFS and set aside
	adj := make([][]int, len(ns))
	for _, e := range sp.Edges {
		adj[idx[e.From]] = append(adj[idx[e.From]], idx[e.To])
	}
	state := make([]int, len(ns)) // 0 new, 1 in stack, 2 done
	back := map[[2]int]bool{}
	var dfs func(int)
	dfs = func(u int) {
		state[u] = 1
		for _, v := range adj[u] {
			if state[v] == 1 {
				back[[2]int{u, v}] = true
			} else if state[v] == 0 {
				dfs(v)
			}
		}
		state[u] = 2
	}
	indeg := make([]int, len(ns))
	for _, e := range sp.Edges {
		indeg[idx[e.To]]++
	}
	for i := range ns {
		if indeg[i] == 0 && state[i] == 0 {
			dfs(i)
		}
	}
	for i := range ns {
		if state[i] == 0 {
			dfs(i)
		}
	}
	rank := make([]int, len(ns))
	for changed, guard := true, 0; changed && guard < len(ns)+2; guard++ {
		changed = false
		for _, e := range sp.Edges {
			u, v := idx[e.From], idx[e.To]
			if u == v || back[[2]int{u, v}] {
				continue
			}
			if rank[v] < rank[u]+1 {
				rank[v] = rank[u] + 1
				changed = true
			}
		}
	}
	for i, p := range ns {
		p.rank = rank[i]
	}

	// virtual nodes for edges that jump over ranks
	type chain struct {
		e     Edge
		nodes []*placed // from, virtuals..., to
		back  bool
	}
	var chains []chain
	all := append([]*placed{}, ns...)
	for _, e := range sp.Edges {
		u, v := idx[e.From], idx[e.To]
		c := chain{e: e}
		if u == v || back[[2]int{u, v}] {
			c.back = true
			c.nodes = []*placed{ns[u], ns[v]}
			chains = append(chains, c)
			continue
		}
		c.nodes = []*placed{ns[u]}
		for r := ns[u].rank + 1; r < ns[v].rank; r++ {
			vn := &placed{virtual: true, rank: r}
			all = append(all, vn)
			c.nodes = append(c.nodes, vn)
		}
		c.nodes = append(c.nodes, ns[v])
		chains = append(chains, c)
	}

	maxRank := 0
	for _, p := range all {
		if p.rank > maxRank {
			maxRank = p.rank
		}
	}
	layers := make([][]*placed, maxRank+1)
	for _, p := range all {
		layers[p.rank] = append(layers[p.rank], p)
	}
	for _, l := range layers {
		for i, p := range l {
			p.order = i
		}
	}

	// crossing reduction by barycentre sweeps
	neighbours := func(p *placed, dir int) []*placed {
		var out []*placed
		for _, c := range chains {
			if c.back {
				continue
			}
			for i, n := range c.nodes {
				if n != p {
					continue
				}
				j := i + dir
				if j >= 0 && j < len(c.nodes) {
					out = append(out, c.nodes[j])
				}
			}
		}
		return out
	}
	for pass := 0; pass < 6; pass++ {
		dir := -1
		rng := make([]int, 0, len(layers))
		if pass%2 == 0 {
			for r := 1; r < len(layers); r++ {
				rng = append(rng, r)
			}
		} else {
			dir = 1
			for r := len(layers) - 2; r >= 0; r-- {
				rng = append(rng, r)
			}
		}
		for _, r := range rng {
			l := layers[r]
			bary := map[*placed]float64{}
			for _, p := range l {
				nb := neighbours(p, dir)
				if len(nb) == 0 {
					bary[p] = float64(p.order)
					continue
				}
				s := 0.0
				for _, q := range nb {
					s += float64(q.order)
				}
				bary[p] = s / float64(len(nb))
			}
			sort.SliceStable(l, func(a, b int) bool { return bary[l[a]] < bary[l[b]] })
			for i, p := range l {
				p.order = i
			}
		}
	}

	// a node that sends several labelled edges must be tall (LR) or wide (TB)
	// enough for the labels not to touch each other
	need := map[*placed]float64{}
	count := map[*placed]int{}
	for _, c := range chains {
		if c.back {
			continue
		}
		lines := wrap(c.e.Label, wrapEdge)
		step := 22.0
		if len(lines) > 0 {
			if lr {
				step = float64(len(lines))*lh + 14
			} else {
				step = float64(maxLen(lines))*cw + 28
			}
		}
		count[c.nodes[0]]++
		if step > need[c.nodes[0]] {
			need[c.nodes[0]] = step
		}
	}
	for _, p := range ns { // ports sit at size/(n+1), so the node needs (n+1) steps
		total := need[p] * float64(count[p]+1)
		if count[p] > 1 && lr && total > p.h {
			p.h = total
		}
		if count[p] > 1 && !lr && total > p.w {
			p.w = total
		}
	}

	// sizes along (main) and across (cross) the rank axis
	for _, p := range all {
		switch {
		case p.virtual:
			p.mainSize, p.cross = 0, 14
		case lr:
			p.mainSize, p.cross = p.w, p.h
		default:
			p.mainSize, p.cross = p.h, p.w
		}
	}
	// gap before each rank depends on the edge labels that cross it
	gaps := make([]float64, len(layers))
	for r := range gaps {
		if lr {
			gaps[r] = 72
		} else {
			gaps[r] = 56
		}
	}
	for _, c := range chains {
		if c.back || c.e.Label == "" {
			continue
		}
		lines := wrap(c.e.Label, wrapEdge)
		var need float64
		if lr {
			need = float64(maxLen(lines))*cw + 28
		} else {
			need = float64(len(lines))*lh + 24
		}
		r := c.nodes[1].rank // first gap of the chain
		if need > gaps[r] {
			gaps[r] = need
		}
	}
	mainPos := make([]float64, len(layers))
	crossExtent := 0.0
	layerCross := make([]float64, len(layers))
	layerMain := make([]float64, len(layers))
	for r, l := range layers {
		for _, p := range l {
			if p.mainSize > layerMain[r] {
				layerMain[r] = p.mainSize
			}
			layerCross[r] += p.cross
		}
		layerCross[r] += crossGap * float64(len(l)-1)
		if layerCross[r] > crossExtent {
			crossExtent = layerCross[r]
		}
	}
	pos := margin
	for r := range layers {
		if r > 0 {
			pos += gaps[r]
		}
		mainPos[r] = pos
		pos += layerMain[r]
	}
	mainTotal := pos + margin

	// title block
	lay := &Layout{}
	titleH := 0.0
	if sp.Title != "" {
		lay.Title = wrap(sp.Title, 60)
		titleH = float64(len(lay.Title))*lh + 20
	}
	crossOff := margin + titleH
	centres := map[*placed]float64{}
	for r, l := range layers {
		c := crossOff + (crossExtent-layerCross[r])/2
		for _, p := range l {
			centres[p] = c + p.cross/2
			c += p.cross + crossGap
		}
	}
	for r, l := range layers {
		for _, p := range l {
			if p.virtual {
				continue
			}
			m0 := mainPos[r] + (layerMain[r]-p.mainSize)/2
			cc := centres[p] - p.cross/2
			if lr {
				p.x, p.y = m0, cc
			} else {
				p.x, p.y = cc, m0
			}
		}
	}
	pt := func(main, cross float64) Pt {
		if lr {
			return Pt{main, cross}
		}
		return Pt{cross, main}
	}
	exit := func(p *placed) float64 { // main coordinate where an edge leaves
		return mainPos[p.rank] + (layerMain[p.rank]-p.mainSize)/2 + p.mainSize
	}
	entry := func(p *placed) float64 {
		return mainPos[p.rank] + (layerMain[p.rank]-p.mainSize)/2
	}
	crossEnd := crossOff + crossExtent

	// ports: spread the edges that leave (or enter) a node along its side
	type portKey struct {
		chain int
		out   bool
	}
	port := map[portKey]float64{}
	nodeCross := func(p *placed) (float64, float64) { // start and size across the rank axis
		c := centres[p] - p.cross/2
		return c, p.cross
	}
	for _, p := range ns {
		var outs, ins []int
		for ci, c := range chains {
			if c.back {
				continue
			}
			if c.nodes[0] == p {
				outs = append(outs, ci)
			}
			if c.nodes[len(c.nodes)-1] == p {
				ins = append(ins, ci)
			}
		}
		sort.SliceStable(outs, func(a, b int) bool { return centres[chains[outs[a]].nodes[1]] < centres[chains[outs[b]].nodes[1]] })
		sort.SliceStable(ins, func(a, b int) bool {
			ca, cb := chains[ins[a]], chains[ins[b]]
			return centres[ca.nodes[len(ca.nodes)-2]] < centres[cb.nodes[len(cb.nodes)-2]]
		})
		start, size := nodeCross(p)
		for i, ci := range outs {
			port[portKey{ci, true}] = start + size*float64(i+1)/float64(len(outs)+1)
		}
		for i, ci := range ins {
			port[portKey{ci, false}] = start + size*float64(i+1)/float64(len(ins)+1)
		}
	}
	backLane := 0
	for ci, c := range chains {
		ed := edgeDraw{label: wrap(c.e.Label, wrapEdge)}
		if c.back {
			// route below (LR) or to the right (TB) of the whole diagram
			backLane++
			lane := crossEnd + 22*float64(backLane)
			a, b := c.nodes[0], c.nodes[1]
			ed.back = true
			if lr {
				ed.pts = []Pt{{a.x + a.w/2, a.y + a.h}, {a.x + a.w/2, lane}, {b.x + b.w/2, lane}, {b.x + b.w/2, b.y + b.h}}
			} else {
				ed.pts = []Pt{{a.x + a.w, a.y + a.h/2}, {lane, a.y + a.h/2}, {lane, b.y + b.h/2}, {b.x + b.w, b.y + b.h/2}}
			}
			ed.lpos = Pt{(ed.pts[1].X + ed.pts[2].X) / 2, (ed.pts[1].Y + ed.pts[2].Y) / 2}
			lay.Edges = append(lay.Edges, ed)
			continue
		}
		from := c.nodes[0]
		prevMain, prevCross := exit(from), port[portKey{ci, true}]
		ed.pts = append(ed.pts, pt(prevMain, prevCross))
		labelled := false
		for i := 1; i < len(c.nodes); i++ {
			n := c.nodes[i]
			target := centres[n]
			entryMain := entry(n)
			if n.virtual {
				entryMain = mainPos[n.rank]
			} else {
				target = port[portKey{ci, false}]
			}
			jog := entryMain - 16 // the sideways step happens just before the target
			if jog < prevMain+8 {
				jog = (prevMain + entryMain) / 2
			}
			if !labelled && len(ed.label) > 0 {
				labelled = true
				lw := float64(maxLen(ed.label))*cw + 8
				lhh := float64(len(ed.label)) * lh
				if lr {
					ed.lpos = Pt{(prevMain + jog) / 2, prevCross - lhh/2 - 5}
				} else {
					ed.lpos = Pt{prevCross + 8 + lw/2, (prevMain + jog) / 2}
				}
			}
			ed.pts = append(ed.pts, pt(jog, prevCross), pt(jog, target), pt(entryMain, target))
			prevMain, prevCross = entryMain, target
		}
		lay.Edges = append(lay.Edges, ed)
	}
	for _, p := range all {
		if !p.virtual {
			lay.Nodes = append(lay.Nodes, *p)
		}
	}
	extra := 22 * float64(backLane)
	if lr {
		lay.W, lay.H = mainTotal+0, crossEnd+margin+extra
	} else {
		lay.W, lay.H = crossEnd+margin+extra, mainTotal
	}
	lay.TitleY = margin
	// make sure edge labels never fall outside the canvas
	for _, e := range lay.Edges {
		w := float64(maxLen(e.label))*cw + 12
		if e.lpos.X+w/2 > lay.W {
			lay.W = e.lpos.X + w/2 + margin/2
		}
	}
	return lay
}
