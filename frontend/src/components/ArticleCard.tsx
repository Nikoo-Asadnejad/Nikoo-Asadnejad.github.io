import { FiArrowUpRight, FiCalendar } from "react-icons/fi";
import { SiMedium } from "react-icons/si";
import type { Article } from "@/content/articles";
import { ScrollReveal } from "@/components/ScrollReveal";

export function ArticleCard({ article, revealDelay = 0 }: { article: Article; revealDelay?: number }) {
  const local = article.url.startsWith("/");
  return (
    <ScrollReveal as="article" className="article-card spotlight-card" effect="rise" delay={revealDelay}>
      <div className="article-topline">
        <span className="article-icon" aria-hidden="true"><SiMedium /></span>
        {article.featured && <span className="featured-label">Top article</span>}
      </div>
      <div className="article-copy">
        <p className="article-date"><FiCalendar aria-hidden="true" /> {article.published}</p>
        <h3>{article.title}</h3>
        <p>{article.abstract}</p>
      </div>
      <a className="article-link" href={article.url} target={local ? undefined : "_blank"} rel={local ? undefined : "noreferrer"} aria-label={`Read ${article.title}${local ? "" : " on Medium"}`}>
        {local ? "Read article" : "Read on Medium"}
        <FiArrowUpRight aria-hidden="true" />
      </a>
    </ScrollReveal>
  );
}
