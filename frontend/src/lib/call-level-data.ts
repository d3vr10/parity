import type { Level } from "../components/call/stage";

export function levelDataAttr(level: Level): "1" | "2" | "3" {
  if (level === "text") return "1";
  if (level === "voice") return "2";
  return "3";
}

export function connDataAttr(health: string): "ok" | "weak" {
  return health === "weak" || health === "reconnecting" || health === "offline" ? "weak" : "ok";
}