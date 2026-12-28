import { Route, Routes } from "react-router-dom";
import MainPage from "./pages/Main";
import { ProgressPage } from "./pages/Progress";

function App() {
    return (
        <Routes>
            <Route path="/" element={<MainPage />} />
            <Route path="/progress" element={<ProgressPage />} />
        </Routes>
    );
}

export default App;
