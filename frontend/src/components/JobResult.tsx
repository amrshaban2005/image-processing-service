import { useState, useEffect } from "react";
import { useQuery } from "@tanstack/react-query";

import { getJob } from "../api/jobs";
import { getImage, getImageFile } from "../api/images";
import DownloadButton from "./DownloadButton";

interface Props {
  jobId: string;
}

export default function JobResult({ jobId }: Props) {
  const [imageUrl, setImageUrl] = useState("");

  const jobQuery = useQuery({
    queryKey: ["job", jobId],
    queryFn: () => getJob(jobId),

    refetchInterval: (query) => {
      const status = query.state.data?.status;

      if (status === "completed" || status === "failed") {
        return false;
      }

      return 2000;
    },
  });

  const resultId = jobQuery.data?.result_image_id;

  const resultQuery = useQuery({
    queryKey: ["image", resultId],
    queryFn: () => getImage(resultId!),
    enabled: jobQuery.data?.status === "completed" && !!resultId,
  });

  const fileQuery = useQuery({
    queryKey: ["image-file", resultId],
    queryFn: () => getImageFile(resultId!),
    enabled: jobQuery.data?.status === "completed" && !!resultId,
  });

  useEffect(() => {
    if (!fileQuery.data) return;

    const url = URL.createObjectURL(fileQuery.data);
    setImageUrl(url);

    return () => URL.revokeObjectURL(url);
  }, [fileQuery.data]);

  const status = jobQuery.data?.status;

  return (
    <div className="space-y-4 rounded-xl border border-slate-200 bg-white p-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold">Processed Image</h3>

        {resultQuery.data && (
          <DownloadButton
            imageId={resultQuery.data.id}
            filename={resultQuery.data.filename}
          />
        )}
      </div>

      <p className="text-sm text-slate-500">Status: {status ?? "pending"}</p>

      {(status === "pending" || status === "processing") && (
        <div className="flex items-center justify-center gap-3 py-12">
          <div className="h-6 w-6 animate-spin rounded-full border-2 border-blue-600 border-t-transparent" />

          <p className="text-sm text-slate-500">Processing image...</p>
        </div>
      )}

      {(status === "failed" || jobQuery.isError) && (
        <p className="rounded-lg bg-red-50 p-3 text-red-600">
          Image processing failed or job status is unavailable.
        </p>
      )}

      {status === "completed" && (
        <p className="rounded-lg bg-green-50 p-3 text-sm text-green-700">
          Processing completed successfully.
        </p>
      )}

      {fileQuery.isError && (
        <p className="text-red-600">Failed to load processed image.</p>
      )}

      {imageUrl && (
        <div className="flex justify-center rounded-lg bg-slate-100 p-4">
          <img
            src={imageUrl}
            alt="Processed image"
            className="max-h-[500px] max-w-full object-contain"
          />
        </div>
      )}
    </div>
  );
}
