<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { router } from "@inertiajs/svelte";
    import { ArrowLeft, Clock, Package, CheckCircle, AlertCircle, User, Phone, Mail, MapPin, Calendar, DollarSign } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";

    interface Props {
        order: LabOrderDetail;
    }

    interface LabOrderDetail {
        id: number;
        invoice_no: string;
        customer_id: number;
        total_amount: number;
        discount: number;
        final_total: number;
        dp_amount: number;
        payment_status: string;
        payment_method: string;
        lab_status: string;
        notes: string;
        created_at: string;
        updated_at: string;
        customer_name: string;
        customer_phone: string;
        customer_email: string;
        customer_address: string;
        items: OrderItem[];
    }

    interface OrderItem {
        id: number;
        type: string;
        name: string;
        variant: string;
        quantity: number;
        price: number;
    }

    let { order }: Props = $props();

    let isUpdating = $state(false);

    const statusFlow = [
        { value: "pending", label: "Menunggu Lab", icon: Clock },
        { value: "in_progress", label: "Proses Lab", icon: Package },
        { value: "quality_check", label: "Cek Kualitas", icon: AlertCircle },
        { value: "ready", label: "Siap Ambil", icon: CheckCircle },
    ];

    function getCurrentStatusIndex(): number {
        return statusFlow.findIndex(s => s.value === order.lab_status);
    }

    function canAdvance(): boolean {
        return getCurrentStatusIndex() < statusFlow.length - 1;
    }

    function getStatusBadgeClass(status: string): string {
        const classes: Record<string, string> = {
            pending: "bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400",
            in_progress: "bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-400",
            quality_check: "bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-400",
            ready: "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400",
        };
        return classes[status] || classes.pending;
    }

    function formatDate(dateString: string): string {
        const date = new Date(dateString);
        return date.toLocaleDateString("id-ID", {
            weekday: "long",
            day: "numeric",
            month: "long",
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

    function formatItemType(type: string): string {
        const types: Record<string, string> = {
            frame: "Frame",
            lens: "Lensa",
            service: "Layanan",
        };
        return types[type] || type;
    }

    async function advanceStatus() {
        if (!canAdvance() || isUpdating) return;

        isUpdating = true;
        try {
            const currentIndex = getCurrentStatusIndex();
            const nextStatus = statusFlow[currentIndex + 1].value;

            const response = await fetch("/app/lab/advance-status", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify({
                    order_id: order.id,
                    action: "set",
                    status: nextStatus,
                }),
            });

            if (response.ok) {
                const result = await response.json();
                order.lab_status = result.status;
                
                // Show success message
                alert(`Status berhasil diubah ke ${statusFlow[currentIndex + 1].label}`);
            } else {
                const error = await response.json();
                alert(`Gagal mengubah status: ${error.message}`);
            }
        } catch (e) {
            console.error("Failed to advance status:", e);
            alert("Terjadi kesalahan saat mengubah status");
        } finally {
            isUpdating = false;
        }
    }
</script>

<svelte:head>
    <title>{order.invoice_no} - Lab Tracking | OpticFlow</title>
</svelte:head>

<div class="min-h-screen bg-gray-50 dark:bg-slate-900">
    <!-- Header dengan Back Button -->
    <div class="bg-white dark:bg-slate-800 border-b border-gray-200 dark:border-slate-700">
        <div class="px-6 py-4">
            <a
                href="/app/lab"
                class="inline-flex items-center text-sm text-gray-600 dark:text-slate-400 hover:text-teal-600 dark:hover:text-teal-400 mb-3"
            >
                <ArrowLeft class="w-4 h-4 mr-1" />
                Kembali ke Lab Tracking
            </a>
            <div class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
                        {order.invoice_no}
                    </h1>
                    <p class="text-sm text-gray-500 dark:text-slate-400 mt-1">
                        Detail Order Lab
                    </p>
                </div>
                {#if canAdvance()}
                    <button
                        onclick={advanceStatus}
                        disabled={isUpdating}
                        class="inline-flex items-center px-4 py-2 bg-teal-600 hover:bg-teal-700 disabled:bg-teal-400 text-white rounded-xl text-sm font-medium transition-colors"
                    >
                        {isUpdating ? "Memproses..." : "Lanjutkan Status"}
                    </button>
                {/if}
            </div>
        </div>
    </div>

    <div class="p-6 max-w-6xl mx-auto">
        <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
            <!-- Status Progress -->
            <div class="lg:col-span-3">
                <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6">
                    <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                        Status Lab
                    </h2>
                    <div class="flex items-center justify-between">
                        {#each statusFlow as status, index}
                            {@const StatusIcon = status.icon}
                            {@const isActive = index <= getCurrentStatusIndex()}
                            {@const isCurrent = index === getCurrentStatusIndex()}
                            <div class="flex-1 flex items-center">
                                <div class="flex flex-col items-center">
                                    <div
                                        class="w-12 h-12 rounded-full flex items-center justify-center transition-colors {isActive
                                            ? 'bg-teal-600 text-white'
                                            : 'bg-gray-200 dark:bg-slate-700 text-gray-400 dark:text-slate-500'}"
                                    >
                                        <StatusIcon class="w-6 h-6" />
                                    </div>
                                    <span class="text-xs font-medium mt-2 text-center {isActive
                                        ? 'text-teal-600 dark:text-teal-400'
                                        : 'text-gray-500 dark:text-slate-500'}">
                                        {status.label}
                                    </span>
                                </div>
                                {#if index < statusFlow.length - 1}
                                    <div class="flex-1 h-1 mx-4 {index < getCurrentStatusIndex()
                                        ? 'bg-teal-600'
                                        : 'bg-gray-200 dark:bg-slate-700'}" />
                                {/if}
                            </div>
                        {/each}
                    </div>
                </div>
            </div>

            <!-- Customer Info -->
            <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6">
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center">
                    <User class="w-5 h-5 mr-2" />
                    Informasi Pelanggan
                </h2>
                <div class="space-y-3">
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Nama</p>
                        <p class="text-base font-medium text-gray-900 dark:text-white">
                            {order.customer_name || 'Pelanggan Umum'}
                        </p>
                    </div>
                    {#if order.customer_phone}
                        <div>
                            <p class="text-sm text-gray-500 dark:text-slate-400">Telepon</p>
                            <p class="text-base font-medium text-gray-900 dark:text-white flex items-center">
                                <Phone class="w-4 h-4 mr-1.5" />
                                {order.customer_phone}
                            </p>
                        </div>
                    {/if}
                    {#if order.customer_email}
                        <div>
                            <p class="text-sm text-gray-500 dark:text-slate-400">Email</p>
                            <p class="text-base font-medium text-gray-900 dark:text-white flex items-center">
                                <Mail class="w-4 h-4 mr-1.5" />
                                {order.customer_email}
                            </p>
                        </div>
                    {/if}
                    {#if order.customer_address}
                        <div>
                            <p class="text-sm text-gray-500 dark:text-slate-400">Alamat</p>
                            <p class="text-base font-medium text-gray-900 dark:text-white flex items-center">
                                <MapPin class="w-4 h-4 mr-1.5" />
                                {order.customer_address}
                            </p>
                        </div>
                    {/if}
                </div>
            </div>

            <!-- Order Info -->
            <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6">
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center">
                    <Calendar class="w-5 h-5 mr-2" />
                    Informasi Order
                </h2>
                <div class="space-y-3">
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Tanggal Order</p>
                        <p class="text-base font-medium text-gray-900 dark:text-white">
                            {formatDate(order.created_at)}
                        </p>
                    </div>
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Status Pembayaran</p>
                        <p class="text-base font-medium capitalize text-gray-900 dark:text-white">
                            {order.payment_status}
                        </p>
                    </div>
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Metode Pembayaran</p>
                        <p class="text-base font-medium capitalize text-gray-900 dark:text-white">
                            {order.payment_method}
                        </p>
                    </div>
                    {#if order.dp_amount > 0}
                        <div>
                            <p class="text-sm text-gray-500 dark:text-slate-400">Uang Muka</p>
                            <p class="text-base font-medium text-gray-900 dark:text-white flex items-center">
                                <DollarSign class="w-4 h-4 mr-1" />
                                {formatRupiah(order.dp_amount)}
                            </p>
                        </div>
                    {/if}
                </div>
            </div>

            <!-- Order Items -->
            <div class="lg:col-span-3">
                <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6">
                    <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                        Item Order
                    </h2>
                    <div class="overflow-x-auto">
                        <table class="w-full">
                            <thead>
                                <tr class="border-b border-gray-200 dark:border-slate-700">
                                    <th class="text-left py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Item
                                    </th>
                                    <th class="text-left py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Tipe
                                    </th>
                                    <th class="text-left py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Varian
                                    </th>
                                    <th class="text-right py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Qty
                                    </th>
                                    <th class="text-right py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Harga
                                    </th>
                                    <th class="text-right py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Subtotal
                                    </th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each order.items as item}
                                    <tr class="border-b border-gray-100 dark:border-slate-700/50">
                                        <td class="py-3 px-4 text-sm font-medium text-gray-900 dark:text-white">
                                            {item.name}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400">
                                            {formatItemType(item.type)}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400">
                                            {item.variant || '-'}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400 text-right">
                                            {item.quantity}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400 text-right">
                                            {formatRupiah(item.price)}
                                        </td>
                                        <td class="py-3 px-4 text-sm font-semibold text-gray-900 dark:text-white text-right">
                                            {formatRupiah(item.price * item.quantity)}
                                        </td>
                                    </tr>
                                {/each}
                            </tbody>
                            <tfoot>
                                <tr>
                                    <td colspan="4" class="pt-4 px-4 text-right text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Subtotal
                                    </td>
                                    <td class="pt-4 px-4 text-right text-sm font-semibold text-gray-900 dark:text-white">
                                        {formatRupiah(order.total_amount)}
                                    </td>
                                </tr>
                                {#if order.discount > 0}
                                    <tr>
                                        <td colspan="4" class="pt-2 px-4 text-right text-sm font-medium text-gray-500 dark:text-slate-400">
                                            Diskon
                                        </td>
                                        <td class="pt-2 px-4 text-right text-sm font-semibold text-red-600 dark:text-red-400">
                                            -{formatRupiah(order.discount)}
                                        </td>
                                    </tr>
                                {/if}
                                <tr>
                                    <td colspan="4" class="pt-4 px-4 text-right text-base font-bold text-gray-900 dark:text-white">
                                        Total
                                    </td>
                                    <td class="pt-4 px-4 text-right text-base font-bold text-teal-600 dark:text-teal-400">
                                        {formatRupiah(order.final_total)}
                                    </td>
                                </tr>
                            </tfoot>
                        </table>
                    </div>
                </div>
            </div>

            <!-- Notes -->
            {#if order.notes}
                <div class="lg:col-span-3">
                    <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6">
                        <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">
                            Catatan
                        </h2>
                        <p class="text-gray-600 dark:text-slate-400 whitespace-pre-wrap">
                            {order.notes}
                        </p>
                    </div>
                </div>
            {/if}
        </div>
    </div>
</div>
