import { CLI_SESSION } from "../../content/demo";

export function TerminalWindow() {
  return (
    <div className="win win-dark term">
      <div className="win-chrome term-chrome">
        <span className="tl tl-r" />
        <span className="tl tl-y" />
        <span className="tl tl-g" />
        <span className="term-title">fenlow — transfers</span>
      </div>
      <div className="term-body">
        {CLI_SESSION.map((line, index) => (
          <p key={index} className="term-line" data-kind={line.kind}>
            {line.kind === "prompt" ? <span className="term-prompt">› </span> : null}
            {line.text}
          </p>
        ))}
        <p className="term-line" data-kind="prompt">
          <span className="term-prompt">› </span>
          <span className="term-cursor" />
        </p>
      </div>
    </div>
  );
}
