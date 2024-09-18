import AdminLayout from "@/layouts/AdminLayout.vue";
import BlankLayout from "@/layouts/BlankLayout.vue";
import { globalMessage } from '@/store';
import { createRouter, createWebHistory, isNavigationFailure } from 'vue-router';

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
					component: () => import("@/views/TemplatesView.vue"),
				},
				{
					path: ":id",
					name: "template",
					component: () => import("@/views/TemplateView.vue")
				},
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
				},
			]
		},
		{
			path: "/admin",
			meta: { layout: AdminLayout },
			children: [
				{
					path: "dashboard",
					name: "admin",
					component: () => import("@/views/admin/AdminDashboardView.vue"),
				},
				{
					path: "networks",
					name: "admin-networks",
					component: () => import("@/views/admin/AdminNetworksView.vue"),
					meta: {
						title: "Networks",
						backLink: "/admin/dashboard"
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
								backLink: "/admin/dashboard"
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
						},
					]
				}
			]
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