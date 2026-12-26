import { useMutation, useQuery } from "@tanstack/react-query";
import { useBrowserStore } from "../store/useBrowserStore";
import { listDir, upload } from "../api/mtp";

const objectKeys = {
    active: ["object", "active"] as const,
};

export const useObjects = () => {
    const path = useBrowserStore((s) => s.path);
    const parent = useBrowserStore((s) => s.pathLeaf());
    return useQuery({
        queryKey: [...objectKeys.active, ...path],
        queryFn: () => listDir(parent.id),
    });
};

export const useUploadObjects = () => {
    const parent = useBrowserStore((s) => s.pathLeaf());
    return useMutation({
        mutationFn: async () => {
            upload(parent.id);
        },
    });
};
