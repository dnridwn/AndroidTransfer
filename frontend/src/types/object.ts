export interface Object {
    id: number;
    name: string;
    format: "Folder" | "Image" | "Audio" | "Video" | "Text" | "Unknown";
    size: number;
    modification_date: string;
}
