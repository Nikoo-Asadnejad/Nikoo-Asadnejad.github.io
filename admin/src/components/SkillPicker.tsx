"use client";
import { useEffect, useRef, useState } from "react";
import { request } from "../lib/api";
type Skill = {
  id: string;
  name: string;
};
export default function SkillPicker({
  ids,
  onChange,
  disabled = false,
}: {
  ids: string[];
  onChange: (ids: string[]) => void;
  disabled?: boolean;
}) {
  const [query, setQuery] = useState("");
  const [matches, setMatches] = useState<Skill[]>([]);
  const [names, setNames] = useState<Record<string, string>>({});
  const [active, setActive] = useState(-1);
  const [open, setOpen] = useState(false);
  const [error, setError] = useState("");
  const generation = useRef(0);
  useEffect(() => {
    let alive = true;
    Promise.all(
      ids
        .filter((id) => !names[id])
        .map((id) => request<Skill>("/skills/" + id)),
    )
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
    const current = ++generation.current;
    const timer = setTimeout(() => {
      if (!query.trim()) {
        setMatches([]);
        return;
      }
      request<{
        items: Skill[];
      }>("/skills?search=" + encodeURIComponent(query) + "&limit=8")
        .then((page) => {
          if (generation.current !== current) return;
          setMatches(
            (page.items || []).filter((skill) => !ids.includes(skill.id)),
          );
          setActive(-1);
          setError("");
        })
        .catch((error) => {
          if (generation.current === current) setError(error.message);
        });
    }, 200);
    return () => {
      clearTimeout(timer);
      generation.current++;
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
          aria-controls="skill-options"
          aria-autocomplete="list"
          aria-activedescendant={active >= 0 ? "skill-" + active : undefined}
          value={query}
          onChange={(event) => {
            setQuery(event.target.value);
            setOpen(true);
          }}
          onBlur={() => setOpen(false)}
          onKeyDown={(event) => {
            if (event.key === "Escape") setOpen(false);
            if (event.key === "ArrowDown") {
              event.preventDefault();
              setActive(Math.min(active + 1, matches.length - 1));
            }
            if (event.key === "ArrowUp") {
              event.preventDefault();
              setActive(Math.max(active - 1, 0));
            }
            if (event.key === "Enter") {
              event.preventDefault();
              if (matches[active]) add(matches[active]);
            }
          }}
        />
      </label>
      {open && query && (
        <div id="skill-options" role="listbox">
          {matches.map((skill, index) => (
            <button
              className="record"
              type="button"
              role="option"
              id={"skill-" + index}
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
