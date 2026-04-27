import { type RouteConfig, index } from "@react-router/dev/routes";

export default [
    index("routes/home.tsx") // Solo la ruta principal, nada de /welcome
] satisfies RouteConfig;