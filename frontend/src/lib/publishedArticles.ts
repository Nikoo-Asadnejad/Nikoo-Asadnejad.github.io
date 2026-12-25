import { readFile } from "node:fs/promises";
import path from "node:path";
import { cache } from "react";
import { profile } from "@/content/portfolio";
import { articles as staticArticles, type Article } from "@/content/articles";

export type PublishedArticle = {
  id: string;
  slug: string;
  title: string;
  description: string;
  body?: string;
  mediumUrl: string;
  publishedOn: string;
  contentLanguage: string;
  contentModifiedAt?: string;
  featured: boolean;
  image?: { url: string; altText: string; width?: number; height?: number };
  metadata: { seoTitle?: string; seoDescription?: string; tags: string[] };
};

// A fresh API snapshot is produced by the normal build/dev command. All routes
// consume the same file so a rebuild cannot mix revisions or reuse stale fetch caches.
const getSnapshot = cache(
  async (): Promise<{ articles: PublishedArticle[]; author?: string }> => {
    try {
      return JSON.parse(
        await readFile(
          path.join(process.cwd(), ".content/articles.json"),
          "utf8",
        ),
      );
    } catch (error) {
      if (process.env.CONTENT_API_ORIGIN) throw error;
      return { articles: [] };
    }
  },
);
export const getPublishedArticles = cache(
  async () => (await getSnapshot()).articles,
);

export async function getArticleCards(): Promise<Article[]> {
  if (!process.env.CONTENT_API_ORIGIN) return staticArticles;
  return (await getPublishedArticles()).map((article) => ({
    title: article.title,
    abstract: article.description,
    published: article.publishedOn,
    url: article.body?.trim()
      ? `/articles/${article.slug}/`
      : article.mediumUrl,
    featured: article.featured,
  }));
}

export async function getLocalArticle(slug: string) {
  return (await getPublishedArticles()).find(
    (article) => article.slug === slug && article.body?.trim(),
  );
}

export const getArticleAuthor = cache(
  async () => (await getSnapshot()).author || profile.name,
);
