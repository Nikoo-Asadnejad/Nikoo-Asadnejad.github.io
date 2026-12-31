"use client";

import { type CSSProperties, type ReactNode, useEffect, useRef } from "react";

type ScrollRevealProps = {
  children: ReactNode;
  className: string;
  label?: string;
  as?: "div" | "article" | "p" | "h2";
  effect?: "rise";
  delay?: number;
};

export function ScrollReveal({ children, className, label, as: Tag = "div", effect, delay = 0 }: ScrollRevealProps) {
  const visualRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const visual = visualRef.current;
    if (!visual || typeof IntersectionObserver === "undefined") return;
    if (effect === "rise" && window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    if (effect === "rise") {
      visual.dataset.inView = String(visual.getBoundingClientRect().top < window.innerHeight * 0.92);
    }

    const observer = new IntersectionObserver(([entry]) => {
      if (effect === "rise") {
        if (entry.isIntersecting) {
          visual.dataset.inView = "true";
          observer.unobserve(visual);
        }
      } else {
        visual.dataset.inView = String(entry.isIntersecting);
      }
    }, { rootMargin: "0px 0px -8% 0px" });

    observer.observe(visual);
    return () => {
      observer.disconnect();
      delete visual.dataset.inView;
    };
  }, [effect]);

  return (
    <Tag ref={(element) => { visualRef.current = element; }} className={className} aria-label={label}
      data-reveal-effect={effect} style={effect ? { "--reveal-delay": `${delay}ms` } as CSSProperties : undefined}>
      {children}
    </Tag>
  );
}
