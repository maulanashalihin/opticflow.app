<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import { AlertTriangle, AlertCircle, Package, Eye, Glasses } from "lucide-svelte";

    interface StockAlert {
        id: number;
        type: string;
        name: string;
        brand: string;
        model: string;
        stock: number;
        threshold: number;
        status: string;
    }

    interface Props {
        alerts?: StockAlert[];
        filterType?: string;
    }

    let { alerts = [], filterType = "all" }: Props = $props();

    let activeFilter = $state(filterType);

    function handleFilter(type: string) {
        activeFilter = type;
        router.visit(`/app/stock-alerts?type=${type}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function getStatusIcon(alert: StockAlert) {
        if (alert.status === "critical") {
            return AlertCircle;
        }
        return AlertTriangle;
    }

    function getStatusColor(alert: StockAlert) {
        if (alert.status === "critical") {
            return "red";
        }
        return "yellow";
    }

    function getProductIcon(alert: StockAlert) {
        if (alert.type === "frame") {
            return Glasses;
        }
        return Eye;
    }
</script>

<div class="relative min-h-screen bg-white dark:bg-slate-950">
    <!-- Background Effects -->
    <div class="fixed inset-0 overflow-hidden pointer-events-none">
        <div
            class="absolute top-0 -left-4 w-96 h-96 bg-red-500/10 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob"
        ></div>
        <div
            class="absolute top-0 -right-4 w-96 h-96 bg-orange-500/10 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob animation-delay-2000"
        ></div>
    </div>

    <!-- Page Header -->
    <div
        class="relative pt-8 pb-12 px-6 border-b border-slate-200 dark:border-slate-800/50 bg-white/50 dark:bg-slate-950/50 backdrop-blur-xl"
    >
        <div class="max-w-7xl mx-auto">
            <div class="flex items-center justify-between mb-2">
                <h1 class="text-3xl font-bold text-slate-900 dark:text-white">Stock Alerts</h1>
                <div class="flex items-center gap-2">
                    <span class="text-sm text-slate-600 dark:text-slate-400">Filter:</span>
                    <button
                        class="px-3 py-1.5 text-sm rounded-lg transition-colors {activeFilter === 'all' ? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900' : 'text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800'}"
                        onclick={() => handleFilter("all")}
                    >
                        All
                    </button>
                    <button
                        class="px-3 py-1.5 text-sm rounded-lg transition-colors {activeFilter === 'frames' ? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900' : 'text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800'}"
                        onclick={() => handleFilter("frames")}
                    >
                        Frames
                    </button>
                    <button
                        class="px-3 py-1.5 text-sm rounded-lg transition-colors {activeFilter === 'lenses' ? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900' : 'text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800'}"
                        onclick={() => handleFilter("lenses")}
                    >
                        Lenses
                    </button>
                </div>
            </div>
            <p class="text-slate-600 dark:text-slate-400">Monitor low stock items and prevent inventory shortages</p>
        </div>
    </div>

    <!-- Content Area -->
    <div class="relative max-w-7xl mx-auto px-6 py-12">
        {#if alerts.length === 0}
            <!-- Empty State -->
            <div
                class="bg-white/50 dark:bg-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-12 text-center"
                in:fly={{ y: 20, duration: 600 }}
            >
                <div class="w-16 h-16 rounded-full bg-teal-500/10 flex items-center justify-center mx-auto mb-4">
                    <Package class="w-8 h-8 text-teal-400" />
                </div>
                <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">All Stock Levels Good</h3>
                <p class="text-slate-600 dark:text-slate-400">No items currently below threshold levels</p>
            </div>
        {:else}
            <!-- Alert List -->
            <div class="space-y-4">
                {#each alerts as alert, index}
                    <div
                        class="bg-white/50 dark:bg-slate-900/50 rounded-xl border border-slate-200 dark:border-slate-800 p-6 transition-all hover:shadow-lg"
                        in:fly={{ y: 20, duration: 400, delay: index * 50 }}
                    >
                        <div class="flex items-center justify-between">
                            <div class="flex items-center gap-4">
                                <div
                                    class="w-12 h-12 rounded-xl flex items-center justify-center {alert.status === 'critical' ? 'bg-red-500/10' : 'bg-yellow-500/10'}"
                                >
                                    {#if alert.type === "frame"}
                                        <Glasses
                                            class="w-6 h-6 {alert.status === 'critical' ? 'text-red-400' : 'text-yellow-400'}"
                                        />
                                    {:else}
                                        <Eye
                                            class="w-6 h-6 {alert.status === 'critical' ? 'text-red-400' : 'text-yellow-400'}"
                                        />
                                        />
                                    {/if}
                                </div>
                                <div>
                                    <div class="flex items-center gap-2 mb-1">
                                        <h3 class="font-semibold text-slate-900 dark:text-white">{alert.name}</h3>
                                        {#if alert.status === "critical"}
                                            <AlertCircle class="w-4 h-4 text-red-400" />
                                        {:else}
                                            <AlertTriangle class="w-4 h-4 text-yellow-400" />
                                        {/if}
                                    </div>
                                    <div class="flex items-center gap-3 text-sm text-slate-600 dark:text-slate-400">
                                        <span>Type: {alert.type === "frame" ? "Frame" : "Lens"}</span>
                                        <span>•</span>
                                        <span>Threshold: {alert.threshold}</span>
                                    </div>
                                </div>
                            </div>
                            <div class="text-right">
                                <div
                                    class="text-2xl font-bold mb-1"
                                    class:text-red-500={alert.status === "critical"}
                                    class:text-yellow-500={alert.status === "low"}
                                >
                                    {alert.stock}
                                </div>
                                <div class="text-sm text-slate-600 dark:text-slate-400">in stock</div>
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</div>
