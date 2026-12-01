import { useState, useEffect, useCallback } from "react";
import { invoke } from "@tauri-apps/api/core";

interface SongSummary {
  id: string;
  title: string;
  author: string;
  song_key: string;
  tags: string[];
  updated_at: string;
  last_used_at: string | null;
}

interface SongListProps {
  selectedId: string | null;
  onSelect: (id: string) => void;
  onNewSong: () => void;
  refreshTrigger: number;
}

export default function SongList({ selectedId, onSelect, onNewSong, refreshTrigger }: SongListProps) {
  const [songs, setSongs] = useState<SongSummary[]>([]);
  const [searchQuery, setSearchQuery] = useState("");

  const loadSongs = useCallback(async () => {
    try {
      let results: SongSummary[];
      if (searchQuery.trim()) {
        results = await invoke<SongSummary[]>("search_songs", { query: searchQuery });
      } else {
        results = await invoke<SongSummary[]>("list_songs", { offset: 0, limit: 100 });
      }
      setSongs(results);
    } catch (err) {
      console.error("Failed to load songs:", err);
    }
  }, [searchQuery]);

  useEffect(() => {
    loadSongs();
  }, [loadSongs, refreshTrigger]);

  return (
    <div className="song-list">
      <div className="song-list-header">
        <input
          type="text"
          className="search-input"
          placeholder="Search songs..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
        />
        <button className="btn-new" onClick={onNewSong} title="New Song">+</button>
      </div>
      <div className="song-list-items">
        {songs.map((song) => (
          <div
            key={song.id}
            className={`song-item ${selectedId === song.id ? "selected" : ""}`}
            onClick={() => onSelect(song.id)}
          >
            <div className="song-item-title">{song.title}</div>
            <div className="song-item-meta">
              {song.author && <span>{song.author}</span>}
              {song.song_key && <span className="song-key">{song.song_key}</span>}
            </div>
          </div>
        ))}
        {songs.length === 0 && (
          <div className="song-list-empty">
            {searchQuery ? "No songs found" : "No songs yet. Click + to create one."}
          </div>
        )}
      </div>
    </div>
  );
}
