import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import type { HistorySessionSummary } from "../types/models";

export function HistoryPage() {
  const [items, setItems] = useState<HistorySessionSummary[]>([]);
  useEffect(() => {
    api.listHistory().then(setItems).catch(() => setItems([]));
  }, []);

  return (
    <section>
      <p className="eyebrow">History</p>
      <h2>Completed sessions</h2>
      <div className="card-grid">
        {items.map((item) => (
          <Link className="card" key={item.id} to={`/history/${item.id}`}>
            <h3>{item.templateSnapshotName}</h3>
            <p>{item.completedSetCount} sets completed</p>
          </Link>
        ))}
      </div>
    </section>
  );
}
