import type { Metadata } from "next";
import Link from "next/link";
import { FiArrowRight, FiArrowUpRight, FiBookOpen, FiTerminal } from "react-icons/fi";
import { SiDocker, SiGit, SiKubernetes, SiLinux } from "react-icons/si";
import { ScrollReveal } from "@/components/ScrollReveal";
import { getCheatSheets } from "@/content/cheatSheets";
import { pageMetadata } from "@/lib/seo";

export const metadata: Metadata = pageMetadata(
  "Developer Cheat Sheets",
  "Readable Linux, Git, Kubernetes, and Docker command references by software engineer Nikoo Asadnejad.",
  "/cheat-sheets/",
);

const icons = {
  linux: SiLinux,
  git: SiGit,
  kubernetes: SiKubernetes,
  docker: SiDocker,
};

export default function CheatSheetsPage() {
  const cheatSheets = getCheatSheets();

  return (
    <>
      <section className="page-hero section cheat-index-hero">
        <ScrollReveal className="container narrow" effect="rise">
          <p className="eyebrow">Developer reference library</p>
          <h1>Commands you need, right when you need them.</h1>
          <p>Four practical command guides, reformatted from my open-source repositories into fast, searchable, on-site references.</p>
        </ScrollReveal>
      </section>

      <section className="section page-content" aria-labelledby="cheat-library-title">
        <div className="container">
          <ScrollReveal className="section-heading split-heading" effect="rise">
            <div>
              <p className="eyebrow">Browse the library</p>
              <h2 id="cheat-library-title">Cheat sheets</h2>
            </div>
            <p>Open a guide to search its full command set, jump between topics, and copy commands in one click.</p>
          </ScrollReveal>

          <div className="cheat-card-grid">
            {cheatSheets.map((sheet, index) => {
              const Icon = icons[sheet.slug as keyof typeof icons];
              return (
                <ScrollReveal as="article" className={`cheat-card spotlight-card cheat-accent-${sheet.accent}`} effect="rise" delay={(index % 2) * 100} key={sheet.slug}>
                  <div className="cheat-card-topline">
                    <span className="cheat-card-icon"><Icon aria-hidden="true" /></span>
                    <span className="cheat-card-count"><FiTerminal aria-hidden="true" /> {sheet.commandCount} references</span>
                  </div>
                  <div className="cheat-card-copy">
                    <p className="eyebrow">{sheet.sections.length} topics</p>
                    <h3>{sheet.shortTitle}</h3>
                    <p>{sheet.description}</p>
                  </div>
                  <div className="cheat-card-actions">
                    <Link href={`/cheat-sheets/${sheet.slug}/`}>Read {sheet.shortTitle} cheat sheet <FiArrowRight aria-hidden="true" /></Link>
                    <a href={sheet.repositoryUrl} target="_blank" rel="noreferrer" aria-label={`View ${sheet.shortTitle} source repository`}>Source <FiArrowUpRight aria-hidden="true" /></a>
                  </div>
                </ScrollReveal>
              );
            })}
          </div>

          <ScrollReveal className="cheat-library-note" effect="rise">
            <FiBookOpen aria-hidden="true" />
            <div>
              <strong>Readable here, open-source at the source.</strong>
              <p>Each guide mirrors the content of its GitHub repository while adding search, navigation, and copy-friendly formatting.</p>
            </div>
          </ScrollReveal>
        </div>
      </section>
    </>
  );
}
