import { useState } from "react";
import { useMutation } from "@tanstack/react-query";

import { transformImage } from "../api/images";
import type { Transformations } from "../types/image";

interface Props {
  imageId: string;
  onJobCreated: (jobId: string) => void;
}

export default function TransformationPanel({
  imageId,
  onJobCreated,
}: Props) {
  const [transformations, setTransformations] =
    useState<Transformations>({});

  const mutation = useMutation({
    mutationFn: () =>
      transformImage(imageId, { transformations }),

    onSuccess: (response) => {
      onJobCreated(response.job_id);
    },
  });

  function update<K extends keyof Transformations>(
    key: K,
    value: Transformations[K]
  ) {
    setTransformations((prev) => ({
      ...prev,
      [key]: value,
    }));
  }

  const inputClass =
    "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm";

  return (
    <div className="space-y-5 rounded-xl border border-slate-200 bg-white p-6">
      <h3 className="text-lg font-semibold">
        Transformations
      </h3>

      {/* Resize */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Resize</label>

        <div className="grid grid-cols-2 gap-2">
          <input
            type="number"
            min={1}
            placeholder="Width"
            className={inputClass}
            value={transformations.resize?.width || ""}
            onChange={(e) =>
              update("resize", {
                width: Number(e.target.value),
                height: transformations.resize?.height ?? 0,
              })
            }
          />

          <input
            type="number"
            min={1}
            placeholder="Height"
            className={inputClass}
            value={transformations.resize?.height || ""}
            onChange={(e) =>
              update("resize", {
                width: transformations.resize?.width ?? 0,
                height: Number(e.target.value),
              })
            }
          />
        </div>
      </div>

      {/* Crop */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Crop</label>

        <div className="grid grid-cols-2 gap-2">
          {(["x", "y", "width", "height"] as const).map(
            (key) => (
              <input
                key={key}
                type="number"
                min={key === "x" || key === "y" ? 0 : 1}
                placeholder={key}
                className={inputClass}
                value={transformations.crop?.[key] ?? ""}
                onChange={(e) =>
                  update("crop", {
                    x: 0,
                    y: 0,
                    width: 0,
                    height: 0,
                    ...transformations.crop,
                    [key]: Number(e.target.value),
                  })
                }
              />
            )
          )}
        </div>
      </div>

      {/* Rotate */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Rotate</label>

        <select
          className={inputClass}
          value={transformations.rotate ?? ""}
          onChange={(e) =>
            update(
              "rotate",
              e.target.value ? Number(e.target.value) : undefined
            )
          }
        >
          <option value="">None</option>
          <option value="90">90°</option>
          <option value="180">180°</option>
          <option value="270">270°</option>
        </select>
      </div>

      {/* Flip and Mirror */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Flip and Mirror</label>

        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={transformations.flip ?? false}
            onChange={(e) => update("flip", e.target.checked)}
          />
          Flip vertically
        </label>

        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={transformations.mirror ?? false}
            onChange={(e) => update("mirror", e.target.checked)}
          />
          Mirror horizontally
        </label>
      </div>

      {/* Watermark */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Watermark</label>

        <input
          className={inputClass}
          placeholder="Enter watermark text"
          value={transformations.watermark ?? ""}
          onChange={(e) =>
            update("watermark", e.target.value || undefined)
          }
        />
      </div>

      {/* Compression */}
      <div className="space-y-2">
        <label className="text-sm font-medium">
          Compression Quality
        </label>

        <input
          type="number"
          min={1}
          max={100}
          placeholder="Quality (1-100)"
          className={inputClass}
          value={transformations.compress ?? ""}
          onChange={(e) =>
            update(
              "compress",
              e.target.value ? Number(e.target.value) : undefined
            )
          }
        />
      </div>

      {/* Format */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Output Format</label>

        <select
          className={inputClass}
          value={transformations.format ?? ""}
          onChange={(e) =>
            update(
              "format",
              (e.target.value || undefined) as Transformations["format"]
            )
          }
        >
          <option value="">Original</option>
          <option value="jpeg">JPEG</option>
          <option value="png">PNG</option>
        </select>
      </div>

      {/* Filter */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Filter</label>

        <select
          className={inputClass}
          value={transformations.filter ?? ""}
          onChange={(e) =>
            update(
              "filter",
              (e.target.value || undefined) as Transformations["filter"]
            )
          }
        >
          <option value="">None</option>
          <option value="grayscale">Grayscale</option>
          <option value="sepia">Sepia</option>
        </select>
      </div>

      {mutation.isError && (
        <p className="text-sm text-red-600">
          {mutation.error.message}
        </p>
      )}

      <button
        onClick={() => mutation.mutate()}
        disabled={mutation.isPending}
        className="w-full rounded-lg bg-blue-600 py-3 font-semibold text-white hover:bg-blue-700"
      >
        {mutation.isPending
          ? "Submitting..."
          : "Apply Transformations"}
      </button>

      <button
        onClick={() => setTransformations({})}
        disabled={mutation.isPending}
        className="w-full rounded-lg border border-slate-300 py-2 text-sm hover:bg-slate-100"
      >
        Reset
      </button>
    </div>
  );
}