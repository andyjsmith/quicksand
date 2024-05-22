import '@/assets/fonts/geist/geist.css';
import '@/assets/main.css';

import PrimeVue from 'primevue/config';
import ConfirmationService from 'primevue/confirmationservice';
import { definePreset } from 'primevue/themes';
import PrimeOne from 'primevue/themes/primeone';
import Aura from 'primevue/themes/primeone/aura';
import ToastService from 'primevue/toastservice';
import Tooltip from 'primevue/tooltip';
import { createApp } from 'vue';
import App from './App.vue';
import router from './router';

const app = createApp(App)

app.use(router);

const MyPreset = definePreset(Aura, {
	primitive: {
		rounded: {
			sm: '4px',
			base: '6px',
			lg: '8px',
			xl: '12px'
		},
		yellow: { 50: '#fefce8', 100: '#fef9c3', 200: '#fef08a', 300: '#fde047', 400: '#facc15', 500: '#eab308', 600: '#ca8a04', 700: '#a16207', 800: '#854d0e', 900: '#713f12', 950: '#422006' },
		neutral: { 50: '#fafafa', 100: '#f5f5f5', 200: '#e5e5e5', 300: '#d4d4d4', 400: '#a3a3a3', 500: '#737373', 600: '#525252', 700: '#404040', 800: '#262626', 900: '#171717', 925: '#101010', 950: '#0a0a0a' }
	},
	semantic: {
		transitionDuration: '0.2s',
		focusRing: {
			width: '1px',
			style: 'solid',
			color: '{primary.500}',
			offset: '2px'
		},
		anchorGutter: '2px',
		primary: {
			50: '{yellow.50}',
			100: '{yellow.100}',
			200: '{yellow.200}',
			300: '{yellow.300}',
			400: '{yellow.400}',
			500: '{yellow.500}',
			600: '{yellow.600}',
			700: '{yellow.700}',
			800: '{yellow.800}',
			900: '{yellow.900}',
			950: '{yellow.950}'
		},
		colorScheme: {
			light: {
				surface: {
					0: '#ffffff',
					50: '{neutral.50}',
					100: '{neutral.100}',
					200: '{neutral.200}',
					300: '{neutral.300}',
					400: '{neutral.400}',
					500: '{neutral.500}',
					600: '{neutral.600}',
					700: '{neutral.700}',
					800: '{neutral.800}',
					900: '{neutral.900}',
					925: '{neutral.925}',
					950: '{neutral.950}'
				},
				primary: {
					color: '{primary.500}',
					inverseColor: '#ffffff',
					hoverColor: '{primary.600}',
					activeColor: '{primary.700}'
				},
				highlight: {
					background: '{primary.50}',
					focusBackground: '{primary.100}',
					color: '{primary.700}',
					focusColor: '{primary.800}'
				},
				maskBackground: 'rgba(0,0,0,0.4)',
				formField: {
					background: '{surface.0}',
					disabledBackground: '{surface.200}',
					filledBackground: '{surface.50}',
					filledFocusBackground: '{surface.0}',
					borderColor: '{surface.300}',
					hoverBorderColor: '{surface.400}',
					focusBorderColor: '{primary.color}',
					invalidBorderColor: '{red.400}',
					color: '{surface.700}',
					disabledColor: '{surface.500}',
					placeholderColor: '{surface.500}',
					floatLabelColor: '{surface.500}',
					floatLabelFocusColor: '{surface.500}',
					floatLabelInvalidColor: '{red.400}',
					boxShadow: '0 0 #0000, 0 0 #0000, 0 1px 2px 0 rgba(18, 18, 23, 0.05)'
				}
			},
			dark: {
				surface: {
					0: '#ffffff',
					50: '{neutral.50}',
					100: '{neutral.100}',
					200: '{neutral.200}',
					300: '{neutral.300}',
					400: '{neutral.400}',
					500: '{neutral.500}',
					600: '{neutral.600}',
					700: '{neutral.700}',
					800: '{neutral.800}',
					900: '{neutral.900}',
					925: '{neutral.925}',
					950: '{neutral.950}'
				},
				primary: {
					color: '{primary.400}',
					inverseColor: '{surface.900}',
					hoverColor: '{primary.300}',
					activeColor: '{primary.200}'
				},
				highlight: {
					background: 'color-mix(in srgb, {primary.400}, transparent 84%)',
					focusBackground: 'color-mix(in srgb, {primary.400}, transparent 76%)',
					color: 'rgba(255,255,255,.87)',
					focusColor: 'rgba(255,255,255,.87)'
				},
				maskBackground: 'rgba(0,0,0,0.4)',
				formField: {
					background: '{surface.950}',
					disabledBackground: '{surface.700}',
					filledBackground: '{surface.800}',
					filledFocusBackground: '{surface.950}',
					borderColor: '{surface.700}',
					hoverBorderColor: '{surface.600}',
					focusBorderColor: '{primary.color}',
					invalidBorderColor: '{red.300}',
					color: '{surface.0}',
					disabledColor: '{surface.400}',
					placeholderColor: '{surface.400}',
					floatLabelColor: '{surface.400}',
					floatLabelFocusColor: '{surface.400}',
					floatLabelInvalidColor: '{red.300}',
					boxShadow: '0 0 #0000, 0 0 #0000, 0 1px 2px 0 rgba(18, 18, 23, 0.05)'
				}
			}
		}
	},
});

app.directive('tooltip', Tooltip);
app.use(PrimeVue, {
	theme: {
		base: PrimeOne,
		preset: MyPreset,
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
app.use(ConfirmationService);
app.mount('#app')