import Link from "next/link";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export default function HomePage() {
  return (
    <section className="mx-auto max-w-3xl space-y-6 py-8">
      <Card>
        <CardHeader>
          <CardTitle className="text-3xl font-bold tracking-tight">
            Find your next engineering role
          </CardTitle>
          <CardDescription className="text-base">
            Browse open positions, upload your CV, and track your application
            status in one place.
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-3">
          <Button render={<Link href="/jobs" />}>Browse Jobs</Button>
          <Button variant="outline" render={<Link href="/register" />}>
            Create Account
          </Button>
        </CardContent>
      </Card>
    </section>
  );
}
