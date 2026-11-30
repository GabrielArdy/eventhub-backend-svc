import { useState } from "react";
import { invoke } from "@tauri-apps/api/core";

function App() {
  const [version, setVersion] = useState<string>("");

  async function loadVersion() {
    const v = await invoke<string>("get_app_version");
    setVersion(v);
  }

  if (!version) {
    loadVersion();
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>WorshipRS</h1>
        {version && <span className="version">v{version}</span>}
      </header>
      <main className="app-main">
        <div className="panel library-panel">
          <h2>Library</h2>
          <p>Songs, Scripture, Media</p>
        </div>
        <div className="panel editor-panel">
          <h2>Editor</h2>
          <p>Select an item to edit</p>
        </div>
        <div className="panel service-panel">
          <h2>Service Plan</h2>
          <p>Drag items here</p>
        </div>
      </main>
      <footer className="app-footer">
        <div className="preview-pane">
          <h3>Preview</h3>
        </div>
        <div className="live-pane">
          <h3>Live Output</h3>
        </div>
      </footer>
    </div>
  );
}

export default App;
