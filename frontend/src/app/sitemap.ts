import type { MetadataRoute } from "next";
import { getCheatSheetSlugs } from "@/content/cheatSheets";
import { getPublishedArticles } from "@/lib/publishedArticles";
import { absoluteUrl } from "@/lib/seo";

export const dynamic = "force-static";

const staticRoutes = ["/", "/projects/", "/resume/", "/articles/", "/cheat-sheets/", "/contact/"];

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const routes = [
    ...staticRoutes,
    ...getCheatSheetSlugs().map((slug) => `/cheat-sheets/${slug}/`),
  ];

  const articleRoutes = (await getPublishedArticles()).filter(article => article.body?.trim()).map(article => ({
    url: absoluteUrl(`/articles/${article.slug}/`),
    lastModified: article.contentModifiedAt || article.publishedOn,
  }));
  return [...articleRoutes, ...routes.map((route, index) => ({
    url: absoluteUrl(route),
    changeFrequency: route === "/" ? "weekly" as const : "monthly" as const,
    priority: index === 0 ? 1 : route === "/resume/" || route === "/projects/" ? 0.8 : 0.6,
  }))];
}
