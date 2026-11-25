import { HexagonIcon } from "lucide-react";
import type { PreferencesCatalog } from "../../api/client";

export function InterestSlots({
  topicIds,
  catalog,
  onRemove,
  onAdd,
}: {
  topicIds: string[];
  catalog: PreferencesCatalog | null;
  onRemove: (id: string) => void;
  onAdd: () => void;
}) {
  const labelFor = (id: string) => catalog?.topics.find((t) => t.id === id)?.label ?? id;
  const slots = Array.from({ length: 8 }, (_, i) => topicIds[i] ?? null);

  return (
    <div id="slots">
      {slots.map((id, i) =>
        id ? (
          <div key={`${id}-${i}`} className="slot">
            <HexagonIcon className="ico" aria-hidden />
            <span className="nm">{labelFor(id)}</span>
            <button type="button" aria-label={`Remove ${labelFor(id)}`} onClick={() => onRemove(id)}>
              Remove
            </button>
          </div>
        ) : (
          <div key={`empty-${i}`} className="slot empty">
            <HexagonIcon className="ico" aria-hidden />
            <span className="nm">Empty slot</span>
            <button type="button" aria-label="Add an interest" onClick={onAdd} disabled={topicIds.length >= 8}>
              Add
            </button>
          </div>
        ),
      )}
    </div>
  );
}