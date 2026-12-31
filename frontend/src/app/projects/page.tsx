import type { Metadata } from "next";
import { ScrollReveal } from "@/components/ScrollReveal";
import { ProjectCard } from "@/components/ProjectCard";
import { projects } from "@/content/portfolio";
import { pageMetadata } from "@/lib/seo";

export const metadata: Metadata = pageMetadata(
  "Projects",
  "Selected backend development, distributed systems, observability, automation, and AI engineering projects by software engineer Nikoo Asadnejad.",
  "/projects/",
);

export default function ProjectsPage() {
  return (
    <>
      <section className="page-hero section">
        <ScrollReveal className="container narrow" effect="rise">
          <p className="eyebrow">Portfolio</p>
          <h1>Selected engineering projects</h1>
          <p>Distributed systems, developer tooling, operational automation, and practical AI experiments built around real engineering needs.</p>
        </ScrollReveal>
      </section>
      <section className="section page-content">
        <div className="container project-grid project-grid-full">
          {projects.map((project, index) => <ProjectCard project={project} revealDelay={(index % 3) * 100} headingLevel="h2" key={project.slug} />)}
        </div>
      </section>
    </>
  );
}
