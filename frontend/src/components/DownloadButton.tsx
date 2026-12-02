import { useMutation } from "@tanstack/react-query";
import { downloadImage } from "../api/images";

interface Props {
  imageId: string;
  filename: string;
}

export default function DownloadButton({ imageId, filename }: Props) {
  const mutation = useMutation({
    mutationFn: () => downloadImage(imageId, filename),
  });

  return (
    <div>
      <button
        onClick={() => mutation.mutate()}
        disabled={mutation.isPending}
        className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-700"
      >
        {mutation.isPending ? "Downloading..." : "Download"}
      </button>

      {mutation.isError && (
        <p className="mt-2 text-sm text-red-600">{mutation.error.message}</p>
      )}
    </div>
  );
}
