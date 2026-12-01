import { useState, useEffect } from "react";
import { invoke } from "@tauri-apps/api/core";

interface LyricLine {
  text: string;
  chord: string;
  translation: string;
}

interface SongSection {
  id: string;
  section_type: string;
  label: string;
  lines: LyricLine[];
  sort_order: number;
}

interface Song {
  id: string;
  title: string;
  author: string;
  copyright: string;
  ccli_number: string;
  song_key: string;
  tempo: number | null;
  time_signature: string;
  tags: string[];
  notes: string;
  sections: SongSection[];
  arrangement: string[];
  created_at: string;
  updated_at: string;
  last_used_at: string | null;
}

const SECTION_TYPES = [
  "Verse", "Chorus", "Bridge", "PreChorus", "Tag",
  "Ending", "Intro", "Outro", "Interlude", "Other",
];

interface SongEditorProps {
  songId: string | null;
  isNew: boolean;
  onSaved: () => void;
  onDeleted: () => void;
  onCancel: () => void;
}

export default function SongEditor({ songId, isNew, onSaved, onDeleted, onCancel }: SongEditorProps) {
  const [title, setTitle] = useState("");
  const [author, setAuthor] = useState("");
  const [copyright, setCopyright] = useState("");
  const [ccliNumber, setCcliNumber] = useState("");
  const [songKey, setSongKey] = useState("");
  const [tempo, setTempo] = useState<string>("");
  const [timeSignature, setTimeSignature] = useState("4/4");
  const [tags, setTags] = useState("");
  const [notes, setNotes] = useState("");
  const [sections, setSections] = useState<SongSection[]>([]);
  const [originalSong, setOriginalSong] = useState<Song | null>(null);

  useEffect(() => {
    if (songId && !isNew) {
      loadSong(songId);
    } else {
      resetForm();
    }
  }, [songId, isNew]);

  async function loadSong(id: string) {
    try {
      const song = await invoke<Song>("get_song", { id });
      setOriginalSong(song);
      setTitle(song.title);
      setAuthor(song.author);
      setCopyright(song.copyright);
      setCcliNumber(song.ccli_number);
      setSongKey(song.song_key);
      setTempo(song.tempo?.toString() ?? "");
      setTimeSignature(song.time_signature);
      setTags(song.tags.join(", "));
      setNotes(song.notes);
      setSections(song.sections);
    } catch (err) {
      console.error("Failed to load song:", err);
    }
  }

  function resetForm() {
    setOriginalSong(null);
    setTitle("");
    setAuthor("");
    setCopyright("");
    setCcliNumber("");
    setSongKey("");
    setTempo("");
    setTimeSignature("4/4");
    setTags("");
    setNotes("");
    setSections([]);
  }

  async function handleSave() {
    const tagList = tags.split(",").map((t) => t.trim()).filter((t) => t);
    const tempoNum = tempo ? parseInt(tempo, 10) : null;

    if (isNew) {
      try {
        await invoke("create_song", {
          song: {
            title,
            author,
            copyright,
            ccli_number: ccliNumber,
            song_key: songKey,
            tempo: tempoNum,
            time_signature: timeSignature,
            tags: tagList,
            notes,
            sections: sections.map((s) => ({
              section_type: s.section_type,
              label: s.label,
              lines: s.lines,
            })),
          },
        });
        onSaved();
      } catch (err) {
        console.error("Failed to create song:", err);
      }
    } else if (originalSong) {
      try {
        await invoke("update_song", {
          song: {
            ...originalSong,
            title,
            author,
            copyright,
            ccli_number: ccliNumber,
            song_key: songKey,
            tempo: tempoNum,
            time_signature: timeSignature,
            tags: tagList,
            notes,
            sections,
          },
        });
        onSaved();
      } catch (err) {
        console.error("Failed to update song:", err);
      }
    }
  }

  async function handleDelete() {
    if (!songId || isNew) return;
    if (!confirm("Delete this song?")) return;
    try {
      await invoke("delete_song", { id: songId });
      onDeleted();
    } catch (err) {
      console.error("Failed to delete song:", err);
    }
  }

  function addSection() {
    const newSection: SongSection = {
      id: crypto.randomUUID(),
      section_type: "Verse",
      label: `Verse ${sections.filter((s) => s.section_type === "Verse").length + 1}`,
      lines: [{ text: "", chord: "", translation: "" }],
      sort_order: sections.length,
    };
    setSections([...sections, newSection]);
  }

  function updateSection(index: number, updates: Partial<SongSection>) {
    const updated = [...sections];
    updated[index] = { ...updated[index], ...updates };
    setSections(updated);
  }

  function removeSection(index: number) {
    setSections(sections.filter((_, i) => i !== index));
  }

  function updateLine(sectionIndex: number, lineIndex: number, text: string) {
    const updated = [...sections];
    const lines = [...updated[sectionIndex].lines];
    lines[lineIndex] = { ...lines[lineIndex], text };
    updated[sectionIndex] = { ...updated[sectionIndex], lines };
    setSections(updated);
  }

  function addLine(sectionIndex: number) {
    const updated = [...sections];
    const lines = [...updated[sectionIndex].lines, { text: "", chord: "", translation: "" }];
    updated[sectionIndex] = { ...updated[sectionIndex], lines };
    setSections(updated);
  }

  function removeLine(sectionIndex: number, lineIndex: number) {
    const updated = [...sections];
    const lines = updated[sectionIndex].lines.filter((_, i) => i !== lineIndex);
    updated[sectionIndex] = { ...updated[sectionIndex], lines };
    setSections(updated);
  }

  function moveSection(index: number, direction: -1 | 1) {
    const target = index + direction;
    if (target < 0 || target >= sections.length) return;
    const updated = [...sections];
    [updated[index], updated[target]] = [updated[target], updated[index]];
    setSections(updated);
  }

  if (!songId && !isNew) {
    return (
      <div className="editor-empty">
        <p>Select a song to edit, or click + to create a new one.</p>
      </div>
    );
  }

  return (
    <div className="song-editor">
      <div className="editor-toolbar">
        <h2>{isNew ? "New Song" : "Edit Song"}</h2>
        <div className="editor-actions">
          <button className="btn btn-save" onClick={handleSave}>Save</button>
          <button className="btn btn-cancel" onClick={onCancel}>Cancel</button>
          {!isNew && <button className="btn btn-delete" onClick={handleDelete}>Delete</button>}
        </div>
      </div>

      <div className="editor-form">
        <div className="form-row">
          <label>Title</label>
          <input type="text" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Song title" />
        </div>
        <div className="form-row-group">
          <div className="form-row">
            <label>Author</label>
            <input type="text" value={author} onChange={(e) => setAuthor(e.target.value)} placeholder="Author / Composer" />
          </div>
          <div className="form-row">
            <label>Copyright</label>
            <input type="text" value={copyright} onChange={(e) => setCopyright(e.target.value)} placeholder="Copyright info" />
          </div>
        </div>
        <div className="form-row-group">
          <div className="form-row">
            <label>CCLI #</label>
            <input type="text" value={ccliNumber} onChange={(e) => setCcliNumber(e.target.value)} placeholder="CCLI number" />
          </div>
          <div className="form-row">
            <label>Key</label>
            <input type="text" value={songKey} onChange={(e) => setSongKey(e.target.value)} placeholder="e.g. G, Am" />
          </div>
          <div className="form-row">
            <label>Tempo</label>
            <input type="number" value={tempo} onChange={(e) => setTempo(e.target.value)} placeholder="BPM" />
          </div>
          <div className="form-row">
            <label>Time</label>
            <input type="text" value={timeSignature} onChange={(e) => setTimeSignature(e.target.value)} placeholder="4/4" />
          </div>
        </div>
        <div className="form-row">
          <label>Tags</label>
          <input type="text" value={tags} onChange={(e) => setTags(e.target.value)} placeholder="Comma-separated tags" />
        </div>

        <div className="sections-header">
          <h3>Sections</h3>
          <button className="btn btn-add-section" onClick={addSection}>+ Add Section</button>
        </div>

        {sections.map((section, si) => (
          <div key={section.id} className="section-block">
            <div className="section-header">
              <select
                value={section.section_type}
                onChange={(e) => updateSection(si, { section_type: e.target.value })}
              >
                {SECTION_TYPES.map((t) => (
                  <option key={t} value={t}>{t}</option>
                ))}
              </select>
              <input
                type="text"
                className="section-label"
                value={section.label}
                onChange={(e) => updateSection(si, { label: e.target.value })}
                placeholder="Label"
              />
              <div className="section-actions">
                <button onClick={() => moveSection(si, -1)} disabled={si === 0} title="Move up">&#9650;</button>
                <button onClick={() => moveSection(si, 1)} disabled={si === sections.length - 1} title="Move down">&#9660;</button>
                <button onClick={() => removeSection(si)} title="Remove section">&times;</button>
              </div>
            </div>
            <div className="section-lines">
              {section.lines.map((line, li) => (
                <div key={li} className="lyric-line">
                  <input
                    type="text"
                    value={line.text}
                    onChange={(e) => updateLine(si, li, e.target.value)}
                    placeholder="Lyric line..."
                  />
                  <button className="btn-remove-line" onClick={() => removeLine(si, li)} title="Remove line">&times;</button>
                </div>
              ))}
              <button className="btn-add-line" onClick={() => addLine(si)}>+ Line</button>
            </div>
          </div>
        ))}

        <div className="form-row">
          <label>Notes</label>
          <textarea value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Performance notes..." rows={3} />
        </div>
      </div>
    </div>
  );
}
