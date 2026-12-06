"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Building2, MapPin, Search } from "lucide-react";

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
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { apiGet, ApiError } from "@/lib/api";
import type { JobListResponse } from "@/types/api";

const PAGE_SIZE = 10;

export function JobsBoard() {
  const router = useRouter();
  const searchParams = useSearchParams();

  const urlQuery = searchParams.get("query") ?? "";
  const urlLocation = searchParams.get("location") ?? "";
  const urlType = searchParams.get("type") ?? "";
  const urlPage = Math.max(1, Number(searchParams.get("page") ?? "1") || 1);

  const [queryInput, setQueryInput] = useState(urlQuery);
  const [locationInput, setLocationInput] = useState(urlLocation);
  const [data, setData] = useState<JobListResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);

  // Sync debounced search/location inputs into URL query params.
  useEffect(() => {
    const timer = setTimeout(() => {
      if (queryInput === urlQuery && locationInput === urlLocation) {
        return;
      }
      const params = new URLSearchParams(searchParams.toString());
      if (queryInput.trim()) {
        params.set("query", queryInput.trim());
      } else {
        params.delete("query");
      }
      if (locationInput.trim()) {
        params.set("location", locationInput.trim());
      } else {
        params.delete("location");
      }
      params.set("page", "1");
      router.replace(`/jobs?${params.toString()}`);
    }, 350);

    return () => clearTimeout(timer);
  }, [queryInput, locationInput, urlQuery, urlLocation, router, searchParams]);

  useEffect(() => {
    let active = true;
    const params = new URLSearchParams();
    if (urlQuery) params.set("query", urlQuery);
    if (urlLocation) params.set("location", urlLocation);
    if (urlType) params.set("type", urlType);
    params.set("page", String(urlPage));
    params.set("page_size", String(PAGE_SIZE));

    void apiGet<JobListResponse>(`/jobs?${params.toString()}`)
      .then((res) => {
        if (active) {
          setData(res);
          setError(null);
          setLoading(false);
        }
      })
      .catch((err: unknown) => {
        if (active) {
          const msg =
            err instanceof ApiError ? err.message : "Failed to load jobs";
          setError(msg);
          setLoading(false);
        }
      });

    return () => {
      active = false;
    };
  }, [urlQuery, urlLocation, urlType, urlPage, reloadTick]);

  const updateFilter = (key: string, value: string) => {
    const params = new URLSearchParams(searchParams.toString());
    if (value && value !== "all") {
      params.set(key, value);
    } else {
      params.delete(key);
    }
    if (key !== "page") {
      params.set("page", "1");
    }
    router.replace(`/jobs?${params.toString()}`);
  };

  const totalPages = data ? Math.max(1, Math.ceil(data.total / PAGE_SIZE)) : 1;

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div className="relative">
          <Search
            className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <Input
            aria-label="Search jobs"
            placeholder="Search title, company, keywords..."
            className="pl-9"
            value={queryInput}
            onChange={(e) => setQueryInput(e.target.value)}
          />
        </div>

        <Input
          aria-label="Filter by location"
          placeholder="Location (e.g. Remote)"
          value={locationInput}
          onChange={(e) => setLocationInput(e.target.value)}
        />

        <Select
          value={urlType || "all"}
          onValueChange={(val) => updateFilter("type", val ?? "all")}
        >
          <SelectTrigger aria-label="Employment type">
            <SelectValue placeholder="All employment types" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All types</SelectItem>
            <SelectItem value="full-time">Full-time</SelectItem>
            <SelectItem value="part-time">Part-time</SelectItem>
            <SelectItem value="contract">Contract</SelectItem>
            <SelectItem value="internship">Internship</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {loading ? (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          {Array.from({ length: 4 }).map((_, idx) => (
            <Card key={idx}>
              <CardHeader>
                <Skeleton className="h-6 w-2/3" />
                <Skeleton className="h-4 w-1/2" />
              </CardHeader>
              <CardContent>
                <Skeleton className="h-12 w-full" />
              </CardContent>
            </Card>
          ))}
        </div>
      ) : error ? (
        <Card>
          <CardHeader>
            <CardTitle>Unable to load jobs</CardTitle>
            <CardDescription>{error}</CardDescription>
          </CardHeader>
          <CardFooter>
            <Button
              variant="outline"
              onClick={() => {
                setLoading(true);
                setReloadTick((t) => t + 1);
              }}
            >
              Try again
            </Button>
          </CardFooter>
        </Card>
      ) : !data || data.items.length === 0 ? (
        <Card>
          <CardHeader>
            <CardTitle>No matching jobs found</CardTitle>
            <CardDescription>
              Try adjusting your search keywords or filters.
            </CardDescription>
          </CardHeader>
        </Card>
      ) : (
        <>
          <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            {data.items.map((job) => (
              <Card key={job.id} className="flex flex-col justify-between">
                <CardHeader>
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div>
                      <CardTitle className="text-xl">{job.title}</CardTitle>
                      <CardDescription className="mt-1 flex flex-wrap items-center gap-3">
                        <span className="inline-flex items-center gap-1">
                          <Building2 className="h-3.5 w-3.5" aria-hidden="true" />
                          {job.company}
                        </span>
                        <span className="inline-flex items-center gap-1">
                          <MapPin className="h-3.5 w-3.5" aria-hidden="true" />
                          {job.location}
                        </span>
                      </CardDescription>
                    </div>
                    <Badge variant="secondary">{job.employment_type}</Badge>
                  </div>
                </CardHeader>
                <CardContent>
                  <p className="line-clamp-3 text-sm text-muted-foreground">
                    {job.description}
                  </p>
                  {job.salary_range && (
                    <p className="mt-3 text-sm font-medium">
                      {job.salary_range}
                    </p>
                  )}
                </CardContent>
                <CardFooter>
                  <Button
                    variant="outline"
                    className="w-full"
                    render={<Link href={`/jobs/${job.id}`} />}
                  >
                    View Details
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>

          {totalPages > 1 && (
            <div className="flex items-center justify-between pt-2">
              <p className="text-sm text-muted-foreground">
                Page {urlPage} of {totalPages} ({data.total} total)
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={urlPage <= 1}
                  onClick={() => updateFilter("page", String(urlPage - 1))}
                >
                  Previous
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={urlPage >= totalPages}
                  onClick={() => updateFilter("page", String(urlPage + 1))}
                >
                  Next
                </Button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
