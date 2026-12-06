"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, bffDelete, bffGet } from "@/lib/api";
import type { ApplicationStatus, MyApplication } from "@/types/api";

function statusVariant(
  status: ApplicationStatus
): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "accepted":
      return "default";
    case "rejected":
      return "destructive";
    case "reviewed":
      return "secondary";
    default:
      return "outline";
  }
}

export default function ApplicationsPage() {
  const [items, setItems] = useState<MyApplication[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [withdrawTarget, setWithdrawTarget] = useState<MyApplication | null>(
    null
  );
  const [withdrawing, setWithdrawing] = useState(false);

  useEffect(() => {
    let active = true;
    void bffGet<{ items: MyApplication[] }>("/me/applications")
      .then((res) => {
        if (active) {
          setItems(res.items ?? []);
          setLoading(false);
        }
      })
      .catch((err: unknown) => {
        if (active) {
          setError(
            err instanceof ApiError
              ? err.message
              : "Failed to load applications"
          );
          setLoading(false);
        }
      });

    return () => {
      active = false;
    };
  }, []);

  const handleWithdraw = async () => {
    if (!withdrawTarget) return;
    setWithdrawing(true);
    try {
      await bffDelete(`/me/applications/${withdrawTarget.id}`);
      setItems((prev) => prev.filter((a) => a.id !== withdrawTarget.id));
      toast.success("Application withdrawn");
      setWithdrawTarget(null);
    } catch (err: unknown) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to withdraw application"
      );
    } finally {
      setWithdrawing(false);
    }
  };

  return (
    <section className="mx-auto max-w-4xl space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">My Applications</h1>
        <p className="text-muted-foreground">
          Track your submitted applications or withdraw pending ones.
        </p>
      </div>

      {loading ? (
        <div className="space-y-3">
          <Skeleton className="h-28 w-full" />
          <Skeleton className="h-28 w-full" />
        </div>
      ) : error ? (
        <Card>
          <CardHeader>
            <CardTitle>Unable to load applications</CardTitle>
            <CardDescription>{error}</CardDescription>
          </CardHeader>
        </Card>
      ) : items.length === 0 ? (
        <Card>
          <CardHeader>
            <CardTitle>No applications yet</CardTitle>
            <CardDescription>
              Browse open positions and submit your first application.
            </CardDescription>
          </CardHeader>
          <CardFooter>
            <Button render={<Link href="/jobs" />}>Browse Jobs</Button>
          </CardFooter>
        </Card>
      ) : (
        <div className="space-y-4">
          {items.map((app) => (
            <Card key={app.id}>
              <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-2">
                <div>
                  <CardTitle className="text-lg">
                    <Link
                      href={`/jobs/${app.job_id}`}
                      className="hover:underline"
                    >
                      {app.job_title}
                    </Link>
                  </CardTitle>
                  <CardDescription>
                    {app.job_company} — {app.job_location}
                  </CardDescription>
                </div>
                <Badge variant={statusVariant(app.status)}>{app.status}</Badge>
              </CardHeader>
              {app.cover_letter && (
                <CardContent>
                  <p className="line-clamp-2 text-sm text-muted-foreground">
                    {app.cover_letter}
                  </p>
                </CardContent>
              )}
              {app.status === "pending" && (
                <CardFooter>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setWithdrawTarget(app)}
                  >
                    Withdraw
                  </Button>
                </CardFooter>
              )}
            </Card>
          ))}
        </div>
      )}

      <Dialog
        open={Boolean(withdrawTarget)}
        onOpenChange={(open) => {
          if (!open) setWithdrawTarget(null);
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Withdraw application?</DialogTitle>
            <DialogDescription>
              Are you sure you want to withdraw your application for{" "}
              <strong>{withdrawTarget?.job_title}</strong>? This action cannot
              be undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setWithdrawTarget(null)}
              disabled={withdrawing}
            >
              Keep
            </Button>
            <Button
              variant="destructive"
              onClick={() => void handleWithdraw()}
              disabled={withdrawing}
            >
              {withdrawing ? "Withdrawing..." : "Withdraw"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </section>
  );
}
