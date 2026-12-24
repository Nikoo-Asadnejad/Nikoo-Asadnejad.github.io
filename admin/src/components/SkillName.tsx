"use client";
import { useEffect, useState } from "react";
import { request } from "../lib/api";
export default function SkillName({ id }: { id: string }) {
  const [name, setName] = useState(id);
  useEffect(() => {
    let alive = true;
    request<{ name: string }>("/skills/" + id)
      .then((skill) => {
        if (alive) setName(skill.name);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [id]);
  return <>{name}</>;
}
