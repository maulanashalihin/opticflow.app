<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import {
        Search,
        Award,
        TrendingUp,
        Gift,
        Calendar,
        X,
        Plus,
        Minus,
    } from "lucide-svelte";

    interface LoyaltyAccount {
        id: number;
        customer_id: number;
        points: number;
        tier: "silver" | "gold" | "platinum";
        expires_at: string | null;
        created_at: string;
        updated_at: string;
        customer_name: string;
        customer_phone: string;
        customer_email: string;
    }

    interface Props {
        accounts?: LoyaltyAccount[];
        search?: string;
        count?: number;
    }

    let { accounts = [], search = "", count = 0 }: Props = $props();

    let searchQuery = $state(search ?? "");
    let showAdjustModal = $state(false);
    let selectedAccount = $state<LoyaltyAccount | null>(null);
    let isSubmitting = $state(false);
    let adjustmentPoints = $state(0);
    let adjustmentNotes = $state("");

    function handleSearch() {
        router.visit(`/app/loyalty?search=${encodeURIComponent(searchQuery)}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function clearSearch() {
        searchQuery = "";
        router.visit("/app/loyalty", {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function openAdjustModal(account: LoyaltyAccount) {
        selectedAccount = account;
        adjustmentPoints = 0;
        adjustmentNotes = "";
        showAdjustModal = true;
    }

    function closeAdjustModal() {
        showAdjustModal = false;
        selectedAccount = null;
    }

    async function handleAdjustPoints(e: Event) {
        e.preventDefault();
        if (!selectedAccount || adjustmentPoints === 0) return;

        isSubmitting = true;
        try {
            const response = await fetch(`/app/api/loyalty/${selectedAccount.customer_id}/adjust`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": (document.cookie.match(/csrf_token=([^;]+)/) || [])[1] || "",
                },
                body: JSON.stringify({
                    points: adjustmentPoints,
                    notes: adjustmentNotes,
                }),
            });

            if (response.ok) {
                showAdjustModal = false;
                router.visit("/app/loyalty");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menyesuaikan poin");
            }
        } catch (err) {
            console.error("Failed to adjust points:", err);
            alert("Gagal menyesuaikan poin");
        } finally {
            isSubmitting = false;
        }
    }

    function getTierBadgeClass(tier: string): string {
        switch (tier) {
            case "platinum":
                return "bg-gradient-to-r from-purple-500 to-indigo-500 text-white shadow-lg shadow-purple-500/30";
            case "gold":
                return "bg-gradient-to-r from-amber-400 to-orange-500 text-white shadow-lg shadow-amber-500/30";
            default:
                return "bg-slate-100 dark:bg-slate-700 text-slate-600 dark:text-slate-300";
        }
    }

    function getTierIcon(tier: string): string {
        switch (tier) {
            case "platinum":
                return "💎";
            case "gold":
                return "🥇";
            default:
                return "🥈";
        }
    }

    function getDiscountPercent(tier: string): number {
        switch (tier) {
            case "platinum":
                return 10;
            case "gold":
                return 5;
            default:
                return 0;
        }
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
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && showAdjustModal) closeAdjustModal(); }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <!-- Header -->
        <div class="flex items-center justify-between mb-6">
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">Program Loyalitas</h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {count || accounts.length} akun loyalitas terdaftar
                </p>
            </div>
        </div>

        <!-- Tier Info Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6" in:fly={{ y: 10, duration: 300 }}>
            <div class="bg-gradient-to-br from-slate-500 to-slate-600 rounded-2xl p-5 text-white shadow-lg">
                <div class="flex items-center gap-3 mb-2">
                    <span class="text-2xl">🥈</span>
                    <h3 class="font-bold text-lg">Silver</h3>
                </div>
                <p class="text-sm opacity-90">0 - 4,999 poin</p>
                <p class="text-xs opacity-75 mt-1">Tidak ada diskon</p>
            </div>
            <div class="bg-gradient-to-br from-amber-400 to-orange-500 rounded-2xl p-5 text-white shadow-lg">
                <div class="flex items-center gap-3 mb-2">
                    <span class="text-2xl">🥇</span>
                    <h3 class="font-bold text-lg">Gold</h3>
                </div>
                <p class="text-sm opacity-90">5,000 - 14,999 poin</p>
                <p class="text-xs opacity-75 mt-1">Diskon 5% pada frame</p>
            </div>
            <div class="bg-gradient-to-br from-purple-500 to-indigo-500 rounded-2xl p-5 text-white shadow-lg">
                <div class="flex items-center gap-3 mb-2">
                    <span class="text-2xl">💎</span>
                    <h3 class="font-bold text-lg">Platinum</h3>
                </div>
                <p class="text-sm opacity-90">15,000+ poin</p>
                <p class="text-xs opacity-75 mt-1">Diskon 10% pada frame</p>
            </div>
        </div>

        <!-- Search Bar -->
        <div class="relative mb-6" in:fly={{ y: 10, duration: 300 }}>
            <Search class="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
            <input
                type="text"
                bind:value={searchQuery}
                onkeydown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                placeholder="Cari nama, telepon, atau email..."
                class="w-full pl-12 pr-12 py-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-2xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition shadow-sm"
            />
            {#if searchQuery}
                <button
                    onclick={clearSearch}
                    class="absolute right-4 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition"
                >
                    <X class="w-4 h-4" />
                </button>
            {/if}
        </div>

        <!-- Accounts List -->
        {#if accounts.length === 0}
            <div class="text-center py-16" in:fly={{ y: 20, duration: 400 }}>
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Award class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">
                    {search ? 'Tidak ada hasil' : 'Belum ada akun loyalitas'}
                </h3>
                <p class="text-sm text-slate-500 dark:text-slate-400">
                    {search ? 'Coba kata kunci lain' : 'Akun akan dibuat otomatis saat pelanggan melakukan pembelian'}
                </p>
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                {#each accounts as account, i (account.id)}
                    <div
                        class="group bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-5 hover:border-teal-300 dark:hover:border-teal-600 hover:shadow-lg hover:shadow-teal-500/5 transition-all"
                        in:fly={{ y: 20, duration: 400, delay: i * 50 }}
                    >
                        <div class="flex items-start gap-4 mb-4">
                            <div class="w-12 h-12 {getAvatarColor(account.customer_id)} rounded-xl flex items-center justify-center text-white font-bold text-sm shrink-0 shadow-md">
                                {getInitials(account.customer_name)}
                            </div>
                            <div class="flex-1 min-w-0">
                                <h3 class="font-bold text-slate-800 dark:text-white truncate">
                                    {account.customer_name}
                                </h3>
                                <p class="text-xs text-slate-500 dark:text-slate-400 truncate">{account.customer_phone}</p>
                            </div>
                        </div>

                        <div class="flex items-center justify-between mb-3">
                            <span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold {getTierBadgeClass(account.tier)}">
                                {getTierIcon(account.tier)}
                                {account.tier.toUpperCase()}
                            </span>
                            <span class="text-xs text-slate-500 dark:text-slate-400">
                                Diskon {getDiscountPercent(account.tier)}%
                            </span>
                        </div>

                        <div class="bg-slate-50 dark:bg-slate-700/50 rounded-xl p-4 mb-4">
                            <div class="flex items-center justify-between">
                                <div class="flex items-center gap-2">
                                    <Award class="w-4 h-4 text-teal-600 dark:text-teal-400" />
                                    <span class="text-xs text-slate-500 dark:text-slate-400">Total Poin</span>
                                </div>
                                <span class="text-lg font-bold text-teal-600 dark:text-teal-400">
                                    {account.points.toLocaleString('id-ID')}
                                </span>
                            </div>
                        </div>

                        <div class="flex gap-2">
                            <button
                                onclick={() => openAdjustModal(account)}
                                class="flex-1 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-xs transition"
                            >
                                Sesuaikan Poin
                            </button>
                            <a
                                href="/app/patients/{account.customer_id}"
                                class="px-3 py-2 bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600 text-slate-600 dark:text-slate-300 rounded-xl font-semibold text-xs transition"
                            >
                                Detail
                            </a>
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</div>

<!-- Adjust Points Modal -->
{#if showAdjustModal && selectedAccount}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <!-- Backdrop -->
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeAdjustModal}></div>

        <!-- Modal -->
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-lg max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Sesuaikan Poin</h2>
                    <button onclick={closeAdjustModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <div class="bg-slate-50 dark:bg-slate-700/50 rounded-xl p-4 mb-6">
                    <div class="flex items-center gap-3 mb-2">
                        <div class="w-10 h-10 {getAvatarColor(selectedAccount.customer_id)} rounded-full flex items-center justify-center text-white font-bold text-sm">
                            {getInitials(selectedAccount.customer_name)}
                        </div>
                        <div>
                            <p class="font-bold text-slate-800 dark:text-white">{selectedAccount.customer_name}</p>
                            <p class="text-xs text-slate-500 dark:text-slate-400">Poin saat ini: {selectedAccount.points.toLocaleString('id-ID')}</p>
                        </div>
                    </div>
                </div>

                <form onsubmit={handleAdjustPoints} class="space-y-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                            Jumlah Poin
                        </label>
                        <div class="relative">
                            <button
                                type="button"
                                onclick={() => adjustmentPoints = Math.max(0, adjustmentPoints - 100)}
                                class="absolute left-3 top-1/2 -translate-y-1/2 w-8 h-8 bg-slate-200 dark:bg-slate-600 hover:bg-slate-300 dark:hover:bg-slate-500 rounded-lg flex items-center justify-center transition"
                            >
                                <Minus class="w-4 h-4" />
                            </button>
                            <input
                                type="number"
                                bind:value={adjustmentPoints}
                                placeholder="0"
                                class="w-full px-12 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition text-center font-bold"
                            />
                            <button
                                type="button"
                                onclick={() => adjustmentPoints = adjustmentPoints + 100}
                                class="absolute right-3 top-1/2 -translate-y-1/2 w-8 h-8 bg-slate-200 dark:bg-slate-600 hover:bg-slate-300 dark:hover:bg-slate-500 rounded-lg flex items-center justify-center transition"
                            >
                                <Plus class="w-4 h-4" />
                            </button>
                        </div>
                        <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
                            Gunakan nilai positif untuk menambah, negatif untuk mengurangi
                        </p>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                            Catatan
                        </label>
                        <textarea
                            bind:value={adjustmentNotes}
                            rows="3"
                            placeholder="Alasan penyesuaian poin..."
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none"
                        ></textarea>
                    </div>

                    <div class="flex gap-3 pt-4">
                        <button
                            type="button"
                            onclick={closeAdjustModal}
                            class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={isSubmitting || adjustmentPoints === 0}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            {#if isSubmitting}
                                <div class="flex items-center justify-center gap-2">
                                    <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    Menyimpan...
                                </div>
                            {:else}
                                Simpan
                            {/if}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
{/if}
