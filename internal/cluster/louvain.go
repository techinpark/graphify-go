package cluster

import (
	"math"
	"sort"

	"github.com/techinpark/graphify-go/internal/graph"
)

const (
	maxCommunityFraction = 0.25
	minSplitSize         = 10
	maxIterations        = 20
)

// Communities maps community ID to list of node IDs.
type Communities map[int][]string

// CohesionScores maps community ID to cohesion score.
type CohesionScores map[int]float64

// Cluster performs Louvain community detection on a graph.
// Returns communities and cohesion scores.
func Cluster(g *graph.Graph) (Communities, CohesionScores) {
	nodeCount := g.NodeCount()
	if nodeCount == 0 {
		return Communities{}, CohesionScores{}
	}

	// Collect all node IDs
	nodeIDs := make([]string, 0, nodeCount)
	for id := range g.Nodes() {
		nodeIDs = append(nodeIDs, id)
	}

	if g.EdgeCount() == 0 {
		// Each node is its own community
		comms := make(Communities)
		scores := make(CohesionScores)
		for i, id := range nodeIDs {
			comms[i] = []string{id}
			scores[i] = 1.0
		}
		return comms, scores
	}

	// Build adjacency with weights
	adj := buildAdj(g, nodeIDs)

	// Run Louvain
	partition := louvain(nodeIDs, adj)

	// Convert partition to communities
	comms := partitionToCommunities(partition)

	// Split oversized communities
	maxSize := max(minSplitSize, int(float64(nodeCount)*maxCommunityFraction))
	comms = splitOversized(g, comms, adj, maxSize)

	// Sort by size descending and re-index
	comms = reindex(comms)

	// Compute cohesion scores
	scores := scoreAll(g, comms)

	// Assign community IDs to graph nodes
	for cid, members := range comms {
		for _, nid := range members {
			g.SetCommunity(nid, cid)
		}
	}

	return comms, scores
}

type adjMap map[string]map[string]float64

func buildAdj(g *graph.Graph, nodeIDs []string) adjMap {
	adj := make(adjMap, len(nodeIDs))
	for _, id := range nodeIDs {
		adj[id] = make(map[string]float64)
	}

	for _, e := range g.Edges() {
		adj[e.Source][e.Target] += e.Weight
		adj[e.Target][e.Source] += e.Weight
	}

	return adj
}

// louvain implements the Louvain algorithm for modularity optimization.
func louvain(nodeIDs []string, adj adjMap) map[string]int {
	// Initialize: each node in its own community
	comm := make(map[string]int, len(nodeIDs))
	for i, id := range nodeIDs {
		comm[id] = i
	}

	// Total edge weight
	totalWeight := 0.0
	for _, neighbors := range adj {
		for _, w := range neighbors {
			totalWeight += w
		}
	}
	totalWeight /= 2 // undirected, each edge counted twice

	if totalWeight == 0 {
		return comm
	}

	// Node degree (weighted)
	degree := make(map[string]float64, len(nodeIDs))
	for id, neighbors := range adj {
		for _, w := range neighbors {
			degree[id] += w
		}
	}

	// Community internal weight and total weight
	commInternal := make(map[int]float64) // sum of weights inside community
	commTotal := make(map[int]float64)    // sum of degrees of nodes in community

	for _, id := range nodeIDs {
		c := comm[id]
		commTotal[c] += degree[id]
		for neighbor, w := range adj[id] {
			if comm[neighbor] == c {
				commInternal[c] += w / 2 // each counted twice
			}
		}
	}

	// Phase 1: Local moving
	for iter := 0; iter < maxIterations; iter++ {
		improved := false

		for _, nodeID := range nodeIDs {
			currentComm := comm[nodeID]
			nodeDeg := degree[nodeID]

			// Weight to each neighboring community
			neighborComms := make(map[int]float64)
			for neighbor, w := range adj[nodeID] {
				neighborComms[comm[neighbor]] += w
			}

			// Remove node from current community
			commTotal[currentComm] -= nodeDeg
			commInternal[currentComm] -= neighborComms[currentComm]

			bestComm := currentComm
			bestGain := 0.0

			for targetComm, edgeWeight := range neighborComms {
				// Modularity gain of moving to targetComm
				gain := edgeWeight - commTotal[targetComm]*nodeDeg/(2*totalWeight)
				if gain > bestGain {
					bestGain = gain
					bestComm = targetComm
				}
			}

			// Re-check current community
			currentGain := neighborComms[currentComm] - commTotal[currentComm]*nodeDeg/(2*totalWeight)
			if currentGain >= bestGain {
				bestComm = currentComm
			}

			// Move node
			comm[nodeID] = bestComm
			commTotal[bestComm] += nodeDeg
			commInternal[bestComm] += neighborComms[bestComm]

			if bestComm != currentComm {
				improved = true
			}
		}

		if !improved {
			break
		}
	}

	return comm
}

func partitionToCommunities(partition map[string]int) Communities {
	comms := make(Communities)
	for nodeID, cid := range partition {
		comms[cid] = append(comms[cid], nodeID)
	}
	return comms
}

func splitOversized(g *graph.Graph, comms Communities, adj adjMap, maxSize int) Communities {
	result := make(Communities)
	nextID := 0

	for _, members := range comms {
		if len(members) <= maxSize {
			result[nextID] = members
			nextID++
			continue
		}

		// Sub-partition this community
		subAdj := make(adjMap, len(members))
		memberSet := make(map[string]bool, len(members))
		for _, m := range members {
			memberSet[m] = true
			subAdj[m] = make(map[string]float64)
		}
		for _, m := range members {
			for neighbor, w := range adj[m] {
				if memberSet[neighbor] {
					subAdj[m][neighbor] = w
				}
			}
		}

		subPartition := louvain(members, subAdj)
		subComms := partitionToCommunities(subPartition)

		for _, subMembers := range subComms {
			result[nextID] = subMembers
			nextID++
		}
	}

	return result
}

func reindex(comms Communities) Communities {
	type entry struct {
		id      int
		members []string
	}
	var entries []entry
	for id, members := range comms {
		sort.Strings(members)
		entries = append(entries, entry{id, members})
	}

	sort.Slice(entries, func(i, j int) bool {
		return len(entries[i].members) > len(entries[j].members)
	})

	result := make(Communities, len(entries))
	for i, e := range entries {
		result[i] = e.members
	}
	return result
}

// CohesionScore computes the ratio of actual intra-edges to max possible edges.
func CohesionScore(g *graph.Graph, members []string) float64 {
	n := len(members)
	if n <= 1 {
		return 1.0
	}

	memberSet := make(map[string]bool, n)
	for _, m := range members {
		memberSet[m] = true
	}

	intraEdges := 0
	for _, m := range members {
		for _, neighbor := range g.Neighbors(m) {
			if memberSet[neighbor] {
				intraEdges++
			}
		}
	}
	intraEdges /= 2 // undirected

	maxEdges := n * (n - 1) / 2
	if maxEdges == 0 {
		return 1.0
	}

	return math.Round(float64(intraEdges)/float64(maxEdges)*100) / 100
}

func scoreAll(g *graph.Graph, comms Communities) CohesionScores {
	scores := make(CohesionScores, len(comms))
	for cid, members := range comms {
		scores[cid] = CohesionScore(g, members)
	}
	return scores
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
