export const publicSite = (
  process.env.NEXT_PUBLIC_SITE_URL || "https://nikoo-asadnejad.github.io"
).replace(/\/$/, "");
export function publicUrl(path: string) {
  try {
    const url = new URL(path, publicSite + "/");
    return ["http:", "https:"].includes(url.protocol) ? url.href : "";
  } catch {
    return "";
  }
}
