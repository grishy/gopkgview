import { Panel } from "@xyflow/react";
import "./controls.css";

const typeToggles = [
  { key: "showExt", text: "External", description: "Show the packages of dependency modules." },
  { key: "showStd", text: "Std", description: "Show the packages of the Go standard library." },
  { key: "showErr", text: "Failed", description: "Show the packages that go list cannot load." },
];

function ToggleButton({ text, description, active, onClick }) {
  return (
    <button
      type="button"
      title={description}
      aria-pressed={active}
      onClick={onClick}
      className={active ? "gopkgview-btn gopkgview-btn-active" : "gopkgview-btn"}
    >
      {text}
    </button>
  );
}

export default function GoPkgViewControls({ filters, setFilters, selectedId, onUnselect, hoveredPkg }) {
  const toggle = (key) => setFilters((current) => ({ ...current, [key]: !current[key] }));

  return (
    <>
      {selectedId && (
        <Panel position="top-left">
          <div className="gopkgview-box gopkgview-row">
            <button type="button" onClick={onUnselect} className="gopkgview-btn gopkgview-btn-close">
              ✕ Unselect
            </button>
            <ToggleButton
              text="Show only direct edges"
              description="Show only the edges of the selected package."
              active={filters.onlySelectedEdges}
              onClick={() => toggle("onlySelectedEdges")}
            />
          </div>
          <div className="gopkgview-box gopkgview-text">{selectedId}</div>
        </Panel>
      )}

      <Panel position="top-right" className="gopkgview-right">
        <div className="gopkgview-box gopkgview-row">
          {typeToggles.map(({ key, text, description }) => (
            <ToggleButton
              key={key}
              text={text}
              description={description}
              active={filters[key]}
              onClick={() => toggle(key)}
            />
          ))}
        </div>
        {hoveredPkg && (
          <div className="gopkgview-box gopkgview-text">
            {hoveredPkg.importPath}
            {hoveredPkg.error && <div className="gopkgview-error">{hoveredPkg.error}</div>}
          </div>
        )}
      </Panel>
    </>
  );
}
