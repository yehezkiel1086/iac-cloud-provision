"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Trash2, Upload } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { ApiError, bffDelete, bffPost, bffPut, bffUpload } from "@/lib/api";
import {
  adminJobSchema,
  validateAttachmentFile,
  type AdminJobFormValues,
} from "@/lib/schemas/admin-job";
import type { Job, JobAttachment } from "@/types/api";

interface AdminJobFormProps {
  initialJob?: Job;
  initialAttachments?: JobAttachment[];
}

export function AdminJobForm({
  initialJob,
  initialAttachments = [],
}: AdminJobFormProps) {
  const router = useRouter();
  const isEdit = Boolean(initialJob);

  const [submitting, setSubmitting] = useState(false);
  const [attachments, setAttachments] =
    useState<JobAttachment[]>(initialAttachments);
  const [pendingFile, setPendingFile] = useState<File | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const [uploading, setUploading] = useState(false);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors },
  } = useForm<AdminJobFormValues>({
    resolver: zodResolver(adminJobSchema),
    defaultValues: {
      title: initialJob?.title ?? "",
      company: initialJob?.company ?? "",
      location: initialJob?.location ?? "",
      description: initialJob?.description ?? "",
      employment_type: initialJob?.employment_type ?? "full-time",
      salary_range: initialJob?.salary_range ?? "",
      is_published: initialJob?.is_published ?? false,
    },
  });

  const employmentType = watch("employment_type");
  const isPublished = watch("is_published");

  const uploadAttachment = async (jobId: string, file: File) => {
    const fd = new FormData();
    fd.append("file", file);
    const created = await bffUpload<JobAttachment>(
      `/admin/jobs/${jobId}/attachments`,
      fd
    );
    setAttachments((prev) => [...prev, created]);
  };

  const onSubmit = async (values: AdminJobFormValues) => {
    if (pendingFile) {
      const fErr = validateAttachmentFile(pendingFile);
      if (fErr) {
        setFileError(fErr);
        return;
      }
    }

    setSubmitting(true);
    try {
      if (isEdit && initialJob) {
        await bffPut<Job>(`/admin/jobs/${initialJob.id}`, values);
        toast.success("Job updated");
      } else {
        const created = await bffPost<Job>("/admin/jobs", values);
        if (pendingFile) {
          await uploadAttachment(created.id, pendingFile);
        }
        toast.success("Job created");
      }
      router.push("/admin/jobs");
      router.refresh();
    } catch (err: unknown) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to save job"
      );
    } finally {
      setSubmitting(false);
    }
  };

  const handleImmediateUpload = async () => {
    if (!initialJob || !pendingFile) return;
    const fErr = validateAttachmentFile(pendingFile);
    if (fErr) {
      setFileError(fErr);
      return;
    }

    setUploading(true);
    try {
      await uploadAttachment(initialJob.id, pendingFile);
      setPendingFile(null);
      toast.success("Attachment uploaded");
    } catch (err: unknown) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to upload attachment"
      );
    } finally {
      setUploading(false);
    }
  };

  const handleDeleteAttachment = async (attId: string) => {
    if (!initialJob) return;
    try {
      await bffDelete(`/admin/jobs/${initialJob.id}/attachments/${attId}`);
      setAttachments((prev) => prev.filter((a) => a.id !== attId));
      toast.success("Attachment deleted");
    } catch (err: unknown) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to delete attachment"
      );
    }
  };

  return (
    <Card className="mx-auto max-w-2xl">
      <CardHeader>
        <CardTitle>{isEdit ? "Edit Job" : "Create New Job"}</CardTitle>
        <CardDescription>
          Fill out the job listing details and manage attachments.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="title">Title</Label>
            <Input id="title" {...register("title")} />
            {errors.title && (
              <p className="text-sm text-destructive">{errors.title.message}</p>
            )}
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="company">Company</Label>
              <Input id="company" {...register("company")} />
              {errors.company && (
                <p className="text-sm text-destructive">
                  {errors.company.message}
                </p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="location">Location</Label>
              <Input id="location" {...register("location")} />
              {errors.location && (
                <p className="text-sm text-destructive">
                  {errors.location.message}
                </p>
              )}
            </div>
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>Employment Type</Label>
              <Select
                value={employmentType}
                onValueChange={(v) =>
                  setValue("employment_type", v ?? "full-time", {
                    shouldValidate: true,
                  })
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="full-time">Full-time</SelectItem>
                  <SelectItem value="part-time">Part-time</SelectItem>
                  <SelectItem value="contract">Contract</SelectItem>
                  <SelectItem value="internship">Internship</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label htmlFor="salary_range">Salary Range (optional)</Label>
              <Input
                id="salary_range"
                placeholder="e.g. $120k - $150k"
                {...register("salary_range")}
              />
            </div>
          </div>

          <div className="space-y-2">
            <Label htmlFor="description">Description</Label>
            <Textarea id="description" rows={6} {...register("description")} />
            {errors.description && (
              <p className="text-sm text-destructive">
                {errors.description.message}
              </p>
            )}
          </div>

          <div className="flex items-center gap-2">
            <input
              id="is_published"
              type="checkbox"
              className="h-4 w-4 rounded border"
              checked={isPublished}
              onChange={(e) => setValue("is_published", e.target.checked)}
            />
            <Label htmlFor="is_published">Publish immediately</Label>
          </div>

          <div className="space-y-3 border-t pt-4">
            <Label htmlFor="attachment">
              Job Attachment (.pdf, .doc, .docx, .png, .jpg)
            </Label>
            <div className="flex flex-wrap items-center gap-2">
              <Input
                id="attachment"
                type="file"
                accept=".pdf,.doc,.docx,.png,.jpg,.jpeg"
                onChange={(e) => {
                  const f = e.target.files?.[0] ?? null;
                  setPendingFile(f);
                  setFileError(validateAttachmentFile(f));
                }}
              />
              {isEdit && pendingFile && !fileError && (
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  disabled={uploading}
                  onClick={() => void handleImmediateUpload()}
                >
                  <Upload className="mr-2 h-4 w-4" aria-hidden="true" />
                  {uploading ? "Uploading..." : "Upload File"}
                </Button>
              )}
            </div>
            {fileError && (
              <p className="text-sm text-destructive">{fileError}</p>
            )}

            {attachments.length > 0 && (
              <ul className="space-y-2">
                {attachments.map((att) => (
                  <li
                    key={att.id}
                    className="flex items-center justify-between rounded-md border px-3 py-2 text-sm"
                  >
                    <span>{att.file_name}</span>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => void handleDeleteAttachment(att.id)}
                    >
                      <Trash2 className="h-4 w-4 text-destructive" />
                    </Button>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => router.push("/admin/jobs")}
              disabled={submitting}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={submitting || Boolean(fileError)}>
              {submitting
                ? "Saving..."
                : isEdit
                ? "Save Changes"
                : "Create Job"}
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
