import { z } from "zod";

export const ALLOWED_ATTACHMENT_EXTENSIONS = [
  ".pdf",
  ".doc",
  ".docx",
  ".png",
  ".jpg",
  ".jpeg",
] as const;

export const MAX_ATTACHMENT_MB = 5;
export const MAX_ATTACHMENT_BYTES = MAX_ATTACHMENT_MB * 1024 * 1024;

export const adminJobSchema = z.object({
  title: z.string().trim().min(1, "Title is required").max(200),
  company: z.string().trim().min(1, "Company is required").max(150),
  location: z.string().trim().min(1, "Location is required").max(150),
  description: z.string().trim().min(1, "Description is required"),
  employment_type: z
    .string()
    .trim()
    .min(1, "Employment type is required")
    .max(50),
  salary_range: z.string().trim().max(100),
  is_published: z.boolean(),
});

export type AdminJobFormValues = z.infer<typeof adminJobSchema>;

export function validateAttachmentFile(
  file: File | null | undefined
): string | null {
  if (!file) {
    return null;
  }
  const lower = file.name.toLowerCase();
  const validExt = ALLOWED_ATTACHMENT_EXTENSIONS.some((ext) =>
    lower.endsWith(ext)
  );
  if (!validExt) {
    return "Allowed file types: .pdf, .doc, .docx, .png, .jpg";
  }
  if (file.size > MAX_ATTACHMENT_BYTES) {
    return `File must be smaller than ${MAX_ATTACHMENT_MB} MB`;
  }
  return null;
}
