import { useState } from "react";
import type { FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";

import { uploadImage } from "../api/images";

interface Props {
  onClose: () => void;
}

export default function UploadModal({ onClose }: Props) {
  const [file, setFile] = useState<File | null>(null);

  const queryClient = useQueryClient();

  const mutation = useMutation({
    mutationFn: uploadImage,

    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ["images"],
      });

      onClose();
    },
  });

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (file) {
      mutation.mutate(file);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <form
        onSubmit={handleSubmit}
        className="w-full max-w-lg space-y-6 rounded-2xl bg-white p-6 shadow-xl"
      >
        <div>
          <h2 className="text-2xl font-bold">Upload Image</h2>

          <p className="mt-1 text-sm text-slate-500">
            Select an image to add to your gallery.
          </p>
        </div>

        <label className="flex cursor-pointer flex-col items-center justify-center gap-3 rounded-xl border-2 border-dashed border-slate-300 bg-slate-50 p-10 transition hover:border-blue-500 hover:bg-blue-50">
          <span className="text-3xl text-blue-600">↑</span>

          <span className="font-semibold text-blue-600">
            {file ? file.name : "Click to select an image"}
          </span>

          <span className="text-xs text-slate-500">
            JPEG or PNG — Maximum 10 MB
          </span>

          <input
            type="file"
            accept="image/jpeg,image/png"
            className="hidden"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
          />
        </label>

        {file && (
          <div className="rounded-lg bg-slate-100 p-3 text-sm">
            <p className="break-all font-medium">{file.name}</p>

            <p className="mt-1 text-slate-500">
              {(file.size / 1024).toFixed(1)} KB
            </p>
          </div>
        )}

        {mutation.isError && (
          <p className="rounded-lg bg-red-50 p-3 text-sm text-red-600">
            {mutation.error.message}
          </p>
        )}

        <div className="flex justify-end gap-3">
          <button
            type="button"
            onClick={onClose}
            disabled={mutation.isPending}
            className="rounded-lg border border-slate-300 px-5 py-2.5 text-sm font-medium hover:bg-slate-100"
          >
            Cancel
          </button>

          <button
            disabled={!file || mutation.isPending}
            className="rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-blue-700"
          >
            {mutation.isPending ? "Uploading..." : "Upload"}
          </button>
        </div>
      </form>
    </div>
  );
}
