export function ParityMark({ className }: { className?: string }) {
  return (
    <span className={["mark", className].filter(Boolean).join(" ")} aria-hidden>
      <i />
      <i />
    </span>
  );
}

export function CoreMark({ className }: { className?: string }) {
  return (
    <span className={["core", className].filter(Boolean).join(" ")} aria-hidden>
      <i />
      <i />
    </span>
  );
}