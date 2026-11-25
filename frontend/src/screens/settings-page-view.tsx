/* Presentational Vesper You layout — wired from SettingsPage. */
import { Link } from "react-router-dom";
import {
  CameraIcon,
  CopyIcon,
  KeyRoundIcon,
  LinkIcon,
  LogOutIcon,
  MailIcon,
  SearchIcon,
  ShieldIcon,
  SmartphoneIcon,
  UserIcon,
  Volume2Icon,
} from "lucide-react";
import type { PreferencesCatalog, PrivacySettings, Profile } from "../api/client";
import { VesperVeil } from "../components/call/vesper-veil";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { InterestSlots } from "../components/vesper/interest-slots";
import { PresetChannelSeg } from "../components/vesper/preset-channel-seg";
import { SettingsRow } from "../components/vesper/settings-row";
import { ThemePickerCards } from "../components/vesper/theme-picker-cards";
import { VesperFace } from "../components/vesper/vesper-face";
import { VesperSwitch } from "../components/vesper/vesper-switch";
import type { Preset } from "../types/preset";
import type { Theme } from "../lib/theme";

export type SettingsPageViewProps = {
  profile: Profile | null | undefined;
  handle: string;
  subline: string;
  want: Preset | "";
  offer: Preset | "";
  setWant: (p: Preset) => void;
  setOffer: (p: Preset) => void;
  relaxation: boolean;
  setRelaxation: (v: boolean) => void;
  area: string;
  setArea: (v: string) => void;
  saving: boolean;
  onSaveQueue: () => void;
  prefCatalog: PreferencesCatalog | null;
  primaryIntent: string;
  setPrimaryIntent: (v: string) => void;
  secondary1: string;
  setSecondary1: (v: string) => void;
  secondary2: string;
  setSecondary2: (v: string) => void;
  matchWith: string;
  setMatchWith: (v: string) => void;
  gender: string;
  setGender: (v: string) => void;
  topics: string[];
  toggleTopic: (id: string) => void;
  addNextTopic: () => void;
  prefSaving: boolean;
  prefError: string | null;
  onSaveMatchPrefs: () => void;
  privacy: PrivacySettings | null;
  setPrivacy: (p: PrivacySettings) => void;
  onPutPrivacy: (body: PrivacySettings) => void;
  hideContacts: {
    partner_user_id: string;
    partner_label?: string;
  }[];
  hiddenOpen: boolean;
  setHiddenOpen: (v: boolean) => void;
  hiddenCount: number;
  hasAvatar: boolean;
  avatarVersion?: number;
  avatarBusy: boolean;
  avatarError: string | null;
  onAvatarFile: (file: File) => void;
  onRemoveAvatar: () => void;
  crewKept: number | null;
  openThreads: number | null;
  passkeyBusy: boolean;
  passkeyMessage: string | null;
  onAddPasskey: () => void;
  linkCode: string | null;
  linkTtl: string;
  linkBusy: boolean;
  onGenerateLink: () => void;
  theme: Theme;
  setTheme: (t: Theme) => void;
  soundEnabled: boolean;
  setSoundEnabled: (v: boolean) => void;
  soundVolume: number;
  setSoundVolume: (v: number) => void;
  hapticsEnabled: boolean;
  setHapticsEnabled: (v: boolean) => void;
  typingSoundEnabled: boolean;
  setTypingSoundEnabled: (v: boolean) => void;
  shareTypingStatus: boolean;
  setShareTypingStatus: (v: boolean) => void;
  reducedMotion: boolean;
  setReducedMotion: (v: boolean) => void;
  telemetryEnabled: boolean;
  setTelemetryEnabled: (v: boolean) => void;
  onCopyInvite: () => void;
  onOpenShareInvite: () => void;
  onSignOut: () => void;
  authAccessToken: string | null;
  onSocialBlur: (patch: { display_name?: string; bio?: string }) => void;
};

export function SettingsPageView(props: SettingsPageViewProps) {
  const p = props.profile;
  const uid = p?.user_id ?? "";

  return (
  <>
    <main className="you-grid" id="main">
      <aside className="side">
        <section className="panel" aria-label="Your profile">
          <h2 className="ptitle">Profile</h2>
          <div className="id-card">
            {uid ? (
              <div className="avatar">
                <VesperFace
                  id={uid}
                  name={props.handle}
                  hasAvatar={props.hasAvatar}
                  avatarVersion={props.avatarVersion}
                  className="xl"
                />
                <button
                  type="button"
                  className="cam"
                  aria-label="Change photo"
                  disabled={props.avatarBusy}
                  onClick={() => document.getElementById("avatar-file")?.click()}
                >
                  <CameraIcon className="ico" aria-hidden />
                </button>
                <input
                  id="avatar-file"
                  type="file"
                  accept="image/jpeg,image/png,image/webp,image/*"
                  className="sr-only"
                  onChange={(e) => {
                    const file = e.target.files?.[0];
                    e.target.value = "";
                    if (file) {
                      props.onAvatarFile(file);
                    }
                  }}
                />
              </div>
            ) : null}
            <b className="handle">{props.handle}</b>
            <span className="sub">{props.subline}</span>
            {props.crewKept != null || props.openThreads != null ? (
              <div className="stats">
                <div>
                  <b>{props.openThreads ?? "—"}</b>
                  <span>open channels</span>
                </div>
                <div>
                  <b>{props.crewKept ?? "—"}</b>
                  <span>crew kept</span>
                </div>
              </div>
            ) : null}
            <div className="id-acts">
              {p?.username_change_available_at ? null : (
                <Button type="button" variant="ghost" size="sm" asChild>
                  <Link to="/username">Edit handle</Link>
                </Button>
              )}
              {props.hasAvatar ? (
                <Button type="button" variant="ghost" size="sm" disabled={props.avatarBusy} onClick={props.onRemoveAvatar}>
                  Remove photo
                </Button>
              ) : null}
            </div>
            {props.avatarError ? (
              <p className="text-xs text-destructive" role="alert">
                {props.avatarError}
              </p>
            ) : null}
          </div>
        </section>
      </aside>

      <div className="you-main">
        {props.privacy ? (
          <section className="panel" aria-labelledby="pv">
            <h2 className="ptitle" id="pv">
              Privacy <small>Your call</small>
            </h2>
            <SettingsRow
              icon={UserIcon}
              title="Show when I am on shift"
              description="Crew see a teal dot next to your name."
              trailing={
                <VesperSwitch
                  label="Show when I am on shift"
                  checked={props.privacy.show_online}
                  onChange={(v) => {
                    const next = { ...props.privacy!, show_online: v };
                    props.setPrivacy(next);
                    props.onPutPrivacy(next);
                  }}
                />
              }
            />
            <SettingsRow
              icon={CameraIcon}
              title="Show profile photo"
              description="Contacts see your photo unless you hide it from them."
              trailing={
                <VesperSwitch
                  label="Show profile photo"
                  checked={props.privacy.show_avatar}
                  onChange={(v) => {
                    const next = { ...props.privacy!, show_avatar: v };
                    props.setPrivacy(next);
                    props.onPutPrivacy(next);
                  }}
                />
              }
            />
            <SettingsRow
              icon={UserIcon}
              title="Last seen"
              description="Both of you must allow this."
              trailing={
                <VesperSwitch
                  label="Last seen"
                  checked={props.privacy.show_last_seen}
                  onChange={(v) => {
                    const next = { ...props.privacy!, show_last_seen: v };
                    props.setPrivacy(next);
                    props.onPutPrivacy(next);
                  }}
                />
              }
            />
            {props.hideContacts.length > 0 ? (
              <SettingsRow
                icon={ShieldIcon}
                title="Hidden from"
                description="Crew with custom privacy for your photo or status."
                trailing={
                  <Button type="button" variant="ghost" size="sm" onClick={() => props.setHiddenOpen(true)}>
                    {props.hiddenCount} crew
                  </Button>
                }
              />
            ) : null}
          </section>
        ) : null}

        <section className="panel" aria-labelledby="mt">
          <h2 className="ptitle" id="mt">
            Matching defaults <small>Used when you open a channel</small>
          </h2>
          <div className="srow stack">
            {props.want && props.offer ? (
              <>
                <PresetChannelSeg label="What you want" value={props.want} onChange={props.setWant} />
                <PresetChannelSeg label="What you offer" value={props.offer} onChange={props.setOffer} />
              </>
            ) : null}
            <div className="field">
              <div className="box">
                <Input
                  value={props.area}
                  onChange={(e) => props.setArea(e.target.value)}
                  placeholder="Area"
                  aria-label="Area"
                  className="border-0 bg-transparent shadow-none focus-visible:ring-0"
                />
              </div>
            </div>
            <Button type="button" size="sm" disabled={props.saving || !props.want || !props.offer} onClick={props.onSaveQueue}>
              Save matching defaults
            </Button>
          </div>
          <SettingsRow
            icon={SearchIcon}
            title="Wider search"
            description="Pair me sooner when nobody fits exactly."
            trailing={
              <VesperSwitch
                label="Wider search"
                checked={props.relaxation}
                onChange={props.setRelaxation}
              />
            }
          />
        </section>

        {props.prefCatalog ? (
          <section className="panel" aria-labelledby="it">
            <h2 className="ptitle" id="it">
              Interests <small>{topicsCountLabel(props.topics.length)}</small>
            </h2>
            <InterestSlots
              topicIds={props.topics}
              catalog={props.prefCatalog}
              onRemove={props.toggleTopic}
              onAdd={props.addNextTopic}
            />
          </section>
        ) : null}

        <section className="panel" aria-labelledby="sc">
          <h2 className="ptitle" id="sc">
            Security
          </h2>
          <SettingsRow
            icon={KeyRoundIcon}
            title="Passkeys"
            description={props.passkeyMessage ?? "Add a passkey on this device."}
            trailing={
              <Button type="button" variant="ghost" size="sm" disabled={props.passkeyBusy} onClick={props.onAddPasskey}>
                Add
              </Button>
            }
          />
          <SettingsRow
            icon={SmartphoneIcon}
            title="Link another device"
            description="Make a one-time code to sign in elsewhere."
            trailing={
              <Button type="button" variant="ghost" size="sm" disabled={props.linkBusy} onClick={props.onGenerateLink}>
                Get code
              </Button>
            }
          />
          <div className={`code-box ${props.linkCode ? "on" : ""}`} aria-live="polite">
            <span>Enter this on the new device</span>
            <b>{props.linkCode ?? "········"}</b>
            {props.linkTtl ? <span>Expires in {props.linkTtl}</span> : null}
          </div>
          <SettingsRow icon={MailIcon} title="Sign-in methods" description="Passkey or invite sign-in on this account." />
        </section>

        {props.prefCatalog ? (
          <section className="panel" aria-labelledby="mp">
              <h2 className="ptitle" id="mp">
                Matching profile <small>Who you can be paired with</small>
              </h2>
              {props.prefError ? (
                <p className="px-[18px] text-sm text-destructive" role="alert">
                  {props.prefError}
                </p>
              ) : null}
              <div className="srow stack">
                <label className="text-sm" htmlFor="primary-intent">
                  Primary intent
                </label>
                <select
                  id="primary-intent"
                  className="field box min-h-11 w-full px-3 text-sm"
                  value={props.primaryIntent}
                  onChange={(e) => props.setPrimaryIntent(e.target.value)}
                >
                  <option value="">Select…</option>
                  {props.prefCatalog.intents.map((it) => (
                    <option key={it.id} value={it.id}>
                      {it.label}
                      {it.dating_type ? " (dating)" : ""}
                    </option>
                  ))}
                </select>
                <div className="grid gap-3 sm:grid-cols-2">
                  <select
                    id="sec1"
                    className="field box min-h-11 w-full px-3 text-sm"
                    value={props.secondary1}
                    onChange={(e) => props.setSecondary1(e.target.value)}
                    aria-label="Secondary intent"
                  >
                    <option value="">None</option>
                    {props.prefCatalog.intents
                      .filter((it) => it.id !== props.primaryIntent)
                      .map((it) => (
                        <option key={it.id} value={it.id}>
                          {it.label}
                        </option>
                      ))}
                  </select>
                  <select
                    id="sec2"
                    className="field box min-h-11 w-full px-3 text-sm"
                    value={props.secondary2}
                    onChange={(e) => props.setSecondary2(e.target.value)}
                    aria-label="Second secondary intent"
                  >
                    <option value="">None</option>
                    {props.prefCatalog.intents
                      .filter((it) => it.id !== props.primaryIntent && it.id !== props.secondary1)
                      .map((it) => (
                        <option key={it.id} value={it.id}>
                          {it.label}
                        </option>
                      ))}
                  </select>
                </div>
                <select
                  id="match-with"
                  className="field box min-h-11 w-full px-3 text-sm"
                  value={props.matchWith}
                  onChange={(e) => props.setMatchWith(e.target.value)}
                  aria-label="Who to match with"
                >
                  <option value="">Select…</option>
                  {props.prefCatalog.match_with.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
                <select
                  id="gender"
                  className="field box min-h-11 w-full px-3 text-sm"
                  value={props.gender}
                  onChange={(e) => props.setGender(e.target.value)}
                  aria-label="Your gender"
                >
                  <option value="">Select…</option>
                  {props.prefCatalog.genders.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
                <Button type="button" size="sm" disabled={props.prefSaving || !props.primaryIntent} onClick={props.onSaveMatchPrefs}>
                  Save matching profile
                </Button>
              </div>
          </section>
        ) : null}

        <section className="panel" aria-labelledby="pd">
          <h2 className="ptitle" id="pd">
            Profile details
          </h2>
          <div className="srow stack">
            <div className="field">
              <LabelRow id="display-name" label="Display name" />
              <div className="box">
                <Input
                  id="display-name"
                  defaultValue={p?.display_name?.trim() || p?.username || ""}
                  className="border-0 bg-transparent shadow-none focus-visible:ring-0"
                  onBlur={(e) => props.onSocialBlur({ display_name: e.target.value })}
                />
              </div>
            </div>
            <div className="field">
              <LabelRow id="bio" label="Bio" />
              <div className="box">
                <Input
                  id="bio"
                  defaultValue={p?.bio ?? ""}
                  className="border-0 bg-transparent shadow-none focus-visible:ring-0"
                  onBlur={(e) => props.onSocialBlur({ bio: e.target.value })}
                />
              </div>
            </div>
          </div>
        </section>

        <section className="panel" aria-labelledby="ap">
          <h2 className="ptitle" id="ap">
            Appearance <small>Same app, your look</small>
          </h2>
          <ThemePickerCards value={props.theme} onChange={props.setTheme} />
          <SettingsRow
            icon={Volume2Icon}
            title="Sound effects"
            description="Soft blips and chimes. Off by default."
            trailing={
              <VesperSwitch
                label="Sound effects"
                checked={props.soundEnabled}
                onChange={props.setSoundEnabled}
              />
            }
          />
          <SettingsRow title="Volume" stack>
            <b style={{ fontWeight: 500, padding: "0 18px" }}>Volume</b>
            <input
              type="range"
              min={0}
              max={1}
              step={0.05}
              value={props.soundVolume}
              disabled={!props.soundEnabled}
              className="mx-[18px] w-[calc(100%-36px)] accent-[var(--blue)]"
              aria-label="Sound volume"
              onChange={(e) => props.setSoundVolume(Number(e.target.value))}
            />
          </SettingsRow>
          <SettingsRow
            title="Haptics"
            description="Short vibration on accept and match."
            trailing={
              <VesperSwitch label="Haptics" checked={props.hapticsEnabled} onChange={props.setHapticsEnabled} />
            }
          />
          <SettingsRow
            title="Typing sounds"
            description="Quiet ticks when they start typing in chat."
            trailing={
              <VesperSwitch
                label="Typing sounds"
                checked={props.typingSoundEnabled}
                disabled={!props.soundEnabled}
                onChange={props.setTypingSoundEnabled}
              />
            }
          />
          <SettingsRow
            title="Share when you are typing"
            description="Lets your match see typing in chat."
            trailing={
              <VesperSwitch label="Share typing status" checked={props.shareTypingStatus} onChange={props.setShareTypingStatus} />
            }
          />
          <SettingsRow
            title="Reduce motion"
            description="Less animation across the station."
            trailing={
              <VesperSwitch label="Reduce motion" checked={props.reducedMotion} onChange={props.setReducedMotion} />
            }
          />
        </section>

        <section className="panel" aria-labelledby="diag">
          <h2 className="ptitle" id="diag">
            Diagnostics <small>Anonymous metrics</small>
          </h2>
          <SettingsRow
            title="Call telemetry"
            description="No names, IPs, or call IDs."
            trailing={
              <VesperSwitch label="Call telemetry" checked={props.telemetryEnabled} onChange={props.setTelemetryEnabled} />
            }
          />
        </section>

        <section className="panel" aria-labelledby="iv">
          <h2 className="ptitle" id="iv">
            Invite
          </h2>
          <SettingsRow
            icon={LinkIcon}
            title="Invite link"
            description="Crew you invite can join without a code."
            trailing={
              <Button type="button" size="sm" onClick={props.onCopyInvite}>
                <CopyIcon className="ico" aria-hidden />
                Copy
              </Button>
            }
          />
          <div className="srow">
            <Button type="button" variant="ghost" size="sm" className="w-full justify-center" onClick={props.onOpenShareInvite}>
              Reset or preview link
            </Button>
          </div>
        </section>

        <div className="danger-zone">
          <Button type="button" variant="ghost" onClick={props.onSignOut}>
            <LogOutIcon className="ico" aria-hidden />
            Sign out
          </Button>
          <Button type="button" variant="ghost" asChild>
            <Link to="/chat/contacts">Crew contacts</Link>
          </Button>
        </div>
      </div>
    </main>

    <footer className="hints you-hints" aria-hidden>
      <span>
        <span className="keyhint">Tab</span> Next setting
      </span>
      <span>
        <span className="keyhint">Space</span> Toggle
      </span>
    </footer>

    <VesperVeil open={props.hiddenOpen} onClose={() => props.setHiddenOpen(false)} labelledBy="h-t">
      <div className="dialog">
        <h2 id="h-t">Hidden from</h2>
        {props.hideContacts.map((c) => {
          const hide = props.privacy?.hides?.find((h) => h.user_id === c.partner_user_id);
          const label = c.partner_label ?? "Someone";
          return (
            <div key={c.partner_user_id} className="srow" style={{ padding: "6px 0" }}>
              <VesperFace id={c.partner_user_id} name={label} className="!w-[38px] !h-[38px]" />
              <div className="t">
                <b>{label}</b>
              </div>
              <VesperSwitch
                label={`Hide photo from ${label}`}
                checked={Boolean(hide?.hide_avatar)}
                onChange={(v) => {
                  if (!props.privacy) {
                    return;
                  }
                  const hides = (props.privacy.hides ?? []).filter((h) => h.user_id !== c.partner_user_id);
                  if (v || hide?.hide_last_seen || hide?.hide_online) {
                    hides.push({
                      user_id: c.partner_user_id,
                      hide_avatar: v,
                      hide_last_seen: Boolean(hide?.hide_last_seen),
                      hide_online: Boolean(hide?.hide_online),
                    });
                  }
                  const next = { ...props.privacy, hides };
                  props.setPrivacy(next);
                  props.onPutPrivacy(next);
                }}
              />
            </div>
          );
        })}
        <div className="acts">
          <Button type="button" size="sm" onClick={() => props.setHiddenOpen(false)}>
            Done
          </Button>
        </div>
      </div>
    </VesperVeil>
  </>
  );
}

function topicsCountLabel(n: number) {
  return `${n} / 8 installed`;
}

function LabelRow({ id, label }: { id: string; label: string }) {
  return (
    <label htmlFor={id} className="px-[18px] text-sm font-medium text-muted-foreground">
      {label}
    </label>
  );
}