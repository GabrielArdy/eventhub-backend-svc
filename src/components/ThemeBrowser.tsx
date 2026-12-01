import { useState, useEffect, useCallback } from "react";
import { invoke } from "@tauri-apps/api/core";

interface ThemeSummary {
  id: string;
  name: string;
  description: string;
  is_default: boolean;
}

interface ThemeData {
  id: string;
  name: string;
  description: string;
  background: Record<string, unknown>;
  text_style: Record<string, unknown>;
  is_default: boolean;
}

export default function ThemeBrowser() {
  const [themes, setThemes] = useState<ThemeSummary[]>([]);
  const [selectedTheme, setSelectedTheme] = useState<ThemeData | null>(null);

  const loadThemes = useCallback(async () => {
    try {
      const result = await invoke<ThemeSummary[]>("list_themes");
      setThemes(result);
    } catch (err) {
      console.error("Failed to load themes:", err);
    }
  }, []);

  useEffect(() => {
    loadThemes();
  }, [loadThemes]);

  async function handleSelectTheme(id: string) {
    try {
      const theme = await invoke<ThemeData>("get_theme", { id });
      setSelectedTheme(theme);
    } catch (err) {
      console.error("Failed to load theme:", err);
    }
  }

  async function handleSetDefault(id: string) {
    try {
      await invoke("set_default_theme", { id });
      await loadThemes();
    } catch (err) {
      console.error("Failed to set default:", err);
    }
  }

  async function handleDelete(id: string) {
    try {
      await invoke("delete_theme", { id });
      setSelectedTheme(null);
      await loadThemes();
    } catch (err) {
      console.error("Failed to delete theme:", err);
    }
  }

  if (selectedTheme) {
    return (
      <div className="theme-browser">
        <div className="theme-browser-header">
          <button className="btn-icon" onClick={() => setSelectedTheme(null)} title="Back">
            &larr;
          </button>
          <h3>{selectedTheme.name}</h3>
        </div>
        <div className="theme-detail">
          <p className="theme-description">{selectedTheme.description}</p>
          <div className="theme-preview-box">
            <div className="theme-preview-label">Background</div>
            <pre className="theme-json">{JSON.stringify(selectedTheme.background, null, 2)}</pre>
          </div>
          <div className="theme-preview-box">
            <div className="theme-preview-label">Text Style</div>
            <pre className="theme-json">{JSON.stringify(selectedTheme.text_style, null, 2)}</pre>
          </div>
          <div className="theme-actions">
            {!selectedTheme.is_default && (
              <button
                className="btn-primary"
                onClick={() => handleSetDefault(selectedTheme.id)}
              >
                Set as Default
              </button>
            )}
            <button
              className="btn-secondary btn-danger"
              onClick={() => handleDelete(selectedTheme.id)}
            >
              Delete
            </button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="theme-browser">
      <div className="theme-browser-header">
        <h3>Themes</h3>
      </div>
      <div className="theme-list">
        {themes.length === 0 ? (
          <div className="service-plan-empty">
            <p>No themes available</p>
          </div>
        ) : (
          themes.map((theme) => (
            <div
              key={theme.id}
              className="theme-item"
              onClick={() => handleSelectTheme(theme.id)}
            >
              <div className="theme-item-info">
                <div className="theme-item-name">
                  {theme.name}
                  {theme.is_default && <span className="theme-default-badge">Default</span>}
                </div>
                <div className="theme-item-desc">{theme.description}</div>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
