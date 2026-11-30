import { useState } from "react";
import SongList from "./SongList";

type LibraryTab = "songs" | "scripture" | "media" | "presentations";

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
    { key: "media", label: "Media" },
    { key: "presentations", label: "Slides" },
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
        {activeTab === "scripture" && (
          <div className="placeholder-content">
            <div className="placeholder-icon">&#128214;</div>
            <p>Scripture Browser</p>
            <p className="placeholder-hint">Book / Chapter / Verse picker coming in M6</p>
          </div>
        )}
        {activeTab === "media" && (
          <div className="placeholder-content">
            <div className="placeholder-icon">&#127910;</div>
            <p>Media Library</p>
            <p className="placeholder-hint">Images, videos, and backgrounds coming in M9</p>
          </div>
        )}
        {activeTab === "presentations" && (
          <div className="placeholder-content">
            <div className="placeholder-icon">&#128196;</div>
            <p>Presentations</p>
            <p className="placeholder-hint">Slide decks and announcements coming in M5</p>
          </div>
        )}
      </div>
    </div>
  );
}
