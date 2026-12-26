import { FileX, HardDrive, Loader, RefreshCw, Upload } from "lucide-react";
import { BreadCrumbComponent } from "../components/Breadcrumb";
import { useObjects, useUploadObjects } from "../hooks/useObject";
import { useBrowserStore } from "../store/useBrowserStore";
import { Placeholder } from "../components/Placeholder";
import { ObjectComponent } from "../components/Object";
import { Object } from "../types/object";
import { useDevice } from "../hooks/useDevice";
import { useAppEvent } from "../events/useAppEvent";
import { EV } from "../events/contract";

export default function MainPage() {
    const { data: activeDevice, refetch: refetchActiveDevice } = useDevice();
    const { path, openPath } = useBrowserStore();
    const {
        data: objects,
        isLoading: isLoadingObjects,
        refetch: refetchObjects,
    } = useObjects();
    const { mutate: uploadObjects } = useUploadObjects();

    useAppEvent(EV.objectDeleted, () => {
        refetchObjects();
    });
    useAppEvent(EV.uploadDone, () => {
        refetchObjects();
    });

    return (
        <div className="w-screen h-screen">
            <div className="pt-8 h-full">
                {/* Top Bar Buttons */}
                <div className="p-3 flex justify-between gap-4 border-b border-gray-200">
                    <BreadCrumbComponent
                        items={path.map((p) => ({
                            key: p.id,
                            name: p.name,
                        }))}
                        onClick={(item) => {
                            const target = path.find((p) => p.id === item.key);
                            if (target) {
                                openPath(target);
                            }
                        }}
                    />

                    <button
                        className="p-2 rounded-md bg-gray-100 hover:bg-gray-200"
                        onClick={() => uploadObjects()}
                    >
                        <Upload size={18} />
                    </button>

                    <button
                        className="p-2 rounded-md bg-gray-100 hover:bg-gray-200"
                        onClick={() => refetchActiveDevice()}
                    >
                        <RefreshCw size={18} />
                    </button>
                </div>

                {/* Main Content */}
                <div className="h-[calc(100%-64px)] overflow-scroll">
                    {!activeDevice && (
                        <div className="flex flex-col justify-center items-center h-full">
                            <HardDrive size={64} />
                            <p>No device connected</p>
                        </div>
                    )}

                    {activeDevice && isLoadingObjects && (
                        <div className="h-full">
                            <Placeholder icon={<Loader size={64} />} title="Loading..." />
                        </div>
                    )}

                    {activeDevice && !isLoadingObjects && objects?.length === 0 && (
                        <div className="h-full">
                            <Placeholder
                                icon={<FileX size={64} />}
                                title="Folder empty"
                            />
                        </div>
                    )}

                    {activeDevice && !isLoadingObjects && objects!.length > 0 && (
                        <div className="grid grid-cols-6 gap-2 p-3">
                            {objects!.map((object) => (
                                <ObjectComponent
                                    key={object.id}
                                    object={object}
                                    onDoubleClick={(object) => {
                                        if (object.format === "Folder") {
                                            openPath(object as Object);
                                        }
                                    }}
                                />
                            ))}
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}
