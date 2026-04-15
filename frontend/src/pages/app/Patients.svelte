<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import {
        Search,
        Plus,
        Users,
        Phone,
        Mail,
        MapPin,
        Calendar,
        X,
        Download,
    } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";

    interface Patient {
        id: number;
        name: string;
        phone: string;
        email: string;
        address: string;
        notes: string;
        created_at: string;
        loyalty_tier?: string;
        loyalty_points?: number;
    }

    interface Props {
        patients?: Patient[];
        search?: string;
    }

    let { patients = [], search = "" }: Props = $props();

    let searchQuery = $state(search ?? "");
    let showAddModal = $state(false);
    let isSubmitting = $state(false);
    let newPatient = $state({
        name: "",
        phone: "",
        email: "",
        address: "",
        notes: "",
    });

    function handleSearch() {
        router.visit(`/app/patients?search=${encodeURIComponent(searchQuery)}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function clearSearch() {
        searchQuery = "";
        router.visit("/app/patients", {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function openAddModal() {
        showAddModal = true;
        newPatient = { name: "", phone: "", email: "", address: "", notes: "" };
    }

    function closeAddModal() {
        showAddModal = false;
    }

    async function handleAddPatient(e: Event) {
        e.preventDefault();
        if (!newPatient.name.trim()) return;

        isSubmitting = true;
        try {
            const response = await fetch("/app/patients", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify(newPatient),
            });

            if (response.ok) {
                showAddModal = false;
                router.visit("/app/patients");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menambah pasien");
            }
        } catch (err) {
            console.error("Failed to create patient:", err);
            alert("Gagal menambah pasien");
        } finally {
            isSubmitting = false;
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

    function getTierBadgeClass(tier: string | undefined): string {
        if (!tier) return "bg-slate-100 dark:bg-slate-700 text-slate-600 dark:text-slate-300";
        switch (tier) {
            case "platinum":
                return "bg-gradient-to-r from-purple-500 to-indigo-500 text-white shadow-md";
            case "gold":
                return "bg-gradient-to-r from-amber-400 to-orange-500 text-white shadow-md";
            default:
                return "bg-slate-100 dark:bg-slate-700 text-slate-600 dark:text-slate-300";
        }
    }

    function getTierIcon(tier: string | undefined): string {
        if (!tier) return "";
        switch (tier) {
            case "platinum":
                return "💎";
            case "gold":
                return "🥇";
            default:
                return "🥈";
        }
    }

    function exportPatients() {
        const url = search 
            ? `/app/export/patients?search=${encodeURIComponent(search)}`
            : '/app/export/patients';
        window.open(url, '_blank');
    }
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && showAddModal) closeAddModal(); }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <!-- Header -->
        <div class="flex items-center justify-between mb-6">
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">Data Pasien</h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {patients.length} pasien terdaftar
                </p>
            </div>
            <div class="flex gap-2">
                <button
                    onclick={exportPatients}
                    class="flex items-center gap-2 px-4 py-2.5 bg-green-600 hover:bg-green-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-green-500/25 transition-all"
                >
                    <Download class="w-4 h-4" />
                    Export Excel
                </button>
                <button
                    onclick={openAddModal}
                    class="flex items-center gap-2 px-4 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition-all"
                >
                    <Plus class="w-4 h-4" />
                    Tambah Pasien
                </button>
            </div>
        </div>

        <!-- Search Bar -->
        <div class="relative mb-6" in:fly={{ y: 10, duration: 300 }}>
            <Search class="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
            <input
                type="text"
                bind:value={searchQuery}
                onkeydown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                placeholder="Cari nama atau nomor telepon..."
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

        <!-- Patient List -->
        {#if patients.length === 0}
            <div class="text-center py-16" in:fly={{ y: 20, duration: 400 }}>
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Users class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">
                    {search ? 'Tidak ada hasil' : 'Belum ada pasien'}
                </h3>
                <p class="text-sm text-slate-500 dark:text-slate-400">
                    {search ? 'Coba kata kunci lain' : 'Tambahkan pasien pertama Anda'}
                </p>
                {#if !search}
                    <button
                        onclick={openAddModal}
                        class="mt-4 inline-flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm transition"
                    >
                        <Plus class="w-4 h-4" />
                        Tambah Pasien
                    </button>
                {/if}
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                {#each patients as patient, i (patient.id)}
                    <a
                        href="/app/patients/{patient.id}"
                        class="group bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-5 hover:border-teal-300 dark:hover:border-teal-600 hover:shadow-lg hover:shadow-teal-500/5 transition-all"
                        in:fly={{ y: 20, duration: 400, delay: i * 50 }}
                    >
                        <div class="flex items-start gap-4">
                            <div class="w-12 h-12 {getAvatarColor(patient.id)} rounded-xl flex items-center justify-center text-white font-bold text-sm shrink-0 shadow-md">
                                {getInitials(patient.name)}
                            </div>
                            <div class="flex-1 min-w-0">
                                <div class="flex items-center gap-2">
                                    <h3 class="font-bold text-slate-800 dark:text-white truncate group-hover:text-teal-600 dark:group-hover:text-teal-400 transition-colors">
                                        {patient.name}
                                    </h3>
                                    {#if patient.loyalty_tier}
                                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-bold {getTierBadgeClass(patient.loyalty_tier)}">
                                            {getTierIcon(patient.loyalty_tier)}
                                            {patient.loyalty_tier.toUpperCase()}
                                        </span>
                                    {/if}
                                </div>
                                {#if patient.phone}
                                    <div class="flex items-center gap-1.5 mt-1.5">
                                        <Phone class="w-3.5 h-3.5 text-slate-400" />
                                        <span class="text-sm text-slate-500 dark:text-slate-400">{patient.phone}</span>
                                    </div>
                                {/if}
                                {#if patient.email}
                                    <div class="flex items-center gap-1.5 mt-1">
                                        <Mail class="w-3.5 h-3.5 text-slate-400" />
                                        <span class="text-sm text-slate-500 dark:text-slate-400 truncate">{patient.email}</span>
                                    </div>
                                {/if}
                                <div class="flex items-center gap-1.5 mt-2">
                                    <Calendar class="w-3.5 h-3.5 text-slate-400" />
                                    <span class="text-xs text-slate-400 dark:text-slate-500">{formatDate(patient.created_at)}</span>
                                </div>
                            </div>
                        </div>
                    </a>
                {/each}
            </div>
        {/if}
    </div>
</div>

<!-- Add Patient Modal -->
{#if showAddModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <!-- Backdrop -->
        <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeAddModal}></div>

        <!-- Modal -->
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-lg max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Tambah Pasien Baru</h2>
                    <button onclick={closeAddModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <form onsubmit={handleAddPatient} class="space-y-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Nama Pasien *</label>
                        <input
                            type="text"
                            bind:value={newPatient.name}
                            required
                            placeholder="Nama lengkap pasien"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Nomor Telepon</label>
                        <div class="relative">
                            <Phone class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                            <input
                                type="text"
                                bind:value={newPatient.phone}
                                placeholder="08xxxxxxxxxx"
                                class="w-full pl-10 pr-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Email</label>
                        <div class="relative">
                            <Mail class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                            <input
                                type="email"
                                bind:value={newPatient.email}
                                placeholder="email@contoh.com"
                                class="w-full pl-10 pr-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Alamat</label>
                        <div class="relative">
                            <MapPin class="absolute left-3 top-3 w-4 h-4 text-slate-400" />
                            <textarea
                                bind:value={newPatient.address}
                                rows="2"
                                placeholder="Alamat lengkap"
                                class="w-full pl-10 pr-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none"
                            ></textarea>
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Catatan</label>
                        <textarea
                            bind:value={newPatient.notes}
                            rows="2"
                            placeholder="Catatan tambahan..."
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none"
                        ></textarea>
                    </div>

                    <div class="flex gap-3 pt-4">
                        <button
                            type="button"
                            onclick={closeAddModal}
                            class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={isSubmitting || !newPatient.name.trim()}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            {#if isSubmitting}
                                <div class="flex items-center justify-center gap-2">
                                    <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    Menyimpan...
                                </div>
                            {:else}
                                Simpan Pasien
                            {/if}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
{/if}