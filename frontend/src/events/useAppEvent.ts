import { useEffect, useRef } from "react";
import { EventMap, EventName } from "./contract";
import { on } from "./bus";

export function useAppEvent<K extends EventName>(
    name: K,
    handler: (data: EventMap[K]) => void
) {
    const ref = useRef(handler);
    useEffect(() => {
        ref.current = handler;
    });
    useEffect(() => on(name, (data) => ref.current(data)), [name]);
}
