interface ToolbarProps {
  version: string;
  isLive: boolean;
  onGoLive: () => void;
  onBlackScreen: () => void;
  onClearOutput: () => void;
  onNewService: () => void;
  onOpenService: () => void;
  onSaveService: () => void;
}

export default function Toolbar({
  version,
  isLive,
  onGoLive,
  onBlackScreen,
  onClearOutput,
  onNewService,
  onOpenService,
  onSaveService,
}: ToolbarProps) {
  return (
    <header className="toolbar">
      <div className="toolbar-left">
        <h1 className="toolbar-title">WorshipRS</h1>
        {version && <span className="toolbar-version">v{version}</span>}
      </div>
      <div className="toolbar-center">
        <div className="toolbar-group">
          <button className="toolbar-btn" onClick={onNewService} title="New Service (Ctrl+N)">
            <span className="toolbar-icon">+</span>
            <span>New</span>
          </button>
          <button className="toolbar-btn" onClick={onOpenService} title="Open Service (Ctrl+O)">
            <span className="toolbar-icon">&#128194;</span>
            <span>Open</span>
          </button>
          <button className="toolbar-btn" onClick={onSaveService} title="Save Service (Ctrl+S)">
            <span className="toolbar-icon">&#128190;</span>
            <span>Save</span>
          </button>
        </div>
      </div>
      <div className="toolbar-right">
        <div className="toolbar-group output-controls">
          <button
            className={`toolbar-btn go-live-btn ${isLive ? "active" : ""}`}
            onClick={onGoLive}
            title="Go Live (Space)"
          >
            GO LIVE
          </button>
          <button className="toolbar-btn black-btn" onClick={onBlackScreen} title="Black Screen (B)">
            BLACK
          </button>
          <button className="toolbar-btn clear-btn" onClick={onClearOutput} title="Clear Output (Esc)">
            CLEAR
          </button>
        </div>
      </div>
    </header>
  );
}
