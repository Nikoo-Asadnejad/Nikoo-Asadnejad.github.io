import type { Metadata } from "next";
import Image from "next/image";
import { FiArrowUpRight, FiDownload, FiEye, FiGithub } from "react-icons/fi";
import { certifications, education, experiences, languages, profile, projects, skillGroups } from "@/content/portfolio";
import { pageMetadata } from "@/lib/seo";
import { ScrollReveal } from "@/components/ScrollReveal";
import { ResumeScrollEffects } from "@/components/ResumeScrollEffects";

export const metadata: Metadata = pageMetadata(
  "Resume",
  "Resume of Nikoo Asadnejad, a Senior Software Engineer, backend developer, and software consultant specializing in .NET, distributed systems, and software architecture.",
  "/resume/",
);

function renderEmphasis(text: string) {
  return text.split(/(\*\*[^*]+\*\*)/g).map((part, index) =>
    part.startsWith("**") ? <strong className="resume-emphasis" key={index}>{part.slice(2, -2)}</strong> : part,
  );
}

const resumeProjects = projects
  .filter((project) => project.resumeOrder !== undefined)
  .sort((a, b) => (a.resumeOrder ?? 0) - (b.resumeOrder ?? 0));

export default function ResumePage() {
  return (
    <>
      <section className="page-hero section resume-hero">
        <div className="container resume-hero-grid">
          <div>
            <p className="eyebrow">Resume</p>
            <h1>Engineering reliable systems from idea to operation.</h1>
            <p>{renderEmphasis(profile.summary[0])}</p>
          </div>
          <div className="resume-cv-actions">
            <a className="button" href={profile.cv} download><FiDownload aria-hidden="true" /> Download CV</a>
            <a className="button button-secondary" href={profile.cvPreview} target="_blank" rel="noopener noreferrer"><FiEye aria-hidden="true" /> Preview CV</a>
          </div>
        </div>
      </section>

      <ResumeScrollEffects>
        <div className="container resume-layout">
          <aside className="resume-sidebar">
            <ScrollReveal className="resume-panel" effect="rise">
              <p className="eyebrow">Profile</p>
              {profile.summary.slice(1).map((paragraph) => <p key={paragraph}>{renderEmphasis(paragraph)}</p>)}
            </ScrollReveal>
            <section className="resume-panel sidebar-skills" aria-labelledby="sidebar-skills-title">
              <h2 className="eyebrow" id="sidebar-skills-title">Technical skills</h2>
              {skillGroups.map((group) => (
                <div className="sidebar-skill-group" key={group.title}>
                  <h3>{group.title}</h3>
                  <ul>
                    {group.skills.map((skill) => <li key={skill}>{skill}</li>)}
                  </ul>
                </div>
              ))}
            </section>
          </aside>
          <div className="resume-main">
            <section className="resume-section" aria-labelledby="experience-title">
              <ScrollReveal className="resume-section-heading" effect="rise"><span>01</span><h2 id="experience-title">Experience</h2></ScrollReveal>
              <div className="timeline">
                {experiences.map((experience) => (
                  <article className="timeline-item" key={`${experience.company}-${experience.role}`}>
                    <p className="timeline-period">{experience.period} · {experience.duration}</p>
                    <h3>{experience.role}</h3>
                    <div className="experience-company">
                      <div className="company-logo">
                        <Image src={experience.companyLogo} alt="" width={56} height={56} />
                      </div>
                      <div className="company-details">
                        <p className="company">
                          {experience.companyUrl ? (
                            <a href={experience.companyUrl} target="_blank" rel="noopener noreferrer">{experience.company}</a>
                          ) : experience.company}
                        </p>
                        {experience.companySummary && <p className="company-summary">{experience.companySummary}</p>}
                      </div>
                    </div>
                    {experience.achievements.length > 0 && (
                      <ul>
                        {experience.achievements.map((achievement) => <li key={achievement}>{renderEmphasis(achievement)}</li>)}
                      </ul>
                    )}
                  </article>
                ))}
              </div>
            </section>

            <section className="resume-section" aria-labelledby="education-title">
              <ScrollReveal className="resume-section-heading" effect="rise"><span>02</span><h2 id="education-title">Education</h2></ScrollReveal>
              <div className="credential-timeline">
                {education.map((item) => (
                  <article className="credential-item" key={item.degree}>
                    <p className="card-meta">{item.period}</p>
                    <h3>{item.degree}</h3>
                    <p className="company">{item.institution}</p>
                  </article>
                ))}
              </div>
            </section>
            <section className="resume-section" aria-labelledby="languages-title">
              <ScrollReveal className="resume-section-heading" effect="rise"><span>03</span><h2 id="languages-title">Languages</h2></ScrollReveal>
              <div className="credential-timeline">
                {languages.map((language) => (
                  <article className="credential-item" key={language.name}>
                    <h3>{language.name}</h3>
                    <p className="credential-topics">{language.proficiency}</p>
                  </article>
                ))}
              </div>
            </section>
          </div>
        </div>
        <section className="container resume-section resume-certifications" aria-labelledby="certifications-title">
          <ScrollReveal className="resume-section-heading" effect="rise"><span>04</span><h2 id="certifications-title">Licenses &amp; certifications</h2></ScrollReveal>
          <div className="credential-timeline">
            {certifications.map((item) => (
              <article className={`credential-item${item.preview ? " credential-entry" : ""}`} key={item.title}>
                <div>
                  <p className="card-meta">{item.issued}{item.duration && ` · ${item.duration}`}</p>
                  <h3>{item.title}</h3>
                  <p className="company">{item.provider}</p>
                  <p className="credential-topics">{item.topics}</p>
                </div>
                {item.preview && item.document && (
                  <a className="credential-preview" href={item.document} target="_blank" rel="noopener noreferrer" aria-label={`View ${item.title} certificate`}>
                    <Image src={item.preview} alt={`${item.title} certificate`} width={220} height={156} sizes="220px" />
                    <span>View certificate</span>
                  </a>
                )}
              </article>
            ))}
          </div>
        </section>
        <section className="container resume-section resume-projects" aria-labelledby="resume-projects-title">
          <ScrollReveal className="resume-section-heading" effect="rise"><span>05</span><h2 id="resume-projects-title">Projects</h2></ScrollReveal>
          <div className="credential-timeline">
            {resumeProjects.map((project) => (
              <article className="credential-item resume-project" key={project.slug}>
                <h3>{project.title}</h3>
                <a className="resume-project-link" href={project.repositoryUrl} target="_blank" rel="noopener noreferrer" aria-label={`View ${project.title} repository on GitHub`}>
                  <FiGithub aria-hidden="true" />
                  <span>{project.repositoryUrl.replace("https://", "")}</span>
                  <FiArrowUpRight aria-hidden="true" />
                </a>
                <p className="credential-topics">{project.description}</p>
              </article>
            ))}
          </div>
        </section>
      </ResumeScrollEffects>
    </>
  );
}
