import Image from "next/image";
import Link from "next/link";
import { FiArrowRight, FiDownload, FiGithub, FiLinkedin, FiMail } from "react-icons/fi";
import { LuCodeXml } from "react-icons/lu";
import { SiMedium } from "react-icons/si";
import { ArticleCard } from "@/components/ArticleCard";
import { ScrollReveal } from "@/components/ScrollReveal";
import { ProjectCard } from "@/components/ProjectCard";
import { TechnologyRibbons } from "@/components/TechnologyRibbons";
import { articles } from "@/content/articles";
import { profile, projects } from "@/content/portfolio";

export default function HomePage() {
  return (
    <>
      <section className="hero section">
        <div className="container hero-grid">
          <div className="hero-copy">
            <ScrollReveal as="p" className="availability" effect="rise"><span aria-hidden="true" /> Open to meaningful engineering opportunities</ScrollReveal>
            <ScrollReveal className="hero-intro">
              <p className="eyebrow"><span aria-label="Hello, I'm">{"HELLO, I'M".split("").map((letter, index) => <span className="hero-greeting-letter" aria-hidden="true" style={{ "--letter-index": index } as React.CSSProperties} key={index}>{letter === " " ? "\u00a0" : letter}</span>)}</span></p>
              <h1 aria-label="Nikoo Asadnejad"><span className="hero-name-line">{"Nikoo".split("").map((letter, index) => <span className="hero-name-letter" aria-hidden="true" style={{ "--letter-index": index } as React.CSSProperties} key={`first-${index}`}>{letter}</span>)}</span><br /><span className="hero-name-line hero-name-outline">{"Asadnejad".split("").map((letter, index) => <span className="hero-name-letter" aria-hidden="true" style={{ "--letter-index": index + 4 } as React.CSSProperties} key={`last-${index}`}>{letter}</span>)}</span></h1>
            </ScrollReveal>
            <ScrollReveal as="h2" className="hero-role" effect="rise">Senior Software Engineer &amp; Backend Developer</ScrollReveal>
            <ScrollReveal as="p" className="hero-summary" effect="rise" delay={100}>{profile.shortSummary}</ScrollReveal>
            <ScrollReveal className="button-row" effect="rise" delay={200}>
              <Link className="button" href="/projects/">Explore my work <FiArrowRight aria-hidden="true" /></Link>
              <Link className="button button-secondary" href="/contact/">Contact me</Link>
              <a className="text-link" href={profile.cv} download><FiDownload aria-hidden="true" /> Download CV</a>
            </ScrollReveal>
            <ScrollReveal className="social-links" label="Social links" effect="rise" delay={300}>
              <a href={profile.github} target="_blank" rel="noreferrer" aria-label="GitHub"><FiGithub /></a>
              <a href={profile.linkedin} target="_blank" rel="noreferrer" aria-label="LinkedIn"><FiLinkedin /></a>
              <a href={profile.medium} target="_blank" rel="noreferrer" aria-label="Medium"><SiMedium /></a>
              <a href={`mailto:${profile.email}`} aria-label="Email"><FiMail /></a>
            </ScrollReveal>
          </div>
          <ScrollReveal className="hero-visual" label="Portrait of Nikoo Asadnejad" effect="rise" delay={150}>
            <div className="portrait-orbit" aria-hidden="true" />
            <div className="portrait">
              <div className="portrait-frame">
                <div className="portrait-crop">
                  <Image src={profile.portrait} alt="Nikoo Asadnejad" width={400} height={400} priority sizes="(max-width: 760px) 78vw, 400px" />
                </div>
              </div>
              <span className="portrait-badge portrait-code-icon" aria-hidden="true"><LuCodeXml /></span>
              <span className="portrait-badge portrait-binary-icon" aria-hidden="true">01</span>
            </div>
            <div className="code-card" aria-hidden="true">
              <span>engineer.profile</span>
              <strong>architecture · delivery</strong>
              <em>reliability · impact</em>
            </div>
            <div className="experience-card"><strong>+5 years</strong><span>software engineering</span></div>
          </ScrollReveal>
        </div>
      </section>

      <section className="section section-surface technology-section" aria-labelledby="skills-title">
        <div className="container">
          <ScrollReveal className="section-heading split-heading" effect="rise">
            <div><p className="eyebrow">Technical toolkit</p><h2 id="skills-title">Technologies I work with</h2></div>
            <p>Backend engineering and distributed systems are my core work. I also explore AI agents, LangGraph, LangChain, and RAG.</p>
          </ScrollReveal>
          <TechnologyRibbons />
        </div>
      </section>

      <section className="section" aria-labelledby="featured-projects-title">
        <div className="container">
          <ScrollReveal className="section-heading split-heading" effect="rise">
            <div><p className="eyebrow">Selected work</p><h2 id="featured-projects-title">Systems built to solve real problems</h2></div>
            <Link className="text-link" href="/projects/">View all projects <FiArrowRight aria-hidden="true" /></Link>
          </ScrollReveal>
          <div className="project-grid featured-project-grid">
            {projects.filter((project) => project.featured).map((project, index) => <ProjectCard project={project} technologyLimit={4} revealDelay={(index % 3) * 100} key={project.slug} />)}
          </div>
        </div>
      </section>

      <section className="section section-surface" aria-labelledby="featured-articles-title">
        <div className="container">
          <ScrollReveal className="section-heading split-heading" effect="rise">
            <div><p className="eyebrow">Featured writing</p><h2 id="featured-articles-title">Ideas for building better systems</h2></div>
            <Link className="text-link" href="/articles/">View all articles <FiArrowRight aria-hidden="true" /></Link>
          </ScrollReveal>
          <div className="article-grid featured-article-grid">
            {articles.filter((article) => article.featured).map((article, index) => <ArticleCard article={article} revealDelay={(index % 2) * 100} key={article.url} />)}
          </div>
        </div>
      </section>

      <section className="section callout-section">
        <ScrollReveal className="container callout" effect="rise">
          <div><p className="eyebrow">Let&apos;s work together</p><h2>Building something ambitious?</h2><p>I&apos;m interested in engineering challenges where architecture, reliability, and product thinking matter.</p></div>
          <Link className="button" href="/contact/">Start a conversation <FiArrowRight aria-hidden="true" /></Link>
        </ScrollReveal>
      </section>
    </>
  );
}
