export function AuthBrand() {
  return (
    <aside className="auth-brand">
      <div className="auth-art" aria-hidden="true">
        <div className="auth-art-sheet auth-art-back" />
        <div className="auth-art-sheet auth-art-front">
          <div className="auth-art-image" />
          <div className="auth-art-lines">
            <i />
            <i />
          </div>
        </div>
        <div className="auth-art-note">
          <span>✓</span> Delivery ready
        </div>
      </div>
      <div>
        <h2>Your creative work, delivered beautifully.</h2>
        <p>A better way to share, review and deliver original-quality media.</p>
      </div>
    </aside>
  );
}
