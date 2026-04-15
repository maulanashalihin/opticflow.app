<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { ArrowLeft, Save } from "lucide-svelte";

    interface Supplier {
        id: number;
        name: string;
        contact_person: string;
        phone: string;
        email: string;
        address: string;
        payment_terms: string;
    }

    interface Props {
        supplier?: Supplier | null;
        editing?: boolean;
    }

    let { supplier = null, editing = false }: Props = $props();

    let isSubmitting = $state(false);

    let form = $state({
        name: supplier?.name ?? "",
        contact_person: supplier?.contact_person ?? "",
        phone: supplier?.phone ?? "",
        email: supplier?.email ?? "",
        address: supplier?.address ?? "",
        payment_terms: supplier?.payment_terms ?? "",
    });

    function getCsrfToken(): string | null {
        const match = document.cookie.match(/csrf_token=([^;]+)/);
        return match ? match[1] : null;
    }

    async function handleSubmit(e: Event) {
        e.preventDefault();
        if (!form.name.trim()) return;

        isSubmitting = true;
        try {
            if (editing && supplier) {
                const response = await fetch(`/app/suppliers/${supplier.id}`, {
                    method: "PUT",
                    headers: {
                        "Content-Type": "application/json",
                        "X-CSRF-Token": getCsrfToken() || "",
                    },
                    body: JSON.stringify(form),
                });

                if (response.ok) {
                    router.visit("/app/suppliers");
                } else {
                    const data = await response.json();
                    alert(data.error || "Gagal mengupdate supplier");
                }
            } else {
                const response = await fetch("/app/suppliers", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                        "X-CSRF-Token": getCsrfToken() || "",
                    },
                    body: JSON.stringify(form),
                });

                if (response.ok) {
                    router.visit("/app/suppliers");
                } else {
                    const data = await response.json();
                    alert(data.error || "Gagal menambah supplier");
                }
            }
        } catch (err) {
            console.error("Failed to save supplier:", err);
            alert("Gagal menyimpan supplier");
        } finally {
            isSubmitting = false;
        }
    }
</script>

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <div class="flex items-center gap-4 mb-6">
            <a
                href="/app/suppliers"
                class="p-2 rounded-xl text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition"
            >
                <ArrowLeft class="w-5 h-5" />
            </a>
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">
                    {editing ? 'Edit Supplier' : 'Tambah Supplier'}
                </h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {editing ? 'Ubah informasi supplier' : 'Masukkan data supplier baru'}
                </p>
            </div>
        </div>

        <div class="max-w-2xl">
            <form onsubmit={handleSubmit} class="bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-6 space-y-5">
                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Nama Supplier *</label>
                    <input
                        type="text"
                        bind:value={form.name}
                        required
                        placeholder="Cth: PT. Optical Supply Indonesia"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                    />
                </div>

                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Kontak Person</label>
                    <input
                        type="text"
                        bind:value={form.contact_person}
                        placeholder="Cth: John Doe"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                    />
                </div>

                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Telepon</label>
                        <input
                            type="text"
                            bind:value={form.phone}
                            placeholder="0812-3456-7890"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Email</label>
                        <input
                            type="email"
                            bind:value={form.email}
                            placeholder="supplier@example.com"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>
                </div>

                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Alamat</label>
                    <textarea
                        bind:value={form.address}
                        rows="3"
                        placeholder="Alamat lengkap supplier"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none"
                    ></textarea>
                </div>

                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Syarat Pembayaran</label>
                    <input
                        type="text"
                        bind:value={form.payment_terms}
                        placeholder="Cth: NET 30, COD, Transfer 50%"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                    />
                </div>

                <div class="flex gap-3 pt-4 border-t border-slate-100 dark:border-slate-700">
                    <a
                        href="/app/suppliers"
                        class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition text-center"
                    >
                        Batal
                    </a>
                    <button
                        type="submit"
                        disabled={isSubmitting || !form.name.trim()}
                        class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition flex items-center justify-center gap-2"
                    >
                        {#if isSubmitting}
                            <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                            Menyimpan...
                        {:else}
                            <Save class="w-4 h-4" />
                            {editing ? 'Update Supplier' : 'Simpan Supplier'}
                        {/if}
                    </button>
                </div>
            </form>
        </div>
    </div>
</div>
