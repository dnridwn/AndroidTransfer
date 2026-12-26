import { useQuery } from "@tanstack/react-query";
import { findDevice } from "../api/mtp";
import { useBrowserStore } from "../store/useBrowserStore";
import { useEffect } from "react";

const deviceKeys = {
    active: ["device", "active"] as const,
};

export const useDevice = () => {
    const query = useQuery({
        queryKey: deviceKeys.active,
        queryFn: findDevice,
        refetchInterval: 10000, // refetch every 10 seconds
    });

    const openPath = useBrowserStore((s) => s.openPath);
    useEffect(() => {
        // reset path
        openPath(null);
    }, [query.data]);

    return query;
};
