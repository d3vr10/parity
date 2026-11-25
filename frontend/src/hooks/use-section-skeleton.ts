import { useEffect } from "react";
import { hasVisitedSection, markSectionVisited, type MainSection } from "../lib/section-visit";
import { usePendingVisual } from "../lib/use-pending-visual";

/** Vesper skeleton only on first visit while data is still loading. */
export function useSectionSkeleton(section: MainSection, pending: boolean, delayMs = 80): boolean {
  const firstVisit = !hasVisitedSection(section);
  const show = usePendingVisual(pending && firstVisit, delayMs);

  useEffect(() => {
    if (!pending) {
      markSectionVisited(section);
    }
  }, [pending, section]);

  return show;
}