export const EV = {
    objectDeleted: "object:deleted",
    uploadDone: "upload:done",
} as const;

export interface EventMap {
    [EV.objectDeleted]: number;
    [EV.uploadDone]: void;
}

export type EventName = keyof EventMap;
