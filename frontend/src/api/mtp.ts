import {
    FindDevice,
    ListDir,
    Upload,
} from "../../bindings/AndroidTransfer/services/mtpservice";
import { Device } from "../types/device";
import { Object } from "../types/object";
import { Storage } from "../types/storage";

export const findDevice = async function (): Promise<Device | null> {
    try {
        const [device, storage] = await FindDevice();
        return device !== null
            ? {
                  serial_number: device.serial_number,
                  name: device.name,
                  storage: storage
                      ? ({
                            id: storage.id,
                            name: storage.name,
                        } as Storage)
                      : null,
              }
            : null;
    } catch (e) {
        throw new Error("failed find device" + e);
    }
};

export const listDir = async function (parentID: number): Promise<Object[]> {
    try {
        const objects = await ListDir(parentID);
        if (objects === null) {
            return [];
        }

        return objects
            .filter((o) => !!o)
            .map(
                (o) =>
                    ({
                        id: o.id,
                        name: o.name,
                        format: o.format,
                        size: o.size,
                        modification_date: o.modification_date,
                    }) as Object
            );
    } catch (e) {
        throw new Error("failed find device" + e);
    }
};

export const upload = (parentID: number) => {
    try {
        Upload(parentID);
    } catch (e) {}
};
