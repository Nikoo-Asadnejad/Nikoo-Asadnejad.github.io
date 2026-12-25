"use client";
import { useState } from "react";
import type { RecordData } from "../lib/fields";

export default function ContentTable({
  records,
  resource,
  disabled,
  onEdit,
}: {
  records: RecordData[];
  resource: string;
  disabled: boolean;
  onEdit: (id: string) => void;
}) {
  const [selectedId, setSelectedId] = useState("");
  const selected = records.find((record) => record.id === selectedId);
  return (
    <>
      <div className="collection-selection row between">
        <span className="muted">
          {selected ? String(selected.title) : "Select a record to edit"}
        </span>
        <button
          className="button secondary small"
          type="button"
          disabled={disabled || !selected}
          onClick={() => onEdit(selectedId)}
        >
          Edit selected
        </button>
      </div>
      <div className="content-table-scroll">
        <table
          className="content-table"
          aria-label={resource === "articles" ? "Articles" : "Projects"}
        >
          <thead>
            <tr>
              <th scope="col">Select</th>
              <th scope="col">Title</th>
              <th scope="col">Status</th>
              <th scope="col">Placement</th>
              {resource === "articles" && <th scope="col">Published</th>}
              <th scope="col">Action</th>
            </tr>
          </thead>
          <tbody>
            {records.map((record) => {
              const id = String(record.id);
              const title = String(record.title || "Untitled");
              const status = String(record.status || "Draft");
              return (
                <tr key={id} data-selected={id === selectedId}>
                  <td>
                    <input
                      type="radio"
                      name="record-selection"
                      aria-label={"Select " + title}
                      checked={id === selectedId}
                      disabled={disabled}
                      onChange={() => setSelectedId(id)}
                    />
                  </td>
                  <th scope="row">
                    <button
                      className="record-title"
                      type="button"
                      disabled={disabled}
                      onClick={() => setSelectedId(id)}
                    >
                      {title}
                    </button>
                    {record.description && (
                      <p className="record-description">
                        {String(record.description)}
                      </p>
                    )}
                  </th>
                  <td>
                    <span className={"status " + status.toLowerCase()}>
                      {status}
                    </span>
                  </td>
                  <td>{String(record.type || "Normal")}</td>
                  {resource === "articles" && (
                    <td className="record-date">
                      {String(record.publishedOn || "—")}
                    </td>
                  )}
                  <td>
                    <button
                      className="button secondary small"
                      type="button"
                      disabled={disabled}
                      aria-label={"Edit " + title}
                      onClick={() => onEdit(id)}
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {!records.length && (
          <p className="empty">No matching records on this page.</p>
        )}
      </div>
    </>
  );
}
