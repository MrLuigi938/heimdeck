import { mount } from 'svelte';
import './app.css';
import './themes.css';
import App from './App.svelte';
import { startLang } from './lib/i18n.svelte.js';

startLang().then(() => mount(App, { target: document.getElementById('app') }));
