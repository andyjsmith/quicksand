import AdminLayout from "@/layouts/AdminLayout.vue";
import BlankLayout from "@/layouts/BlankLayout.vue";
import { createRouter, createWebHistory, isNavigationFailure } from "vue-router";
import { useMessagesStore } from "@/stores/messages.ts";

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/",
      name: "home",
      component: () => import("@/views/HomeView.vue")
    },
    {
      path: "/templates",
      children: [
        {
          path: "",
          name: "templates",
          component: () => import("@/views/TemplatesView.vue")
        }
      ]
    },
    {
      path: "/settings",
      name: "settings",
      component: () => import("@/views/SettingsView.vue")
    },
    {
      path: "/deployments",
      children: [
        {
          path: "",
          name: "deployments",
          component: () => import("@/views/DeploymentsView.vue")
        },
        {
          path: ":id",
          name: "deployment",
          component: () => import("@/views/ConnectionView.vue"),
          meta: { layout: BlankLayout }
        }
      ]
    },
    {
      path: "/files",
      name: "files",
      component: () => import("@/views/FileTransferView.vue")
    },
    {
      path: "/admin",
      meta: { layout: AdminLayout },
      children: [
        {
          path: "",
          name: "admin",
          component: () => import("@/views/admin/AdminDashboardView.vue")
        },
        {
          path: "networks",
          name: "admin-networks",
          component: () => import("@/views/admin/AdminNetworksView.vue"),
          meta: {
            title: "Networks",
            backLink: "/admin"
          }
        },
        {
          path: "deployments",
          name: "admin-deployments",
          component: () => import("@/views/admin/AdminDeploymentsView.vue"),
          meta: {
            title: "Deployments",
            backLink: "/admin"
          }
        },
        {
          path: "agent",
          name: "admin-agent",
          component: () => import("@/views/admin/AdminAgentView.vue"),
          meta: {
            title: "Agent",
            backLink: "/admin"
          }
        },
        {
          path: "templates",
          children: [
            {
              path: "",
              name: "admin-templates",
              component: () => import("@/views/admin/AdminTemplatesView.vue"),
              meta: {
                title: "Templates",
                backLink: "/admin"
              }
            },
            {
              path: "new",
              name: "admin-templates-new",
              component: () => import("@/views/admin/AdminNewTemplateView.vue"),
              meta: {
                title: "New Template",
                backLink: "/admin/templates"
              }
            },
            {
              path: ":id",
              name: "admin-templates-edit",
              component: () => import("@/views/admin/AdminTemplateEditView.vue"),
              meta: {
                title: "Edit Template",
                backLink: "/admin/templates"
              }
            }
          ]
        },
        {
          path: "events",
          name: "admin-events",
          component: () => import("@/views/admin/AdminEventsView.vue"),
          meta: {
            title: "Events",
            backLink: "/admin"
          }
        },
        {
          path: "backup",
          name: "admin-backup",
          component: () => import("@/views/admin/AdminBackupView.vue"),
          meta: {
            title: "Backup & Restore",
            backLink: "/admin"
          }
        }
      ]
    }
  ]
});

router.afterEach((to, from, failure) => {
  // Clear global message after page change
  if (!isNavigationFailure(failure)) {
    useMessagesStore().clear();
  }
});

export default router;