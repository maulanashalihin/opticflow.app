<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import { Search, Plus, Building2, Trash2, Pencil, X, Phone, Mail, MapPin } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";

    interface Supplier {
        id: number;
        name: string;
        contact_person: string;
        phone: string;
        email: string;
        created_at: string;
    }

    interface Props {
        suppliers?: Supplier[];
        search?: string;
    }

    let { suppliers = [], search = "" }: Props = $props();

    let searchQuery = $state(search ?? "");
    let showAddModal = $state(false);
    let isSubmitting = $state(false);
    let deleteTarget = $state<Supplier | null>(null);
    let newSupplier = $state({
        name: "",
        contact_person: "",
        phone: "",
        email: "",
        address: "",
        payment_terms: "",
    });

    function handleSearch() {
        router.visit(`/app/suppliers?search=${encodeURIComponent(searchQuery)}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function clearSearch() {
        searchQuery = "";
        router.visit("/app/suppliers", {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function openAddModal() {
        showAddModal = true;
        newSupplier = {
            name: "",
            contact_person: "",
            phone: "",
            email: "",
            address: "",
            payment_terms: "",
        };
    }

    function closeAddModal() {
        showAddModal = false;
    }

    async function handleAddSupplier(e: Event) {
        e.preventDefault();
        if (!newSupplier.name.trim()) return;

        isSubmitting = true;
        try {
            const response = await fetch("/app/suppliers", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify(newSupplier),
            });

            if (response.ok) {
                showAddModal = false;
                router.visit("/app/suppliers");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menambah supplier");
            }
        } catch (err) {
            console.error("Failed to create supplier:", err);
            alert("Gagal menambah supplier");
        } finally {
            isSubmitting = false;
        }
    }

    async function handleDelete(supplier: Supplier) {
        if (!confirm(`Hapus supplier ${supplier.name}?`)) return;

        try {
            const response = await fetch(`/app/suppliers/${supplier.id}`, {
                method: "DELETE",
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
            });
            if (response.ok) {
                router.visit("/app/suppliers");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menghapus supplier");
            }
        } catch (err) {
            console.error("Failed to delete supplier:", err);
            alert("Gagal menghapus supplier");
        }
    }
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && showAddModal) closeAddModal(); }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <div class="flex items-center justify-between mb-6">
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">Data Supplier</h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {suppliers.length} supplier terdaftar
                </p>
            </div>
            <button
                onclick={openAddModal}
                class="flex items-center gap-2 px-4 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition-all"
            >
                <Plus class="w-4 h-4" />
                Tambah Supplier
            </button>
        </div>

        <div class="relative mb-6" in:fly={{ y: 10, duration: 300 }}>
            <Search class="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
            <input
                type="text"
                bind:value={searchQuery}
                onkeydown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                placeholder="Cari nama supplier, kontak, atau email..."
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

        {#if suppliers.length === 0}
            <div class="text-center py-16" in:fly={{ y: 20, duration: 400 }}>
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Building2 class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">
                    {search ? 'Tidak ada hasil' : 'Belum ada supplier'}
                </h3>
                <p class="text-sm text-slate-500 dark:text-slate-400">
                    {search ? 'Coba kata kunci lain' : 'Tambahkan supplier pertama Anda'}
                </p>
                {#if !search}
                    <button
                        onclick={openAddModal}
                        class="mt-4 inline-flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm transition"
                    >
                        <Plus class="w-4 h-4" />
                        Tambah Supplier
                    </button>
                {/if}
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                {#each suppliers as supplier, i (supplier.id)}
                    <div
                        class="group bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-5 hover:border-teal-300 dark:hover:border-teal-600 hover:shadow-lg hover:shadow-teal-500/5 transition-all"
                        in:fly={{ y: 20, duration: 400, delay: i * 50 }}
                    >
                        <div class="flex items-start justify-between">
                            <div class="flex items-start gap-3">
                                <div class="w-12 h-12 bg-teal-50 dark:bg-teal-900/20 border border-teal-100 dark:border-teal-800 rounded-xl flex items-center justify-center shrink-0">
                                    <Building2 class="w-6 h-6 text-teal-600 dark:text-teal-400" />
                                </div>
                                <div class="min-w-0">
                                    <h3 class="font-bold text-slate-800 dark:text-white truncate group-hover:text-teal-600 dark:group-hover:text-teal-400 transition-colors">
                                        {supplier.name}
                                    </h3>
                                    {#if supplier.contact_person}
                                        <p class="text-sm text-slate-500 dark:text-slate-400 truncate">{supplier.contact_person}</p>
                                    {/if}
                                </div>
                            </div>
                            <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                                <a
                                    href="/app/suppliers/{supplier.id}/edit"
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-teal-600 hover:bg-teal-50 dark:hover:bg-teal-900/20 transition"
                                >
                                    <Pencil class="w-4 h-4" />
                                </a>
                                <button
                                    onclick={() => handleDelete(supplier)}
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20 transition"
                                >
                                    <Trash2 class="w-4 h-4" />
                                </button>
                            </div>
                        </div>

                        <div class="mt-4 space-y-2">
                            {#if supplier.phone}
                                <div class="flex items-center gap-2 text-sm text-slate-600 dark:text-slate-400">
                                    <Phone class="w-4 h-4 text-slate-400" />
                                    <span>{supplier.phone}</span>
                                </div>
                            {/if}
                            {#if supplier.email}
                                <div class="flex items-center gap-2 text-sm text-slate-600 dark:text-slate-400">
                                    <Mail class="w-4 h-4 text-slate-400" />
                                    <span>{supplier.email}</span>
                                </div>
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</div>

{#if showAddModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeAddModal}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-lg max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Tambah Supplier Baru</h2>
                    <button onclick={closeAddModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <form onsubmit={handleAddSupplier} class="space-y-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Nama Supplier *</label>
                        <input
                            type="text"
                            bind:value={newSupplier.name}
                            required
                            placeholder="Cth: PT. Optical Supply Indonesia"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Kontak Person</label>
                        <input
                            type="text"
                            bind:value={newSupplier.contact_person}
                            placeholder="Cth: John Doe"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div class="grid grid-cols-2 gap-4">
                        <div>
                            <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Telepon</label>
                            <input
                                type="text"
                                bind:value={newSupplier.phone}
                                placeholder="0812-3456-7890"
                                class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>

                        <div>
                            <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Email</label>
                            <input
                                type="email"
                                bind:value={newSupplier.email}
                                placeholder="supplier@example.com"
                                class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Alamat</label>
                        <textarea
                            bind:value={newSupplier.address}
                            rows="2"
                            placeholder="Alamat lengkap supplier"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none"
                        ></textarea>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Syarat Pembayaran</label>
                        <input
                            type="text"
                            bind:value={newSupplier.payment_terms}
                            placeholder="Cth: NET 30, COD, Transfer 50%"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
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
                            disabled={isSubmitting || !newSupplier.name.trim()}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            {#if isSubmitting}
                                <div class="flex items-center justify-center gap-2">
                                    <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    Menyimpan...
                                </div>
                            {:else}
                                Simpan Supplier
                            {/if}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
{/if}
