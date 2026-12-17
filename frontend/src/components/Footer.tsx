import Image from "next/image";
import Link from "next/link";
import { profile } from "@/content/portfolio";

export function Footer() {
  return (
    <footer className="footer">
      <div className="container footer-content">
        <div className="footer-brand">
          <Link className="footer-logo" href="/" aria-label="Nikoo Asadnejad home">
            <Image src="/assets/nikoo-logo.svg" alt="" width={72} height={64} />
          </Link>
          <div>
            <strong>Nikoo Asadnejad</strong>
            <p>Senior Software Engineer building reliable systems and thoughtful products.</p>
          </div>
        </div>
        <div className="footer-links" aria-label="Footer navigation">
          <Link href="/projects/">Projects</Link>
          <Link href="/cheat-sheets/">Cheat Sheets</Link>
          <Link href="/articles/">Articles</Link>
          <Link href="/resume/">Resume</Link>
          <a href={profile.github} target="_blank" rel="noreferrer">GitHub</a>
          <a href={`mailto:${profile.email}`}>Email</a>
        </div>
      </div>
    </footer>
  );
}
