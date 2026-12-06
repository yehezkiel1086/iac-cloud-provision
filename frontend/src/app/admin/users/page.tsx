"use client";

import { useEffect, useState } from "react";
import { ChevronDown, ChevronRight, Download, Trash2 } from "lucide-react";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useSession } from "@/hooks/use-session";
import { ApiError, bffDelete, bffGet, bffPatch } from "@/lib/api";
import type {
  AdminUser,
  AdminUserListResponse,
  ApplicationStatus,
} from "@/types/api";

const PAGE_SIZE = 10;

export default function AdminUsersPage() {
  const { user: currentUser } = useSession();
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [query, setQuery] = useState("");
  const [roleFilter, setRoleFilter] = useState("all");
  const [loading, setLoading] = useState(true);
  const [expandedIds, setExpandedIds] = useState<Record<string, boolean>>({});
  const [deleteTarget, setDeleteTarget] = useState<AdminUser | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      const params = new URLSearchParams({
        page: String(page),
        page_size: String(PAGE_SIZE),
      });
      if (query.trim()) params.set("query", query.trim());
      if (roleFilter !== "all") params.set("role", roleFilter);

      void bffGet<AdminUserListResponse>(`/admin/users?${params.toString()}`)
        .then((res) => {
          if (active) {
            setUsers(res.items ?? []);
            setTotal(res.total);
            setLoading(false);
          }
        })
        .catch((err: unknown) => {
          if (active) {
            toast.error(
              err instanceof ApiError ? err.message : "Failed to load users"
            );
            setLoading(false);
          }
        });
    }, 250);

    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [page, query, roleFilter]);

  const toggleExpand = (id: string) => {
    setExpandedIds((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const toggleUserStatus = async (target: AdminUser) => {
    if (currentUser?.id === target.id) {
      toast.error("You cannot deactivate your own account");
      return;
    }

    const nextActive = !target.is_active;
    setUsers((prev) =>
      prev.map((u) => (u.id === target.id ? { ...u, is_active: nextActive } : u))
    );
    try {
      await bffPatch(`/admin/users/${target.id}/status`, {
        is_active: nextActive,
      });
      toast.success(nextActive ? "User activated" : "User deactivated");
    } catch (err: unknown) {
      setUsers((prev) =>
        prev.map((u) =>
          u.id === target.id ? { ...u, is_active: target.is_active } : u
        )
      );
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update user status"
      );
    }
  };

  const updateApplicationStatus = async (
    userId: string,
    appId: string,
    prevStatus: ApplicationStatus,
    nextStatus: ApplicationStatus
  ) => {
    setUsers((prev) =>
      prev.map((u) =>
        u.id === userId
          ? {
              ...u,
              applications: u.applications.map((a) =>
                a.application_id === appId ? { ...a, status: nextStatus } : a
              ),
            }
          : u
      )
    );

    try {
      await bffPatch(`/admin/applications/${appId}/status`, {
        status: nextStatus,
      });
      toast.success(`Application marked ${nextStatus}`);
    } catch (err: unknown) {
      setUsers((prev) =>
        prev.map((u) =>
          u.id === userId
            ? {
                ...u,
                applications: u.applications.map((a) =>
                  a.application_id === appId ? { ...a, status: prevStatus } : a
                ),
              }
            : u
        )
      );
      toast.error(
        err instanceof ApiError
          ? err.message
          : "Failed to update application status"
      );
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await bffDelete(`/admin/users/${deleteTarget.id}`);
      setUsers((prev) => prev.filter((u) => u.id !== deleteTarget.id));
      setTotal((t) => Math.max(0, t - 1));
      toast.success("User deleted");
      setDeleteTarget(null);
    } catch (err: unknown) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to delete user"
      );
    } finally {
      setDeleting(false);
    }
  };

  const columns: DataTableColumn<AdminUser>[] = [
    {
      key: "expand",
      header: "",
      className: "w-10",
      cell: (u) => (
        <Button
          variant="ghost"
          size="sm"
          aria-label="Toggle applications"
          onClick={() => toggleExpand(u.id)}
        >
          {expandedIds[u.id] ? (
            <ChevronDown className="h-4 w-4" />
          ) : (
            <ChevronRight className="h-4 w-4" />
          )}
        </Button>
      ),
    },
    {
      key: "user",
      header: "User",
      cell: (u) => (
        <div>
          <div className="font-medium">{u.name}</div>
          <div className="text-xs text-muted-foreground">{u.email}</div>
        </div>
      ),
    },
    {
      key: "role",
      header: "Role",
      cell: (u) => <Badge variant="secondary">{u.role}</Badge>,
    },
    {
      key: "applications",
      header: "Applications",
      cell: (u) => <span>{u.applications.length}</span>,
    },
    {
      key: "status",
      header: "Account",
      cell: (u) => {
        const isSelf = currentUser?.id === u.id;
        return (
          <Button
            variant="outline"
            size="sm"
            disabled={isSelf}
            title={isSelf ? "Cannot deactivate yourself" : undefined}
            onClick={() => void toggleUserStatus(u)}
          >
            {u.is_active ? "Active" : "Inactive"}
          </Button>
        );
      },
    },
    {
      key: "actions",
      header: "Actions",
      className: "text-right",
      cell: (u) => {
        const isSelf = currentUser?.id === u.id;
        return (
          <Button
            variant="ghost"
            size="sm"
            disabled={isSelf}
            title={isSelf ? "Cannot delete yourself" : "Delete user"}
            onClick={() => setDeleteTarget(u)}
          >
            <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
          </Button>
        );
      },
    },
  ];

  return (
    <section className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Manage Users</h1>
        <p className="text-muted-foreground">
          Review user accounts, inspect submitted applications, and update
          statuses.
        </p>
      </div>

      <div className="flex flex-wrap gap-3">
        <Input
          aria-label="Search users"
          placeholder="Search name or email..."
          className="max-w-xs"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setPage(1);
          }}
        />
        <Select
          value={roleFilter}
          onValueChange={(v) => {
            setRoleFilter(v ?? "all");
            setPage(1);
          }}
        >
          <SelectTrigger className="w-40">
            <SelectValue placeholder="All roles" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All roles</SelectItem>
            <SelectItem value="user">User</SelectItem>
            <SelectItem value="admin">Admin</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <DataTable
        columns={columns}
        data={users}
        rowKey={(u) => u.id}
        loading={loading}
        page={page}
        pageSize={PAGE_SIZE}
        total={total}
        onPageChange={setPage}
        renderExpandedRow={(u) => {
          if (!expandedIds[u.id]) return null;
          if (u.applications.length === 0) {
            return (
              <p className="text-sm text-muted-foreground">
                No applications submitted by this user.
              </p>
            );
          }
          return (
            <div className="space-y-3">
              {u.applications.map((app) => (
                <div
                  key={app.application_id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-md border bg-background p-3"
                >
                  <div>
                    <div className="font-medium">{app.job_title}</div>
                    <div className="text-xs text-muted-foreground">
                      {app.job_company} · Applied{" "}
                      {new Date(app.created_at).toLocaleDateString()}
                    </div>
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    {app.cv_stored_name && (
                      <Button
                        variant="outline"
                        size="sm"
                        render={
                          <a
                            href={`/app-session/proxy/admin/applications/${app.application_id}/cv`}
                          />
                        }
                      >
                        <Download className="mr-1 h-3.5 w-3.5" aria-hidden="true" />
                        CV
                      </Button>
                    )}
                    <Select
                      value={app.status}
                      onValueChange={(val) => {
                        if (val && val !== app.status) {
                          void updateApplicationStatus(
                            u.id,
                            app.application_id,
                            app.status,
                            val as ApplicationStatus
                          );
                        }
                      }}
                    >
                      <SelectTrigger className="w-32">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="pending">pending</SelectItem>
                        <SelectItem value="reviewed">reviewed</SelectItem>
                        <SelectItem value="accepted">accepted</SelectItem>
                        <SelectItem value="rejected">rejected</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              ))}
            </div>
          );
        }}
      />

      <Dialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete user?</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete{" "}
              <strong>{deleteTarget?.email}</strong>? Their applications will
              also be deleted.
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
