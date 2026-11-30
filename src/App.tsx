import { useState, useEffect } from "react";
import { invoke } from "@tauri-apps/api/core";
import SongList from "./components/SongList";
import SongEditor from "./components/SongEditor";

function App() {
  const [version, setVersion] = useState<string>("");
  const [selectedSongId, setSelectedSongId] = useState<string | null>(null);
  const [isNewSong, setIsNewSong] = useState(false);
  const [refreshTrigger, setRefreshTrigger] = useState(0);

  useEffect(() => {
    invoke<string>("get_app_version").then(setVersion);
  }, []);

  function handleNewSong() {
    setSelectedSongId(null);
    setIsNewSong(true);
  }

  function handleSelectSong(id: string) {
    setSelectedSongId(id);
    setIsNewSong(false);
  }

  function handleSaved() {
    setIsNewSong(false);
    setRefreshTrigger((n) => n + 1);
  }

  function handleDeleted() {
    setSelectedSongId(null);
    setIsNewSong(false);
    setRefreshTrigger((n) => n + 1);
  }

  function handleCancel() {
    if (isNewSong) {
      setIsNewSong(false);
      setSelectedSongId(null);
    }
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>WorshipRS</h1>
        {version && <span className="version">v{version}</span>}
      </header>
      <main className="app-main">
        <div className="panel library-panel">
          <SongList
            selectedId={selectedSongId}
            onSelect={handleSelectSong}
            onNewSong={handleNewSong}
            refreshTrigger={refreshTrigger}
          />
        </div>
        <div className="panel editor-panel">
          <SongEditor
            songId={selectedSongId}
            isNew={isNewSong}
            onSaved={handleSaved}
            onDeleted={handleDeleted}
            onCancel={handleCancel}
          />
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
