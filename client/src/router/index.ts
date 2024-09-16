import BlankLayout from "@/layouts/BlankLayout.vue";
import { globalMessage } from '@/store';
import { createRouter, createWebHistory, isNavigationFailure } from 'vue-router';

const router = createRouter({
	history: createWebHistory(import.meta.env.BASE_URL),
	routes: [
		{
			path: "/",
			name: "Home",
			component: () => import("@/views/HomeView.vue")
		},
		{
			path: "/templates",
			name: "Templates",
			component: () => import("@/views/TemplatesView.vue")
		},
		{
			path: "/templates/:id",
			name: "Template",
			component: () => import("@/views/TemplateView.vue")
		},
		{
			path: "/settings",
			name: "Settings",
			component: () => import("@/views/SettingsView.vue")
		},
		{
			path: "/deployments",
			name: "Deployments",
			component: () => import("@/views/DeploymentsView.vue")
		},
		{
			path: "/deployments/:id",
			name: "Deployment",
			component: () => import("@/views/ConnectionView.vue"),
			meta: { layout: BlankLayout }
		},
		{
			path: "/templates/:id/edit",
			name: "Edit Template",
			component: () => import("@/views/admin/EditTemplateView.vue")
		},
		{
			path: "/admin",
			name: "Admin",
			component: () => import("@/views/admin/AdminView.vue")
		}
	]
});

router.afterEach((to, from, failure) => {
	// Clear global message after page change
	if (!isNavigationFailure(failure)) {
		globalMessage.value = null;
	}
});

export default router