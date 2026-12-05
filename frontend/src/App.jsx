import { useEffect, useMemo, useState } from "react";
import {
  Background,
  BackgroundVariant,
  Controls,
  getNodesBounds,
  MarkerType,
  MiniMap,
  ReactFlow,
  ReactFlowProvider,
  useEdgesState,
  useNodesState,
  useReactFlow,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";

import GoPkgViewControls from "./GoPkgViewControls";
import { layoutGraph } from "./layout";

// Node background. Local packages ("loc") use the default background.
const typeColor = {
  std: "#ecfccb",
  ext: "#eff6ff",
  err: "#ffefef",
};

const colorToSelected = "rgb(34 197 94)";
const colorFromSelected = "rgb(59 130 246)";
const colorHovered = "rgb(255 0 0)";

const initialFilters = {
  showStd: false,
  showExt: false,
  showErr: true,
  onlySelectedEdges: false,
};

export default function App() {
  return (
    <ReactFlowProvider>
      <GraphView />
    </ReactFlowProvider>
  );
}

function GraphView() {
  const [graph, setGraph] = useState(null);
  const [error, setError] = useState(null);
  const [filters, setFilters] = useState(initialFilters);
  const [selectedId, setSelectedId] = useState(null);
  const [hoveredId, setHoveredId] = useState(null);

  const [nodes, setNodes, onNodesChange] = useNodesState([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState([]);
  const { fitBounds } = useReactFlow();

  useEffect(() => {
    fetch("/data")
      .then((res) => {
        if (!res.ok) {
          throw new Error(`GET /data: ${res.status} ${res.statusText}`);
        }
        return res.json();
      })
      .then(setGraph)
      .catch((err) => setError(err.message));
  }, []);

  useEffect(() => {
    if (!graph) return;

    const { packages, imports } = visibleGraph(graph, filters, selectedId);
    const flowEdges = imports.map(toFlowEdge);
    const flowNodes = toFlowNodes(packages, imports);

    // Ignore a layout that finishes after a newer layout starts.
    let stale = false;
    layoutGraph(flowNodes, flowEdges)
      .then((positionedNodes) => {
        if (stale) return;
        setNodes(positionedNodes);
        setEdges(flowEdges);
        // Use the bounds from the layout. fitView is too early here: React Flow did not measure the new nodes yet.
        fitBounds(getNodesBounds(positionedNodes));
      })
      .catch((err) => setError(`Layout failed: ${err.message}`));

    return () => {
      stale = true;
    };
  }, [graph, filters, selectedId, setNodes, setEdges, fitBounds]);

  // The hovered node can disappear after a new layout.
  const hoveredPkg = nodes.find((node) => node.id === hoveredId)?.data.pkg ?? null;
  const activeHoverId = hoveredPkg ? hoveredId : null;

  const styledNodes = useMemo(() => highlightNodes(nodes, edges, activeHoverId), [nodes, edges, activeHoverId]);
  const styledEdges = useMemo(
    () => edges.map((edge) => ({ ...edge, ...edgeStyle(edge, activeHoverId, selectedId) })),
    [edges, activeHoverId, selectedId],
  );

  if (error) return <p className="gopkgview-message">Error: {error}</p>;
  if (!graph) return <p className="gopkgview-message">Loading...</p>;

  return (
    <ReactFlow
      nodes={styledNodes}
      edges={styledEdges}
      onNodesChange={onNodesChange}
      onEdgesChange={onEdgesChange}
      onNodeClick={(_, node) => setSelectedId(node.id)}
      onNodeMouseEnter={(_, node) => setHoveredId(node.id)}
      onNodeMouseLeave={() => setHoveredId(null)}
      minZoom={0.1}
      maxZoom={3}
      forceColorMode="light"
    >
      <MiniMap nodeStrokeWidth={3} />
      <Controls />
      <GoPkgViewControls
        filters={filters}
        setFilters={setFilters}
        selectedId={selectedId}
        onUnselect={() => {
          setSelectedId(null);
          setFilters((current) => ({ ...current, onlySelectedEdges: false }));
        }}
        hoveredPkg={hoveredPkg}
      />
      <Background variant={BackgroundVariant.Dots} gap={12} size={1} />
    </ReactFlow>
  );
}

function visibleGraph(graph, filters, selectedId) {
  let packages = graph.nodes;
  let imports = graph.edges;

  if (selectedId) {
    const neighbors = new Set([selectedId]);
    for (const { from, to } of imports) {
      if (from === selectedId) neighbors.add(to);
      if (to === selectedId) neighbors.add(from);
    }
    packages = packages.filter((pkg) => neighbors.has(pkg.importPath));
  }

  packages = packages.filter((pkg) => pkg.importPath === selectedId || isTypeShown(pkg.type, filters));

  const shown = new Set(packages.map((pkg) => pkg.importPath));
  imports = imports.filter(({ from, to }) => shown.has(from) && shown.has(to));

  if (selectedId && filters.onlySelectedEdges) {
    imports = imports.filter(({ from, to }) => from === selectedId || to === selectedId);
  }

  return { packages, imports };
}

function isTypeShown(type, filters) {
  switch (type) {
    case "loc":
      return true;
    case "std":
      return filters.showStd;
    case "ext":
      return filters.showExt;
    case "err":
      return filters.showErr;
    default:
      throw new Error(`Unknown package type: ${type}`);
  }
}

function toFlowNodes(packages, imports) {
  const importers = new Set(imports.map(({ from }) => from));
  const imported = new Set(imports.map(({ to }) => to));

  return packages.map((pkg) => {
    const label = packageLabel(pkg);
    return {
      id: pkg.importPath,
      type: nodeType(imported.has(pkg.importPath), importers.has(pkg.importPath)),
      data: { label, pkg },
      position: { x: 0, y: 0 },
      width: Math.max(80, label.length * 7), // Approximately 7 px for each character.
      height: 40,
      style: { background: typeColor[pkg.type] },
      targetPosition: "left",
      sourcePosition: "right",
      connectable: false,
      deletable: false,
    };
  });
}

// A main package shows its directory name, because go build gives this name to the binary.
function packageLabel(pkg) {
  if (pkg.type !== "loc") return pkg.importPath;
  if (pkg.name === "main") return pkg.importPath.split("/").pop();
  return pkg.name;
}

// An "input" node has only an output handle. An "output" node has only an input handle.
function nodeType(hasIncoming, hasOutgoing) {
  if (hasIncoming && !hasOutgoing) return "output";
  if (!hasIncoming && hasOutgoing) return "input";
  return "default";
}

function toFlowEdge({ from, to }) {
  return {
    id: `${from}->${to}`,
    source: from,
    target: to,
    deletable: false,
    reconnectable: false,
  };
}

function marker(color, size = 24) {
  return { type: MarkerType.Arrow, width: size, height: size, color };
}

function highlightNodes(nodes, edges, hoveredId) {
  if (!hoveredId) return nodes;

  const connected = new Set([hoveredId]);
  for (const { source, target } of edges) {
    if (source === hoveredId) connected.add(target);
    if (target === hoveredId) connected.add(source);
  }

  return nodes.map((node) => ({
    ...node,
    style: { ...node.style, opacity: connected.has(node.id) ? 1 : 0.2 },
  }));
}

function edgeStyle(edge, hoveredId, selectedId) {
  if (hoveredId) {
    if (edge.source === hoveredId || edge.target === hoveredId) {
      return { style: { stroke: colorHovered }, markerEnd: marker(colorHovered, 32) };
    }
    return { style: { opacity: 0.1 }, markerEnd: marker() };
  }
  if (edge.target === selectedId) {
    return { style: { stroke: colorToSelected }, markerEnd: marker(colorToSelected) };
  }
  if (edge.source === selectedId) {
    return { style: { stroke: colorFromSelected }, markerEnd: marker(colorFromSelected) };
  }
  return { style: {}, markerEnd: marker() };
}
