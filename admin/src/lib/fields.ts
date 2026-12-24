export type Value = string | number | null | string[] | Record<string, unknown>;
export type RecordData = Record<string, Value> & {
  id?: string;
  version?: number;
};
export type Field = {
  key: string;
  label: string;
  type?: string;
  choices?: string[];
  required?: boolean;
};
const f = (
  key: string,
  label: string,
  type = "text",
  required = false,
  choices?: string[],
): Field => ({ key, label, type, required, choices });
const placement = [
  f("type", "Placement", "select", false, ["Normal", "Featured"]),
  f("displayOrder", "Display order", "number"),
  f("featuredOrder", "Featured order", "nullableNumber"),
];
export const fields: Record<string, Field[]> = {
  skills: [
    f("name", "Skill name", "text", true),
    f("iconKey", "Icon key"),
    f("level", "Level", "select", false, [
      "",
      "Foundational",
      "Intermediate",
      "Advanced",
      "Expert",
    ]),
  ],
  projects: [
    f("title", "Title", "text", true),
    f("slug", "Slug", "text", true),
    f("repositoryUrl", "Repository URL", "url", true),
    f("description", "Description", "textarea", true),
    ...placement,
  ],
  articles: [
    f("title", "Title", "text", true),
    f("slug", "Slug", "text", true),
    f("description", "Excerpt", "textarea", true),
    f("publishedOn", "Publication date", "date"),
    f("body", "Article body", "markdown"),
    f("mediumUrl", "Medium URL", "url"),
    f("contentLanguage", "Content language"),
    f("metadata.seoTitle", "SEO title"),
    f("metadata.seoDescription", "SEO description", "textarea"),
    f("metadata.tags", "Topics", "array"),
    f("image.url", "Cover image URL", "url"),
    f("image.altText", "Image alt text"),
    ...placement,
  ],
  profile: [
    f("name", "Display name", "text", true),
    f("localizedName", "Localized name"),
    f("title", "Professional title", "text", true),
    f("summary", "Homepage summary", "textarea", true),
    f("location", "Location"),
    f("image.url", "Image URL", "text", true),
    f("image.altText", "Image alt text", "text", true),
  ],
  resume: [f("summary", "Resume summary", "paragraphs", true)],
  experiences: [
    f("jobTitle", "Job title", "text", true),
    f("companyName", "Company", "text", true),
    f("startDate", "Start date", "date", true),
    f("endDate", "End date", "nullableDate"),
    f("companyDescription", "Company description", "textarea"),
    f("companyUrl", "Company URL", "url"),
    f("companyLogoUrl", "Company logo URL", "text"),
    f("achievements", "Achievements (one per line)", "array"),
    f("displayOrder", "Display order", "number"),
  ],
  education: [
    f("institutionName", "Institution", "text", true),
    f("fieldOfStudy", "Field of study", "text", true),
    f("degreeLevel", "Degree level", "select", true, [
      "Bachelor",
      "Master",
      "Doctorate",
      "Other",
    ]),
    f("startDate", "Start date", "date", true),
    f("endDate", "End date", "nullableDate"),
    f("displayOrder", "Display order", "number"),
  ],
  languages: [
    f("name", "Language", "text", true),
    f("proficiency", "Proficiency", "text", true),
    f("displayOrder", "Display order", "number"),
  ],
  courses: [
    f("title", "Title", "text", true),
    f("providerName", "Provider", "text", true),
    f("durationHours", "Duration (hours)", "nullableNumber"),
    f("issuedOn", "Issued on", "nullableDate"),
    f("topics", "Topics", "textarea"),
    f("credentialKind", "Type", "select", false, [
      "",
      "Training",
      "Certification",
      "Attendance",
    ]),
    f("certificateImageUrl", "Certificate image URL"),
    f("certificateDocumentUrl", "Certificate document URL"),
    f("credentialUrl", "Credential URL", "url"),
    f("displayOrder", "Display order", "number"),
  ],
};
export function read(data: RecordData, key: string): Value | undefined {
  const [parent, child] = key.split(".");
  return child
    ? (data[parent] as Record<string, Value> | undefined)?.[child]
    : data[parent];
}
export function write(data: RecordData, key: string, value: Value): RecordData {
  const [parent, child] = key.split(".");
  return child
    ? {
        ...data,
        [parent]: { ...((data[parent] as object) || {}), [child]: value },
      }
    : { ...data, [key]: value };
}
export function defaults(resource: string): RecordData {
  let result: RecordData = {};
  for (const field of fields[resource] || [])
    result = write(
      result,
      field.key,
      field.choices?.[0] ??
        (field.type === "number"
          ? 0
          : field.type?.startsWith("nullable")
            ? null
            : ["array", "paragraphs"].includes(field.type || "")
              ? []
              : ""),
    );
  if (resource === "articles") result.contentLanguage = "en";
  if (resource === "projects") {
    result.skillIds = [];
    result.featuredSkillIds = [];
  }
  if (resource === "profile") {
    result.highlightSkillIds = [];
    result.linkIds = [];
  }
  if (["projects", "articles"].includes(resource)) result.status = "Draft";
  return result;
}
