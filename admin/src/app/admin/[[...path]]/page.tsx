import { notFound } from "next/navigation";
import Admin from "../../../components/Admin";
const resources = new Set([
  "login",
  "articles",
  "projects",
  "skills",
  "profile",
  "resume",
]);
const sections = new Set([
  "summary",
  "experiences",
  "education",
  "languages",
  "skills",
  "courses",
]);
export default async function Page({
  params,
}: {
  params: Promise<{ path?: string[] }>;
}) {
  const path = (await params).path || [];
  const resource = path[0] || "articles";
  if (!resources.has(resource) || path.length > 2) notFound();
  if (resource === "resume" && path[1] && !sections.has(path[1])) notFound();
  if (["login", "profile"].includes(resource) && path[1]) notFound();
  if (
    ["articles", "projects", "skills"].includes(resource) &&
    path[1] &&
    path[1] !== "new" &&
    !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(
      path[1],
    )
  )
    notFound();
  return <Admin />;
}
