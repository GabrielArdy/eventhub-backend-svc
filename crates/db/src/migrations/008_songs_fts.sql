CREATE VIRTUAL TABLE IF NOT EXISTS songs_fts USING fts5(
    title,
    author,
    lyrics,
    content='',
    tokenize='unicode61'
);
