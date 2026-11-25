import { cn } from "../../lib/utils";
import { CoreMark } from "./mark";

export function RadarScanner({ scanning, className }: { scanning?: boolean; className?: string }) {
  return (
    <div className={cn("radar", scanning && "scanning", className)} aria-hidden>
      <svg viewBox="0 0 400 400">
        <circle className="ring" cx="200" cy="200" r="196" />
        <circle className="ring hot" cx="200" cy="200" r="140" />
        <circle className="ring" cx="200" cy="200" r="84" />
        <line className="tick" x1="200" y1="4" x2="200" y2="30" />
        <line className="tick" x1="200" y1="370" x2="200" y2="396" />
        <line className="tick" x1="4" y1="200" x2="30" y2="200" />
        <line className="tick" x1="370" y1="200" x2="396" y2="200" />
        <path className="tick" d="M200 200 L340 60" strokeDasharray="2 6" />
        <path className="tick" d="M200 200 L60 340" strokeDasharray="2 6" />
      </svg>
      <div className="sweep" />
      <div className="blip" style={{ left: "72%", top: "24%" }} />
      <div className="blip" style={{ left: "22%", top: "64%" }} />
      <div className="blip" style={{ left: "66%", top: "78%" }} />
      <CoreMark />
    </div>
  );
}