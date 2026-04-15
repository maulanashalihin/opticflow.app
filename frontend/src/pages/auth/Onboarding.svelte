<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { Store, MapPin, Phone, ArrowRight, Check, Loader2, Building2 } from "lucide-svelte";

    // Form state
    let form = $state({
        name: "",
        slug: "",
        address: "",
        phone: "",
    });

    // UI state
    let currentStep = $state(1);
    let isLoading = $state(false);
    let slugChecking = $state(false);
    let slugAvailable = $state<boolean | null>(null);
    let slugMessage = $state("");
    let slugManuallyEdited = $state(false);

    interface Props {
        flash?: {
            error?: string;
        };
    }

    let { flash }: Props = $props();

    function generateSlug(name: string): string {
        return name
            .toLowerCase()
            .trim()
            .replace(/[^a-z0-9\s-]/g, "")
            .replace(/\s+/g, "-")
            .replace(/-+/g, "-")
            .replace(/^-+|-+$/g, "");
    }

    $effect(() => {
        if (form.name && !slugManuallyEdited) {
            const generatedSlug = generateSlug(form.name);
            form.slug = generatedSlug;
        }
    });

    async function checkSlugAvailability() {
        if (!form.slug || form.slug.length < 3) {
            slugAvailable = null;
            slugMessage = "";
            return;
        }
        slugChecking = true;
        try {
            const response = await fetch(`/api/check-slug?slug=${encodeURIComponent(form.slug)}`);
            const data = await response.json();
            slugAvailable = data.available;
            slugMessage = data.message || "";
        } catch (error) {
            slugAvailable = null;
            slugMessage = "";
        } finally {
            slugChecking = false;
        }
    }

    let debounceTimer: ReturnType<typeof setTimeout>;
    $effect(() => {
        if (form.slug) {
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(checkSlugAvailability, 500);
        }
    });

    function nextStep() {
        if (currentStep === 1 && !form.name) return;
        if (currentStep === 2 && (!form.slug || !slugAvailable)) return;
        if (currentStep < 3) currentStep++;
    }

    function prevStep() {
        if (currentStep > 1) currentStep--;
    }

    function submitForm(e: Event) {
        e.preventDefault();
        if (!form.name || !form.slug || !slugAvailable) return;
        isLoading = true;
        router.post("/onboarding", form);
    }
</script>

<svelte:head>
    <title>Setup Toko - OpticFlow</title>
</svelte:head>

<section class="min-h-screen bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 flex items-center justify-center p-6">
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
        <div class="absolute -top-40 -right-40 w-80 h-80 bg-teal-500/20 rounded-full blur-3xl"></div>
        <div class="absolute -bottom-40 -left-40 w-80 h-80 bg-teal-500/20 rounded-full blur-3xl"></div>
    </div>

    <div class="w-full max-w-xl relative z-10">
        <!-- Progress -->
        <div class="mb-8">
            <div class="flex items-center justify-between">
                {#each [1, 2, 3] as step}
                    <div class="flex items-center {step > 1 ? "flex-1" : ""}">
                        {#if step > 1}
                            <div class="flex-1 h-1 mx-2 bg-slate-700 rounded">
                                <div class="h-full bg-teal-500 rounded transition-all" style="width: {currentStep >= step ? "100%" : "0%"}"></div>
                            </div>
                        {/if}
                        <div class="w-10 h-10 rounded-full flex items-center justify-center font-semibold transition-colors {currentStep >= step ? "bg-teal-500 text-white" : "bg-slate-700 text-slate-400"}">
                            {#if currentStep > step}
                                <Check class="w-5 h-5" />
                            {:else}
                                {step}
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
        </div>

        <!-- Form Card -->
        <div class="bg-slate-800/50 backdrop-blur-xl rounded-2xl border border-slate-700/50 p-8 shadow-2xl">
            <div class="text-center mb-8">
                <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-teal-500/20 mb-4">
                    <Building2 class="w-8 h-8 text-teal-400" />
                </div>
                <h1 class="text-2xl font-bold text-white">Setup Toko Anda</h1>
                <p class="text-slate-400 mt-2">Langkah {currentStep} dari 3 - {currentStep === 1 ? "Nama Toko" : currentStep === 2 ? "Pilih Domain" : "Detail Kontak"}</p>
            </div>

            {#if flash?.error}
                <div class="mb-6 p-4 rounded-xl bg-red-500/10 border border-red-500/20">
                    <span class="text-red-400 text-sm">{flash.error}</span>
                </div>
            {/if}

            <form onsubmit={submitForm}>
                {#if currentStep === 1}
                    <div class="space-y-4">
                        <label class="block text-sm font-medium text-slate-300">Nama Toko</label>
                        <div class="relative">
                            <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
                                <Store class="w-5 h-5 text-slate-500" />
                            </div>
                            <input type="text" bind:value={form.name} class="w-full pl-12 pr-4 py-3 rounded-xl bg-slate-900 border border-slate-700 text-white placeholder-slate-500 focus:outline-none focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 transition-colors" placeholder="Contoh: Toko Sejahtera" />
                        </div>
                        <p class="text-sm text-slate-500">Nama ini akan ditampilkan di aplikasi POS Anda</p>
                    </div>
                {/if}

                {#if currentStep === 2}
                    <div class="space-y-4">
                        <label class="block text-sm font-medium text-slate-300">Domain Toko</label>
                        <div class="relative">
                            <input 
                                type="text" 
                                bind:value={form.slug} 
                                oninput={() => slugManuallyEdited = true}
                                class="w-full px-4 py-3 rounded-xl bg-slate-900 border text-white placeholder-slate-500 focus:outline-none transition-colors {slugAvailable === true ? "border-green-500 focus:border-green-500 focus:ring-2 focus:ring-green-500/20" : slugAvailable === false ? "border-red-500 focus:border-red-500 focus:ring-2 focus:ring-red-500/20" : "border-slate-700 focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20"}" 
                                placeholder="toko-sejahtera" 
                            />
                            {#if slugChecking}
                                <div class="absolute inset-y-0 right-0 pr-4 flex items-center">
                                    <Loader2 class="w-5 h-5 text-slate-500 animate-spin" />
                                </div>
                            {:else if slugAvailable === true}
                                <div class="absolute inset-y-0 right-0 pr-4 flex items-center">
                                    <Check class="w-5 h-5 text-green-500" />
                                </div>
                            {/if}
                        </div>
                        {#if slugMessage}
                            <p class="text-sm {slugAvailable ? "text-green-400" : "text-red-400"}">{slugMessage}</p>
                        {/if}
                        <p class="text-sm text-slate-500">Hanya huruf kecil, angka, dan tanda hubung. Minimal 3 karakter.</p>
                    </div>
                {/if}

                {#if currentStep === 3}
                    <div class="space-y-4">
                        <div>
                            <label class="block text-sm font-medium text-slate-300 mb-2">Alamat (Opsional)</label>
                            <div class="relative">
                                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
                                    <MapPin class="w-5 h-5 text-slate-500" />
                                </div>
                                <input type="text" bind:value={form.address} class="w-full pl-12 pr-4 py-3 rounded-xl bg-slate-900 border border-slate-700 text-white placeholder-slate-500 focus:outline-none focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 transition-colors" placeholder="Jl. Contoh No. 123" />
                            </div>
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-slate-300 mb-2">Telepon (Opsional)</label>
                            <div class="relative">
                                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
                                    <Phone class="w-5 h-5 text-slate-500" />
                                </div>
                                <input type="tel" bind:value={form.phone} class="w-full pl-12 pr-4 py-3 rounded-xl bg-slate-900 border border-slate-700 text-white placeholder-slate-500 focus:outline-none focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 transition-colors" placeholder="08123456789" />
                            </div>
                        </div>
                    </div>
                {/if}

                <div class="flex gap-4 mt-8">
                    {#if currentStep > 1}
                        <button type="button" onclick={prevStep} class="flex-1 py-3 px-4 rounded-xl border border-slate-600 text-white font-semibold hover:bg-slate-700 transition-colors">Kembali</button>
                    {/if}
                    {#if currentStep < 3}
                        <button type="button" onclick={nextStep} disabled={currentStep === 1 ? !form.name : !form.slug || !slugAvailable} class="flex-1 py-3 px-4 rounded-xl bg-gradient-to-r from-teal-500 to-teal-600 text-white font-semibold hover:from-teal-600 hover:to-teal-700 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2">Lanjut <ArrowRight class="w-5 h-5" /></button>
                    {:else}
                        <button type="submit" disabled={isLoading} class="flex-1 py-3 px-4 rounded-xl bg-gradient-to-r from-teal-500 to-teal-600 text-white font-semibold hover:from-teal-600 hover:to-teal-700 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2">{#if isLoading}<Loader2 class="w-5 h-5 animate-spin" /> Membuat...{:else}Buat Toko{/if}</button>
                    {/if}
                </div>
            </form>
        </div>
    </div>
</section>
