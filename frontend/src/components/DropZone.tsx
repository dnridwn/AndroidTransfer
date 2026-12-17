import { ReactNode, useEffect, useRef, useState } from "react";
import { Download } from "lucide-react";
import { Events } from "@wailsio/runtime";

interface DropZoneComponentProps {
    children: ReactNode;
    className?: string;
    onDrop: (paths: string[]) => void;
}

export const DropZoneComponent = ({
    children,
    className,
    onDrop,
}: DropZoneComponentProps) => {
    const [isHovering, setIsHovering] = useState(false);
    const dragZoneRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        const el = dragZoneRef.current;
        if (!el) return;

        const onDropObserver = new MutationObserver(() => {
            setIsHovering(el.classList.contains("file-drop-target-active"));
        });
        onDropObserver.observe(el, { attributes: true, attributeFilter: ["class"] });

        const unregisterOnFileDrop = Events.On("files-dropped", (event) => {
            const { files } = event.data;
            onDrop(files);
        });

        return () => {
            onDropObserver.disconnect();
            unregisterOnFileDrop();
        };
    }, [dragZoneRef.current]);

    return (
        <div
            className={`
                relative
                ${className || ""}
            `}
            ref={dragZoneRef}
            data-file-drop-target
        >
            {isHovering && (
                <div className="absolute inset-0 bg-gray-300/50 z-9999 flex justify-center items-center">
                    <div className="flex flex-col justify-center items-center gap-2">
                        <Download className="text-gray-500" size={64} />
                        <p className="text-sm text-gray-500 font-bold">Drop files here</p>
                    </div>
                </div>
            )}
            {children}
        </div>
    );
};
