import { z } from "zod";

export const ALLOWED_CV_EXTENSIONS = [".pdf", ".doc", ".docx"] as const;
export const MAX_CV_MB = 5;
export const MAX_CV_BYTES = MAX_CV_MB * 1024 * 1024;

export const applySchema = z.object({
  cover_letter: z
    .string()
    .trim()
    .max(5000, "Cover letter must be at most 5000 characters"),
});

export type ApplyFormValues = z.infer<typeof applySchema>;

export function validateCVFile(file: File | null | undefined): string | null {
  if (!file) {
    return null;
  }
  const lowerName = file.name.toLowerCase();
  const hasValidExt = ALLOWED_CV_EXTENSIONS.some((ext) =>
    lowerName.endsWith(ext)
  );
  if (!hasValidExt) {
    return "CV must be a .pdf, .doc, or .docx file";
  }
  if (file.size > MAX_CV_BYTES) {
    return `CV must be smaller than ${MAX_CV_MB} MB`;
  }
  return null;
}
