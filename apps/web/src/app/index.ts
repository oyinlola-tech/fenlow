export { default as HomePage } from "./page";
export {
  default as RootLayout,
  metadata as rootMetadata,
  viewport as rootViewport,
} from "./layout";
export { default as NotFoundPage, metadata as notFoundMetadata } from "./not-found";
export { default as ErrorBoundary } from "./error";
export { default as GlobalErrorBoundary } from "./global-error";
export * as ProductRoutes from "./product";
export * as ConsoleRoutes from "./console";
export * as RedirectRoutes from "./redirect";
export * as SolutionRoutes from "./solutions";
export * as ErrorRoutes from "./error";
