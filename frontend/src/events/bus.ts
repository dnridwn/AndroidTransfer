import { Events } from "@wailsio/runtime";
import { EventMap, EventName } from "./contract";

export function on<K extends EventName>(
    name: K,
    handler: (data: EventMap[K]) => void
): () => void {
    return Events.On(name as string, (event) => {
        try {
            handler(event.data as EventMap[K]);
        } catch (e) {}
    });
}

export function emit<K extends EventName>(
    name: K,
    ...args: EventMap[K] extends null ? [] : [data: EventMap[K]]
) {
    return Events.Emit(name as string, args[0] ?? null);
}
