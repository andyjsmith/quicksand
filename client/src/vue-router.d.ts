import { RouteLocationNormalizedLoaded, Router, TypesConfig } from "vue-router";

declare module "vue" {
  interface ComponentCustomProperties {
    // JetBrains isn't picking up Vue Router's custom component props, so copied here
    $route: TypesConfig extends Record<"$route", infer T> ? T : RouteLocationNormalizedLoaded;
    $router: TypesConfig extends Record<"$router", infer T> ? T : Router;
  }
}