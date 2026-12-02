import { useState, useEffect } from "react";
import { useParams, Link } from "react-router";
import { useQuery } from "@tanstack/react-query";

import { getImage, getImageFile } from "../api/images";
import TransformationPanel from "../components/TransformationPanel";
import JobResult from "../components/JobResult";
import DownloadButton from "../components/DownloadButton";

export default function EditorPage() {
  const { id } = useParams<{ id: string }>();

  const [imageUrl, setImageUrl] = useState("");
  const [jobId, setJobId] = useState<string | null>(null);

  const imageQuery = useQuery({
    queryKey: ["image", id],
    queryFn: () => getImage(id!),
    enabled: !!id,
  });

  const fileQuery = useQuery({
    queryKey: ["image-file", id],
    queryFn: () => getImageFile(id!),
    enabled: !!id,
  });

  useEffect(() => {
    if (!fileQuery.data) return;

    const url = URL.createObjectURL(fileQuery.data);
    setImageUrl(url);

    return () => URL.revokeObjectURL(url);
  }, [fileQuery.data]);

  if (imageQuery.isPending) {
    return <p className="p-8">Loading image...</p>;
  }

  if (imageQuery.isError) {
    return <p className="p-8 text-red-600">Failed to load image</p>;
  }

  const image = imageQuery.data;

  return (
    <div className="min-h-screen bg-slate-100">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl items-center gap-6 px-6 py-5">
          <Link
            to="/images"
            className="text-sm font-medium text-blue-600 hover:underline"
          >
            ← Back to My Images
          </Link>

          <h1 className="text-xl font-bold">Image Editor</h1>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-6 py-8">
        <h2 className="mb-6 break-all text-2xl font-bold">{image.filename}</h2>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
          {/* Image Preview */}
          <div className="space-y-6 lg:col-span-2">
            <div className="rounded-xl border border-slate-200 bg-white p-6">
              <div className="mb-4 flex items-center justify-between">
                <h3 className="font-semibold">Original Image</h3>

                <DownloadButton imageId={image.id} filename={image.filename} />
              </div>

              <div className="flex min-h-80 items-center justify-center rounded-lg bg-slate-100 p-4">
                {fileQuery.isError ? (
                  <p className="text-red-600">Failed to load preview</p>
                ) : imageUrl ? (
                  <img
                    src={imageUrl}
                    alt={image.filename}
                    className="max-h-[500px] max-w-full object-contain"
                  />
                ) : (
                  <p className="text-slate-500">Loading preview...</p>
                )}
              </div>
            </div>
            {jobId && <JobResult key={jobId} jobId={jobId} />}
          </div>

          {/* Right Panel */}
          <div className="space-y-6">
            <div className="rounded-xl border border-slate-200 bg-white p-6">
              <h3 className="mb-4 text-lg font-semibold">Image Details</h3>

              <div className="space-y-4 text-sm">
                <div>
                  <p className="text-slate-500">Filename</p>
                  <p className="break-all font-medium">{image.filename}</p>
                </div>

                <div>
                  <p className="text-slate-500">Dimensions</p>
                  <p className="font-medium">
                    {image.width} × {image.height}
                  </p>
                </div>

                <div>
                  <p className="text-slate-500">Format</p>
                  <p className="font-medium">{image.format.toUpperCase()}</p>
                </div>

                <div>
                  <p className="text-slate-500">File Size</p>
                  <p className="font-medium">
                    {(image.size / 1024).toFixed(1)} KB
                  </p>
                </div>

                <div>
                  <p className="text-slate-500">Uploaded At</p>
                  <p className="font-medium">
                    {new Date(image.created_at).toLocaleString()}
                  </p>
                </div>
              </div>
            </div>

            <div className="rounded-xl border border-slate-200 bg-white p-6">
              <TransformationPanel imageId={image.id} onJobCreated={setJobId} />
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}
