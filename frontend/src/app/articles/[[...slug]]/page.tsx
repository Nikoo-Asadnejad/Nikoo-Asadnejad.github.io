import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { notFound } from "next/navigation";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import {
  getLocalArticle,
  getPublishedArticles,
  getArticleAuthor,
} from "@/lib/publishedArticles";
import { absoluteUrl, pageMetadata } from "@/lib/seo";
import ArticlesIndex from "@/components/ArticlesIndex";

export const dynamic = "force-static";
export const dynamicParams = false;
export async function generateStaticParams() {
  return [
    { slug: [] },
    ...(await getPublishedArticles())
      .filter((article) => article.body?.trim())
      .map(({ slug }) => ({ slug: [slug] })),
  ];
}
type Props = { params: Promise<{ slug?: string[] }> };
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const slug = (await params).slug || [];
  if (!slug.length)
    return pageMetadata(
      "Articles",
      "Articles by software engineer and backend developer Nikoo Asadnejad about software architecture, .NET, distributed systems, cloud-native engineering, and AI.",
      "/articles/",
    );
  if (slug.length !== 1) notFound();
  const article = await getLocalArticle(slug[0]);
  if (!article) notFound();
  const url = absoluteUrl(`/articles/${article.slug}/`);
  const title = article.metadata.seoTitle || article.title;
  const description = article.metadata.seoDescription || article.description;
  const images = article.image
    ? [
        {
          ...article.image,
          url: new URL(article.image.url, absoluteUrl("/")).href,
          alt: article.image.altText,
        },
      ]
    : [];
  return {
    title,
    description,
    alternates: { canonical: url },
    openGraph: {
      type: "article",
      title,
      description,
      url,
      images,
      publishedTime: article.publishedOn,
      modifiedTime: article.contentModifiedAt,
      authors: [absoluteUrl("/")],
    },
    twitter: {
      card: images.length ? "summary_large_image" : "summary",
      title,
      description,
      images,
    },
  };
}
function anchor(text: string) {
  return (
    text
      .toLowerCase()
      .trim()
      .replace(/[^\p{L}\p{N}\s-]/gu, "")
      .replace(/\s+/g, "-") || "section"
  );
}
export default async function Page({ params }: Props) {
  const slug = (await params).slug || [];
  if (!slug.length) return <ArticlesIndex />;
  if (slug.length !== 1) notFound();
  const article = await getLocalArticle(slug[0]);
  if (!article) notFound();
  const author = await getArticleAuthor();
  const url = absoluteUrl(`/articles/${article.slug}/`);
  const structuredData = {
    "@context": "https://schema.org",
    "@type": "BlogPosting",
    "@id": url + "#article",
    headline: article.title,
    description: article.description,
    author: { "@type": "Person", name: author, url: absoluteUrl("/") },
    datePublished: article.publishedOn,
    dateModified: article.contentModifiedAt,
    inLanguage: article.contentLanguage || "en",
    mainEntityOfPage: url,
    image: article.image
      ? new URL(article.image.url, absoluteUrl("/")).href
      : undefined,
    keywords: article.metadata.tags,
  };
  const anchors = new Map<string, number>();
  const headingId = (children: React.ReactNode) => {
    // React children from Markdown can include inline formatting. Walk their text.
    const textOf = (value: React.ReactNode): string => {
      if (typeof value === "string" || typeof value === "number")
        return String(value);
      if (Array.isArray(value)) return value.map(textOf).join("");
      if (value && typeof value === "object" && "props" in value)
        return textOf((value.props as { children?: React.ReactNode }).children);
      return "";
    };
    const base = anchor(textOf(children));
    const count = anchors.get(base) || 0;
    anchors.set(base, count + 1);
    return count ? `${base}-${count + 1}` : base;
  };
  return (
    <article
      className="section article-reading"
      lang={article.contentLanguage || "en"}
      dir={/^(fa|ar|he|ur)(-|$)/.test(article.contentLanguage) ? "rtl" : "ltr"}
    >
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify(structuredData).replace(/</g, "\\u003c"),
        }}
      />
      <div className="container narrow">
        <Link className="text-link" href="/articles/">
          All articles
        </Link>
        <header>
          <h1>{article.title}</h1>
          <p>{article.description}</p>
          <p>
            <Link href="/">{author}</Link> ·{" "}
            <time dateTime={article.publishedOn}>{article.publishedOn}</time>
          </p>
          {article.contentModifiedAt && (
            <p>
              Updated{" "}
              <time dateTime={article.contentModifiedAt}>
                {article.contentModifiedAt.slice(0, 10)}
              </time>
            </p>
          )}
        </header>
        {article.image && (
          <Image
            unoptimized
            src={article.image.url}
            alt={article.image.altText}
            width={article.image.width || 1200}
            height={article.image.height || 630}
            style={{ height: "auto" }}
          />
        )}
        <Markdown
          remarkPlugins={[remarkGfm]}
          skipHtml
          components={{
            h1: ({ children }) => <h2 id={headingId(children)}>{children}</h2>,
            h2: ({ children }) => <h2 id={headingId(children)}>{children}</h2>,
            h3: ({ children }) => <h3 id={headingId(children)}>{children}</h3>,
            h4: ({ children }) => <h4 id={headingId(children)}>{children}</h4>,
            h5: ({ children }) => <h5 id={headingId(children)}>{children}</h5>,
            h6: ({ children }) => <h6 id={headingId(children)}>{children}</h6>,
          }}
        >
          {article.body}
        </Markdown>
      </div>
    </article>
  );
}
