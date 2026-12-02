import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";

import type { Image } from "../types/image";
import { getImageFile } from "../api/images";

export default function ImageCard({ image }: { image: Image }) {
  const [imageUrl, setImageUrl] = useState("");

  const { data } = useQuery({
    queryKey: ["image-file", image.id],
    queryFn: () => getImageFile(image.id),
  });

  useEffect(() => {
    if (!data) return;

    const url = URL.createObjectURL(data);
    setImageUrl(url);

    return () => URL.revokeObjectURL(url);
  }, [data]);

  return (
    <Link
      to={`/images/${image.id}`}
      className="group block overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm transition hover:shadow-lg"
    >
      <div className="h-48 w-full overflow-hidden bg-slate-100">
        {imageUrl ? (
          <img
            src={imageUrl}
            alt={image.filename}
            className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
          />
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-slate-400">
            No preview
          </div>
        )}
      </div>

      <div className="space-y-2 p-4">
        <h3 className="truncate font-semibold text-slate-900">
          {image.filename}
        </h3>

        <p className="text-sm text-slate-500">
          {image.width} × {image.height}
        </p>

        <div className="flex items-center justify-between">
          <span className="rounded-md bg-blue-50 px-2 py-1 text-xs font-medium text-blue-600">
            {image.format.toUpperCase()}
          </span>

          <span className="text-xs text-slate-500">
            {(image.size / 1024).toFixed(1)} KB
          </span>
        </div>
      </div>
    </Link>
  );
}
