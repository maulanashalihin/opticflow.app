<script lang="ts">
    import Sidebar from "../components/Sidebar.svelte";
    import BillingPanel from "../components/BillingPanel.svelte";
    import { Lock, ArrowRight, Menu } from "lucide-svelte";

    interface Props {
        children?: any;
        view_only?: boolean;
        trial_days_remaining?: number;
        show_billing_panel?: boolean;
    }

    let { children, view_only = false, trial_days_remaining = 0, show_billing_panel = false }: Props = $props();
    
    let mobileMenuOpen = $state(false);
    
    function toggleMobileMenu() {
        mobileMenuOpen = !mobileMenuOpen;
    }
    
    function closeMobileMenu() {
        mobileMenuOpen = false;
    }
</script>

<div
    class="bg-slate-50 dark:bg-slate-900 text-slate-800 dark:text-slate-200 font-sans h-screen flex overflow-hidden antialiased selection:bg-teal-100 selection:text-teal-900 dark:selection:bg-teal-900 dark:selection:text-teal-100"
>
    {#if mobileMenuOpen}
        <div 
            class="fixed inset-0 bg-black/50 z-40 lg:hidden"
            onclick={closeMobileMenu}
        ></div>
    {/if}

    <div class="lg:block {mobileMenuOpen ? 'fixed inset-y-0 left-0 z-50 lg:static' : 'hidden lg:block'}">
        <Sidebar on:close={closeMobileMenu} />
    </div>

    <main
        class="flex-1 flex flex-col h-full overflow-y-auto bg-slate-50 dark:bg-slate-900"
    >
        <header class="lg:hidden bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 px-4 py-3 flex items-center justify-between sticky top-0 z-30">
            <button
                onclick={toggleMobileMenu}
                class="p-2 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
                aria-label="Toggle menu"
            >
                <Menu class="w-6 h-6" />
            </button>
            <h1 class="text-lg font-bold text-slate-900 dark:text-white">OpticFlow</h1>
            <div class="w-10"></div>
        </header>

        {#if view_only}
            <div class="bg-amber-500/10 border-b border-amber-500/20 px-6 py-3">
                <div class="max-w-5xl mx-auto flex items-center justify-between">
                    <div class="flex items-center gap-3">
                        <Lock class="w-5 h-5 text-amber-600 dark:text-amber-400" />
                        <span class="text-sm text-amber-800 dark:text-amber-200">
                            Mode Lihat Saja - 
                            {#if trial_days_remaining > 0}
                                Trial berakhir dalam {trial_days_remaining} hari
                            {:else}
                                Trial Anda telah berakhir
                            {/if}
                        </span>
                    </div>
                    <a 
                        href="/buy" 
                        class="text-sm font-medium text-amber-700 dark:text-amber-300 hover:text-amber-800 dark:hover:text-amber-200 flex items-center gap-1"
                    >
                        Upgrade Sekarang
                        <ArrowRight class="w-4 h-4" />
                    </a>
                </div>
            </div>
        {/if}
        {@render children()}
    </main>

    {#if show_billing_panel}
        <div class="hidden lg:flex">
            <BillingPanel />
        </div>
    {/if}
</div>
