import { apiRequest } from "./client";
import type { ImageListResponse } from "../types/image";
import { getToken } from "../utils/auth";
import type { Image } from "../types/image";
import type { TransformRequest, TransformResponse } from "../types/image";

export function listImages(page: number, limit: number) {
  return apiRequest<ImageListResponse>(`/images?page=${page}&limit=${limit}`);
}

export async function getImageFile(id: string): Promise<Blob> {
  const response = await fetch(`/api/v1/images/${id}/file`, {
    headers: {
      Authorization: `Bearer ${getToken()}`,
    },
  });

  if (!response.ok) {
    throw new Error("Failed to retrieve image");
  }

  return response.blob();
}

export function uploadImage(file: File) {
  const formData = new FormData();

  formData.append("image", file);

  return apiRequest<Image>("/images", {
    method: "POST",
    body: formData,
  });
}

export function getImage(id: string) {
  return apiRequest<Image>(`/images/${id}`);
}

export function transformImage(id: string, request: TransformRequest) {
  return apiRequest<TransformResponse>(`/images/${id}/transform`, {
    method: "POST",
    body: JSON.stringify(request),
  });
}

export async function downloadImage(
  id: string,
  filename: string,
): Promise<void> {
  const response = await fetch(`/api/v1/images/${id}/download`, {
    headers: {
      Authorization: `Bearer ${getToken()}`,
    },
  });

  if (!response.ok) {
    throw new Error("Failed to download image");
  }

  const blob = await response.blob();
  const url = URL.createObjectURL(blob);

  const link = document.createElement("a");

  link.href = url;
  link.download = filename;

  document.body.appendChild(link);
  link.click();
  link.remove();

  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
