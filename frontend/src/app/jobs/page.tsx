import { Suspense } from "react";
import { JobsBoard } from "@/components/jobs-board";
import { Skeleton } from "@/components/ui/skeleton";

export default function JobsPage() {
  return (
    <section className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Open Positions</h1>
        <p className="text-muted-foreground">
          Search and filter published roles across engineering and operations.
        </p>
      </div>

      <Suspense
        fallback={
          <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            <Skeleton className="h-44 w-full" />
            <Skeleton className="h-44 w-full" />
          </div>
        }
      >
        <JobsBoard />
      </Suspense>
    </section>
  );
}
