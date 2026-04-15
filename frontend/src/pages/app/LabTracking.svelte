<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { Search, Clock, CheckCircle, AlertCircle, Package, ChevronRight } from "lucide-svelte";

    interface LabOrder {
        id: number;
        invoice_no: string;
        lab_status: string;
        total_amount: number;
        final_total: number;
        created_at: string;
        customer_name: string;
        customer_phone: string;
    }

    interface Props {
        orders?: LabOrder[];
        status_filter?: string;
        search_query?: string;
    }

    let { orders = [], status_filter = "all", search_query = "" }: Props = $props();
    
    const safeOrders = orders ?? [];

    const statusOptions = [
        { value: "all", label: "Semua Order", color: "slate" },
        { value: "pending", label: "Menunggu Lab", color: "yellow" },
        { value: "in_progress", label: "Proses Lab", color: "blue" },
        { value: "quality_check", label: "Cek Kualitas", color: "purple" },
        { value: "ready", label: "Siap Ambil", color: "green" },
    ];

    function getStatusBadgeClass(status: string): string {
        const statusClasses: Record<string, string> = {
            pending: "bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400",
            in_progress: "bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-400",
            quality_check: "bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-400",
            ready: "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400",
        };
        return statusClasses[status] || statusClasses.pending;
    }

    function getStatusIcon(status: string) {
        const icons: Record<string, any> = {
            pending: Clock,
            in_progress: Package,
            quality_check: AlertCircle,
            ready: CheckCircle,
        };
        return icons[status] || Clock;
    }

    function formatDate(dateString: string): string {
        const date = new Date(dateString);
        return date.toLocaleDateString("id-ID", {
            day: "numeric",
            month: "short",
            year: "numeric",
            hour: "2-digit",
            minute: "2-digit",
        });
    }

    function formatRupiah(amount: number): string {
        return new Intl.NumberFormat("id-ID", {
            style: "currency",
            currency: "IDR",
            minimumFractionDigits: 0,
        }).format(amount);
    }
</script>

<svelte:head>
    <title>Lab Tracking - OpticFlow</title>
</svelte:head>

<div class="min-h-screen bg-gray-50 dark:bg-slate-900">
    <!-- Header -->
    <div class="bg-white dark:bg-slate-800 border-b border-gray-200 dark:border-slate-700">
        <div class="px-6 py-4">
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Lab Tracking</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-slate-400">
                Lacak status order lab optik Anda
            </p>
        </div>
    </div>

    <div class="p-6">
        <!-- Status Filter Tabs -->
        <div class="mb-6">
            <div class="flex gap-2 overflow-x-auto pb-2">
                {#each statusOptions as option}
                    <a
                        href="/app/lab?status={option.value}&q={search_query}"
                        class="inline-flex items-center px-4 py-2 rounded-xl text-sm font-medium whitespace-nowrap transition-colors {status_filter === option.value
                            ? 'bg-teal-600 text-white'
                            : 'bg-white dark:bg-slate-800 text-gray-700 dark:text-slate-300 hover:bg-gray-50 dark:hover:bg-slate-700 border border-gray-200 dark:border-slate-700'}"
                    >
                        {option.label}
                    </a>
                {/each}
            </div>
        </div>

        <!-- Search Bar -->
        <div class="mb-6">
            <form action="/app/lab" method="GET" class="relative">
                <input
                    type="hidden"
                    name="status"
                    value={status_filter}
                />
                <Search
                    class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400 dark:text-slate-500"
                />
                <input
                    type="text"
                    name="q"
                    value={search_query}
                    placeholder="Cari berdasarkan nomor invoice atau nama pelanggan..."
                    class="w-full pl-10 pr-4 py-3 rounded-xl border border-gray-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-teal-500 focus:border-transparent"
                />
            </form>
        </div>

        <!-- Orders List -->
        {#if safeOrders.length === 0}
            <div class="text-center py-12">
                <Package class="w-16 h-16 mx-auto text-gray-300 dark:text-slate-600 mb-4" />
                <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">
                    Tidak ada order lab
                </h3>
                <p class="text-gray-500 dark:text-slate-400">
                    Belum ada order lab dengan filter yang dipilih
                </p>
            </div>
        {:else}
            <div class="grid gap-4">
                {#each safeOrders as order}
                    {@const StatusIcon = getStatusIcon(order.lab_status)}
                    <a
                        href="/app/lab/{order.id}"
                        class="block bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-5 hover:shadow-lg hover:border-teal-300 dark:hover:border-teal-700 transition-all group"
                    >
                        <div class="flex items-start justify-between">
                            <div class="flex-1">
                                <div class="flex items-center gap-3 mb-2">
                                    <span class="inline-flex items-center px-2.5 py-1 rounded-lg text-xs font-medium {getStatusBadgeClass(order.lab_status)}">
                                        <StatusIcon class="w-3.5 h-3.5 mr-1.5" />
                                        {order.lab_status === 'pending' && 'Menunggu Lab'}
                                        {order.lab_status === 'in_progress' && 'Proses Lab'}
                                        {order.lab_status === 'quality_check' && 'Cek Kualitas'}
                                        {order.lab_status === 'ready' && 'Siap Ambil'}
                                    </span>
                                    <span class="text-sm text-gray-500 dark:text-slate-400">
                                        {formatDate(order.created_at)}
                                    </span>
                                </div>
                                <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-1">
                                    {order.invoice_no}
                                </h3>
                                <p class="text-sm text-gray-600 dark:text-slate-400 mb-2">
                                    {order.customer_name || 'Pelanggan Umum'}
                                    {#if order.customer_phone}
                                        <span class="text-gray-400 dark:text-slate-500"> • {order.customer_phone}</span>
                                    {/if}
                                </p>
                                <p class="text-base font-semibold text-teal-600 dark:text-teal-400">
                                    {formatRupiah(order.final_total)}
                                </p>
                            </div>
                            <ChevronRight
                                class="w-5 h-5 text-gray-400 dark:text-slate-500 group-hover:text-teal-600 dark:group-hover:text-teal-400 transition-colors"
                            />
                        </div>
                    </a>
                {/each}
            </div>
        {/if}
    </div>
</div>
