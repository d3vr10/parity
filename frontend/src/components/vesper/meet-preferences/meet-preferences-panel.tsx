import { ChevronRight, Lock } from "lucide-react";
import type { MeetEditor } from "../../../hooks/use-meet-preferences";
import { LevelPips } from "../pips";
import { presetLabel } from "../../../types/preset";
import type { PendingMeetRow } from "../../../lib/meet-preferences";
import { PreferencesEditor } from "./preferences-editor";
import type { useMeetPreferences } from "../../../hooks/use-meet-preferences";

type PrefsHook = ReturnType<typeof useMeetPreferences>;

export function MeetPreferencesPanel({
  prefs,
  channelLocked,
  scanning,
}: {
  prefs: PrefsHook;
  channelLocked: boolean;
  scanning: boolean;
}) {
  const {
    catalog,
    loading,
    loadError,
    editor,
    setEditor,
    pendingRows,
    summary,
    intentLabel,
    topicLabel,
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
    saveCallLevelAndMode,
    saveUserPreferences,
  } = prefs;

  const openEditor = (k: MeetEditor) => {
    setEditor(k);
  };

  const closeEditor = () => {
    setEditor(null);
  };

  const pend = (row: PendingMeetRow) => scanning && pendingRows.has(row);

  return (
    <>
      <section
        id="meet-prefs"
        className={`panel prefs meet-prefs${loading ? " is-loading" : ""}`}
        aria-labelledby="prefs-title"
      >
        <h2 className="ptitle" id="prefs-title">
          Your preferences
        </h2>
        <p className="lockline">
          <Lock className="ico" aria-hidden />
          Only you see this
        </p>
        {loadError ? (
          <p className="bad" role="alert">
            {loadError}
          </p>
        ) : null}
        <PreferenceRow
          k="Call level"
          pending={pend("level")}
          onClick={() => openEditor("level")}
          value={presetLabel(summary.callLevel)}
          extra={<LevelPips level={summary.callLevel === "text" ? 1 : summary.callLevel === "voice" ? 2 : 3} className="pips" />}
        />
        <PreferenceRow
          k="Intent"
          pending={pend("intent")}
          onClick={() => openEditor("intent")}
          value={summary.intentParts.join(" · ") || "Open"}
          sub={summary.intentParts[0] === "Open" ? "No specific intent" : undefined}
        />
        <PreferenceRow
          k="Interests"
          pending={pend("interests")}
          onClick={() => openEditor("interests")}
          value={summary.totalInterests ? `${summary.totalInterests} selected` : "None yet"}
          chips={[
            ...summary.loveTopics.map((id) => ({ id, label: topicLabel(id), love: true })),
            ...summary.intoTopics.map((id) => ({ id, label: topicLabel(id), love: false })),
          ]}
        />
        <PreferenceRow
          k="Languages"
          pending={pend("languages")}
          onClick={() => openEditor("languages")}
          value={summary.languages.map(prefs.languageLabel).join(", ")}
        />
        <PreferenceRow
          k="Search mode"
          pending={pend("search")}
          onClick={() => openEditor("search")}
          value={summary.relaxation ? "Relax over time" : "Strict"}
          sub={summary.relaxation ? "Widens automatically while you wait" : "Stays narrow unless you widen one search"}
        />
      </section>
      <PreferencesEditor
        open={editor !== null}
        kind={editor}
        onClose={closeEditor}
        catalog={catalog}
        callLevel={callLevel}
        setCallLevel={setCallLevel}
        relaxation={relaxation}
        setRelaxation={setRelaxation}
        primaryIntent={primaryIntent}
        setPrimaryIntent={setPrimaryIntent}
        secondaryIntents={secondaryIntents}
        setSecondaryIntents={setSecondaryIntents}
        loveTopics={loveTopics}
        setLoveTopics={setLoveTopics}
        intoTopics={intoTopics}
        setIntoTopics={setIntoTopics}
        languages={languages}
        setLanguages={setLanguages}
        saving={saving}
        saveStatus={saveStatus}
        saveMessage={saveMessage}
        onSaveLevel={async () => {
          await saveCallLevelAndMode();
          closeEditor();
        }}
        onSavePrefs={async () => {
          await saveUserPreferences();
          closeEditor();
        }}
        intentLabel={intentLabel}
        topicLabel={topicLabel}
        locked={channelLocked}
      />
    </>
  );
}

function PreferenceRow({
  k,
  value,
  sub,
  extra,
  chips,
  pending,
  onClick,
}: {
  k: string;
  value: string;
  sub?: string;
  extra?: React.ReactNode;
  chips?: { id: string; label: string; love: boolean }[];
  pending?: boolean;
  onClick?: () => void;
}) {
  return (
    <button type="button" className="prow" onClick={onClick}>
      <span className="k">
        {k}
        {pending ? <span className="pend">Next search</span> : null}
      </span>
      <span className={`v${!value ? " soft" : ""}`}>{value}</span>
      {sub ? <span className="s">{sub}</span> : null}
      {chips?.length ? (
        <span className="miniChips">
          {chips.slice(0, 4).map((c) => (
            <span key={c.id} className={c.love ? "love" : ""}>
              {c.label}
            </span>
          ))}
          {chips.length > 4 ? <span>+{chips.length - 4}</span> : null}
        </span>
      ) : null}
      <span className="r">
        {extra}
        <ChevronRight className="ico" aria-hidden />
      </span>
    </button>
  );
}