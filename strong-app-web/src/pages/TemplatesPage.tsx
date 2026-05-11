import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import type { TemplateSummary } from "../types/models";

export function TemplatesPage() {
  const [templates, setTemplates] = useState<TemplateSummary[]>([]);

  useEffect(() => {
    api.listTemplates().then(setTemplates).catch(() => setTemplates([]));
  }, []);

  return (
    <section>
      <div className="page-header">
        <div>
          <p className="eyebrow">Templates</p>
          <h2>Training blocks you can actually reuse</h2>
        </div>
        <Link className="button-link" to="/templates/new">New Template</Link>
      </div>
      <div className="card-grid">
        {templates.map((template) => (
          <Link className="card" key={template.id} to={`/templates/${template.id}`}>
            <h3>{template.name}</h3>
            <p>{template.exerciseCount} exercises</p>
          </Link>
        ))}
      </div>
    </section>
  );
}
