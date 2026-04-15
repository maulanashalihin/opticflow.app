<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import {
        Bell,
        MessageCircle,
        Calendar,
        User,
        FileText,
        Shield,
        DollarSign,
        Filter,
        X,
        ChevronDown,
    } from "lucide-svelte";
    import { createWhatsAppLink } from "@/lib/utils/whatsapp";

    interface Reminder {
        id: number;
        customer_id: number;
        customer_name: string;
        customer_phone: string;
        reminder_type: "contact_lens" | "prescription" | "warranty" | "dp_reminder";
        due_date: string;
        last_purchase: string;
        invoice_no: string;
        days_until_due: number;
        is_overdue: boolean;
    }

    interface FilterOptions {
        type: string;
        sort_by: string;
        sort_order: string;
        include_past: boolean;
    }

    interface Props {
        reminders?: Reminder[];
        filter?: FilterOptions;
    }

    let { reminders = [], filter: initialFilter }: Props = $props();

    let currentFilter = $state<FilterOptions>(initialFilter ?? {
        type: "all",
        sort_by: "due_date",
        sort_order: "asc",
        include_past: false,
    });

    let showFilterModal = $state(false);

    function applyFilter() {
        const params = new URLSearchParams();
        if (currentFilter.type !== "all") {
            params.set("type", currentFilter.type);
        }
        if (currentFilter.sort_by !== "due_date") {
            params.set("sort_by", currentFilter.sort_by);
        }
        if (currentFilter.sort_order !== "asc") {
            params.set("sort_order", currentFilter.sort_order);
        }
        if (currentFilter.include_past) {
            params.set("include_past", "true");
        }

        const queryString = params.toString();
        router.visit(`/app/reminders${queryString ? "?" + queryString : ""}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function resetFilter() {
        currentFilter = {
            type: "all",
            sort_by: "due_date",
            sort_order: "asc",
            include_past: false,
        };
        router.visit("/app/reminders", {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function openWhatsApp(reminder: Reminder) {
        const message = generateReminderMessage(reminder);
        createWhatsAppLink(reminder.customer_phone, message);
        window.open(createWhatsAppLink(reminder.customer_phone, message), "_blank");
    }

    function generateReminderMessage(reminder: Reminder): string {
        const typeLabels = {
            contact_lens: "Pengingat Lens Kontak",
            prescription: "Pengingat Cek Resep",
            warranty: "Pengingat Garansi",
            dp_reminder: "Pengingat Pelunasan",
        };

        const typeLabel = typeLabels[reminder.reminder_type];

        if (reminder.reminder_type === "dp_reminder") {
            return `Halo ${reminder.customer_name}!

📋 ${typeLabel}

Order: ${reminder.invoice_no}
Tanggal: ${formatDate(reminder.last_purchase)}

Sudah 7 hari sejak order dengan DP. Silakan segera melakukan pelunasan.

Terima kasih!`;
        }

        if (reminder.reminder_type === "warranty") {
            return `Halo ${reminder.customer_name}!

📋 ${typeLabel}

Order: ${reminder.invoice_no}
Tanggal: ${formatDate(reminder.last_purchase)}

Sudah 6 bulan sejak pembelian frame. Bagaimana kepuasan Anda dengan produk kami?

Jika ada pertanyaan atau keluhan, silakan hubungi kami.

Terima kasih!`;
        }

        if (reminder.reminder_type === "prescription") {
            return `Halo ${reminder.customer_name}!

📋 ${typeLabel}

Tanggal Resep Terakhir: ${formatDate(reminder.last_purchase)}

Sudah 12 bulan sejak cek resep terakhir. Kami sarankan untuk melakukan pemeriksaan ulang.

Silakan hubungi kami untuk menjadwalkan appointment.

Terima kasih!`;
        }

        // contact_lens
        return `Halo ${reminder.customer_name}!

📋 ${typeLabel}

Order Terakhir: ${reminder.invoice_no}
Tanggal: ${formatDate(reminder.last_purchase)}

Sudah 3 bulan sejak pembelian lens kontak. Saatnya untuk refill!

Silakan hubungi kami untuk order ulang.

Terima kasih!`;
    }

    function formatDate(dateStr: string): string {
        if (!dateStr) return "-";
        const date = new Date(dateStr);
        return date.toLocaleDateString("id-ID", {
            day: "numeric",
            month: "long",
            year: "numeric",
        });
    }

    function getReminderTypeIcon(type: string) {
        switch (type) {
            case "contact_lens":
                return FileText;
            case "prescription":
                return FileText;
            case "warranty":
                return Shield;
            case "dp_reminder":
                return DollarSign;
            default:
                return Bell;
        }
    }

    function getReminderTypeLabel(type: string): string {
        const labels = {
            contact_lens: "Lens Kontak (3 Bulan)",
            prescription: "Cek Resep (1 Tahun)",
            warranty: "Garansi Frame (6 Bulan)",
            dp_reminder: "Pelunasan DP (7 Hari)",
        };
        return labels[type as keyof typeof labels] || type;
    }

    function getReminderTypeColor(type: string): string {
        const colors = {
            contact_lens: "bg-blue-500",
            prescription: "bg-purple-500",
            warranty: "bg-amber-500",
            dp_reminder: "bg-rose-500",
        };
        return colors[type as keyof typeof colors] || "bg-slate-500";
    }

    function getUrgencyColor(days: number, isOverdue: boolean): string {
        if (isOverdue) {
            return "bg-rose-100 dark:bg-rose-900/20 text-rose-700 dark:text-rose-400 border-rose-200 dark:border-rose-800";
        }
        if (days <= 3) {
            return "bg-amber-100 dark:bg-amber-900/20 text-amber-700 dark:text-amber-400 border-amber-200 dark:border-amber-800";
        }
        return "bg-emerald-100 dark:bg-emerald-900/20 text-emerald-700 dark:text-emerald-400 border-emerald-200 dark:border-emerald-800";
    }

    function getUrgencyLabel(days: number, isOverdue: boolean): string {
        if (isOverdue) {
            return `Terlambat ${Math.abs(days)} hari`;
        }
        if (days === 0) {
            return "Hari ini";
        }
        if (days === 1) {
            return "Besok";
        }
        return `${days} hari lagi`;
    }

    function getInitials(name: string): string {
        return name
            .split(" ")
            .map((n) => n.charAt(0))
            .join("")
            .toUpperCase()
            .slice(0, 2);
    }

    const avatarColors = [
        "bg-teal-500",
        "bg-blue-500",
        "bg-purple-500",
        "bg-amber-500",
        "bg-rose-500",
        "bg-indigo-500",
        "bg-emerald-500",
        "bg-cyan-500",
    ];

    function getAvatarColor(id: number): string {
        return avatarColors[id % avatarColors.length];
    }

    function getFilterCount(): number {
        let count = 0;
        if (currentFilter.type !== "all") count++;
        if (currentFilter.sort_by !== "due_date") count++;
        if (currentFilter.sort_order !== "asc") count++;
        if (currentFilter.include_past) count++;
        return count;
    }
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && showFilterModal) showFilterModal = false; }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <!-- Header -->
        <div class="flex items-center justify-between mb-6">
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">Pengingat Customer</h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {reminders.length} pengingat {currentFilter.type !== "all" ? getReminderTypeLabel(currentFilter.type) : ""}
                </p>
            </div>
            <div class="flex gap-3">
                <button
                    onclick={() => showFilterModal = true}
                    class="flex items-center gap-2 px-4 py-2.5 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 rounded-xl font-semibold text-sm shadow-sm transition-all relative"
                >
                    <Filter class="w-4 h-4" />
                    Filter
                    {#if getFilterCount() > 0}
                        <span class="absolute -top-1 -right-1 w-5 h-5 bg-teal-600 text-white text-xs rounded-full flex items-center justify-center font-bold">
                            {getFilterCount()}
                        </span>
                    {/if}
                </button>
                {#if getFilterCount() > 0}
                    <button
                        onclick={resetFilter}
                        class="flex items-center gap-2 px-4 py-2.5 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                    >
                        <X class="w-4 h-4" />
                        Reset
                    </button>
                {/if}
            </div>
        </div>

        <!-- Reminder List -->
        {#if reminders.length === 0}
            <div class="text-center py-16" in:fly={{ y: 20, duration: 400 }}>
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Bell class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">
                    Tidak ada pengingat
                </h3>
                <p class="text-sm text-slate-500 dark:text-slate-400">
                    {currentFilter.type !== "all" || currentFilter.include_past ? "Coba ubah filter" : "Semua pengingat sudah ditangani"}
                </p>
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                {#each reminders as reminder, i (reminder.id)}
                    <div
                        class="group bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-5 hover:border-teal-300 dark:hover:border-teal-600 hover:shadow-lg hover:shadow-teal-500/5 transition-all"
                        in:fly={{ y: 20, duration: 400, delay: i * 50 }}
                    >
                        <div class="flex items-start gap-4">
                            <div class="w-12 h-12 {getAvatarColor(reminder.customer_id)} rounded-xl flex items-center justify-center text-white font-bold text-sm shrink-0 shadow-md">
                                {getInitials(reminder.customer_name)}
                            </div>
                            <div class="flex-1 min-w-0">
                                <div class="flex items-start justify-between gap-2">
                                    <h3 class="font-bold text-slate-800 dark:text-white truncate">
                                        {reminder.customer_name}
                                    </h3>
                                    <span class="shrink-0 px-2 py-1 text-xs font-bold rounded-lg border {getUrgencyColor(reminder.days_until_due, reminder.is_overdue)}">
                                        {getUrgencyLabel(reminder.days_until_due, reminder.is_overdue)}
                                    </span>
                                </div>

                                <div class="flex items-center gap-2 mt-2">
                                    <span class="px-2 py-0.5 text-xs font-semibold rounded-md {getReminderTypeColor(reminder.reminder_type)} text-white">
                                        {getReminderTypeLabel(reminder.reminder_type)}
                                    </span>
                                </div>

                                {#if reminder.invoice_no}
                                    <div class="flex items-center gap-1.5 mt-2">
                                        <FileText class="w-3.5 h-3.5 text-slate-400" />
                                        <span class="text-xs text-slate-500 dark:text-slate-400">{reminder.invoice_no}</span>
                                    </div>
                                {/if}

                                <div class="flex items-center gap-1.5 mt-1.5">
                                    <Calendar class="w-3.5 h-3.5 text-slate-400" />
                                    <span class="text-xs text-slate-500 dark:text-slate-400">{formatDate(reminder.last_purchase)}</span>
                                </div>

                                <button
                                    onclick={() => openWhatsApp(reminder)}
                                    class="w-full mt-3 flex items-center justify-center gap-2 px-3 py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-emerald-500/25 transition-all"
                                >
                                    <MessageCircle class="w-4 h-4" />
                                    Kirim WhatsApp
                                </button>
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</div>

<!-- Filter Modal -->
{#if showFilterModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <!-- Backdrop -->
        <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={() => showFilterModal = false}></div>

        <!-- Modal -->
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-md">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Filter Pengingat</h2>
                    <button onclick={() => showFilterModal = false} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <div class="space-y-5">
                    <!-- Filter by Type -->
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                            Tipe Pengingat
                        </label>
                        <div class="space-y-2">
                            <label class="flex items-center gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700 transition">
                                <input
                                    type="radio"
                                    name="type"
                                    checked={currentFilter.type === "all"}
                                    onchange={() => currentFilter.type = "all"}
                                    class="w-4 h-4 text-teal-600"
                                />
                                <span class="text-sm text-slate-700 dark:text-slate-300">Semua</span>
                            </label>
                            <label class="flex items-center gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700 transition">
                                <input
                                    type="radio"
                                    name="type"
                                    checked={currentFilter.type === "contact_lens"}
                                    onchange={() => currentFilter.type = "contact_lens"}
                                    class="w-4 h-4 text-teal-600"
                                />
                                <span class="text-sm text-slate-700 dark:text-slate-300">Lens Kontak (3 Bulan)</span>
                            </label>
                            <label class="flex items-center gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700 transition">
                                <input
                                    type="radio"
                                    name="type"
                                    checked={currentFilter.type === "prescription"}
                                    onchange={() => currentFilter.type = "prescription"}
                                    class="w-4 h-4 text-teal-600"
                                />
                                <span class="text-sm text-slate-700 dark:text-slate-300">Cek Resep (1 Tahun)</span>
                            </label>
                            <label class="flex items-center gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700 transition">
                                <input
                                    type="radio"
                                    name="type"
                                    checked={currentFilter.type === "warranty"}
                                    onchange={() => currentFilter.type = "warranty"}
                                    class="w-4 h-4 text-teal-600"
                                />
                                <span class="text-sm text-slate-700 dark:text-slate-300">Garansi Frame (6 Bulan)</span>
                            </label>
                            <label class="flex items-center gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700 transition">
                                <input
                                    type="radio"
                                    name="type"
                                    checked={currentFilter.type === "dp_reminder"}
                                    onchange={() => currentFilter.type = "dp_reminder"}
                                    class="w-4 h-4 text-teal-600"
                                />
                                <span class="text-sm text-slate-700 dark:text-slate-300">Pelunasan DP (7 Hari)</span>
                            </label>
                        </div>
                    </div>

                    <!-- Sort By -->
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                            Urutkan Berdasarkan
                        </label>
                        <select
                            bind:value={currentFilter.sort_by}
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        >
                            <option value="due_date">Tanggal Jatuh Tempo</option>
                            <option value="customer_name">Nama Customer</option>
                        </select>
                    </div>

                    <!-- Sort Order -->
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                            Urutan
                        </label>
                        <select
                            bind:value={currentFilter.sort_order}
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        >
                            <option value="asc">Naik (A-Z / Terlama)</option>
                            <option value="desc">Turun (Z-A / Terbaru)</option>
                        </select>
                    </div>

                    <!-- Include Past -->
                    <div>
                        <label class="flex items-center gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-700 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700 transition">
                            <input
                                type="checkbox"
                                checked={currentFilter.include_past}
                                onchange={(e) => currentFilter.include_past = e.currentTarget.checked}
                                class="w-4 h-4 text-teal-600 rounded"
                            />
                            <div>
                                <span class="block text-sm font-semibold text-slate-700 dark:text-slate-300">
                                    Tampilkan yang Terlambat
                                </span>
                                <span class="block text-xs text-slate-500 dark:text-slate-400">
                                    Include overdue reminders
                                </span>
                            </div>
                        </label>
                    </div>
                </div>

                <div class="flex gap-3 pt-6">
                    <button
                        type="button"
                        onclick={() => showFilterModal = false}
                        class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                    >
                        Batal
                    </button>
                    <button
                        onclick={() => { applyFilter(); showFilterModal = false; }}
                        class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                    >
                        Terapkan
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}
