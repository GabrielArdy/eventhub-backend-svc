import { useState } from "react";
import SongList from "./SongList";
import ScriptureBrowser from "./ScriptureBrowser";
import ThemeBrowser from "./ThemeBrowser";

type LibraryTab = "songs" | "scripture" | "themes" | "media";

interface LibraryBrowserProps {
  selectedSongId: string | null;
  onSelectSong: (id: string) => void;
  onNewSong: () => void;
  refreshTrigger: number;
}

export default function LibraryBrowser({
  selectedSongId,
  onSelectSong,
  onNewSong,
  refreshTrigger,
}: LibraryBrowserProps) {
  const [activeTab, setActiveTab] = useState<LibraryTab>("songs");

  const tabs: { key: LibraryTab; label: string }[] = [
    { key: "songs", label: "Songs" },
    { key: "scripture", label: "Scripture" },
    { key: "themes", label: "Themes" },
    { key: "media", label: "Media" },
  ];

  return (
    <div className="library-browser">
      <div className="library-tabs">
        {tabs.map((tab) => (
          <button
            key={tab.key}
            className={`library-tab ${activeTab === tab.key ? "active" : ""}`}
            onClick={() => setActiveTab(tab.key)}
          >
            {tab.label}
          </button>
        ))}
      </div>
      <div className="library-content">
        {activeTab === "songs" && (
          <SongList
            selectedId={selectedSongId}
            onSelect={onSelectSong}
            onNewSong={onNewSong}
            refreshTrigger={refreshTrigger}
          />
        )}
        {activeTab === "scripture" && <ScriptureBrowser />}
        {activeTab === "themes" && <ThemeBrowser />}
        {activeTab === "media" && (
          <div className="placeholder-content">
            <div className="placeholder-icon">&#127910;</div>
            <p>Media Library</p>
            <p className="placeholder-hint">Images, videos, and backgrounds coming in M9</p>
          </div>
        )}
      </div>
    </div>
  );
}
