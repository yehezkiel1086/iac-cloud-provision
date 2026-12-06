"use client";

import { use, useEffect, useState } from "react";
import Link from "next/link";
import { ArrowLeft, Building2, FileText, MapPin } from "lucide-react";

import { ApplyDialog } from "@/components/apply-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { apiGet, ApiError } from "@/lib/api";
import type { JobDetailResponse } from "@/types/api";

export function JobDetailClient({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const [job, setJob] = useState<JobDetailResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    void apiGet<JobDetailResponse>(`/jobs/${id}`)
      .then((res) => {
        if (active) {
          setJob(res);
          setLoading(false);
        }
      })
      .catch((err: unknown) => {
        if (active) {
          setError(
            err instanceof ApiError ? err.message : "Failed to load job details"
          );
          setLoading(false);
        }
      });

    return () => {
      active = false;
    };
  }, [id]);

  if (loading) {
    return (
      <div className="mx-auto max-w-3xl space-y-4">
        <Skeleton className="h-8 w-40" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (error || !job) {
    return (
      <div className="mx-auto max-w-3xl space-y-4">
        <Button variant="ghost" size="sm" render={<Link href="/jobs" />}>
          <ArrowLeft className="mr-2 h-4 w-4" aria-hidden="true" />
          Back to Jobs
        </Button>
        <Card>
          <CardHeader>
            <CardTitle>Job not available</CardTitle>
            <CardDescription>{error ?? "Job listing not found."}</CardDescription>
          </CardHeader>
        </Card>
      </div>
    );
  }

  return (
    <section className="mx-auto max-w-3xl space-y-6">
      <Button variant="ghost" size="sm" render={<Link href="/jobs" />}>
        <ArrowLeft className="mr-2 h-4 w-4" aria-hidden="true" />
        Back to Jobs
      </Button>

      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div className="space-y-1">
              <CardTitle className="text-2xl sm:text-3xl">{job.title}</CardTitle>
              <CardDescription className="flex flex-wrap items-center gap-4 text-sm">
                <span className="inline-flex items-center gap-1">
                  <Building2 className="h-4 w-4" aria-hidden="true" />
                  {job.company}
                </span>
                <span className="inline-flex items-center gap-1">
                  <MapPin className="h-4 w-4" aria-hidden="true" />
                  {job.location}
                </span>
              </CardDescription>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="secondary">{job.employment_type}</Badge>
              {job.salary_range && (
                <Badge variant="outline">{job.salary_range}</Badge>
              )}
            </div>
          </div>
        </CardHeader>

        <CardContent className="space-y-6">
          <div className="whitespace-pre-line text-sm leading-relaxed">
            {job.description}
          </div>

          {job.attachments.length > 0 && (
            <div className="space-y-2 border-t pt-4">
              <h2 className="text-sm font-semibold">Attachments</h2>
              <ul className="space-y-1">
                {job.attachments.map((att) => (
                  <li key={att.id}>
                    <a
                      href={`/api/v1/files/jobs/${att.id}`}
                      className="inline-flex items-center gap-2 text-sm text-primary underline hover:opacity-80"
                    >
                      <FileText className="h-4 w-4" aria-hidden="true" />
                      {att.file_name}
                    </a>
                  </li>
                ))}
              </ul>
            </div>
          )}

          <div className="border-t pt-4">
            <ApplyDialog jobId={job.id} jobTitle={job.title} />
          </div>
        </CardContent>
      </Card>
    </section>
  );
}
