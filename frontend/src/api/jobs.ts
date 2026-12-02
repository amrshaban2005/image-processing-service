import { apiRequest } from "./client";
import type { Job } from "../types/image";

export function getJob(id: string) {
  return apiRequest<Job>(`/jobs/${id}`);
}
