import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { Toast } from "@heroui/react";
// 字体随控制台本地打包（不请求 Google Fonts，内网/离线部署可用，也不向第三方暴露访问者 IP）。
import "@fontsource-variable/sora";
import "@fontsource-variable/manrope";
import "@fontsource-variable/jetbrains-mono";
import "./globals.css";
import { App } from "./App.tsx";

// 入口：HeroUI v3 无需 Provider；挂载 Toast.Provider 支持全局通知。
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Toast.Provider placement="bottom end" />
    <App />
  </StrictMode>,
);
