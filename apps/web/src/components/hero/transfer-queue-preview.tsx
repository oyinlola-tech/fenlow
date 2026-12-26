const transfers = [
  { name: "Highlights.mov", detail: "Original video · 2.4 GB", progress: 68 },
  { name: "Ceremony.zip", detail: "Photo archive", progress: 100 },
];

export function TransferQueuePreview() {
  return (
    <div className="win win-light transfer-preview">
      <div className="win-chrome">
        <span className="tl tl-r" />
        <span className="tl tl-y" />
        <span className="tl tl-g" />
      </div>
      <div className="win-body transfer-preview-body">
        <p>Workspace uploads</p>
        <h2>Transfer queue</h2>
        {transfers.map((transfer) => (
          <article key={transfer.name}>
            <strong>{transfer.name}</strong>
            <small>{transfer.detail}</small>
            <div className="transfer-track">
              <span style={{ width: `${transfer.progress}%` }} />
            </div>
            <small>
              {transfer.progress === 100 ? "Complete" : `Uploading · ${transfer.progress}%`}
            </small>
          </article>
        ))}
        <small>Illustrative preview</small>
      </div>
    </div>
  );
}
