interface ProgressUpdateData {
    total: number;
    sent: number;
}

export const EV = {
    objectDeleted: "object:deleted",
    uploadDone: "upload:done",
    downloadDone: "download:done",
    progressUpdate: "progress:update",
} as const;

export interface EventMap {
    [EV.objectDeleted]: number;
    [EV.uploadDone]: void;
    [EV.downloadDone]: void;
    [EV.progressUpdate]: ProgressUpdateData;
}

export type EventName = keyof EventMap;
