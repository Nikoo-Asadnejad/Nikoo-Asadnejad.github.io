import { mkdir, rename, writeFile } from "node:fs/promises";
import nextEnv from "@next/env";
nextEnv.loadEnvConfig(process.cwd());
const origin = process.env.CONTENT_API_ORIGIN?.replace(/\/$/, "");
async function get(path) {
  const response = await fetch(origin + path, {
    signal: AbortSignal.timeout(30000),
  });
  if (!response.ok)
    throw new Error(`Content export failed for ${path} (${response.status}).`);
  return response.json();
}
const articles = [];
let author;
if (origin) {
  let page = 1;
  let total = 0;
  do {
    const batch = await get(`/api/v1/articles?page=${page}&limit=100`);
    total = batch.total;
    if (!batch.items.length && articles.length < total)
      throw new Error("Article export returned an incomplete page.");
    // List DTOs omit Markdown. Read details in bounded batches to classify local pages.
    for (let offset = 0; offset < batch.items.length; offset += 10) {
      articles.push(
        ...(await Promise.all(
          batch.items
            .slice(offset, offset + 10)
            .map((item) =>
              get(`/api/v1/articles/${encodeURIComponent(item.slug)}`),
            ),
        )),
      );
    }
    page++;
  } while (articles.length < total);
  author = (await get("/api/v1/profile")).name;
}
await mkdir(".content", { recursive: true });
await writeFile(".content/articles.tmp", JSON.stringify({ articles, author }));
await rename(".content/articles.tmp", ".content/articles.json");
console.log(`Article snapshot ready (${articles.length} records).`);
