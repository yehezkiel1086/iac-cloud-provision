import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export default function JobsPlaceholderPage() {
  return (
    <section className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-2xl font-bold tracking-tight">Open Positions</h1>
      <Card>
        <CardHeader>
          <CardTitle>Job listings coming soon</CardTitle>
          <CardDescription>
            The job board and application workflow will be wired in upcoming
            issues.
          </CardDescription>
        </CardHeader>
        <CardContent className="text-sm text-muted-foreground">
          Check back soon for live listings from the backend API.
        </CardContent>
      </Card>
    </section>
  );
}
