"use client";

import { type ReactNode, useEffect, useRef } from "react";

export function ScrollReveal({ children, className, label }: { children: ReactNode; className: string; label?: string }) {
  const visualRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const visual = visualRef.current;
    if (!visual || typeof IntersectionObserver === "undefined") return;

    const observer = new IntersectionObserver(([entry]) => {
      visual.dataset.inView = String(entry.isIntersecting);
    }, { rootMargin: "0px 0px -8% 0px" });

    observer.observe(visual);
    return () => observer.disconnect();
  }, []);

  return <div ref={visualRef} className={className} aria-label={label}>{children}</div>;
}
