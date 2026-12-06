"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useSession } from "@/hooks/use-session";
import { ApiError, bffUpload } from "@/lib/api";
import {
  applySchema,
  MAX_CV_MB,
  validateCVFile,
  type ApplyFormValues,
} from "@/lib/schemas/application";
import type { Application } from "@/types/api";

export function ApplyDialog({ jobId, jobTitle }: { jobId: string; jobTitle: string }) {
  const router = useRouter();
  const { user } = useSession();
  const [open, setOpen] = useState(false);
  const [cvFile, setCvFile] = useState<File | null>(null);
  const [cvError, setCvError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<ApplyFormValues>({
    resolver: zodResolver(applySchema),
    defaultValues: { cover_letter: "" },
  });

  const handleOpenAttempt = () => {
    if (!user) {
      router.push(`/login?next=/jobs/${jobId}`);
      return;
    }
    setOpen(true);
  };

  const onSubmit = async (values: ApplyFormValues) => {
    const fileErr = validateCVFile(cvFile);
    if (fileErr) {
      setCvError(fileErr);
      return;
    }

    setSubmitting(true);
    try {
      const formData = new FormData();
      formData.append("cover_letter", values.cover_letter);
      if (cvFile) {
        formData.append("cv", cvFile);
      }

      await bffUpload<Application>(`/jobs/${jobId}/apply`, formData);
      toast.success("Application submitted!");
      setOpen(false);
      reset();
      setCvFile(null);
      router.push("/applications");
    } catch (err: unknown) {
      if (err instanceof ApiError && err.status === 409) {
        toast.info("You have already applied to this job.");
        setOpen(false);
      } else if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error("Failed to submit application");
      }
    } finally {
      setSubmitting(false);
    }
  };

  if (!user) {
    return (
      <Button onClick={handleOpenAttempt}>
        Sign in to Apply
      </Button>
    );
  }

  if (user.role === "admin") {
    return null;
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={<Button />}>Apply Now</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Apply for {jobTitle}</DialogTitle>
          <DialogDescription>
            Include an optional cover letter and CV (.pdf, .doc, .docx up to{" "}
            {MAX_CV_MB} MB).
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="cover_letter">Cover Letter</Label>
            <Textarea
              id="cover_letter"
              rows={5}
              placeholder="Tell us why you're a great fit..."
              {...register("cover_letter")}
            />
            {errors.cover_letter && (
              <p className="text-sm text-destructive">
                {errors.cover_letter.message}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <Label htmlFor="cv">CV / Resume (optional)</Label>
            <Input
              id="cv"
              type="file"
              accept=".pdf,.doc,.docx"
              onChange={(e) => {
                const file = e.target.files?.[0] ?? null;
                setCvFile(file);
                setCvError(validateCVFile(file));
              }}
            />
            {cvError && <p className="text-sm text-destructive">{cvError}</p>}
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setOpen(false)}
              disabled={submitting}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={submitting || Boolean(cvError)}>
              {submitting ? "Submitting..." : "Submit Application"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
