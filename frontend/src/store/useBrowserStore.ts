import { create } from "zustand";
import { Object } from "../types/object";

interface BrowserState {
    path: Object[];
    pathLeaf(): Object;
    openPath: (target: Object | null) => void;
}

const rootPath: Object = {
    id: 0,
    name: "Root",
    format: "Folder",
    size: 0,
    modification_date: "",
};

export const useBrowserStore = create<BrowserState>((set, curr) => ({
    path: [rootPath],
    pathLeaf: () => {
        const currPath = curr().path;
        return currPath[currPath.length - 1];
    },
    openPath: (target: Object | null) => {
        if (target === null) {
            set(() => ({ path: [rootPath] }));
            return;
        }

        const currPath = curr().path;
        const index = currPath.findIndex((cp) => cp.id === target.id);
        if (index > -1) {
            set(() => ({ path: currPath.slice(0, index + 1) }));
            return;
        }

        set(() => ({ path: [...currPath, target] }));
    },
}));
