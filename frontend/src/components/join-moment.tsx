import { useEffect, useRef } from "react";
import { motion } from "motion/react";
import { prefersReducedMotion } from "../lib/design-preferences";
import { haptics } from "../lib/haptics";
import { sfx } from "../lib/sound";
import { ParityMark } from "./parity-mark";

export function JoinMoment({ onComplete }: { onComplete: () => void }) {
  const reduced = prefersReducedMotion();
  const onCompleteRef = useRef(onComplete);
  onCompleteRef.current = onComplete;

  useEffect(() => {
    if (reduced) {
      const id = setTimeout(() => onCompleteRef.current(), 200);
      return () => clearTimeout(id);
    }
    const snap = setTimeout(() => {
      sfx.matched();
      haptics.matched();
    }, 520);
    const done = setTimeout(() => onCompleteRef.current(), 1220);
    return () => {
      clearTimeout(snap);
      clearTimeout(done);
    };
  }, [reduced]);

  if (reduced) {
    return (
      <div className="fixed inset-0 z-50 flex items-center justify-center bg-background/95">
        <ParityMark matched className="h-16 w-16" />
      </div>
    );
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-background/90">
      <motion.div
        initial={{ scale: 0.92, opacity: 0 }}
        animate={{ scale: 1, opacity: 1 }}
        transition={{ duration: 0.52, ease: [0.34, 1.4, 0.5, 1] }}
        className="relative"
      >
        <motion.div
          initial={{ opacity: 0.35, scale: 0.85 }}
          animate={{ opacity: 0, scale: 1.45 }}
          transition={{ duration: 0.45, delay: 0.52 }}
          className="pointer-events-none absolute inset-[-20%] rounded-full border-2 border-primary"
        />
        <ParityMark matched className="h-20 w-20" />
      </motion.div>
    </div>
  );
}
