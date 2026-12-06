import { Suspense } from "react";
import { JobDetailClient } from "@/components/job-detail";
import { Skeleton } from "@/components/ui/skeleton";

export default function JobDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  return (
    <Suspense
      fallback={
        <div className="mx-auto max-w-3xl space-y-4">
          <Skeleton className="h-8 w-40" />
          <Skeleton className="h-64 w-full" />
        </div>
      }
    >
      <JobDetailClient params={params} />
    </Suspense>
  );
}
