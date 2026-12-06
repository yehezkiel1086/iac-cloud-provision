"use client";

import { Suspense, use, useEffect, useState } from "react";
import { AdminJobForm } from "@/components/admin-job-form";
import { Card, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { apiGet, bffGet } from "@/lib/api";
import type { Job, JobAttachment, JobDetailResponse, JobListResponse } from "@/types/api";

function EditJobInner({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const [job, setJob] = useState<Job | null>(null);
  const [attachments, setAttachments] = useState<JobAttachment[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    void bffGet<JobListResponse>("/admin/jobs?page=1&page_size=100")
      .then(async (res) => {
        if (!active) return;
        const found = res.items.find((j) => j.id === id) ?? null;
        setJob(found);
        if (found?.is_published) {
          try {
            const detail = await apiGet<JobDetailResponse>(`/jobs/${id}`);
            if (active) setAttachments(detail.attachments ?? []);
          } catch {
            // Attachment list unavailable if unpublished or network error.
          }
        }
        if (active) setLoading(false);
      })
      .catch(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [id]);

  if (loading) {
    return <Skeleton className="mx-auto h-96 max-w-2xl" />;
  }

  if (!job) {
    return (
      <Card className="mx-auto max-w-2xl">
        <CardHeader>
          <CardTitle>Job not found</CardTitle>
        </CardHeader>
      </Card>
    );
  }

  return <AdminJobForm initialJob={job} initialAttachments={attachments} />;
}

export default function EditAdminJobPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  return (
    <section className="py-4">
      <Suspense fallback={<Skeleton className="mx-auto h-96 max-w-2xl" />}>
        <EditJobInner params={params} />
      </Suspense>
    </section>
  );
}
