import { describe, expect, it } from "vitest";
import {
  applySchema,
  MAX_CV_BYTES,
  validateCVFile,
} from "@/lib/schemas/application";

describe("applySchema", () => {
  it("accepts valid cover letter", () => {
    const res = applySchema.safeParse({ cover_letter: "Excited to apply!" });
    expect(res.success).toBe(true);
  });

  it("rejects cover letter over 5000 chars", () => {
    const res = applySchema.safeParse({ cover_letter: "a".repeat(5001) });
    expect(res.success).toBe(false);
  });
});

describe("validateCVFile", () => {
  it("accepts valid pdf and docx files under 5 MB", () => {
    const pdf = new File(["%PDF-1.4"], "resume.pdf", {
      type: "application/pdf",
    });
    expect(validateCVFile(pdf)).toBeNull();

    const docx = new File(["PK"], "cv.docx", {
      type: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    });
    expect(validateCVFile(docx)).toBeNull();
  });

  it("rejects disallowed extensions", () => {
    const exe = new File(["MZ"], "payload.exe", {
      type: "application/octet-stream",
    });
    expect(validateCVFile(exe)).toMatch(/\.pdf, \.doc, or \.docx/);
  });

  it("rejects oversized files", () => {
    const big = new File([new Uint8Array(MAX_CV_BYTES + 1)], "big.pdf", {
      type: "application/pdf",
    });
    expect(validateCVFile(big)).toMatch(/smaller than 5 MB/);
  });
});
