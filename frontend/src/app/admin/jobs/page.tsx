"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { DataTable, type DataTableColumn } from "@/components/data-table";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { ApiError, bffDelete, bffGet, bffPatch } from "@/lib/api";
import type { Job, JobListResponse } from "@/types/api";

const PAGE_SIZE = 10;

export default function AdminJobsPage() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [deleteTarget, setDeleteTarget] = useState<Job | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      const params = new URLSearchParams({
        page: String(page),
        page_size: String(PAGE_SIZE),
      });
      if (query.trim()) params.set("query", query.trim());

      void bffGet<JobListResponse>(`/admin/jobs?${params.toString()}`)
        .then((res) => {
          if (active) {
            setJobs(res.items ?? []);
            setTotal(res.total);
            setLoading(false);
          }
        })
        .catch((err: unknown) => {
          if (active) {
            toast.error(
              err instanceof ApiError ? err.message : "Failed to load jobs"
            );
            setLoading(false);
          }
        });
    }, 250);

    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [page, query]);

  const togglePublish = async (job: Job) => {
    const nextPublished = !job.is_published;
    setJobs((prev) =>
      prev.map((j) =>
        j.id === job.id ? { ...j, is_published: nextPublished } : j
      )
    );
    try {
      await bffPatch<Job>(`/admin/jobs/${job.id}/publish`, {
        is_published: nextPublished,
      });
      toast.success(nextPublished ? "Job published" : "Job unpublished");
    } catch (err: unknown) {
      setJobs((prev) =>
        prev.map((j) =>
          j.id === job.id ? { ...j, is_published: job.is_published } : j
        )
      );
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update publish state"
      );
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await bffDelete(`/admin/jobs/${deleteTarget.id}`);
      setJobs((prev) => prev.filter((j) => j.id !== deleteTarget.id));
      setTotal((t) => Math.max(0, t - 1));
      toast.success("Job deleted");
      setDeleteTarget(null);
    } catch (err: unknown) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to delete job"
      );
    } finally {
      setDeleting(false);
    }
  };

  const columns: DataTableColumn<Job>[] = [
    {
      key: "title",
      header: "Title",
      cell: (job) => (
        <div>
          <div className="font-medium">{job.title}</div>
          <div className="text-xs text-muted-foreground">
            {job.company} · {job.location}
          </div>
        </div>
      ),
    },
    {
      key: "type",
      header: "Type",
      cell: (job) => <Badge variant="secondary">{job.employment_type}</Badge>,
    },
    {
      key: "status",
      header: "Status",
      cell: (job) => (
        <Button
          variant="outline"
          size="sm"
          onClick={() => void togglePublish(job)}
        >
          {job.is_published ? "Published" : "Draft"}
        </Button>
      ),
    },
    {
      key: "actions",
      header: "Actions",
      className: "text-right",
      cell: (job) => (
        <div className="flex justify-end gap-2">
          <Button
            variant="ghost"
            size="sm"
            render={<Link href={`/admin/jobs/${job.id}/edit`} />}
          >
            <Pencil className="h-4 w-4" aria-hidden="true" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setDeleteTarget(job)}
          >
            <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
          </Button>
        </div>
      ),
    },
  ];

  return (
    <section className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Manage Jobs</h1>
          <p className="text-muted-foreground">
            Create, edit, publish, or remove job listings.
          </p>
        </div>
        <Button render={<Link href="/admin/jobs/new" />}>
          <Plus className="mr-2 h-4 w-4" aria-hidden="true" />
          New Job
        </Button>
      </div>

      <Input
        aria-label="Search admin jobs"
        placeholder="Search by title or company..."
        className="max-w-sm"
        value={query}
        onChange={(e) => {
          setQuery(e.target.value);
          setPage(1);
        }}
      />

      <DataTable
        columns={columns}
        data={jobs}
        rowKey={(j) => j.id}
        loading={loading}
        page={page}
        pageSize={PAGE_SIZE}
        total={total}
        onPageChange={setPage}
      />

      <Dialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete job listing?</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete{" "}
              <strong>{deleteTarget?.title}</strong>? All related applications
              will also be removed.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setDeleteTarget(null)}
              disabled={deleting}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={() => void confirmDelete()}
              disabled={deleting}
            >
              {deleting ? "Deleting..." : "Delete"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </section>
  );
}
