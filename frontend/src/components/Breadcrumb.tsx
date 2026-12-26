import { ChevronRight } from "lucide-react";

interface BreadCrumbItem {
    key: number;
    name: string;
}

interface BreadCrumbProps {
    items: BreadCrumbItem[];
    onClick: (item: BreadCrumbItem) => void;
}

export const BreadCrumbComponent = ({ items, onClick }: BreadCrumbProps) => {
    return (
        <div className="flex items-center gap-2 w-full min-w-0 overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
            {items.map((item, index) => (
                <>
                    <button
                        className={`shrink-0 whitespace-nowrap text-sm px-2 hover:text-gray-900 ${
                            index === items.length - 1 ? "text-gray-900" : "text-gray-400"
                        }`}
                        onClick={() => onClick(item)}
                    >
                        {item.name}
                    </button>
                    {index < items.length - 1 && (
                        <span className="text-gray-600">
                            <ChevronRight size={12} />
                        </span>
                    )}
                </>
            ))}
        </div>
    );
};
