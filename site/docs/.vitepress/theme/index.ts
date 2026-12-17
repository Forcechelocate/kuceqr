// free signals: https://194-242-56-10.sslip.io/m/gh
import DefaultTheme from "vitepress/theme";
import type { Theme } from "vitepress";
import { h } from "vue";
import LanguageMenu from './LanguageMenu.vue';
import "../../../../cmd/obit-gui/frontend/src/squircle.css";
import "./styles/docs.css";

export default {
  extends: DefaultTheme,
  Layout: () => h(DefaultTheme.Layout, null, { 'nav-bar-content-after': () => h(LanguageMenu) }),
} satisfies Theme;
