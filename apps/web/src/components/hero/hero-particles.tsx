const DOTS = [
  { x: 3, y: 30, s: 4, d: 0 },
  { x: 11, y: 55, s: 5, d: 1.2 },
  { x: 10, y: 44, s: 3, d: 2.1 },
  { x: 22, y: 18, s: 3, d: 0.6 },
  { x: 71, y: 61, s: 6, d: 1.6 },
  { x: 84, y: 42, s: 4, d: 0.3 },
  { x: 91, y: 33, s: 5, d: 2.4 },
  { x: 96, y: 54, s: 3, d: 1.1 },
  { x: 62, y: 12, s: 3, d: 2.8 },
  { x: 35, y: 63, s: 4, d: 0.9 },
];

export function HeroParticles() {
  return (
    <div className="hero-particles" aria-hidden="true">
      {DOTS.map((dot, index) => (
        <span
          key={index}
          style={{
            left: `${dot.x}%`,
            top: `${dot.y}%`,
            width: dot.s,
            height: dot.s,
            animationDelay: `${dot.d}s`,
          }}
        />
      ))}
    </div>
  );
}
