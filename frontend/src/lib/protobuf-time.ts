import type { Timestamp } from "@bufbuild/protobuf/wkt";

/** Convert google.protobuf.Timestamp to Date (Buf ES gen). */
export function protobufTimestampToDate(ts: Timestamp | undefined): Date | null {
  if (!ts) {
    return null;
  }
  const sec =
    typeof ts.seconds === "bigint" ? Number(ts.seconds) : typeof ts.seconds === "number" ? ts.seconds : 0;
  const ns = typeof ts.nanos === "number" ? ts.nanos : 0;
  return new Date(sec * 1000 + ns / 1e6);
}
