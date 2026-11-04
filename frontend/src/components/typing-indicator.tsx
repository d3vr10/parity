export function TypingIndicator() {
  return (
    <div
      className="mr-auto flex items-center gap-1 rounded-2xl bg-muted px-4 py-3"
      role="status"
      aria-live="polite"
      aria-label="Partner is typing"
    >
      {[0, 150, 300].map((delay) => (
        <span
          key={delay}
          className="h-2 w-2 rounded-full bg-foreground/45 motion-reduce:animate-none animate-bounce"
          style={{ animationDelay: `${delay}ms`, animationDuration: "0.9s" }}
        />
      ))}
    </div>
  );
}
