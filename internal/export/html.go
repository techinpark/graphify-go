package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/techinpark/graphify-go/internal/cluster"
	"github.com/techinpark/graphify-go/internal/graph"
)

var communityColors = []string{
	"#4E79A7", "#F28E2B", "#E15759", "#76B7B2", "#59A14F",
	"#EDC948", "#B07AA1", "#FF9DA7", "#9C755F", "#BAB0AC",
}

type visNode struct {
	ID            string  `json:"id"`
	Label         string  `json:"label"`
	Color         visColor `json:"color"`
	Size          float64 `json:"size"`
	Font          visFont `json:"font"`
	Title         string  `json:"title"`
	Community     int     `json:"community"`
	CommunityName string  `json:"community_name"`
	SourceFile    string  `json:"source_file"`
	FileType      string  `json:"file_type"`
	Degree        int     `json:"degree"`
}

type visColor struct {
	Background string `json:"background"`
	Border     string `json:"border"`
	Highlight  struct {
		Background string `json:"background"`
		Border     string `json:"border"`
	} `json:"highlight"`
}

type visFont struct {
	Size  int    `json:"size"`
	Color string `json:"color"`
}

type visEdge struct {
	From   string   `json:"from"`
	To     string   `json:"to"`
	Label  string   `json:"label"`
	Title  string   `json:"title"`
	Dashes bool     `json:"dashes"`
	Width  int      `json:"width"`
	Color  visEdgeColor `json:"color"`
}

type visEdgeColor struct {
	Color   string  `json:"color"`
	Opacity float64 `json:"opacity"`
}

// WriteHTML generates graph.html with vis.js visualization.
func WriteHTML(outDir string, g *graph.Graph, comms cluster.Communities, communityLabels map[int]string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	// Find max degree for sizing
	maxDeg := 1
	for id := range g.Nodes() {
		d := g.Degree(id)
		if d > maxDeg {
			maxDeg = d
		}
	}

	// Build vis nodes
	var nodes []visNode
	for id, node := range g.Nodes() {
		degree := g.Degree(id)
		color := communityColors[node.Community%len(communityColors)]
		fontSize := 12
		if degree > 5 {
			fontSize = 14
		}

		commName := communityLabels[node.Community]
		if commName == "" {
			commName = fmt.Sprintf("Community %d", node.Community)
		}

		nodes = append(nodes, visNode{
			ID:    id,
			Label: node.Label,
			Color: visColor{
				Background: color,
				Border:     color,
				Highlight: struct {
					Background string `json:"background"`
					Border     string `json:"border"`
				}{Background: "#ffffff", Border: color},
			},
			Size:          10 + 30*float64(degree)/float64(maxDeg),
			Font:          visFont{Size: fontSize, Color: "#ffffff"},
			Title:         node.Label,
			Community:     node.Community,
			CommunityName: commName,
			SourceFile:    node.SourceFile,
			FileType:      node.FileType,
			Degree:        degree,
		})
	}

	// Build vis edges
	var edges []visEdge
	for _, e := range g.Edges() {
		dashes := e.Confidence != "EXTRACTED"
		width := 2
		opacity := 0.7
		if dashes {
			width = 1
			opacity = 0.35
		}

		edges = append(edges, visEdge{
			From:   e.Source,
			To:     e.Target,
			Label:  e.Relation,
			Title:  fmt.Sprintf("%s [%s]", e.Relation, e.Confidence),
			Dashes: dashes,
			Width:  width,
			Color:  visEdgeColor{Color: "#555555", Opacity: opacity},
		})
	}

	// Build legend
	type legendItem struct {
		CID   int    `json:"cid"`
		Label string `json:"label"`
		Color string `json:"color"`
		Count int    `json:"count"`
	}
	var legend []legendItem
	for cid, members := range comms {
		label := communityLabels[cid]
		if label == "" {
			label = fmt.Sprintf("Community %d", cid)
		}
		legend = append(legend, legendItem{
			CID:   cid,
			Label: label,
			Color: communityColors[cid%len(communityColors)],
			Count: len(members),
		})
	}

	nodesJSON, _ := json.Marshal(nodes)
	edgesJSON, _ := json.Marshal(edges)
	legendJSON, _ := json.Marshal(legend)

	html := generateHTML(string(nodesJSON), string(edgesJSON), string(legendJSON))

	return os.WriteFile(filepath.Join(outDir, "graph.html"), []byte(html), 0o644)
}

func generateHTML(nodesJSON, edgesJSON, legendJSON string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>graphify - Knowledge Graph</title>
<script src="https://unpkg.com/vis-network@9.1.6/standalone/umd/vis-network.min.js"></script>
<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body { background: #0f0f1a; color: #e0e0e0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; display: flex; height: 100vh; overflow: hidden; }
#graph { flex: 1; }
#sidebar { width: 280px; background: #1a1a2e; border-left: 1px solid #2a2a4e; display: flex; flex-direction: column; overflow: hidden; }
#search-wrap { padding: 12px; border-bottom: 1px solid #2a2a4e; }
#search { width: 100%%; background: #0f0f1a; border: 1px solid #3a3a5e; color: #e0e0e0; padding: 7px 10px; border-radius: 6px; font-size: 13px; outline: none; }
#search:focus { border-color: #4E79A7; }
#search-results { max-height: 140px; overflow-y: auto; padding: 4px 12px; border-bottom: 1px solid #2a2a4e; display: none; }
.search-item { padding: 4px 6px; cursor: pointer; border-radius: 4px; font-size: 12px; }
.search-item:hover { background: #2a2a4e; }
#info-panel { padding: 14px; border-bottom: 1px solid #2a2a4e; min-height: 140px; }
#info-panel h3 { font-size: 13px; color: #aaa; margin-bottom: 8px; text-transform: uppercase; letter-spacing: 0.05em; }
#info-content { font-size: 13px; color: #ccc; line-height: 1.6; }
.empty { color: #555; font-style: italic; }
#legend-wrap { flex: 1; overflow-y: auto; padding: 12px; }
#legend-wrap h3 { font-size: 13px; color: #aaa; margin-bottom: 10px; text-transform: uppercase; }
.legend-item { display: flex; align-items: center; gap: 8px; padding: 4px 0; cursor: pointer; font-size: 12px; }
.legend-item:hover { background: #2a2a4e; }
.legend-dot { width: 12px; height: 12px; border-radius: 50%%; flex-shrink: 0; }
.legend-count { color: #666; font-size: 11px; }
#stats { padding: 10px 14px; border-top: 1px solid #2a2a4e; font-size: 11px; color: #555; }
</style>
</head>
<body>
<div id="graph"></div>
<div id="sidebar">
  <div id="search-wrap"><input id="search" placeholder="Search nodes..." /></div>
  <div id="search-results"></div>
  <div id="info-panel"><h3>Node Info</h3><div id="info-content"><span class="empty">Click a node to inspect</span></div></div>
  <div id="legend-wrap"><h3>Communities</h3><div id="legend"></div></div>
  <div id="stats"></div>
</div>
<script>
const rawNodes = %s;
const rawEdges = %s;
const legendData = %s;

const nodes = new vis.DataSet(rawNodes);
const edges = new vis.DataSet(rawEdges);
const container = document.getElementById('graph');
const network = new vis.Network(container, { nodes, edges }, {
  physics: { solver: 'forceAtlas2Based', forceAtlas2Based: { gravitationalConstant: -50, centralGravity: 0.005, springLength: 100 }, stabilization: { iterations: 150 } },
  interaction: { hover: true, tooltipDelay: 200 },
  edges: { smooth: { type: 'continuous' }, font: { size: 0 } },
  nodes: { shape: 'dot', borderWidth: 2 }
});

// Stats
document.getElementById('stats').textContent = rawNodes.length + ' nodes · ' + rawEdges.length + ' edges · ' + legendData.length + ' communities';

// Search
const searchInput = document.getElementById('search');
const searchResults = document.getElementById('search-results');
searchInput.addEventListener('input', function() {
  const q = this.value.toLowerCase();
  searchResults.innerHTML = '';
  if (!q) { searchResults.style.display = 'none'; return; }
  const matches = rawNodes.filter(n => n.label.toLowerCase().includes(q)).slice(0, 10);
  if (matches.length === 0) { searchResults.style.display = 'none'; return; }
  searchResults.style.display = 'block';
  matches.forEach(m => {
    const div = document.createElement('div');
    div.className = 'search-item';
    div.textContent = m.label;
    div.onclick = () => { network.selectNodes([m.id]); network.focus(m.id, {scale: 1.5, animation: true}); showInfo(m.id); };
    searchResults.appendChild(div);
  });
});

// Click to inspect
network.on('click', function(params) {
  if (params.nodes.length > 0) showInfo(params.nodes[0]);
});

function showInfo(nodeId) {
  const n = rawNodes.find(x => x.id === nodeId);
  if (!n) return;
  const neighbors = network.getConnectedNodes(nodeId);
  let html = '<div><b>' + n.label + '</b></div>';
  html += '<div>Type: ' + n.file_type + '</div>';
  html += '<div>File: ' + n.source_file + '</div>';
  html += '<div>Community: ' + n.community_name + '</div>';
  html += '<div>Degree: ' + n.degree + '</div>';
  if (neighbors.length > 0) {
    html += '<div style="margin-top:8px"><b>Neighbors:</b></div>';
    neighbors.slice(0, 10).forEach(nid => {
      const nb = rawNodes.find(x => x.id === nid);
      if (nb) html += '<div style="font-size:12px;padding:2px 0;cursor:pointer" onclick="network.focus(\'' + nid + '\',{scale:1.5,animation:true})">' + nb.label + '</div>';
    });
    if (neighbors.length > 10) html += '<div style="color:#666">+' + (neighbors.length-10) + ' more</div>';
  }
  document.getElementById('info-content').innerHTML = html;
}

// Legend
const legendEl = document.getElementById('legend');
legendData.forEach(item => {
  const div = document.createElement('div');
  div.className = 'legend-item';
  div.innerHTML = '<span class="legend-dot" style="background:' + item.color + '"></span><span>' + item.label + '</span><span class="legend-count">' + item.count + '</span>';
  div.onclick = () => {
    const memberIds = rawNodes.filter(n => n.community === item.cid).map(n => n.id);
    network.selectNodes(memberIds);
  };
  legendEl.appendChild(div);
});
</script>
</body>
</html>`, nodesJSON, edgesJSON, legendJSON)
}
