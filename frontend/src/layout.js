import ELK from "elkjs/lib/elk-api.js";
import ElkWorker from "elkjs/lib/elk-worker.min.js?worker";

// The worker keeps the UI responsive during the layout of a large graph.
const elk = new ELK({ workerFactory: () => new ElkWorker() });

const layoutOptions = {
  "elk.algorithm": "layered",
  "elk.direction": "RIGHT",
  "elk.edgeRouting": "SPLINES",
  "elk.layered.edgeRouting.splines.mode": "CONSERVATIVE",
  "elk.layered.layering.strategy": "NETWORK_SIMPLEX",
  "elk.layered.spacing.nodeNodeBetweenLayers": 200,
  "elk.spacing.nodeNode": 30,
  "elk.spacing.edgeEdge": 20,
  "elk.spacing.edgeNode": 50,
};

export async function layoutGraph(nodes, edges) {
  const result = await elk.layout({
    id: "root",
    layoutOptions,
    children: nodes.map(({ id, width, height }) => ({ id, width, height })),
    edges: edges.map(({ id, source, target }) => ({ id, sources: [source], targets: [target] })),
  });

  const positions = new Map(result.children.map(({ id, x, y }) => [id, { x, y }]));
  return nodes.map((node) => ({ ...node, position: positions.get(node.id) }));
}
