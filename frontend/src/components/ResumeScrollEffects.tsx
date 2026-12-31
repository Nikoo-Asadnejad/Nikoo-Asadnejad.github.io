"use client";

import { type ReactNode, useEffect, useRef } from "react";

export function ResumeScrollEffects({ children }: { children: ReactNode }) {
  const sectionRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const section = sectionRef.current;
    if (!section || typeof IntersectionObserver === "undefined") return;

    const motionPreference = window.matchMedia("(prefers-reduced-motion: reduce)");
    const timelines = Array.from(section.querySelectorAll<HTMLElement>(".timeline, .credential-timeline"));
    const entries = Array.from(section.querySelectorAll<HTMLElement>(".timeline-item, .credential-item, li"));
    let frame = 0;

    const revealObserver = new IntersectionObserver((observations) => {
      for (const entry of observations) {
        if (entry.isIntersecting) {
          (entry.target as HTMLElement).dataset.revealed = "true";
          revealObserver.unobserve(entry.target);
        }
      }
    }, { rootMargin: "0px 0px -8% 0px" });

    function updateProgress() {
      frame = 0;
      // The line follows the reading position, and retracts when scrolling back up.
      const readingPosition = window.innerHeight * 0.65;
      const progress = timelines.map((timeline) => {
        const rect = timeline.getBoundingClientRect();
        return Math.max(0, Math.min(1, (readingPosition - rect.top) / rect.height));
      });
      timelines.forEach((timeline, index) => {
        timeline.style.setProperty("--timeline-progress", String(progress[index]));
      });
    }

    function scheduleUpdate() {
      if (!motionPreference.matches && !frame) frame = requestAnimationFrame(updateProgress);
    }

    function configureMotion() {
      revealObserver.disconnect();
      cancelAnimationFrame(frame);
      frame = 0;
      if (motionPreference.matches) {
        delete section!.dataset.scrollAnimated;
        return;
      }

      entries.forEach((entry) => {
        if (entry.dataset.revealed !== "true") {
          entry.dataset.revealed = String(entry.getBoundingClientRect().top < window.innerHeight * 0.92);
        }
        if (entry.dataset.revealed !== "true") revealObserver.observe(entry);
      });
      updateProgress();
      section!.dataset.scrollAnimated = "true";
    }

    const resizeObserver = new ResizeObserver(scheduleUpdate);
    timelines.forEach((timeline) => resizeObserver.observe(timeline));
    window.addEventListener("scroll", scheduleUpdate, { passive: true });
    window.addEventListener("resize", scheduleUpdate);
    motionPreference.addEventListener("change", configureMotion);
    configureMotion();

    return () => {
      cancelAnimationFrame(frame);
      revealObserver.disconnect();
      resizeObserver.disconnect();
      window.removeEventListener("scroll", scheduleUpdate);
      window.removeEventListener("resize", scheduleUpdate);
      motionPreference.removeEventListener("change", configureMotion);
      delete section.dataset.scrollAnimated;
    };
  }, []);

  return <section ref={sectionRef} className="section page-content">{children}</section>;
}
