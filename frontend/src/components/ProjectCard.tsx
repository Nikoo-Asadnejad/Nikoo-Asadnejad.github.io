import { FiArrowUpRight, FiGithub } from "react-icons/fi";
import type { Project } from "@/content/portfolio";
import { ProjectTechnologies } from "@/components/ProjectTechnologies";
import { ScrollReveal } from "@/components/ScrollReveal";

export function ProjectCard({ project, headingLevel = "h3", compact = false, revealDelay = 0 }: { project: Project; headingLevel?: "h2" | "h3"; compact?: boolean; revealDelay?: number }) {
  const Heading = headingLevel;
  const previewTechnologies = compact
    ? project.featuredTechnologies ?? project.technologies.slice(0, 4)
    : undefined;

  return (
    <ScrollReveal as="article" className="project-card spotlight-card" effect="rise" delay={revealDelay}>
      <div className="project-topline">
        <span className="project-index" aria-hidden="true">{project.title.slice(0, 2).toUpperCase()}</span>
        {project.featured && <span className="featured-label">Featured</span>}
      </div>
      <div className="project-copy">
        <Heading>{project.title}</Heading>
        <p>{compact ? project.summary ?? project.description : project.description}</p>
      </div>
      <ProjectTechnologies
        id={`${project.slug}-technologies`}
        label={`${project.title} technologies`}
        technologies={project.technologies}
        previewTechnologies={previewTechnologies}
      />
      <a className="project-link" href={project.repositoryUrl} target="_blank" rel="noreferrer" aria-label={`View ${project.title} repository on GitHub`}>
        <FiGithub aria-hidden="true" />
        View repository
        <FiArrowUpRight aria-hidden="true" />
      </a>
    </ScrollReveal>
  );
}
