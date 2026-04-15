import { createInertiaApp } from "@inertiajs/svelte";
import { mount } from "svelte";
import AppLayout from "./layouts/AppLayout.svelte";
import PublicLayout from "./layouts/PublicLayout.svelte";

createInertiaApp({
    resolve: (name) => {
        const pages = import.meta.glob("./pages/**/*.svelte", {
            eager: true,
        });
        const page = pages[`./pages/${name}.svelte`];

        if (!page) {
            console.error(`Page not found: ${name}`);
            return null;
        }

        const layout = name.startsWith("auth/") ? PublicLayout : AppLayout;
        
        const layoutProps = name === "app/Pos" ? { show_billing_panel: true } : {};
        
        return {
            default: page.default,
            layout,
            layoutProps,
        };
    },
    setup({ el, App, props }) {
        mount(App, { target: el, props });
    },
});