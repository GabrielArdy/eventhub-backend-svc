interface SlideThumb {
  id: string;
  text: string;
  isActive: boolean;
}

interface LivePreviewProps {
  previewText: string;
  liveText: string;
  isLive: boolean;
  isBlack: boolean;
  slides: SlideThumb[];
  activeSlideIndex: number;
  onSelectSlide: (index: number) => void;
  onGoLive: () => void;
  onClear: () => void;
  onNextSlide: () => void;
  onPrevSlide: () => void;
}

export default function LivePreview({
  previewText,
  liveText,
  isLive,
  isBlack,
  slides,
  activeSlideIndex,
  onSelectSlide,
  onGoLive,
  onClear,
  onNextSlide,
  onPrevSlide,
}: LivePreviewProps) {
  return (
    <div className="live-preview">
      <div className="preview-section">
        <div className="preview-header">
          <h3>Preview</h3>
          <div className="preview-controls">
            <button className="preview-nav-btn" onClick={onPrevSlide} title="Previous Slide">&#9664;</button>
            <button className="preview-nav-btn" onClick={onNextSlide} title="Next Slide">&#9654;</button>
            <button className="preview-go-live" onClick={onGoLive} title="Send to Live">GO</button>
          </div>
        </div>
        <div className="preview-screen">
          <div className="screen-content preview-content">
            {previewText || <span className="screen-placeholder">No slide selected</span>}
          </div>
        </div>
      </div>

      <div className="live-section">
        <div className="live-header">
          <h3>Live Output</h3>
          <div className="live-controls">
            <div className="live-indicator">
              {isLive && <span className="live-dot" />}
              {isLive ? "LIVE" : "OFF"}
            </div>
            <button className="preview-nav-btn" onClick={onClear} title="Clear Output (Esc)">CLR</button>
          </div>
        </div>
        <div className={`live-screen ${isBlack ? "black-screen" : ""}`}>
          <div className="screen-content live-content">
            {isBlack ? "" : liveText || <span className="screen-placeholder">Output clear</span>}
          </div>
        </div>
      </div>

      <div className="slide-strip">
        {slides.length > 0 ? (
          slides.map((slide, i) => (
            <div
              key={slide.id}
              className={`slide-thumb ${activeSlideIndex === i ? "active" : ""}`}
              onClick={() => onSelectSlide(i)}
              title={slide.text}
            >
              <div className="slide-thumb-text">{slide.text}</div>
              <div className="slide-thumb-number">{i + 1}</div>
            </div>
          ))
        ) : (
          <div className="slide-strip-empty">Select a song to see slides</div>
        )}
      </div>
    </div>
  );
}
