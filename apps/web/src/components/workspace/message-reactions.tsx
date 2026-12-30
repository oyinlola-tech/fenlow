"use client";

const reactions = [
  { kind: "like", symbol: "👍", label: "Like" },
  { kind: "love", symbol: "❤️", label: "Love" },
  { kind: "laugh", symbol: "😄", label: "Laugh" },
  { kind: "celebrate", symbol: "🎉", label: "Celebrate" },
] as const;

export function MessageReactions({
  items,
  ownId,
  onChange,
}: {
  items: { userId: string; kind: string }[];
  ownId: string;
  onChange: (kind: string, add: boolean) => void;
}) {
  return (
    <div className="chat-reactions" aria-label="Message reactions">
      {reactions.map(({ kind, symbol, label }) => {
        const count = items.filter((item) => item.kind === kind).length;
        const selected = items.some((item) => item.kind === kind && item.userId === ownId);
        return (
          <button
            type="button"
            key={kind}
            aria-label={label}
            aria-pressed={selected}
            onClick={() => onChange(kind, !selected)}
          >
            {symbol}
            {count > 0 && <span>{count}</span>}
          </button>
        );
      })}
    </div>
  );
}
