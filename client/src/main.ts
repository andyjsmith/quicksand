import '@/assets/fonts/geist/geist.css';
import '@/assets/main.css';

import PrimeVue from 'primevue/config';
import PrimeOne from 'primevue/themes/primeone';
import Aura from 'primevue/themes/primeone/aura';
import ToastService from 'primevue/toastservice';
import { createApp } from 'vue';
import App from './App.vue';
import router from './router';

const app = createApp(App)

app.use(router)
app.use(PrimeVue, {
	theme: {
		base: PrimeOne,
		preset: Aura,
		options: {
			prefix: "p",
			darkModeSelector: "system",
			cssLayer: {
				name: "primeui",
				order: "tailwind-base, primeui, primevue, tailwind-utilities;"
			}
		},
	},
});
app.use(ToastService);
app.mount('#app')