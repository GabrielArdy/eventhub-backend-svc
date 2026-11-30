//! OpenLyrics XML import and export.
//!
//! OpenLyrics is an open XML format for sharing worship song lyrics.
//! See <http://openlyrics.org/> for the specification.

use crate::error::{ImportError, ImportResult};
use quick_xml::events::{BytesEnd, BytesStart, BytesText, Event};
use quick_xml::{Reader, Writer};
use std::io::Cursor;
use std::path::Path;
use worship_songs::{CreateSection, CreateSong, LyricLine, SectionType, Song};

/// Import an OpenLyrics XML file into a `CreateSong`.
pub fn import_from_file(path: &Path) -> ImportResult<CreateSong> {
    let text = std::fs::read_to_string(path)?;
    import_from_xml(&text)
}

/// Parse an OpenLyrics XML string into a `CreateSong`.
pub fn import_from_xml(xml: &str) -> ImportResult<CreateSong> {
    let mut reader = Reader::from_str(xml);

    let mut title = String::new();
    let mut author = String::new();
    let mut copyright = String::new();
    let mut ccli = String::new();
    let mut song_key = String::new();
    let mut tempo: Option<u32> = None;

    let mut sections: Vec<CreateSection> = Vec::new();

    let mut in_properties = false;
    let mut in_titles = false;
    let mut in_authors = false;
    let mut in_lyrics = false;
    let mut in_verse = false;
    let mut in_lines = false;
    let mut capture_text = false;

    let mut current_section_type = SectionType::Verse;
    let mut current_label = String::new();
    let mut current_lines: Vec<LyricLine> = Vec::new();
    let mut current_text = String::new();

    let mut buf = Vec::new();

    loop {
        match reader.read_event_into(&mut buf) {
            Ok(Event::Start(ref e)) => {
                let name_bytes = e.name();
                let local = local_name(name_bytes.as_ref());
                match local {
                    b"properties" => in_properties = true,
                    b"titles" => in_titles = true,
                    b"authors" => in_authors = true,
                    b"lyrics" => in_lyrics = true,
                    b"title" if in_titles => capture_text = true,
                    b"author" if in_authors => capture_text = true,
                    b"copyright" if in_properties => capture_text = true,
                    b"ccliNo" if in_properties => capture_text = true,
                    b"key" if in_properties => capture_text = true,
                    b"tempo" if in_properties => {
                        capture_text = true;
                    }
                    b"verse" if in_lyrics => {
                        in_verse = true;
                        let name = attr_value(e, b"name").unwrap_or_default();
                        let (st, label) = parse_verse_name(&name);
                        current_section_type = st;
                        current_label = label;
                        current_lines.clear();
                    }
                    b"lines" if in_verse => {
                        in_lines = true;
                        current_text.clear();
                    }
                    _ => {}
                }
            }
            Ok(Event::End(ref e)) => {
                let name_bytes = e.name();
                let local = local_name(name_bytes.as_ref());
                match local {
                    b"properties" => in_properties = false,
                    b"titles" => in_titles = false,
                    b"authors" => in_authors = false,
                    b"lyrics" => in_lyrics = false,
                    b"title" if capture_text => {
                        if title.is_empty() {
                            title = current_text.trim().to_string();
                        }
                        current_text.clear();
                        capture_text = false;
                    }
                    b"author" if capture_text => {
                        if author.is_empty() {
                            author = current_text.trim().to_string();
                        }
                        current_text.clear();
                        capture_text = false;
                    }
                    b"copyright" if capture_text => {
                        copyright = current_text.trim().to_string();
                        current_text.clear();
                        capture_text = false;
                    }
                    b"ccliNo" if capture_text => {
                        ccli = current_text.trim().to_string();
                        current_text.clear();
                        capture_text = false;
                    }
                    b"key" if capture_text => {
                        song_key = current_text.trim().to_string();
                        current_text.clear();
                        capture_text = false;
                    }
                    b"tempo" if capture_text => {
                        tempo = current_text.trim().parse().ok();
                        current_text.clear();
                        capture_text = false;
                    }
                    b"lines" if in_lines => {
                        let text = current_text.trim().to_string();
                        if !text.is_empty() {
                            for line_text in text.lines() {
                                let lt = line_text.trim();
                                if !lt.is_empty() {
                                    current_lines.push(LyricLine {
                                        text: lt.to_string(),
                                        chord: String::new(),
                                        translation: String::new(),
                                    });
                                }
                            }
                        }
                        in_lines = false;
                        current_text.clear();
                    }
                    b"verse" if in_verse => {
                        if !current_lines.is_empty() {
                            sections.push(CreateSection {
                                section_type: current_section_type,
                                label: current_label.clone(),
                                lines: std::mem::take(&mut current_lines),
                            });
                        }
                        in_verse = false;
                    }
                    _ => {
                        if capture_text || in_lines {
                            // keep accumulating
                        }
                    }
                }
            }
            Ok(Event::Text(ref e)) => {
                if capture_text || in_lines {
                    let decoded = e
                        .unescape()
                        .map_err(|err| ImportError::Xml(err.to_string()))?;
                    current_text.push_str(&decoded);
                }
            }
            Ok(Event::Empty(ref e)) => {
                let name_bytes = e.name();
                let local = local_name(name_bytes.as_ref());
                if local == b"br" && in_lines {
                    current_text.push('\n');
                }
            }
            Ok(Event::Eof) => break,
            Err(e) => return Err(ImportError::Xml(format!("XML parse error: {e}"))),
            _ => {}
        }
        buf.clear();
    }

    if title.is_empty() {
        return Err(ImportError::Parse(
            "No title found in OpenLyrics XML".to_string(),
        ));
    }

    Ok(CreateSong {
        title,
        author,
        copyright,
        ccli_number: ccli,
        song_key,
        tempo,
        time_signature: "4/4".to_string(),
        tags: vec!["imported".to_string(), "openlyrics".to_string()],
        notes: String::new(),
        sections,
    })
}

/// Export a song to OpenLyrics XML format.
pub fn export_to_xml(song: &Song) -> ImportResult<String> {
    let mut writer = Writer::new(Cursor::new(Vec::new()));

    writer
        .write_event(Event::Decl(quick_xml::events::BytesDecl::new(
            "1.0",
            Some("UTF-8"),
            None,
        )))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    let mut song_start = BytesStart::new("song");
    song_start.push_attribute(("xmlns", "http://openlyrics.info/namespace/2009/song"));
    song_start.push_attribute(("version", "0.9"));
    writer
        .write_event(Event::Start(song_start))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    // properties
    writer
        .write_event(Event::Start(BytesStart::new("properties")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    writer
        .write_event(Event::Start(BytesStart::new("titles")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;
    write_text_element(&mut writer, "title", &song.title)?;
    writer
        .write_event(Event::End(BytesEnd::new("titles")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    if !song.author.is_empty() {
        writer
            .write_event(Event::Start(BytesStart::new("authors")))
            .map_err(|e| ImportError::Xml(e.to_string()))?;
        write_text_element(&mut writer, "author", &song.author)?;
        writer
            .write_event(Event::End(BytesEnd::new("authors")))
            .map_err(|e| ImportError::Xml(e.to_string()))?;
    }

    if !song.copyright.is_empty() {
        write_text_element(&mut writer, "copyright", &song.copyright)?;
    }
    if !song.ccli_number.is_empty() {
        write_text_element(&mut writer, "ccliNo", &song.ccli_number)?;
    }
    if !song.song_key.is_empty() {
        write_text_element(&mut writer, "key", &song.song_key)?;
    }
    if let Some(t) = song.tempo {
        write_text_element(&mut writer, "tempo", &t.to_string())?;
    }

    writer
        .write_event(Event::End(BytesEnd::new("properties")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    // lyrics
    writer
        .write_event(Event::Start(BytesStart::new("lyrics")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    for (i, section) in song.sections.iter().enumerate() {
        let verse_name = section_to_verse_name(section.section_type, i);
        let mut verse_start = BytesStart::new("verse");
        verse_start.push_attribute(("name", verse_name.as_str()));
        verse_start.push_attribute(("label", section.label.as_str()));
        writer
            .write_event(Event::Start(verse_start))
            .map_err(|e| ImportError::Xml(e.to_string()))?;

        writer
            .write_event(Event::Start(BytesStart::new("lines")))
            .map_err(|e| ImportError::Xml(e.to_string()))?;

        for (j, line) in section.lines.iter().enumerate() {
            if j > 0 {
                writer
                    .write_event(Event::Empty(BytesStart::new("br")))
                    .map_err(|e| ImportError::Xml(e.to_string()))?;
            }
            writer
                .write_event(Event::Text(BytesText::new(&line.text)))
                .map_err(|e| ImportError::Xml(e.to_string()))?;
        }

        writer
            .write_event(Event::End(BytesEnd::new("lines")))
            .map_err(|e| ImportError::Xml(e.to_string()))?;
        writer
            .write_event(Event::End(BytesEnd::new("verse")))
            .map_err(|e| ImportError::Xml(e.to_string()))?;
    }

    writer
        .write_event(Event::End(BytesEnd::new("lyrics")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;
    writer
        .write_event(Event::End(BytesEnd::new("song")))
        .map_err(|e| ImportError::Xml(e.to_string()))?;

    let result = writer.into_inner().into_inner();
    String::from_utf8(result).map_err(|e| ImportError::Xml(e.to_string()))
}

/// Export a song to an OpenLyrics XML file.
pub fn export_to_file(song: &Song, path: &Path) -> ImportResult<()> {
    let xml = export_to_xml(song)?;
    std::fs::write(path, xml)?;
    Ok(())
}

fn write_text_element(
    writer: &mut Writer<Cursor<Vec<u8>>>,
    tag: &str,
    text: &str,
) -> ImportResult<()> {
    writer
        .write_event(Event::Start(BytesStart::new(tag)))
        .map_err(|e| ImportError::Xml(e.to_string()))?;
    writer
        .write_event(Event::Text(BytesText::new(text)))
        .map_err(|e| ImportError::Xml(e.to_string()))?;
    writer
        .write_event(Event::End(BytesEnd::new(tag)))
        .map_err(|e| ImportError::Xml(e.to_string()))?;
    Ok(())
}

fn parse_verse_name(name: &str) -> (SectionType, String) {
    let lower = name.to_lowercase();
    if lower.starts_with('v') {
        (SectionType::Verse, format!("Verse {}", &name[1..]))
    } else if lower.starts_with('c') {
        (SectionType::Chorus, format!("Chorus {}", &name[1..]))
    } else if lower.starts_with('b') {
        (SectionType::Bridge, format!("Bridge {}", &name[1..]))
    } else if lower.starts_with('p') {
        (SectionType::PreChorus, format!("Pre-Chorus {}", &name[1..]))
    } else if lower.starts_with('t') {
        (SectionType::Tag, format!("Tag {}", &name[1..]))
    } else if lower.starts_with('e') {
        (SectionType::Ending, format!("Ending {}", &name[1..]))
    } else if lower.starts_with('i') {
        (SectionType::Intro, format!("Intro {}", &name[1..]))
    } else if lower.starts_with('o') {
        (SectionType::Outro, format!("Outro {}", &name[1..]))
    } else {
        (SectionType::Other, name.to_string())
    }
}

fn section_to_verse_name(st: SectionType, index: usize) -> String {
    let prefix = match st {
        SectionType::Verse => "v",
        SectionType::Chorus => "c",
        SectionType::Bridge => "b",
        SectionType::PreChorus => "p",
        SectionType::Tag => "t",
        SectionType::Ending => "e",
        SectionType::Intro => "i",
        SectionType::Outro => "o",
        SectionType::Interlude => "i",
        SectionType::Other => "x",
    };
    format!("{}{}", prefix, index + 1)
}

fn attr_value(e: &BytesStart, attr_name: &[u8]) -> Option<String> {
    for attr in e.attributes().flatten() {
        if attr.key.as_ref() == attr_name {
            return String::from_utf8(attr.value.to_vec()).ok();
        }
    }
    None
}

fn local_name(name: &[u8]) -> &[u8] {
    name.iter()
        .rposition(|&b| b == b':')
        .map(|i| &name[i + 1..])
        .unwrap_or(name)
}

#[cfg(test)]
mod tests {
    use super::*;

    const SAMPLE_XML: &str = r#"<?xml version="1.0" encoding="UTF-8"?>
<song xmlns="http://openlyrics.info/namespace/2009/song" version="0.9">
  <properties>
    <titles><title>Amazing Grace</title></titles>
    <authors><author>John Newton</author></authors>
    <copyright>Public Domain</copyright>
    <ccliNo>1234</ccliNo>
    <key>G</key>
    <tempo>80</tempo>
  </properties>
  <lyrics>
    <verse name="v1" label="Verse 1">
      <lines>Amazing grace how sweet the sound<br/>That saved a wretch like me</lines>
    </verse>
    <verse name="c1" label="Chorus">
      <lines>I once was lost but now am found</lines>
    </verse>
  </lyrics>
</song>"#;

    #[test]
    fn test_import_openlyrics() {
        let song = import_from_xml(SAMPLE_XML).unwrap();
        assert_eq!(song.title, "Amazing Grace");
        assert_eq!(song.author, "John Newton");
        assert_eq!(song.copyright, "Public Domain");
        assert_eq!(song.ccli_number, "1234");
        assert_eq!(song.song_key, "G");
        assert_eq!(song.tempo, Some(80));
        assert_eq!(song.sections.len(), 2);
        assert_eq!(song.sections[0].section_type, SectionType::Verse);
        assert_eq!(song.sections[0].lines.len(), 2);
        assert_eq!(song.sections[1].section_type, SectionType::Chorus);
    }

    #[test]
    fn test_export_openlyrics() {
        let song = make_test_song();
        let xml = export_to_xml(&song).unwrap();
        assert!(xml.contains("Amazing Grace"));
        assert!(xml.contains("John Newton"));
        assert!(xml.contains("<verse"));
        assert!(xml.contains("<lines>"));
        assert!(xml.contains("openlyrics.info"));
    }

    #[test]
    fn test_roundtrip() {
        let song = make_test_song();
        let xml = export_to_xml(&song).unwrap();
        let imported = import_from_xml(&xml).unwrap();
        assert_eq!(imported.title, "Amazing Grace");
        assert_eq!(imported.author, "John Newton");
        assert_eq!(imported.sections.len(), 2);
    }

    #[test]
    fn test_no_title() {
        let xml = r#"<?xml version="1.0"?><song xmlns="http://openlyrics.info/namespace/2009/song"><properties><titles></titles></properties><lyrics></lyrics></song>"#;
        let result = import_from_xml(xml);
        assert!(result.is_err());
    }

    #[test]
    fn test_file_roundtrip() {
        let dir = tempfile::TempDir::new().unwrap();
        let path = dir.path().join("test.xml");
        let song = make_test_song();
        export_to_file(&song, &path).unwrap();
        let imported = import_from_file(&path).unwrap();
        assert_eq!(imported.title, "Amazing Grace");
    }

    fn make_test_song() -> Song {
        use chrono::Utc;
        use uuid::Uuid;
        use worship_songs::SongSection;

        Song {
            id: Uuid::new_v4(),
            title: "Amazing Grace".to_string(),
            author: "John Newton".to_string(),
            copyright: "Public Domain".to_string(),
            ccli_number: "1234".to_string(),
            song_key: "G".to_string(),
            tempo: Some(80),
            time_signature: "4/4".to_string(),
            tags: vec![],
            notes: String::new(),
            sections: vec![
                SongSection {
                    id: Uuid::new_v4(),
                    section_type: SectionType::Verse,
                    label: "Verse 1".to_string(),
                    lines: vec![
                        LyricLine {
                            text: "Amazing grace how sweet the sound".to_string(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                        LyricLine {
                            text: "That saved a wretch like me".to_string(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                    ],
                    sort_order: 0,
                },
                SongSection {
                    id: Uuid::new_v4(),
                    section_type: SectionType::Chorus,
                    label: "Chorus".to_string(),
                    lines: vec![LyricLine {
                        text: "I once was lost but now am found".to_string(),
                        chord: String::new(),
                        translation: String::new(),
                    }],
                    sort_order: 1,
                },
            ],
            arrangement: vec![],
            created_at: Utc::now().naive_utc(),
            updated_at: Utc::now().naive_utc(),
            last_used_at: None,
        }
    }
}
