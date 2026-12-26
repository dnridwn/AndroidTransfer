import React from "react";
import { createRoot } from "react-dom/client";
import "./style.css";
import App from "./App";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { HashRouter } from "react-router-dom";

const queryClient = new QueryClient();

const container = document.getElementById("root");

const root = createRoot(container!);

root.render(
    <React.StrictMode>
        <HashRouter>
            <QueryClientProvider client={queryClient}>
                <App />
            </QueryClientProvider>
        </HashRouter>
    </React.StrictMode>
);
