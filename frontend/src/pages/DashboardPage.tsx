import { useState } from "react";
import { useNavigate } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";

import { removeToken } from "../utils/auth";
import { listImages } from "../api/images";
import ImageCard from "../components/ImageCard";
import UploadModal from "../components/UploadModal";

export default function DashboardPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [showUpload, setShowUpload] = useState(false);
  const limit = 12;

  const { data, isPending, isError } = useQuery({
    queryKey: ["images", page],
    queryFn: () => listImages(page, limit),
  });

  function handleLogout() {
    removeToken();
    queryClient.clear();
    navigate("/login", { replace: true });
  }

  return (
    <div className="min-h-screen bg-slate-100">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-6 py-5">
          <h2 className="text-lg font-bold text-slate-900">
            Image Processing Service
          </h2>

          <button
            onClick={handleLogout}
            className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-medium hover:bg-slate-100"
          >
            Logout
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-6 py-8">
        <div className="mb-8 flex items-center justify-between gap-4">
          <div>
            <h1 className="text-3xl font-bold">My Images</h1>

            <p className="mt-2 text-sm text-slate-500">
              Upload, manage and edit your images.
            </p>
          </div>

          <button
            onClick={() => setShowUpload(true)}
            className="rounded-lg bg-blue-600 px-5 py-3 text-sm font-semibold text-white hover:bg-blue-700"
          >
            + Upload Image
          </button>
        </div>

        {isPending && (
          <p className="py-10 text-center text-slate-500">Loading images...</p>
        )}

        {isError && (
          <p className="rounded-lg bg-red-50 p-4 text-red-600">
            Failed to load images
          </p>
        )}

        {data?.images.length === 0 && (
          <div className="rounded-xl border-2 border-dashed border-slate-300 bg-white py-20 text-center">
            <h3 className="text-lg font-semibold">No images found</h3>

            <p className="mt-2 text-sm text-slate-500">
              Upload an image to get started.
            </p>
          </div>
        )}

        <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {data?.images.map((image) => (
            <ImageCard key={image.id} image={image} />
          ))}
        </div>

        <div className="mt-8 flex items-center justify-center gap-4">
          <button
            disabled={page === 1 || isPending}
            onClick={() => setPage(page - 1)}
            className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-50"
          >
            Previous
          </button>

          <span className="text-sm font-medium text-slate-600">
            Page {page}
          </span>

          <button
            disabled={!data || data.images.length < limit}
            onClick={() => setPage(page + 1)}
            className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-50"
          >
            Next
          </button>
        </div>
      </main>

      {showUpload && <UploadModal onClose={() => setShowUpload(false)} />}
    </div>
  );
}
