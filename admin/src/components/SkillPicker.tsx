"use client";
import { useEffect, useId, useState } from "react";
import { request } from "../lib/api";
import type { Skill } from "../lib/contracts";
export default function SkillPicker({
  ids,
  onChange,
  disabled = false,
}: {
  ids: string[];
  onChange: (ids: string[]) => void;
  disabled?: boolean;
}) {
  const listId = useId();
  const [query, setQuery] = useState("");
  const [matches, setMatches] = useState<Skill[]>([]);
  const [names, setNames] = useState<Record<string, string>>({});
  const [active, setActive] = useState(-1);
  const [open, setOpen] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    const missingIds = ids.filter((id) => !names[id]);
    if (!missingIds.length) return;
    let alive = true;
    Promise.all(missingIds.map((id) => request<Skill>("/skills/" + id)))
      .then((items) => {
        if (alive)
          setNames((old) => ({
            ...old,
            ...Object.fromEntries(items.map((item) => [item.id, item.name])),
          }));
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [ids, names]);
  useEffect(() => {
    let alive = true;
    const controller = new AbortController();
    const timer = setTimeout(() => {
      if (!query.trim()) {
        setMatches([]);
        return;
      }
      request<{
        items: Skill[];
      }>(
        "/skills?q=" + encodeURIComponent(query) + "&limit=8",
        "GET",
        undefined,
        undefined,
        { signal: controller.signal },
      )
        .then((page) => {
          if (!alive) return;
          setMatches(
            (page.items || []).filter((skill) => !ids.includes(skill.id)),
          );
          setActive(-1);
          setError("");
        })
        .catch((error) => {
          if (alive && error.name !== "AbortError") setError(error.message);
        });
    }, 200);
    return () => {
      controller.abort();
      clearTimeout(timer);
      alive = false;
    };
  }, [query, ids]);
  function add(skill: Skill) {
    setNames((old) => ({ ...old, [skill.id]: skill.name }));
    onChange([...ids, skill.id]);
    setQuery("");
    setOpen(false);
  }
  return (
    <div className="field wide">
      <div className="row">
        {ids.map((id) => (
          <span className="chip" key={id}>
            {names[id] || id}
            <button
              disabled={disabled}
              type="button"
              aria-label={"Remove " + (names[id] || id)}
              onClick={() => onChange(ids.filter((value) => value !== id))}
            >
              ×
            </button>
          </span>
        ))}
      </div>
      <label>
        Search existing skills
        <input
          disabled={disabled}
          role="combobox"
          aria-expanded={open && !!query}
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={
            open && active >= 0 ? listId + "-" + active : undefined
          }
          value={query}
          onChange={(event) => {
            setMatches([]);
            setActive(-1);
            setQuery(event.target.value);
            setOpen(true);
          }}
          onBlur={() => setOpen(false)}
          onKeyDown={(event) => {
            if (event.key === "Escape") setOpen(false);
            if (event.key === "ArrowDown") {
              setOpen(true);
              event.preventDefault();
              setActive(Math.min(active + 1, matches.length - 1));
            }
            if (event.key === "ArrowUp") {
              event.preventDefault();
              setActive(Math.max(active - 1, 0));
            }
            if (event.key === "Enter") {
              event.preventDefault();
              if (open && matches[active]) add(matches[active]);
            }
          }}
        />
      </label>
      {open && query && (
        <div id={listId} role="listbox">
          {matches.map((skill, index) => (
            <button
              className="record"
              type="button"
              role="option"
              id={listId + "-" + index}
              aria-selected={index === active}
              key={skill.id}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => add(skill)}
            >
              {skill.name}
            </button>
          ))}
          {!matches.length && <p>No matching skills.</p>}
        </div>
      )}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
