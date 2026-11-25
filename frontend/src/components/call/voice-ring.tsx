import { ContactMark } from "../parity/contact-mark";

export function VoiceRingBars() {
  return (
    <div className="media voice" aria-hidden={false}>
      <div className="ring">
        <div className="bars">
          {Array.from({ length: 36 }, (_, i) => (
            <i
              key={i}
              style={{
                transform: `rotate(${i * 10}deg) translateY(-130px)`,
                animationDelay: `${(i % 9) * 0.11}s`,
              }}
            />
          ))}
        </div>
        <span className="face">
          <ContactMark variant="someone" size="lg" decorative />
        </span>
      </div>
    </div>
  );
}