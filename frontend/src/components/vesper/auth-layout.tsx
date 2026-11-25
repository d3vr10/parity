import type { ReactNode } from "react";
import { KeyRound, Shield, Ticket } from "lucide-react";
import { ParityMark, CoreMark } from "./mark";
import { loadDesignPreferences, saveDesignPreferences } from "../../lib/design-preferences";
import { Volume2Icon, VolumeXIcon } from "lucide-react";
import { useEffect, useState } from "react";

export function AuthStationLayout({ children }: { children: ReactNode }) {
  const [soundOn, setSoundOn] = useState(() => loadDesignPreferences().soundEnabled);

  useEffect(() => {
    const onPrefs = () => setSoundOn(loadDesignPreferences().soundEnabled);
    window.addEventListener("parity-design-prefs", onPrefs);
    return () => window.removeEventListener("parity-design-prefs", onPrefs);
  }, []);

  return (
    <>
      <div className="bg" aria-hidden />
      <div className="frame" style={{ gridTemplateRows: "auto 1fr" }}>
        <header className="top">
          <div className="brand">
            <ParityMark />
            PARITY
          </div>
          <div className="meters">
            <button
              type="button"
              className="icon-btn"
              aria-pressed={soundOn}
              aria-label={soundOn ? "Sound effects on" : "Sound effects off"}
              onClick={() => {
                saveDesignPreferences({ soundEnabled: !soundOn });
                setSoundOn(!soundOn);
              }}
            >
              {soundOn ? <Volume2Icon strokeWidth={1.6} className="size-5" /> : <VolumeXIcon strokeWidth={1.6} className="size-5" />}
            </button>
          </div>
        </header>
        <div className="access">
          <aside className="lore">
            <div className="emblem" aria-hidden>
              <CoreMark />
            </div>
            <div>
              <h1>
                Off shift.
                <br />
                Off the record.
              </h1>
              <p>
                The back channel for Vesper Station. Meet someone who shares your interests, then decide
                together how much to share.
              </p>
            </div>
            <ul className="points">
              <li>
                <KeyRound className="ico" strokeWidth={1.6} />
                Passkeys. No passwords to leak or forget.
              </li>
              <li>
                <Ticket className="ico" strokeWidth={1.6} />
                Invite only, so the channel stays kind.
              </li>
              <li>
                <Shield className="ico" strokeWidth={1.6} />
                You decide who sees your photo and when you are online.
              </li>
            </ul>
          </aside>
          <main className="gate" id="main-content">
            {children}
          </main>
        </div>
      </div>
    </>
  );
}