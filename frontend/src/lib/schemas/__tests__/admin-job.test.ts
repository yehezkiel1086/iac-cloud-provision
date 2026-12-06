import { describe, expect, it } from "vitest";
import {
  adminJobSchema,
  MAX_ATTACHMENT_BYTES,
  validateAttachmentFile,
} from "@/lib/schemas/admin-job";

describe("adminJobSchema", () => {
  it("accepts valid job payload", () => {
    const res = adminJobSchema.safeParse({
      title: "Platform Engineer",
      company: "Acme",
      location: "Remote",
      description: "Build KVM/Ansible infra",
      employment_type: "full-time",
      salary_range: "$120k-$150k",
      is_published: true,
    });
    expect(res.success).toBe(true);
  });

  it("rejects missing required fields", () => {
    const res = adminJobSchema.safeParse({
      title: "",
      company: "Acme",
      location: "",
      description: "",
      employment_type: "full-time",
      salary_range: "",
      is_published: false,
    });
    expect(res.success).toBe(false);
  });
});

describe("validateAttachmentFile", () => {
  it("accepts pdf and png files", () => {
    const png = new File(["png"], "diagram.png", { type: "image/png" });
    expect(validateAttachmentFile(png)).toBeNull();
  });

  it("rejects unsupported extension and oversized files", () => {
    const sh = new File(["#!/bin/sh"], "run.sh", { type: "text/plain" });
    expect(validateAttachmentFile(sh)).toMatch(/Allowed file types/);

    const big = new File(
      [new Uint8Array(MAX_ATTACHMENT_BYTES + 1)],
      "huge.pdf",
      { type: "application/pdf" }
    );
    expect(validateAttachmentFile(big)).toMatch(/smaller than 5 MB/);
  });
});
