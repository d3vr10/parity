import { loadDesignPreferences } from "./design-preferences";

let ctx: AudioContext | null = null;
let master: GainNode | null = null;

const N = { G4: 392, D5: 587.3, G5: 784, D6: 1174.7, Fs6: 1480, B5: 987.8 };

function prefsAllowSound() {
  return loadDesignPreferences().soundEnabled;
}

function peakGain(base: number) {
  return base * loadDesignPreferences().soundVolume;
}

export function outputLatencyMs() {
  return (ctx?.outputLatency ?? 0) * 1000;
}

export async function playPack(name: string, fallback: () => void) {
  if (!prefsAllowSound()) {
    return;
  }
  unlockAudio();
  const audio = new Audio(`/sfx-local/${name}.ogg`);
  audio.volume = 0.7;
  audio.addEventListener("error", () => fallback(), { once: true });
  try {
    await audio.play();
  } catch {
    fallback();
  }
}

export function unlockAudio() {
  if (typeof window === "undefined") {
    return;
  }
  if (!ctx) {
    ctx = new AudioContext();
    const comp = ctx.createDynamicsCompressor();
    comp.threshold.value = -14;
    comp.ratio.value = 6;
    comp.attack.value = 0.003;
    comp.release.value = 0.25;
    master = ctx.createGain();
    master.gain.value = peakGain(0.7);
    master.connect(comp);
    comp.connect(ctx.destination);
  } else if (master) {
    master.gain.value = peakGain(0.7);
  }
  void ctx.resume();
}

const env = (g: GainNode, t: number, peak: number, a: number, d: number) => {
  g.gain.setValueAtTime(0.0001, t);
  g.gain.exponentialRampToValueAtTime(Math.max(peak, 0.0001), t + a);
  g.gain.exponentialRampToValueAtTime(0.0001, t + a + d);
};

type FmOpts = {
  gain?: number;
  a?: number;
  d?: number;
  at?: number;
  ratio?: number;
  idx?: number;
};

function fm(f: number, o: FmOpts = {}) {
  if (!ctx || !master || !prefsAllowSound()) {
    return;
  }
  const { ratio = 2, idx = 2, gain = 0.1, a = 0.005, d = 0.4, at = 0 } = o;
  const t = ctx.currentTime + at;
  const c = ctx.createOscillator();
  const m = ctx.createOscillator();
  const mg = ctx.createGain();
  const g = ctx.createGain();
  c.frequency.setValueAtTime(f, t);
  m.frequency.setValueAtTime(f * ratio, t);
  mg.gain.setValueAtTime(f * idx, t);
  mg.gain.exponentialRampToValueAtTime(f * 0.01 + 0.0001, t + a + d * 0.6);
  m.connect(mg);
  mg.connect(c.frequency);
  env(g, t, peakGain(gain), a, d);
  c.connect(g);
  g.connect(master);
  c.start(t);
  m.start(t);
  c.stop(t + a + d + 0.05);
  m.stop(t + a + d + 0.05);
}

function pair(f: number, cents: number, o: { gain?: number; d?: number; conv?: number } = {}) {
  if (!ctx || !master || !prefsAllowSound()) {
    return;
  }
  const { gain = 0.06, d = 0.7, conv = 0.35 } = o;
  const t = ctx.currentTime;
  for (const s of [-1, 1]) {
    const x = ctx.createOscillator();
    const g = ctx.createGain();
    x.frequency.setValueAtTime(f * 2 ** ((s * cents) / 2400), t);
    x.frequency.exponentialRampToValueAtTime(f, t + conv);
    env(g, t, peakGain(gain), 0.02, d);
    x.connect(g);
    g.connect(master);
    x.start(t);
    x.stop(t + d + 0.1);
  }
}

function noise(o: { f0?: number; f1?: number; q?: number; gain?: number; a?: number; d?: number } = {}) {
  if (!ctx || !master || !prefsAllowSound()) {
    return;
  }
  const { f0 = 800, f1 = 800, q = 1, gain = 0.05, a = 0.01, d = 0.2 } = o;
  const t = ctx.currentTime;
  const len = Math.ceil(ctx.sampleRate * (a + d + 0.1));
  const b = ctx.createBuffer(1, len, ctx.sampleRate);
  const ch = b.getChannelData(0);
  for (let i = 0; i < len; i++) {
    ch[i] = Math.random() * 2 - 1;
  }
  const s = ctx.createBufferSource();
  const fl = ctx.createBiquadFilter();
  const g = ctx.createGain();
  s.buffer = b;
  fl.type = "bandpass";
  fl.Q.value = q;
  fl.frequency.setValueAtTime(f0, t);
  fl.frequency.exponentialRampToValueAtTime(f1, t + a + d);
  env(g, t, peakGain(gain), a, d);
  s.connect(fl);
  fl.connect(g);
  g.connect(master);
  s.start(t);
}

const bell = (f: number, o: FmOpts = {}) => fm(f, { ratio: 1.41, idx: 1.6, gain: 0.07, a: 0.005, d: 0.7, ...o });
const wood = (f: number, o: FmOpts = {}) => fm(f, { ratio: 4, idx: 2.5, gain: 0.1, a: 0.002, d: 0.35, ...o });
const glass = (f: number, o: FmOpts = {}) => fm(f, { ratio: 3.01, idx: 0.8, gain: 0.05, a: 0.004, d: 1.1, ...o });

export const sfx = {
  queueJoined: () => pair(N.G4, 40, { gain: 0.06, d: 0.6, conv: 0.3 }),
  proposal: () => [N.G4, N.D5, N.G5].forEach((f, i) => bell(f, { at: i * 0.09 })),
  proposalReminder: () => bell(N.G5, { gain: 0.06, d: 0.5 }),
  youAccept: () => wood(N.G4),
  peerAccepts: () => glass(N.D6, { gain: 0.035, d: 0.45 }),
  matched: () => {
    noise({ f0: 400, f1: 2500, q: 1.5, gain: 0.06, a: 0.52, d: 0.05 });
    [N.G4, N.D5, N.G5].forEach((f) => glass(f, { at: 0.52, gain: 0.05, d: 1.3 }));
  },
  mutualLike: () => {
    void playPack("mutual", () => {
      glass(N.D6, { gain: 0.04, d: 0.6 });
      glass(N.Fs6, { gain: 0.04, d: 0.6, at: 0.09 });
    });
  },
  declined: () => {
    void playPack("declined", () => {
      wood(N.D5, { gain: 0.035, a: 0.004, d: 0.1, idx: 1.2 });
      wood(N.G4, { gain: 0.04, a: 0.004, d: 0.16, at: 0.1, idx: 1.4 });
    });
  },
  proposalPack: () => {
    void playPack("matched", () => sfx.proposal());
  },
  typingStart: (at = 0) =>
    [N.G5, N.B5, N.D6].forEach((f, i) =>
      glass(f, { at: at + i * 0.15, gain: 0.02, a: 0.003, d: 0.11, idx: 0.5 }),
    ),
  /** Quiet two-tone drop, in the spirit of WhatsApp's disconnect cue. */
  connectionDrop: () => {
    wood(N.D5, { gain: 0.045, a: 0.004, d: 0.12, idx: 1.2 });
    wood(N.G4, { gain: 0.05, a: 0.004, d: 0.22, at: 0.14, idx: 1.4 });
  },
};
