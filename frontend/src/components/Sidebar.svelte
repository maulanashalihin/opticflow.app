<script lang="ts">
    import { page, router } from "@inertiajs/svelte";
    import { createEventDispatcher } from "svelte";
    import DarkModeToggle from "./DarkModeToggle.svelte";
    import {
        ScanEye,
        Monitor,
        Users,
        LayoutGrid,
        ListTodo,
        LogOut,
        ChevronsLeft,
        ChevronsRight,
        Glasses,
        Aperture,
        X,
    } from "lucide-svelte";

    interface User {
        id: number;
        email: string;
        name: string;
        avatar: string;
        role: string;
        email_verified: boolean;
    }

    const dispatch = createEventDispatcher<{
        close: void;
    }>();

    let collapsed = $state(false);

    const navItems = [
        { href: "/app/dashboard", label: "Dashboard", icon: LayoutGrid },
        { href: "/app/pos", label: "Kasir (POS)", icon: Monitor },
        { href: "/app/patients", label: "Data Pasien", icon: Users },
        { href: "/app/frames", label: "Data Frame", icon: Glasses },
        { href: "/app/lenses", label: "Data Lensa", icon: Aperture },
        { href: "/app/lab", label: "Pesanan Lab", icon: ListTodo },
    ];

    function isActive(href: string): boolean {
        const url = page.url as string;
        return url.startsWith(href);
    }

    function handleLogout() {
        router.post("/logout");
    }

    function toggleSidebar() {
        collapsed = !collapsed;
    }

    function handleNavClick() {
        dispatch('close');
    }

    let user = $derived(page.props.user as User | undefined);
</script>

<aside
    class="h-full flex flex-col justify-between bg-white dark:bg-slate-900 border-r border-slate-200 dark:border-slate-800 transition-all duration-300 z-10 {collapsed
        ? 'w-[73px]'
        : 'w-64'}"
>
    <div>
        <!-- Logo -->
        <div
            class="h-16 flex items-center {collapsed
                ? 'justify-center'
                : 'justify-start px-6'} border-b border-slate-100 dark:border-slate-800"
        >
            <div
                class="w-8 h-8 bg-gradient-to-br from-teal-500 to-teal-600 rounded-lg flex items-center justify-center text-white shadow-md shadow-teal-500/20 shrink-0"
            >
                <ScanEye class="w-5 h-5" />
            </div>
            {#if !collapsed}
                <span
                    class="font-bold text-xl text-slate-900 dark:text-white ml-3 tracking-tight"
                    >Opti<span class="text-teal-500">Flow</span></span
                >
            {/if}
        </div>

        <!-- Toggle Button -->
        <div
            class="flex {collapsed
                ? 'justify-center'
                : 'justify-end px-3'} pt-3"
        >
            <button
                onclick={toggleSidebar}
                class="p-1.5 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            >
                {#if collapsed}
                    <ChevronsRight class="w-4 h-4" />
                {:else}
                    <ChevronsLeft class="w-4 h-4" />
                {/if}
            </button>
        </div>

        <!-- Navigation -->
        <nav class="px-3 space-y-1 mt-2">
            {#each navItems as item}
                {@const Icon = item.icon}
                {@const active = isActive(item.href)}
                <a
                    href={item.href}
                    onclick={handleNavClick}
                    class="flex items-center gap-3 px-3 py-3 rounded-xl transition group {active
                        ? 'bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-semibold border border-teal-500/20'
                        : 'text-slate-500 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-white font-medium'}"
                >
                    <Icon
                        class="w-5 h-5 shrink-0 {active
                            ? 'text-teal-600 dark:text-teal-400'
                            : 'group-hover:text-teal-600 dark:group-hover:text-teal-400 transition-colors'}"
                    />
                    {#if !collapsed}
                        <span class="text-sm">{item.label}</span>
                    {/if}
                    {#if active && !collapsed}
                        <div class="ml-auto w-1.5 h-1.5 rounded-full bg-teal-500"></div>
                    {/if}
                </a>
            {/each}
        </nav>
    </div>

    <div class="border-t border-slate-100 dark:border-slate-800">
        <!-- Dark Mode Toggle -->
        <div
            class="px-3 py-3 {collapsed
                ? 'flex justify-center'
                : ''}"
        >
            {#if collapsed}
                <DarkModeToggle />
            {:else}
                <div
                    class="flex items-center justify-between px-4 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700/50"
                >
                    <div class="flex items-center gap-3">
                        <div
                            class="w-7 h-7 rounded-lg bg-purple-500/10 flex items-center justify-center"
                        >
                            <svg
                                class="w-3.5 h-3.5 text-purple-400"
                                fill="none"
                                stroke="currentColor"
                                viewBox="0 0 24 24"
                            >
                                <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    stroke-width="2"
                                    d="M12 3v2.25m6.364.379l-1.591 1.591M20.25 10.5H18M7.757 14.743l-1.59 1.59M6 10.5H3.75m4.007-4.243l-1.59-1.59M15.75 18.75a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0z"
                                />
                            </svg>
                        </div>
                        <span
                            class="text-sm font-medium text-slate-700 dark:text-slate-300"
                            >Dark Mode</span
                        >
                    </div>
                    <DarkModeToggle />
                </div>
            {/if}
        </div>

        <!-- User Profile & Logout -->
        {#if user && user.id}
            <div class="p-3 border-t border-slate-100 dark:border-slate-800">
                <div
                    class="flex items-center gap-3"
                >
                    <div
                        class="w-9 h-9 rounded-full bg-gradient-to-br from-teal-500 to-teal-600 flex items-center justify-center text-white font-bold text-sm shrink-0"
                    >
                        {user.name?.charAt(0)?.toUpperCase() || "U"}
                    </div>
                    {#if !collapsed}
                        <div class="flex-1 min-w-0">
                            <p
                                class="text-sm font-semibold text-slate-900 dark:text-white leading-none truncate"
                            >
                                {user.name}
                            </p>
                            <p
                                class="text-xs text-slate-500 dark:text-slate-400 mt-1 truncate"
                            >
                                {user.role || "Member"}
                            </p>
                        </div>
                        <button
                            onclick={handleLogout}
                            class="text-slate-400 hover:text-red-500 transition p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800"
                            aria-label="Logout"
                            title="Logout"
                        >
                            <LogOut class="w-4 h-4" />
                        </button>
                    {:else}
                        <button
                            onclick={handleLogout}
                            class="text-slate-400 hover:text-red-500 transition p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800"
                            aria-label="Logout"
                        >
                            <LogOut class="w-4 h-4" />
                        </button>
                    {/if}
                </div>
            </div>
        {/if}
    </div>
</aside>