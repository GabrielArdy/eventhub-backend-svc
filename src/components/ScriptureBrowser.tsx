import { useState, useEffect } from "react";
import { invoke } from "@tauri-apps/api/core";

interface BibleVersionSummary {
  id: string;
  name: string;
  abbreviation: string;
  language: string;
}

interface BibleVerse {
  version_id: string;
  book: string;
  chapter: number;
  verse: number;
  text: string;
}

interface ScriptureBrowserProps {
  onAddToService?: (reference: string, verses: BibleVerse[]) => void;
}

const BOOKS = [
  "Genesis","Exodus","Leviticus","Numbers","Deuteronomy","Joshua","Judges","Ruth",
  "1 Samuel","2 Samuel","1 Kings","2 Kings","1 Chronicles","2 Chronicles",
  "Ezra","Nehemiah","Esther","Job","Psalms","Proverbs","Ecclesiastes","Song of Solomon",
  "Isaiah","Jeremiah","Lamentations","Ezekiel","Daniel","Hosea","Joel","Amos",
  "Obadiah","Jonah","Micah","Nahum","Habakkuk","Zephaniah","Haggai","Zechariah","Malachi",
  "Matthew","Mark","Luke","John","Acts","Romans",
  "1 Corinthians","2 Corinthians","Galatians","Ephesians","Philippians","Colossians",
  "1 Thessalonians","2 Thessalonians","1 Timothy","2 Timothy","Titus","Philemon",
  "Hebrews","James","1 Peter","2 Peter","1 John","2 John","3 John","Jude","Revelation",
];

export default function ScriptureBrowser({ onAddToService }: ScriptureBrowserProps) {
  const [versions, setVersions] = useState<BibleVersionSummary[]>([]);
  const [selectedVersion, setSelectedVersion] = useState<string>("");
  const [referenceInput, setReferenceInput] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [verses, setVerses] = useState<BibleVerse[]>([]);
  const [error, setError] = useState("");
  const [bookFilter, setBookFilter] = useState("");

  useEffect(() => {
    invoke<BibleVersionSummary[]>("list_bible_versions").then((v) => {
      setVersions(v);
      if (v.length > 0) {
        setSelectedVersion(v[0].id);
      }
    });
  }, []);

  async function handleLookup() {
    if (!selectedVersion || !referenceInput.trim()) return;
    setError("");
    setVerses([]);
    try {
      const result = await invoke<BibleVerse[]>("get_bible_verse_range", {
        versionId: selectedVersion,
        reference: referenceInput.trim(),
      });
      setVerses(result);
    } catch (e) {
      setError(String(e));
    }
  }

  async function handleSearch() {
    if (!selectedVersion || !searchQuery.trim()) return;
    setError("");
    setVerses([]);
    try {
      const result = await invoke<BibleVerse[]>("search_bible", {
        versionId: selectedVersion,
        query: searchQuery.trim(),
      });
      setVerses(result);
    } catch (e) {
      setError(String(e));
    }
  }

  function handleKeyDown(e: React.KeyboardEvent, action: () => void) {
    if (e.key === "Enter") {
      e.preventDefault();
      action();
    }
  }

  const filteredBooks = bookFilter
    ? BOOKS.filter((b) => b.toLowerCase().startsWith(bookFilter.toLowerCase()))
    : BOOKS;

  return (
    <div className="scripture-browser">
      <div className="scripture-version-select">
        {versions.length > 0 ? (
          <select
            value={selectedVersion}
            onChange={(e) => setSelectedVersion(e.target.value)}
            className="scripture-select"
          >
            {versions.map((v) => (
              <option key={v.id} value={v.id}>
                {v.abbreviation} - {v.name}
              </option>
            ))}
          </select>
        ) : (
          <div className="scripture-no-versions">No Bible versions imported</div>
        )}
      </div>

      <div className="scripture-lookup">
        <input
          type="text"
          className="scripture-input"
          placeholder="Reference (e.g. John 3:16)"
          value={referenceInput}
          onChange={(e) => setReferenceInput(e.target.value)}
          onKeyDown={(e) => handleKeyDown(e, handleLookup)}
        />
        <button className="scripture-btn" onClick={handleLookup}>
          Go
        </button>
      </div>

      <div className="scripture-search">
        <input
          type="text"
          className="scripture-input"
          placeholder="Search verses..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          onKeyDown={(e) => handleKeyDown(e, handleSearch)}
        />
        <button className="scripture-btn" onClick={handleSearch}>
          Find
        </button>
      </div>

      <div className="scripture-book-list">
        <input
          type="text"
          className="scripture-input book-filter"
          placeholder="Filter books..."
          value={bookFilter}
          onChange={(e) => setBookFilter(e.target.value)}
        />
        <div className="book-grid">
          {filteredBooks.map((book) => (
            <button
              key={book}
              className="book-btn"
              onClick={() => {
                setReferenceInput(`${book} 1:1`);
                setBookFilter("");
              }}
            >
              {book}
            </button>
          ))}
        </div>
      </div>

      {error && <div className="scripture-error">{error}</div>}

      {verses.length > 0 && (
        <div className="scripture-results">
          <div className="scripture-results-header">
            <span>{verses.length} verse{verses.length !== 1 ? "s" : ""}</span>
            {onAddToService && (
              <button
                className="scripture-btn add-to-service-btn"
                onClick={() => onAddToService(referenceInput || searchQuery, verses)}
              >
                Add to Service
              </button>
            )}
          </div>
          <div className="scripture-verse-list">
            {verses.map((v, i) => (
              <div key={i} className="scripture-verse">
                <span className="verse-ref">
                  {v.chapter}:{v.verse}
                </span>
                <span className="verse-text">{v.text}</span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
