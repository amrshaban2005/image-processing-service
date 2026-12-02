export interface Image {
  id: string;
  user_id: string;
  filename: string;
  format: string;
  width: number;
  height: number;
  size: number;
  created_at: string;
}

export interface ImageListResponse {
  images: Image[];
  page: number;
  limit: number;
}

export interface Resize {
  width: number;
  height: number;
}

export interface Crop {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface Transformations {
  resize?: Resize;
  crop?: Crop;
  rotate?: number;
  flip?: boolean;
  mirror?: boolean;
  watermark?: string;
  compress?: number;
  format?: "jpeg" | "png";
  filter?: "grayscale" | "sepia";
}

export interface TransformRequest {
  transformations: Transformations;
}

export type JobStatus = "pending" | "processing" | "completed" | "failed";

export interface TransformResponse {
  job_id: string;
  status: JobStatus;
}

export interface Job {
  job_id: string;
  status: JobStatus;
  result_image_id?: string;
}
