import type { Theme } from "../../lib/theme";

const THEMES: { id: Theme; title: string; blurb: string }[] = [
  { id: "vesper", title: "Vesper", blurb: "Deep navy with blue signal" },
  { id: "ember", title: "Ember", blurb: "Warm dark with amber" },
  { id: "discreet", title: "Discreet", blurb: "Plain grey, nothing loud" },
];

export function ThemePickerCards({
  value,
  onChange,
}: {
  value: Theme;
  onChange: (t: Theme) => void;
}) {
  return (
    <div className="themes" role="radiogroup" aria-label="Theme">
      {THEMES.map((t) => (
        <button
          key={t.id}
          type="button"
          className="theme"
          data-t={t.id}
          role="radio"
          aria-checked={value === t.id}
          onClick={() => onChange(t.id)}
        >
          <span className="sw" aria-hidden>
            <i />
            <i />
          </span>
          <b>{t.title}</b>
          <span>{t.blurb}</span>
        </button>
      ))}
    </div>
  );
}