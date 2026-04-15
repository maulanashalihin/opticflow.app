<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { 
        Check, 
        Sparkles, 
        Zap, 
        Building2, 
        ArrowRight, 
        Loader2,
        CreditCard,
        Wallet
    } from "lucide-svelte";

    interface TrialInfo {
        trial_starts_at?: string;
        trial_ends_at?: string;
        days_remaining: number;
        plan: string;
        subscription_status: string;
    }

    interface Props {
        trial_info?: TrialInfo;
        tenant_slug?: string;
    }

    let { trial_info, tenant_slug }: Props = $props();

    // UI state
    let isStartingTrial = $state(false);
    let selectedPlan = $state<string | null>(null);
    let showPaymentModal = $state(false);
    let paymentForm = $state({
        account_name: "",
        transfer_amount: 0
    });
    let isSubmitting = $state(false);
    let paymentSuccess = $state(false);

    const plans = [
        {
            id: "starter",
            name: "Starter",
            price: 99000,
            period: "bulan",
            description: "Cocok untuk bisnis kecil yang baru memulai",
            features: [
                "1 Outlet/Toko",
                "Produk tidak terbatas",
                "Laporan penjualan dasar",
                "Support email",
                "Backup otomatis"
            ],
            icon: Building2,
            popular: false
        },
        {
            id: "pro",
            name: "Pro",
            price: 149000,
            period: "bulan",
            description: "Untuk bisnis yang berkembang dengan banyak outlet",
            features: [
                "Unlimited Outlet",
                "Produk tidak terbatas",
                "Laporan penjualan lengkap",
                "Manajemen stok multi-gudang",
                "Support prioritas",
                "API Access",
                "Custom domain"
            ],
            icon: Zap,
            popular: true
        }
    ];

    function formatPrice(price: number): string {
        return new Intl.NumberFormat('id-ID').format(price);
    }

    function startTrial() {
        isStartingTrial = true;
        router.post("/buy/trial", {}, {
            onFinish: () => {
                isStartingTrial = false;
            }
        });
    }

    function selectPlan(planId: string) {
        selectedPlan = planId;
        showPaymentModal = true;
        const plan = plans.find(p => p.id === planId);
        if (plan) {
            paymentForm.transfer_amount = plan.price;
        }
    }

    function submitPayment(e: Event) {
        e.preventDefault();
        if (!selectedPlan || !paymentForm.account_name) return;

        isSubmitting = true;
        
        router.post("/buy/confirm", {
            plan: selectedPlan,
            payment_method: "bca_transfer",
            account_name: paymentForm.account_name,
            transfer_amount: paymentForm.transfer_amount
        }, {
            onSuccess: () => {
                isSubmitting = false;
                paymentSuccess = true;
            },
            onFinish: () => {
                isSubmitting = false;
            }
        });
    }

    function closePaymentModal() {
        showPaymentModal = false;
        paymentSuccess = false;
        selectedPlan = null;
    }

    let hasActiveTrial = $derived(trial_info && trial_info.days_remaining > 0 && trial_info.subscription_status !== "active");
    let isSubscribed = $derived(trial_info?.subscription_status === "active");
</script>

<svelte:head>
    <title>Pilih Paket - OpticFlow</title>
</svelte:head>

<section class="min-h-screen bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 py-12 px-4">
    <!-- Background Effects -->
    <div class="fixed inset-0 overflow-hidden pointer-events-none">
        <div class="absolute -top-40 -right-40 w-96 h-96 bg-teal-500/10 rounded-full blur-3xl"></div>
        <div class="absolute -bottom-40 -left-40 w-96 h-96 bg-teal-500/10 rounded-full blur-3xl"></div>
    </div>

    <div class="max-w-6xl mx-auto relative z-10">
        <!-- Header -->
        <div class="text-center mb-12">
            <div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-teal-500/20 mb-6">
                <Sparkles class="w-8 h-8 text-teal-400" />
            </div>
            <h1 class="text-4xl font-bold text-white mb-4">
                Pilih Paket yang Sesuai
            </h1>
            <p class="text-slate-400 text-lg max-w-2xl mx-auto">
                Mulai dengan trial gratis 14 hari. Setup gratis, bayar transfer bank.
            </p>
        </div>

        <!-- Trial Banner -->
        {#if hasActiveTrial}
            <div class="mb-8 p-4 rounded-2xl bg-teal-500/10 border border-teal-500/20 text-center">
                <p class="text-teal-400">
                    <Sparkles class="w-5 h-5 inline mr-2" />
                    Trial aktif! Sisa <strong>{trial_info?.days_remaining} hari</strong> lagi.
                    <a href="/pos" class="ml-2 text-teal-300 hover:text-teal-200 underline">
                        Kembali ke Dashboard →
                    </a>
                </p>
            </div>
        {:else if isSubscribed}
            <div class="mb-8 p-4 rounded-2xl bg-green-500/10 border border-green-500/20 text-center">
                <p class="text-green-400">
                    <Check class="w-5 h-5 inline mr-2" />
                    Berlangganan aktif! Anda menggunakan paket <strong>{trial_info?.plan}</strong>.
                    <a href="/pos" class="ml-2 text-green-300 hover:text-green-200 underline">
                        Kembali ke Dashboard →
                    </a>
                </p>
            </div>
        {/if}

        <!-- Pricing Cards -->
        <div class="grid md:grid-cols-2 gap-8 mb-12">
            {#each plans as plan}
                <div class="relative rounded-3xl border {plan.popular ? 'border-teal-500/50 bg-teal-500/5' : 'border-slate-700/50 bg-slate-800/50'} backdrop-blur-xl p-8">
                    {#if plan.popular}
                        <div class="absolute -top-4 left-1/2 -translate-x-1/2">
                            <span class="px-4 py-1 rounded-full bg-gradient-to-r from-teal-500 to-teal-600 text-white text-sm font-medium">
                                Paling Populer
                            </span>
                        </div>
                    {/if}

                    <div class="flex items-center gap-4 mb-6">
                        <div class="w-12 h-12 rounded-xl {plan.popular ? 'bg-teal-500/20' : 'bg-slate-700/50'} flex items-center justify-center">
                            <plan.icon class="w-6 h-6 {plan.popular ? 'text-teal-400' : 'text-slate-400'}" />
                        </div>
                        <div>
                            <h3 class="text-xl font-bold text-white">{plan.name}</h3>
                            <p class="text-slate-400 text-sm">{plan.description}</p>
                        </div>
                    </div>

                    <div class="mb-2">
                        <span class="text-4xl font-bold text-white">Rp {formatPrice(plan.price)}</span>
                        <span class="text-slate-400">/{plan.period}</span>
                    </div>
                    <p class="text-xs text-slate-500 mb-6">Bayar transfer bank. Tidak auto-debit, cancel kapan saja.</p>

                    <ul class="space-y-3 mb-8">
                        {#each plan.features as feature}
                            <li class="flex items-center gap-3 text-slate-300">
                                <Check class="w-5 h-5 text-teal-400 flex-shrink-0" />
                                <span>{feature}</span>
                            </li>
                        {/each}
                    </ul>

                    {#if isSubscribed && trial_info?.plan === plan.id}
                        <button 
                            disabled
                            class="w-full py-3 px-4 rounded-xl bg-green-500/20 text-green-400 font-semibold flex items-center justify-center gap-2 cursor-default"
                        >
                            <Check class="w-5 h-5" />
                            Aktif
                        </button>
                    {:else}
                        <button 
                            onclick={() => selectPlan(plan.id)}
                            class="w-full py-3 px-4 rounded-xl {plan.popular ? 'bg-gradient-to-r from-teal-500 to-teal-600 hover:from-teal-600 hover:to-teal-700 text-white' : 'bg-slate-700 hover:bg-slate-600 text-white'} font-semibold transition-all flex items-center justify-center gap-2"
                        >
                            Pilih Paket
                            <ArrowRight class="w-5 h-5" />
                        </button>
                    {/if}
                </div>
            {/each}
        </div>

        <!-- Free Trial CTA -->
        {#if !hasActiveTrial && !isSubscribed}
            <div class="text-center">
                <div class="inline-block p-8 rounded-3xl bg-slate-800/50 border border-slate-700/50 backdrop-blur-xl">
                    <h3 class="text-2xl font-bold text-white mb-2">Belum yakin?</h3>
                    <p class="text-slate-400 mb-6">Coba OpticFlow gratis selama 14 hari. Setup gratis, kami bantu input data.</p>
                    <button 
                        onclick={startTrial}
                        disabled={isStartingTrial}
                        class="px-8 py-3 rounded-xl bg-gradient-to-r from-teal-500 to-teal-600 text-white font-semibold hover:from-teal-600 hover:to-teal-700 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
                    >
                        {#if isStartingTrial}
                            <Loader2 class="w-5 h-5 animate-spin" />
                            Memulai Trial...
                        {:else}
                            <Sparkles class="w-5 h-5" />
                            Coba Gratis 14 Hari
                        {/if}
                    </button>
                </div>
            </div>
        {/if}

        <!-- Trust Badges -->
        <div class="mt-16 flex flex-wrap justify-center gap-8 text-slate-500 text-sm">
            <div class="flex items-center gap-2">
                <Check class="w-4 h-4 text-teal-400" />
                <span>Cancel kapan saja, tanpa denda</span>
            </div>
            <div class="flex items-center gap-2">
                <Check class="w-4 h-4 text-teal-400" />
                <span>14 hari uji coba gratis</span>
            </div>
            <div class="flex items-center gap-2">
                <Check class="w-4 h-4 text-teal-400" />
                <span>Bayar transfer bank, tidak auto-debit</span>
            </div>
            <div class="flex items-center gap-2">
                <Check class="w-4 h-4 text-teal-400" />
                <span>Tidak ada biaya tersembunyi</span>
            </div>
        </div>
    </div>
</section>

<!-- Payment Modal -->
{#if showPaymentModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm">
        <div class="w-full max-w-md rounded-3xl bg-slate-800 border border-slate-700 p-8">
            {#if paymentSuccess}
                <div class="text-center">
                    <div class="w-16 h-16 rounded-full bg-green-500/20 flex items-center justify-center mx-auto mb-4">
                        <Check class="w-8 h-8 text-green-400" />
                    </div>
                    <h3 class="text-2xl font-bold text-white mb-2">Konfirmasi Diterima!</h3>
                    <p class="text-slate-400 mb-6">
                        Terima kasih! Tim kami akan memverifikasi pembayaran Anda dalam 1x24 jam.
                    </p>
                    <button 
                        onclick={closePaymentModal}
                        class="w-full py-3 px-4 rounded-xl bg-teal-500 hover:bg-teal-600 text-white font-semibold transition-colors"
                    >
                        Tutup
                    </button>
                </div>
            {:else}
                <div class="flex items-center justify-between mb-6">
                    <h3 class="text-xl font-bold text-white">Konfirmasi Pembayaran</h3>
                    <button onclick={closePaymentModal} class="text-slate-400 hover:text-white">
                        ✕
                    </button>
                </div>

                {@const selectedPlanData = plans.find(p => p.id === selectedPlan)}
                
                <div class="mb-6 p-4 rounded-xl bg-slate-700/50">
                    <div class="flex items-center gap-3 mb-4">
                        <Wallet class="w-5 h-5 text-teal-400" />
                        <span class="text-white font-medium">Transfer Bank BCA</span>
                    </div>
                    <div class="space-y-2 text-sm">
                        <div class="flex justify-between">
                            <span class="text-slate-400">Bank</span>
                            <span class="text-white font-medium">BCA</span>
                        </div>
                        <div class="flex justify-between">
                            <span class="text-slate-400">No. Rekening</span>
                            <span class="text-white font-medium">123-456-7890</span>
                        </div>
                        <div class="flex justify-between">
                            <span class="text-slate-400">Atas Nama</span>
                            <span class="text-white font-medium">PT OpticFlow Teknologi</span>
                        </div>
                        <div class="flex justify-between">
                            <span class="text-slate-400">Jumlah Transfer</span>
                            <span class="text-teal-400 font-bold">Rp {formatPrice(selectedPlanData?.price || 0)}</span>
                        </div>
                    </div>
                </div>

                <form onsubmit={submitPayment} class="space-y-4">
                    <div>
                        <label for="account-name" class="block text-sm font-medium text-slate-300 mb-2">
                            Nama Pemilik Rekening
                        </label>
                        <input 
                            id="account-name"
                            type="text" 
                            bind:value={paymentForm.account_name}
                            required
                            class="w-full px-4 py-3 rounded-xl bg-slate-900 border border-slate-700 text-white placeholder-slate-500 focus:outline-none focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 transition-colors"
                            placeholder="Contoh: Budi Santoso"
                        />
                    </div>

                    <button 
                        type="submit"
                        disabled={isSubmitting || !paymentForm.account_name}
                        class="w-full py-3 px-4 rounded-xl bg-gradient-to-r from-teal-500 to-teal-600 text-white font-semibold hover:from-teal-600 hover:to-teal-700 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
                    >
                        {#if isSubmitting}
                            <Loader2 class="w-5 h-5 animate-spin" />
                            Mengirim...
                        {:else}
                            <CreditCard class="w-5 h-5" />
                            Konfirmasi Pembayaran
                        {/if}
                    </button>
                </form>

                <p class="mt-4 text-xs text-slate-500 text-center">
                    Setelah konfirmasi, tim kami akan memverifikasi pembayaran dalam 1x24 jam.
                </p>
            {/if}
        </div>
    </div>
{/if}
