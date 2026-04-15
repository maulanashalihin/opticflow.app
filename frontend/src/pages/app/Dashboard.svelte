<script lang="ts">
    import { fly } from "svelte/transition";
    import { onMount } from "svelte";
    import { Chart, registerables } from "chart.js";

    Chart.register(...registerables);

    interface User {
        id: number;
        email: string;
        name: string;
        avatar: string;
        role: string;
        email_verified: boolean;
    }

    interface DashboardMetrics {
        today_revenue: number;
        weekly_revenue: number;
        total_orders: number;
        customer_count: number;
        monthly_revenue: number;
        pending_orders: number;
        completed_orders: number;
    }

    interface SalesTrendItem {
        date: string;
        revenue: number;
        orders: number;
    }

    interface TopProduct {
        id: number;
        name: string;
        type: string;
        quantity_sold: number;
        revenue: number;
    }

    interface CustomerRepeatRate {
        new_customers: number;
        returning_customers: number;
        total_orders: number;
    }

    interface Props {
        user?: User;
        success?: string;
        error?: string;
    }

    let { user, success, error }: Props = $props();

    // State
    let metrics: DashboardMetrics | null = null;
    let salesTrend: SalesTrendItem[] = [];
    let topProducts: TopProduct[] = [];
    let customerRepeatRate: CustomerRepeatRate | null = null;
    let alertCount: number = 0;
    let loading = true;

    // Chart refs
    let salesTrendChartCanvas: HTMLCanvasElement;
    let topProductsChartCanvas: HTMLCanvasElement;
    let customerRateChartCanvas: HTMLCanvasElement;

    let salesTrendChart: Chart | null = null;
    let topProductsChart: Chart | null = null;
    let customerRateChart: Chart | null = null;

    // Format currency
    function formatCurrency(amount: number): string {
        return new Intl.NumberFormat("id-ID", {
            style: "currency",
            currency: "IDR",
            minimumFractionDigits: 0,
        }).format(amount);
    }

    // Format date
    function formatDate(dateStr: string): string {
        const date = new Date(dateStr);
        return date.toLocaleDateString("id-ID", { day: "numeric", month: "short" });
    }

    // Fetch analytics data
    async function loadAnalytics() {
        try {
            const [metricsRes, trendRes, productsRes, rateRes, alertRes] = await Promise.all([
                fetch("/app/api/analytics/metrics"),
                fetch("/app/api/analytics/sales-trend?days=7"),
                fetch("/app/api/analytics/top-products?limit=5"),
                fetch("/app/api/analytics/customer-repeat-rate"),
                fetch("/app/api/alerts/count"),
            ]);

            // Log any failed requests for debugging
            if (!metricsRes.ok) console.warn("Failed to fetch metrics:", metricsRes.status, metricsRes.statusText);
            if (!trendRes.ok) console.warn("Failed to fetch sales trend:", trendRes.status, trendRes.statusText);
            if (!productsRes.ok) console.warn("Failed to fetch top products:", productsRes.status, productsRes.statusText);
            if (!rateRes.ok) console.warn("Failed to fetch customer repeat rate:", rateRes.status, rateRes.statusText);
            if (!alertRes.ok) console.warn("Failed to fetch alerts:", alertRes.status, alertRes.statusText);

            if (metricsRes.ok) metrics = await metricsRes.json();
            if (trendRes.ok) salesTrend = await trendRes.json();
            if (productsRes.ok) topProducts = await productsRes.json();
            if (rateRes.ok) customerRepeatRate = await rateRes.json();
            if (alertRes.ok) {
                const alertData = await alertRes.json();
                alertCount = alertData.count;
            }
        } catch (err) {
            console.error("Failed to load analytics:", err);
        } finally {
            loading = false;
        }
    }

    // Create charts
    function createSalesTrendChart() {
        if (salesTrendChart) salesTrendChart.destroy();

        const ctx = salesTrendChartCanvas.getContext("2d");
        if (!ctx) return;

        const gradient = ctx.createLinearGradient(0, 0, 0, 400);
        gradient.addColorStop(0, "rgba(20, 184, 166, 0.3)");
        gradient.addColorStop(1, "rgba(20, 184, 166, 0)");

        salesTrendChart = new Chart(ctx, {
            type: "line",
            data: {
                labels: salesTrend.map((item) => formatDate(item.date)),
                datasets: [
                    {
                        label: "Revenue",
                        data: salesTrend.map((item) => item.revenue),
                        borderColor: "rgb(20, 184, 166)",
                        backgroundColor: gradient,
                        borderWidth: 2,
                        fill: true,
                        tension: 0.4,
                        pointRadius: 4,
                        pointHoverRadius: 6,
                        pointBackgroundColor: "rgb(20, 184, 166)",
                        pointBorderColor: "#fff",
                        pointBorderWidth: 2,
                    },
                ],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { display: false },
                    tooltip: {
                        backgroundColor: "rgba(15, 23, 42, 0.9)",
                        titleColor: "#fff",
                        bodyColor: "#fff",
                        padding: 12,
                        cornerRadius: 8,
                        displayColors: false,
                        callbacks: {
                            label: (context) => formatCurrency(context.parsed.y as number),
                        },
                    },
                },
                scales: {
                    x: {
                        grid: { display: false },
                        ticks: { color: "#64748b", font: { size: 11 } },
                    },
                    y: {
                        grid: { color: "rgba(148, 163, 184, 0.1)" },
                        ticks: {
                            color: "#64748b",
                            font: { size: 11 },
                            callback: (value) => formatCurrency(value as number),
                        },
                    },
                },
            },
        });
    }

    function createTopProductsChart() {
        if (topProductsChart) topProductsChart.destroy();

        const ctx = topProductsChartCanvas.getContext("2d");
        if (!ctx) return;

        topProductsChart = new Chart(ctx, {
            type: "bar",
            data: {
                labels: topProducts.map((p) => p.name.length > 20 ? p.name.substring(0, 20) + "..." : p.name),
                datasets: [
                    {
                        label: "Quantity Sold",
                        data: topProducts.map((p) => p.quantity_sold),
                        backgroundColor: [
                            "rgba(20, 184, 166, 0.8)",
                            "rgba(139, 92, 246, 0.8)",
                            "rgba(59, 130, 246, 0.8)",
                            "rgba(236, 72, 153, 0.8)",
                            "rgba(251, 146, 60, 0.8)",
                        ],
                        borderRadius: 8,
                        borderSkipped: false,
                    },
                ],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { display: false },
                    tooltip: {
                        backgroundColor: "rgba(15, 23, 42, 0.9)",
                        titleColor: "#fff",
                        bodyColor: "#fff",
                        padding: 12,
                        cornerRadius: 8,
                        displayColors: false,
                    },
                },
                scales: {
                    x: {
                        grid: { display: false },
                        ticks: { color: "#64748b", font: { size: 11 } },
                    },
                    y: {
                        grid: { color: "rgba(148, 163, 184, 0.1)" },
                        ticks: {
                            color: "#64748b",
                            font: { size: 11 },
                            precision: 0,
                        },
                    },
                },
            },
        });
    }

    function createCustomerRateChart() {
        if (customerRateChart || !customerRepeatRate) return;

        const ctx = customerRateChartCanvas.getContext("2d");
        if (!ctx) return;

        customerRateChart = new Chart(ctx, {
            type: "doughnut",
            data: {
                labels: ["New Customers", "Returning Customers"],
                datasets: [
                    {
                        data: [customerRepeatRate.new_customers, customerRepeatRate.returning_customers],
                        backgroundColor: ["rgba(59, 130, 246, 0.8)", "rgba(20, 184, 166, 0.8)"],
                        borderWidth: 0,
                        hoverOffset: 4,
                    },
                ],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                cutout: "70%",
                plugins: {
                    legend: {
                        position: "bottom",
                        labels: {
                            color: "#64748b",
                            font: { size: 12 },
                            padding: 20,
                            usePointStyle: true,
                        },
                    },
                    tooltip: {
                        backgroundColor: "rgba(15, 23, 42, 0.9)",
                        titleColor: "#fff",
                        bodyColor: "#fff",
                        padding: 12,
                        cornerRadius: 8,
                        displayColors: true,
                    },
                },
            },
        });
    }

    onMount(() => {
        loadAnalytics();
    });

    $effect(() => {
        if (!loading && salesTrend.length > 0 && salesTrendChartCanvas) {
            createSalesTrendChart();
        }
    });

    $effect(() => {
        if (!loading && topProducts.length > 0 && topProductsChartCanvas) {
            createTopProductsChart();
        }
    });

    $effect(() => {
        if (!loading && customerRepeatRate && customerRateChartCanvas) {
            createCustomerRateChart();
        }
    });
</script>

<div class="relative min-h-screen bg-white dark:bg-slate-950">
    <!-- Background Effects -->
    <div class="fixed inset-0 overflow-hidden pointer-events-none">
        <div
            class="absolute top-0 -left-4 w-96 h-96 bg-teal-500/10 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob"
        ></div>
        <div
            class="absolute top-0 -right-4 w-96 h-96 bg-teal-500/10 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-blob animation-delay-2000"
        ></div>
    </div>

    <!-- Page Header -->
    <div
        class="relative pt-8 pb-12 px-6 border-b border-slate-200 dark:border-slate-800/50 bg-white/50 dark:bg-slate-950/50 backdrop-blur-xl"
    >
        <div class="max-w-7xl mx-auto">
            <h1 class="text-3xl font-bold text-slate-900 dark:text-white mb-2">Dashboard</h1>
            <p class="text-slate-600 dark:text-slate-400">Welcome back, {user?.name || "Guest"}</p>
        </div>
    </div>

    <!-- Content Area -->
    <div class="relative max-w-7xl mx-auto px-6 py-12">
        {#if loading}
            <!-- Loading State -->
            <div class="flex items-center justify-center py-20">
                <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-teal-500"></div>
            </div>
        {:else}
            <!-- Metrics Grid -->
            <div class="grid md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
                <!-- Today's Revenue -->
                <div
                    class="bg-gradient-to-br from-white to-slate-50 dark:from-slate-900 dark:to-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                    in:fly={{ y: 20, duration: 600 }}
                >
                    <div class="flex items-center justify-between mb-4">
                        <div class="w-10 h-10 rounded-xl bg-teal-500/10 flex items-center justify-center">
                            <svg class="w-5 h-5 text-teal-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                            </svg>
                        </div>
                        <span class="text-xs font-medium text-teal-400 bg-teal-500/10 px-2 py-1 rounded-full">Today</span>
                    </div>
                    <div class="text-2xl font-bold text-slate-900 dark:text-white mb-1">
                        {metrics ? formatCurrency(metrics.today_revenue) : "-"}
                    </div>
                    <div class="text-sm text-slate-600 dark:text-slate-400">Today's Revenue</div>
                </div>

                <!-- Weekly Revenue -->
                <div
                    class="bg-gradient-to-br from-white to-slate-50 dark:from-slate-900 dark:to-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                    in:fly={{ y: 20, duration: 600, delay: 100 }}
                >
                    <div class="flex items-center justify-between mb-4">
                        <div class="w-10 h-10 rounded-xl bg-purple-500/10 flex items-center justify-center">
                            <svg class="w-5 h-5 text-purple-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                            </svg>
                        </div>
                        <span class="text-xs font-medium text-purple-400 bg-purple-500/10 px-2 py-1 rounded-full">7 Days</span>
                    </div>
                    <div class="text-2xl font-bold text-slate-900 dark:text-white mb-1">
                        {metrics ? formatCurrency(metrics.weekly_revenue) : "-"}
                    </div>
                    <div class="text-sm text-slate-600 dark:text-slate-400">Weekly Revenue</div>
                </div>

                <!-- Total Orders -->
                <div
                    class="bg-gradient-to-br from-white to-slate-50 dark:from-slate-900 dark:to-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                    in:fly={{ y: 20, duration: 600, delay: 200 }}
                >
                    <div class="flex items-center justify-between mb-4">
                        <div class="w-10 h-10 rounded-xl bg-blue-500/10 flex items-center justify-center">
                            <svg class="w-5 h-5 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 15H4L5 9z" />
                            </svg>
                        </div>
                        <span class="text-xs font-medium text-blue-400 bg-blue-500/10 px-2 py-1 rounded-full">All Time</span>
                    </div>
                    <div class="text-2xl font-bold text-slate-900 dark:text-white mb-1">
                        {metrics ? metrics.total_orders : "-"}
                    </div>
                    <div class="text-sm text-slate-600 dark:text-slate-400">Total Orders</div>
                </div>

                <!-- Customer Count -->
                <div
                    class="bg-gradient-to-br from-white to-slate-50 dark:from-slate-900 dark:to-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                    in:fly={{ y: 20, duration: 600, delay: 300 }}
                >
                    <div class="flex items-center justify-between mb-4">
                        <div class="w-10 h-10 rounded-xl bg-cyan-500/10 flex items-center justify-center">
                            <svg class="w-5 h-5 text-cyan-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                            </svg>
                        </div>
                        <span class="text-xs font-medium text-cyan-400 bg-cyan-500/10 px-2 py-1 rounded-full">Active</span>
                    </div>
                    <div class="text-2xl font-bold text-slate-900 dark:text-white mb-1">
                        {metrics ? metrics.customer_count : "-"}
                    </div>
                    <div class="text-sm text-slate-600 dark:text-slate-400">Total Customers</div>
                </div>

                <!-- Stock Alerts -->
                <a
                    href="/app/stock-alerts"
                    class="bg-gradient-to-br from-white to-slate-50 dark:from-slate-900 dark:to-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6 transition-all hover:shadow-lg hover:scale-105"
                    in:fly={{ y: 20, duration: 600, delay: 400 }}
                >
                    <div class="flex items-center justify-between mb-4">
                        <div class="w-10 h-10 rounded-xl flex items-center justify-center {alertCount > 0 ? 'bg-red-500/10' : 'bg-teal-500/10'}">
                            <svg class="w-5 h-5 {alertCount > 0 ? 'text-red-400' : 'text-teal-400'}" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                            </svg>
                        </div>
                        {#if alertCount > 0}
                            <span class="text-xs font-medium text-red-400 bg-red-500/10 px-2 py-1 rounded-full">Action Needed</span>
                        {:else}
                            <span class="text-xs font-medium text-teal-400 bg-teal-500/10 px-2 py-1 rounded-full">All Good</span>
                        {/if}
                    </div>
                    <div class="text-2xl font-bold mb-1" class:text-red-500={alertCount > 0} class:text-teal-500={alertCount === 0}>
                        {alertCount}
                    </div>
                    <div class="text-sm text-slate-600 dark:text-slate-400">Low Stock Alerts</div>
                </a>
            </div>

            <!-- Charts Grid -->
            <div class="grid lg:grid-cols-3 gap-6 mb-8">
                <!-- Sales Trend Chart -->
                <div
                    class="lg:col-span-2 bg-white/50 dark:bg-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                    in:fly={{ y: 20, duration: 600, delay: 400 }}
                >
                    <div class="flex items-center gap-3 mb-6">
                        <div class="w-10 h-10 rounded-xl bg-teal-500/10 flex items-center justify-center">
                            <svg class="w-5 h-5 text-teal-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
                            </svg>
                        </div>
                        <div>
                            <h3 class="text-lg font-semibold text-slate-900 dark:text-white">Sales Trend</h3>
                            <p class="text-sm text-slate-600 dark:text-slate-500">Last 7 days revenue</p>
                        </div>
                    </div>
                    <div class="h-72">
                        {#if salesTrend.length > 0}
                            <canvas bind:this={salesTrendChartCanvas}></canvas>
                        {:else}
                            <div class="flex items-center justify-center h-full text-slate-500">
                                No sales data available
                            </div>
                        {/if}
                    </div>
                </div>

                <!-- Customer Repeat Rate -->
                <div
                    class="bg-white/50 dark:bg-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                    in:fly={{ y: 20, duration: 600, delay: 500 }}
                >
                    <div class="flex items-center gap-3 mb-6">
                        <div class="w-10 h-10 rounded-xl bg-blue-500/10 flex items-center justify-center">
                            <svg class="w-5 h-5 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
                            </svg>
                        </div>
                        <div>
                            <h3 class="text-lg font-semibold text-slate-900 dark:text-white">Customer Retention</h3>
                            <p class="text-sm text-slate-600 dark:text-slate-500">New vs Returning</p>
                        </div>
                    </div>
                    <div class="h-48">
                        {#if customerRepeatRate}
                            <canvas bind:this={customerRateChartCanvas}></canvas>
                        {:else}
                            <div class="flex items-center justify-center h-full text-slate-500">
                                No customer data available
                            </div>
                        {/if}
                    </div>
                    {#if customerRepeatRate}
                        <div class="mt-4 grid grid-cols-2 gap-4">
                            <div class="text-center">
                                <div class="text-2xl font-bold text-blue-500">{customerRepeatRate.new_customers}</div>
                                <div class="text-xs text-slate-600 dark:text-slate-400">New</div>
                            </div>
                            <div class="text-center">
                                <div class="text-2xl font-bold text-teal-500">{customerRepeatRate.returning_customers}</div>
                                <div class="text-xs text-slate-600 dark:text-slate-400">Returning</div>
                            </div>
                        </div>
                    {/if}
                </div>
            </div>

            <!-- Top Products -->
            <div
                class="bg-white/50 dark:bg-slate-900/50 rounded-2xl border border-slate-200 dark:border-slate-800 p-6"
                in:fly={{ y: 20, duration: 600, delay: 600 }}
            >
                <div class="flex items-center gap-3 mb-6">
                    <div class="w-10 h-10 rounded-xl bg-purple-500/10 flex items-center justify-center">
                        <svg class="w-5 h-5 text-purple-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z" />
                        </svg>
                    </div>
                    <div>
                        <h3 class="text-lg font-semibold text-slate-900 dark:text-white">Top Selling Products</h3>
                        <p class="text-sm text-slate-600 dark:text-slate-500">Best performers by quantity</p>
                    </div>
                </div>
                <div class="h-64">
                    {#if topProducts.length > 0}
                        <canvas bind:this={topProductsChartCanvas}></canvas>
                    {:else}
                        <div class="flex items-center justify-center h-full text-slate-500">
                            No product data available
                        </div>
                    {/if}
                </div>
            </div>
        {/if}
    </div>
</div>
