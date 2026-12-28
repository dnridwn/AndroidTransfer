import { useMemo, useState } from "react";
import { formatByteHumanReadable } from "../utils/format";
import { useAppEvent } from "../events/useAppEvent";
import { EV } from "../events/contract";

export function ProgressPage() {
    const [total, setTotal] = useState<number>(0);
    const [sent, setSent] = useState<number>(0);

    const percent = useMemo<number>(() => {
        if (total === 0 && sent === 0) return 0;
        return (sent / total) * 100;
    }, [total, sent]);

    useAppEvent(EV.progressUpdate, (progress) => {
        setTotal(progress.total);
        setSent(progress.sent);
    });

    useAppEvent(EV.uploadDone, () => {
        setTotal(0);
        setSent(0);
    });

    useAppEvent(EV.downloadDone, () => {
        setTotal(0);
        setSent(0);
    });

    return (
        <div className="h-screen w-screen pt-5 pb-2 px-4 flex flex-col justify-center items-end gap-1">
            <div className="h-5 w-full rounded-sm overflow-hidden border border-gray-300">
                <div className="h-full bg-green-400" style={{ width: percent + "%" }} />
            </div>
            <p className="text-sm text-gray-500">
                {formatByteHumanReadable(sent)} / {formatByteHumanReadable(total)}
            </p>
        </div>
    );
}
