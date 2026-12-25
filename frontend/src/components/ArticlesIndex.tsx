import { ArticleSearch } from "@/components/ArticleSearch";
import { getArticleCards } from "@/lib/publishedArticles";

export default async function ArticlesIndex() {
  const articles = await getArticleCards();
  return (
    <>
      <section className="page-hero section">
        <div className="container narrow">
          <p className="eyebrow">Writing</p>
          <h1>Engineering ideas, explained clearly.</h1>
          <p>
            Notes and practical guides on software architecture, .NET,
            distributed systems, cloud-native engineering, security, and modern
            AI.
          </p>
        </div>
      </section>
      <section
        className="section page-content"
        aria-labelledby="all-articles-title"
      >
        <div className="container">
          <div className="section-heading articles-heading">
            <div>
              <p className="eyebrow">Writing archive</p>
              <h2 id="all-articles-title">All articles</h2>
            </div>
          </div>
          <ArticleSearch articles={articles} />
        </div>
      </section>
    </>
  );
}
