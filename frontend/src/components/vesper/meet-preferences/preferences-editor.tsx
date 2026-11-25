import { useMemo, useState } from "react";
import { Heart, Search, X } from "lucide-react";
import type { PreferencesCatalog } from "../../../api/client";
import type { Preset } from "../../../types/preset";
import { INTENT_OPEN } from "../../../lib/meet-preferences";
import { PresetChannelSeg } from "../preset-channel-seg";
import { VesperSwitch } from "../vesper-switch";
import type { MeetEditor } from "../../../hooks/use-meet-preferences";
import { Button } from "../../ui/button";
import { useIsMobile } from "../../../lib/use-media";
import { Drawer, DrawerContent, DrawerHeader, DrawerTitle } from "../../ui/drawer";

const EDITOR_TITLE: Record<Exclude<MeetEditor, null>, { title: string; subtitle: string }> = {
  level: {
    title: "Call level",
    subtitle: "Both sides meet at the lower level. You always get the least you are open to.",
  },
  intent: {
    title: "Intent",
    subtitle: "Pick up to three. Open is exclusive — it clears the rest.",
  },
  interests: {
    title: "Interests",
    subtitle: "Love up to 3, eight total. They guide ranking, not who you can meet.",
  },
  languages: {
    title: "Languages",
    subtitle: "Pick at least one language you can talk in.",
  },
  search: {
    title: "Search mode",
    subtitle: "Relaxation widens the reach over time. Strict stays narrow unless you widen one search.",
  },
};

export function PreferencesEditor({
  open,
  kind,
  onClose,
  catalog,
  callLevel,
  setCallLevel,
  relaxation,
  setRelaxation,
  primaryIntent,
  setPrimaryIntent,
  secondaryIntents,
  setSecondaryIntents,
  loveTopics,
  setLoveTopics,
  intoTopics,
  setIntoTopics,
  languages,
  setLanguages,
  saving,
  saveStatus,
  saveMessage,
  onSaveLevel,
  onSavePrefs,
  intentLabel,
  topicLabel,
  locked,
}: {
  open: boolean;
  kind: MeetEditor;
  onClose: () => void;
  catalog: PreferencesCatalog | null;
  callLevel: Preset;
  setCallLevel: (p: Preset) => void;
  relaxation: boolean;
  setRelaxation: (v: boolean) => void;
  primaryIntent: string;
  setPrimaryIntent: (v: string) => void;
  secondaryIntents: string[];
  setSecondaryIntents: (v: string[]) => void;
  loveTopics: string[];
  setLoveTopics: (v: string[]) => void;
  intoTopics: string[];
  setIntoTopics: (v: string[]) => void;
  languages: string[];
  setLanguages: (v: string[]) => void;
  saving: boolean;
  saveStatus: "idle" | "saved" | "error" | "offline";
  saveMessage: string | null;
  onSaveLevel: () => void;
  onSavePrefs: () => void;
  intentLabel: (id: string) => string;
  topicLabel: (id: string) => string;
  locked: boolean;
}) {
  const mobile = useIsMobile(861);
  if (!kind) return null;
  const meta = EDITOR_TITLE[kind];

  const body = (
    <div className="ed-body">
      {kind === "level" ? (
        <section className="sec">
          <PresetChannelSeg label="Opens at" value={callLevel} onChange={setCallLevel} disabled={locked} />
        </section>
      ) : null}
      {kind === "search" ? (
        <section className="sec">
          <div className="option" style={{ border: "1px solid var(--line-soft)", padding: 14 }}>
            <div className="t">
              <b>Relax over time</b>
              <span>After about 15s we try related matches, then anyone eligible.</span>
            </div>
            <VesperSwitch
              label="Relax over time"
              checked={relaxation}
              disabled={locked}
              onChange={setRelaxation}
            />
          </div>
          <p className="help" style={{ marginTop: 10 }}>
            In strict mode you can still widen a single search while you wait, without changing this setting.
          </p>
        </section>
      ) : null}
      {kind === "intent" ? (
        <IntentEditor
          catalog={catalog}
          primary={primaryIntent}
          secondary={secondaryIntents}
          setPrimary={setPrimaryIntent}
          setSecondary={setSecondaryIntents}
          intentLabel={intentLabel}
          disabled={locked}
        />
      ) : null}
      {kind === "interests" ? (
        <InterestsEditor
          catalog={catalog}
          love={loveTopics}
          into={intoTopics}
          setLove={setLoveTopics}
          setInto={setIntoTopics}
          topicLabel={topicLabel}
          disabled={locked}
        />
      ) : null}
      {kind === "languages" ? (
        <LanguagesEditor catalog={catalog} languages={languages} setLanguages={setLanguages} disabled={locked} />
      ) : null}
    </div>
  );

  const foot = (
    <div className="ed-foot">
      <div className={`saved${saveStatus === "error" ? " bad" : ""}`} role="status">
        {saveStatus === "saved" ? "Saved" : null}
        {saveMessage}
      </div>
      <Button variant="ghost" onClick={onClose} disabled={saving}>
        Cancel
      </Button>
      <Button
        onClick={() => {
          if (kind === "level" || kind === "search") void onSaveLevel();
          else void onSavePrefs();
        }}
        disabled={saving || locked}
      >
        {saving ? "Saving…" : "Save"}
      </Button>
    </div>
  );

  const head = (
    <div className="ed-head">
      <div>
        <h2 id="ed-title">{meta.title}</h2>
        <small>{meta.subtitle}</small>
      </div>
      <button type="button" className="btn ghost sm" aria-label="Close" onClick={onClose}>
        <X className="ico" aria-hidden />
      </button>
    </div>
  );

  const shell = (
    <>
      {head}
      {body}
      {foot}
    </>
  );

  if (mobile) {
    return (
      <Drawer open={open} onOpenChange={(v) => !v && onClose()}>
        <DrawerContent className="meet-prefs-sheet max-h-[92dvh] h-[92dvh] rounded-none border-t p-0">
          <DrawerHeader className="sr-only">
            <DrawerTitle>{meta.title}</DrawerTitle>
          </DrawerHeader>
          <div className="ed flex flex-col h-full">{shell}</div>
        </DrawerContent>
      </Drawer>
    );
  }

  if (!open) return null;

  return (
    <div className="ed-veil on" role="dialog" aria-modal="true" aria-labelledby="ed-title" onClick={onClose}>
      <div
        className="ed"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.key === "Escape" && onClose()}
        tabIndex={-1}
      >
        {shell}
      </div>
    </div>
  );
}

function Box({ className, style, children }: { className?: string; style?: React.CSSProperties; children: React.ReactNode }) {
  return (
    <div className={className} style={style}>
      {children}
    </div>
  );
}

function IntentEditor({
  catalog,
  primary,
  secondary,
  setPrimary,
  setSecondary,
  intentLabel,
  disabled,
}: {
  catalog: PreferencesCatalog | null;
  primary: string;
  secondary: string[];
  setPrimary: (v: string) => void;
  setSecondary: (v: string[]) => void;
  intentLabel: (id: string) => string;
  disabled?: boolean;
}) {
  const intents = catalog?.intents ?? [];
  const selected = new Set([primary, ...secondary].filter(Boolean));

  const toggle = (id: string) => {
    if (disabled) return;
    if (id === INTENT_OPEN) {
      setPrimary(INTENT_OPEN);
      setSecondary([]);
      return;
    }
    if (primary === INTENT_OPEN) {
      setPrimary(id);
      setSecondary([]);
      return;
    }
    if (primary === id) {
      if (secondary.length > 0) {
        const [next, ...rest] = secondary;
        setPrimary(next);
        setSecondary(rest);
      }
      return;
    }
    if (secondary.includes(id)) {
      setSecondary(secondary.filter((x) => x !== id));
      return;
    }
    if (secondary.length >= 2) return;
    if (selected.has(id)) return;
    setSecondary([...secondary, id]);
  };

  const makePrimary = (id: string) => {
    if (disabled || id === INTENT_OPEN) return;
    const rest = [primary, ...secondary].filter((x) => x && x !== id);
    setPrimary(id);
    setSecondary(rest.slice(0, 2));
  };

  return (
    <section className="sec">
      <div className="opts" role="group" aria-label="Intent">
        {intents.map((it) => {
          const checked = primary === it.id || secondary.includes(it.id);
          return (
            <div key={it.id}>
              <button
                type="button"
                className="opt"
                role="checkbox"
                aria-checked={checked}
                disabled={disabled}
                onClick={() => toggle(it.id)}
              >
                <span className="dot" aria-hidden />
                <span className="n">{it.label}</span>
                <span className="d">
                  {it.id === INTENT_OPEN ? "Anything goes — no specific intent." : "Also fine as a primary."}
                </span>
              </button>
              {checked && it.id !== INTENT_OPEN && primary !== it.id ? (
                <div style={{ padding: "0 16px 8px" }}>
                  <Button variant="ghost" className="btn sm" onClick={() => makePrimary(it.id)}>
                    Make {it.label} primary
                  </Button>
                </div>
              ) : null}
            </div>
          );
        })}
      </div>
      <p className="help" role="status">
        Primary: <b>{intentLabel(primary)}</b>
        {secondary.length ? ` · Also: ${secondary.map(intentLabel).join(", ")}` : null}
      </p>
    </section>
  );
}

function InterestsEditor({
  catalog,
  love,
  into,
  setLove,
  setInto,
  topicLabel,
  disabled,
}: {
  catalog: PreferencesCatalog | null;
  love: string[];
  into: string[];
  setLove: (v: string[]) => void;
  setInto: (v: string[]) => void;
  topicLabel: (id: string) => string;
  disabled?: boolean;
}) {
  const [query, setQuery] = useState("");
  const total = love.length + into.length;
  const atCap = total >= 8;
  const loveCap = love.length >= 3;

  const groups = useMemo(() => {
    const m = new Map<string, { id: string; label: string }[]>();
    for (const t of catalog?.topics ?? []) {
      if (query && !t.label.toLowerCase().includes(query.toLowerCase())) continue;
      const g = t.group_name || "Other";
      const list = m.get(g) ?? [];
      list.push({ id: t.id, label: t.label });
      m.set(g, list);
    }
    return [...m.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [catalog, query]);

  const selected = (id: string) => love.includes(id) || into.includes(id);

  const toggleTag = (id: string) => {
    if (disabled) return;
    if (selected(id)) {
      setLove(love.filter((x) => x !== id));
      setInto(into.filter((x) => x !== id));
      return;
    }
    if (atCap) return;
    setInto([...into, id]);
  };

  const setTier = (id: string, tier: "love" | "into") => {
    if (disabled) return;
    setLove(love.filter((x) => x !== id));
    setInto(into.filter((x) => x !== id));
    if (tier === "love") {
      if (love.length >= 3) return;
      setLove([...love, id]);
    } else {
      setInto([...into, id]);
    }
  };

  return (
  <>
    <div className="lanes">
      <div className="lane love">
        <h4>
          Love <b>{love.length}/3</b>
        </h4>
        <Box className="chips2">
          {love.length === 0 ? <span className="none">No loved topics yet</span> : null}
          {love.map((id) => (
            <span key={id} className="sel">
              <span className="nm">{topicLabel(id)}</span>
              <button type="button" aria-label="Remove" onClick={() => setLove(love.filter((x) => x !== id))}>
                ×
              </button>
            </span>
          ))}
        </Box>
      </div>
      <div className="lane">
        <h4>
          Into <b>{into.length}</b>
        </h4>
        <Box className="chips2">
          {into.length === 0 ? <span className="none">Add from the list below</span> : null}
          {into.map((id) => (
            <span key={id} className="sel">
              <span className="nm">{topicLabel(id)}</span>
              <button
                type="button"
                aria-pressed={false}
                aria-label="Mark as love"
                disabled={loveCap}
                onClick={() => setTier(id, "love")}
              >
                <Heart className="ico sm" />
              </button>
              <button type="button" aria-label="Remove" onClick={() => setInto(into.filter((x) => x !== id))}>
                ×
              </button>
            </span>
          ))}
        </Box>
      </div>
    </div>
    <p className="counter" role="status">
      <b>{total}/8</b> total · <span className={atCap ? "full" : ""}>{love.length} loved</span>
    </p>
    {atCap ? (
      <div className="limit-note on" role="status">
        You are at the interest limit. Remove one to add another.
      </div>
    ) : null}
    <div className="field">
      <label htmlFor="interest-search">Search tags</label>
      <Box className="box">
        <Search className="ico sm" aria-hidden />
        <input
          id="interest-search"
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Filter by name"
        />
      </Box>
    </div>
    <p className="help">Tag names in {catalog?.languages?.[0]?.label ? "catalog language" : "English"}</p>
    <Box className="groups">
      {groups.map(([name, tags]) => (
        <Box key={name} className="group">
          <h5>{name}</h5>
          <Box className="tags">
            {tags.map((t) => {
              const on = selected(t.id);
              const isLove = love.includes(t.id);
              return (
                <button
                  key={t.id}
                  type="button"
                  className={`tag${isLove ? " is-love" : ""}`}
                  aria-pressed={on}
                  aria-disabled={!on && atCap}
                  disabled={!on && atCap}
                  onClick={() => toggleTag(t.id)}
                >
                  <span>{t.label}</span>
                </button>
              );
            })}
          </Box>
        </Box>
      ))}
    </Box>
  </>
  );
}

function LanguagesEditor({
  catalog,
  languages,
  setLanguages,
  disabled,
}: {
  catalog: PreferencesCatalog | null;
  languages: string[];
  setLanguages: (v: string[]) => void;
  disabled?: boolean;
}) {
  const opts = catalog?.languages ?? [{ id: "en", label: "English" }];
  const toggle = (id: string) => {
    if (disabled) return;
    if (languages.includes(id)) {
      if (languages.length <= 1) return;
      setLanguages(languages.filter((x) => x !== id));
      return;
    }
    setLanguages([...languages, id]);
  };
  return (
    <section className="sec">
      <div className="langs" role="group" aria-label="Languages">
        {opts.map((l) => (
          <button
            key={l.id}
            type="button"
            className="tag"
            aria-pressed={languages.includes(l.id)}
            onClick={() => toggle(l.id)}
          >
            <span>{l.label}</span>
          </button>
        ))}
      </div>
    </section>
  );
}