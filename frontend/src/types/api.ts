export type Role = "user" | "admin";

export type ApplicationStatus =
  | "pending"
  | "reviewed"
  | "accepted"
  | "rejected";

export interface User {
  id: string;
  name: string;
  email: string;
  role: Role;
  is_active: boolean;
  created_at: string;
}

export interface AuthResponse {
  access_token: string;
  expires_in: number;
  user: User;
}

export interface HealthReport {
  status: "ok" | "degraded";
  components: Record<string, string>;
}

export interface Job {
  id: string;
  title: string;
  company: string;
  location: string;
  description: string;
  employment_type: string;
  salary_range: string;
  is_published: boolean;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface Application {
  id: string;
  user_id: string;
  job_id: string;
  cover_letter: string;
  cv_stored_name: string;
  status: ApplicationStatus;
  created_at: string;
  updated_at: string;
}

export interface ApiErrorPayload {
  error: string;
}
