<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import {
        Monitor,
        Search,
        User,
        ShoppingCart,
        X,
        ChevronDown,
        ChevronUp,
        Trash2,
        MessageCircle,
        Printer,
        CreditCard,
        Wallet,
        Banknote,
    } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";
    import { openWhatsAppChat, generateReceiptMessage } from "@/lib/utils/whatsapp";

    interface Props {
        nextInvoice?: string;
        user_name?: string;
        view_only?: boolean;
        trial_days_remaining?: number;
    }

    let { nextInvoice = "INV-000001", user_name = "Kasir", view_only = false, trial_days_remaining = 0 }: Props = $props();

    let customerSearch = $state("");
    let selectedCustomer = $state<{ id: number; name: string; phone: string; email: string; loyalty_tier?: string; loyalty_points?: number } | null>(null);
    let customerResults = $state<{ id: number; name: string; phone: string; email: string }[]>([]);
    let showCustomerDropdown = $state(false);
    let tierDiscountPercent = $state(0);
    let tierDiscountAmount = $state(0);

    let prescription = $state({
        od: { sph: "", cyl: "", axis: "", pd: "" },
        os: { sph: "", cyl: "", axis: "", pd: "" },
    });

    let productSearch = $state("");
    let productResults = $state<{ id: number; name: string; sku: string; price: number; stock: number }[]>([]);
    let showProductDropdown = $state(false);

    interface CartItem {
        type: string;
        id: number | null;
        name: string;
        variant: string;
        price: number;
        quantity: number;
    }

    let cart = $state<CartItem[]>([]);
    let subtotal = $derived(cart.reduce((sum, item) => sum + item.price * item.quantity, 0));
    let discount = $state(0);
    let total = $derived(subtotal - discount);
    let paymentType = $state<"dp" | "lunas">("dp");
    let dpAmount = $state(0);
    let remaining = $derived(total - dpAmount);
    let paymentMethod = $state<"tunai" | "qris" | "transfer">("qris");
    let notes = $state("");
    let isSubmitting = $state(false);
    let lastOrderInvoiceNo = $state("");

    // Mobile UI state
    let showBillingPanel = $state(false);
    let activeTab = $state<"products" | "cart">("products");

    function updateClock() {
        const now = new Date();
        const hours = String(now.getHours()).padStart(2, "0");
        const minutes = String(now.getMinutes()).padStart(2, "0");
    }

    $effect(() => {
        updateClock();
        const interval = setInterval(updateClock, 60000);
        return () => clearInterval(interval);
    });

    async function searchCustomers() {
        if (customerSearch.length < 2) {
            customerResults = [];
            showCustomerDropdown = false;
            return;
        }

        try {
            const response = await fetch(`/pos/api/customers?q=${encodeURIComponent(customerSearch)}`, {
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
            });
            if (response.ok) {
                customerResults = await response.json();
                showCustomerDropdown = customerResults.length > 0;
            }
        } catch (e) {
            console.error("Failed to search customers:", e);
        }
    }

    function selectCustomer(customer: { id: number; name: string; phone: string; email: string }) {
        selectedCustomer = customer;
        customerSearch = `${customer.name} - ${customer.phone}`;
        showCustomerDropdown = false;
        customerResults = [];
    }

    async function searchProducts() {
        if (productSearch.length < 2) {
            productResults = [];
            showProductDropdown = false;
            return;
        }

        try {
            const response = await fetch(`/pos/api/products?q=${encodeURIComponent(productSearch)}`, {
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
            });
            if (response.ok) {
                productResults = await response.json();
                showProductDropdown = productResults.length > 0;
            }
        } catch (e) {
            console.error("Failed to search products:", e);
        }
    }

    function addToCart(item: { id: number; name: string; sku: string; price: number }) {
        const existing = cart.find(c => c.id === item.id && c.type === 'frame');
        if (existing) {
            existing.quantity += 1;
        } else {
            cart.push({
                type: 'frame',
                id: item.id,
                name: item.name,
                variant: item.sku,
                price: item.price,
                quantity: 1,
            });
        }
        productSearch = "";
        productResults = [];
        showProductDropdown = false;
        activeTab = "cart";
    }

    function removeFromCart(index: number) {
        cart.splice(index, 1);
    }

    function updateQuantity(index: number, delta: number) {
        const item = cart[index];
        item.quantity = Math.max(1, item.quantity + delta);
    }

    async function submitOrder() {
        if (cart.length === 0) return;
        isSubmitting = true;

        try {
            const response = await fetch("/app/pos/orders", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                    "X-Inertia": "true",
                },
                body: JSON.stringify({
                    customer_id: selectedCustomer?.id,
                    prescription,
                    items: cart,
                    payment_type: paymentType,
                    dp_amount: paymentType === "dp" ? dpAmount : 0,
                    payment_method: paymentMethod,
                    notes,
                    discount,
                }),
            });

            if (response.ok) {
                const result = await response.json();
                lastOrderInvoiceNo = result.invoice_no || "";
                
                if (selectedCustomer?.phone && paymentMethod === "qris") {
                    const message = generateReceiptMessage({
                        invoice: result.invoice_no || nextInvoice,
                        customer: selectedCustomer.name,
                        total: total,
                        payment_method: paymentMethod,
                        date: new Date().toLocaleDateString('id-ID'),
                    });
                    openWhatsAppChat(selectedCustomer.phone, message);
                }

                cart = [];
                discount = 0;
                dpAmount = 0;
                notes = "";
                prescription = {
                    od: { sph: "", cyl: "", axis: "", pd: "" },
                    os: { sph: "", cyl: "", axis: "", pd: "" },
                };
                showBillingPanel = false;
                activeTab = "products";
            }
        } catch (e) {
            console.error("Failed to submit order:", e);
        } finally {
            isSubmitting = false;
        }
    }
</script>

<svelte:head>
    <title>POS Kasir - OpticFlow</title>
</svelte:head>

<div class="h-screen flex flex-col bg-slate-50 dark:bg-slate-900">
    
    <header class="hidden lg:flex items-center justify-between px-6 py-4 bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700">
        <div>
            <h1 class="text-2xl font-bold text-slate-900 dark:text-white">Kasir (POS)</h1>
            <p class="text-sm text-slate-500 dark:text-slate-400">Invoice: {nextInvoice}</p>
        </div>
        <div class="text-right">
            <p class="text-sm text-slate-500 dark:text-slate-400">Kasir</p>
            <p class="font-semibold text-slate-900 dark:text-white">{user_name}</p>
        </div>
    </header>

    
    <header class="lg:hidden flex items-center justify-between px-4 py-3 bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 sticky top-0 z-20">
        <div>
            <h1 class="text-lg font-bold text-slate-900 dark:text-white">Kasir</h1>
            <p class="text-xs text-slate-500 dark:text-slate-400">{cart.length} item</p>
        </div>
        <button
            onclick={() => showBillingPanel = true}
            class="bg-teal-600 text-white px-4 py-2 rounded-lg font-bold text-sm shadow-lg shadow-teal-500/30"
        >
            Rp {total.toLocaleString('id-ID')}
        </button>
    </header>

    
    <div class="lg:hidden flex border-b border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 sticky top-14 z-10">
        <button
            onclick={() => activeTab = "products"}
            class="flex-1 py-3 text-sm font-medium border-b-2 transition-colors {activeTab === 'products' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 dark:text-slate-400'}"
        >
            <Search class="w-4 h-4 inline mr-1" />
            Produk
        </button>
        <button
            onclick={() => activeTab = "cart"}
            class="flex-1 py-3 text-sm font-medium border-b-2 transition-colors {activeTab === 'cart' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 dark:text-slate-400'}"
        >
            <ShoppingCart class="w-4 h-4 inline mr-1" />
            Keranjang
            {#if cart.length > 0}
                <span class="ml-1 bg-teal-600 text-white text-xs px-2 py-0.5 rounded-full">{cart.length}</span>
            {/if}
        </button>
    </div>

    <div class="flex-1 flex overflow-hidden">
        
        <main class="flex-1 overflow-y-auto p-4 lg:p-6">
            
            <div class="mb-6">
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
                    <User class="w-4 h-4 inline mr-1" />
                    Cari Pelanggan
                </label>
                <div class="relative">
                    <input
                        type="text"
                        bind:value={customerSearch}
                        oninput={searchCustomers}
                        placeholder="Nama atau nomor telepon"
                        class="w-full pl-4 pr-4 py-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-teal-500"
                    />
                    {#if showCustomerDropdown}
                        <div class="absolute top-full left-0 right-0 mt-2 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl shadow-lg max-h-60 overflow-y-auto z-30">
                            {#each customerResults as customer}
                                <button
                                    onclick={() => selectCustomer(customer)}
                                    class="w-full px-4 py-3 text-left hover:bg-slate-50 dark:hover:bg-slate-700 border-b border-slate-100 dark:border-slate-700 last:border-0"
                                >
                                    <p class="font-medium text-slate-900 dark:text-white">{customer.name}</p>
                                    <p class="text-sm text-slate-500 dark:text-slate-400">{customer.phone}</p>
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>
                {#if selectedCustomer}
                    <button
                        onclick={() => { selectedCustomer = null; customerSearch = ""; }}
                        class="mt-2 text-sm text-red-600 dark:text-red-400 hover:underline"
                    >
                        <X class="w-3 h-3 inline mr-1" />
                        Hapus pelanggan
                    </button>
                {/if}
            </div>

            
            <div class="hidden lg:grid lg:grid-cols-2 gap-6">
                
                <div>
                    <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
                        <Search class="w-4 h-4 inline mr-1" />
                        Cari Produk
                    </label>
                    <input
                        type="text"
                        bind:value={productSearch}
                        oninput={searchProducts}
                        placeholder="Nama produk atau SKU"
                        class="w-full px-4 py-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-teal-500 mb-4"
                    />
                    {#if showProductDropdown}
                        <div class="space-y-2">
                            {#each productResults as product}
                                <button
                                    onclick={() => addToCart(product)}
                                    class="w-full p-4 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl hover:border-teal-500 dark:hover:border-teal-500 transition text-left"
                                >
                                    <p class="font-medium text-slate-900 dark:text-white">{product.name}</p>
                                    <p class="text-sm text-slate-500 dark:text-slate-400">{product.sku}</p>
                                    <p class="text-teal-600 dark:text-teal-400 font-bold mt-1">Rp {product.price.toLocaleString('id-ID')}</p>
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>

                
                <div>
                    <h3 class="text-lg font-bold text-slate-900 dark:text-white mb-4">Keranjang</h3>
                    {#if cart.length === 0}
                        <div class="text-center py-12 text-slate-400 dark:text-slate-500">
                            <ShoppingCart class="w-12 h-12 mx-auto mb-3 opacity-50" />
                            <p>Belum ada item</p>
                        </div>
                    {:else}
                        <div class="space-y-3">
                            {#each cart as item, i}
                                <div class="flex items-center gap-3 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
                                    <div class="flex-1 min-w-0">
                                        <p class="font-medium text-slate-900 dark:text-white truncate">{item.name}</p>
                                        <p class="text-sm text-slate-500 dark:text-slate-400">{item.variant}</p>
                                        <p class="text-teal-600 dark:text-teal-400 font-bold text-sm">Rp {item.price.toLocaleString('id-ID')}</p>
                                    </div>
                                    <div class="flex items-center gap-2">
                                        <button onclick={() => updateQuantity(i, -1)} class="w-8 h-8 rounded-lg bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600">-</button>
                                        <span class="w-8 text-center font-medium">{item.quantity}</span>
                                        <button onclick={() => updateQuantity(i, 1)} class="w-8 h-8 rounded-lg bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600">+</button>
                                        <button onclick={() => removeFromCart(i)} class="w-8 h-8 rounded-lg text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20">
                                            <Trash2 class="w-4 h-4" />
                                        </button>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>

            
            <div class="lg:hidden">
                {#if activeTab === "products"}
                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
                            <Search class="w-4 h-4 inline mr-1" />
                            Cari Produk
                        </label>
                        <input
                            type="text"
                            bind:value={productSearch}
                            oninput={searchProducts}
                            placeholder="Nama produk atau SKU"
                            class="w-full px-4 py-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-teal-500 mb-4"
                        />
                        {#if showProductDropdown}
                            <div class="space-y-2">
                                {#each productResults as product}
                                    <button
                                        onclick={() => addToCart(product)}
                                        class="w-full p-4 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl hover:border-teal-500 dark:hover:border-teal-500 transition text-left"
                                    >
                                        <p class="font-medium text-slate-900 dark:text-white">{product.name}</p>
                                        <p class="text-sm text-slate-500 dark:text-slate-400">{product.sku}</p>
                                        <p class="text-teal-600 dark:text-teal-400 font-bold mt-1">Rp {product.price.toLocaleString('id-ID')}</p>
                                    </button>
                                {/each}
                            </div>
                        {:else if productSearch.length >= 2}
                            <div class="text-center py-8 text-slate-400">
                                <p>Tidak ada produk ditemukan</p>
                            </div>
                        {/if}
                    </div>
                {:else}
                    <div>
                        <h3 class="text-lg font-bold text-slate-900 dark:text-white mb-4">Keranjang ({cart.length})</h3>
                        {#if cart.length === 0}
                            <div class="text-center py-12 text-slate-400 dark:text-slate-500">
                                <ShoppingCart class="w-12 h-12 mx-auto mb-3 opacity-50" />
                                <p>Keranjang kosong</p>
                                <button onclick={() => activeTab = "products"} class="mt-4 text-teal-600 dark:text-teal-400 font-medium">
                                    Cari produk →
                                </button>
                            </div>
                        {:else}
                            <div class="space-y-3 mb-32">
                                {#each cart as item, i}
                                    <div class="flex items-center gap-3 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
                                        <div class="flex-1 min-w-0">
                                            <p class="font-medium text-slate-900 dark:text-white truncate">{item.name}</p>
                                            <p class="text-sm text-slate-500 dark:text-slate-400">{item.variant}</p>
                                            <p class="text-teal-600 dark:text-teal-400 font-bold text-sm">Rp {item.price.toLocaleString('id-ID')}</p>
                                        </div>
                                        <div class="flex items-center gap-2 shrink-0">
                                            <button onclick={() => updateQuantity(i, -1)} class="w-8 h-8 rounded-lg bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600">-</button>
                                            <span class="w-8 text-center font-medium">{item.quantity}</span>
                                            <button onclick={() => updateQuantity(i, 1)} class="w-8 h-8 rounded-lg bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600">+</button>
                                            <button onclick={() => removeFromCart(i)} class="w-8 h-8 rounded-lg text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20">
                                                <Trash2 class="w-4 h-4" />
                                            </button>
                                        </div>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    </div>
                {/if}
            </div>
        </main>

        
        <aside class="hidden lg:block w-96 border-l border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 p-6 overflow-y-auto">
            <h3 class="text-lg font-bold text-slate-900 dark:text-white mb-6">Tagihan</h3>
            
            <div class="space-y-4 mb-6">
                <div class="flex justify-between text-slate-600 dark:text-slate-400">
                    <span>Subtotal</span>
                    <span class="font-medium">Rp {subtotal.toLocaleString('id-ID')}</span>
                </div>
                <div>
                    <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Diskon (Rp)</label>
                    <input
                        type="number"
                        bind:value={discount}
                        class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white"
                    />
                </div>
                <div class="flex justify-between text-lg font-bold text-slate-900 dark:text-white pt-4 border-t border-slate-200 dark:border-slate-700">
                    <span>Total</span>
                    <span class="text-teal-600 dark:text-teal-400">Rp {total.toLocaleString('id-ID')}</span>
                </div>
            </div>

            <div class="mb-6">
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">Jenis Pembayaran</label>
                <div class="grid grid-cols-2 gap-2">
                    <button
                        onclick={() => paymentType = "dp"}
                        class="py-3 px-4 rounded-xl border-2 font-medium transition {paymentType === 'dp' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                    >
                        DP
                    </button>
                    <button
                        onclick={() => paymentType = "lunas"}
                        class="py-3 px-4 rounded-xl border-2 font-medium transition {paymentType === 'lunas' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                    >
                        Lunas
                    </button>
                </div>
                {#if paymentType === "dp"}
                    <div class="mt-3">
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Jumlah DP (Rp)</label>
                        <input
                            type="number"
                            bind:value={dpAmount}
                            class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white"
                        />
                        <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Sisa: Rp {remaining.toLocaleString('id-ID')}</p>
                    </div>
                {/if}
            </div>

            <div class="mb-6">
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">Metode Pembayaran</label>
                <div class="space-y-2">
                    <button
                        onclick={() => paymentMethod = "tunai"}
                        class="w-full py-3 px-4 rounded-xl border-2 font-medium transition flex items-center gap-3 {paymentMethod === 'tunai' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                    >
                        <Banknote class="w-5 h-5" />
                        Tunai
                    </button>
                    <button
                        onclick={() => paymentMethod = "qris"}
                        class="w-full py-3 px-4 rounded-xl border-2 font-medium transition flex items-center gap-3 {paymentMethod === 'qris' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                    >
                        <CreditCard class="w-5 h-5" />
                        QRIS
                    </button>
                    <button
                        onclick={() => paymentMethod = "transfer"}
                        class="w-full py-3 px-4 rounded-xl border-2 font-medium transition flex items-center gap-3 {paymentMethod === 'transfer' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                    >
                        <Wallet class="w-5 h-5" />
                        Transfer
                    </button>
                </div>
            </div>

            <div class="mb-6">
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Catatan</label>
                <textarea
                    bind:value={notes}
                    rows="3"
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white resize-none"
                    placeholder="Catatan untuk lab/kasir"
                ></textarea>
            </div>

            <button
                onclick={submitOrder}
                disabled={isSubmitting || cart.length === 0}
                class="w-full py-4 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-bold text-lg shadow-lg shadow-teal-500/30 transition"
            >
                {#if isSubmitting}
                    Menyimpan...
                {:else}
                    Simpan & Masuk Lab
                {/if}
            </button>
        </aside>
    </div>

    
    {#if showBillingPanel}
        <div class="fixed inset-0 z-50 lg:hidden">
            <div class="absolute inset-0 bg-black/50" onclick={() => showBillingPanel = false}></div>
            <div class="absolute bottom-0 left-0 right-0 bg-white dark:bg-slate-800 rounded-t-2xl max-h-[90vh] overflow-y-auto">
                <div class="sticky top-0 bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 px-4 py-3 flex items-center justify-between">
                    <h3 class="text-lg font-bold text-slate-900 dark:text-white">Tagihan</h3>
                    <button onclick={() => showBillingPanel = false} class="p-2 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-700">
                        <X class="w-5 h-5 text-slate-600 dark:text-slate-400" />
                    </button>
                </div>

                <div class="p-4 space-y-6">
                    <div class="space-y-3">
                        <div class="flex justify-between text-slate-600 dark:text-slate-400">
                            <span>Subtotal</span>
                            <span class="font-medium">Rp {subtotal.toLocaleString('id-ID')}</span>
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Diskon (Rp)</label>
                            <input
                                type="number"
                                bind:value={discount}
                                class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white"
                            />
                        </div>
                        <div class="flex justify-between text-xl font-bold text-slate-900 dark:text-white pt-3 border-t border-slate-200 dark:border-slate-700">
                            <span>Total</span>
                            <span class="text-teal-600 dark:text-teal-400">Rp {total.toLocaleString('id-ID')}</span>
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">Jenis Pembayaran</label>
                        <div class="grid grid-cols-2 gap-2">
                            <button
                                onclick={() => paymentType = "dp"}
                                class="py-3 px-4 rounded-xl border-2 font-medium transition {paymentType === 'dp' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                            >
                                DP
                            </button>
                            <button
                                onclick={() => paymentType = "lunas"}
                                class="py-3 px-4 rounded-xl border-2 font-medium transition {paymentType === 'lunas' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                            >
                                Lunas
                            </button>
                        </div>
                        {#if paymentType === "dp"}
                            <div class="mt-3">
                                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Jumlah DP (Rp)</label>
                                <input
                                    type="number"
                                    bind:value={dpAmount}
                                    class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white"
                                />
                                <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Sisa: Rp {remaining.toLocaleString('id-ID')}</p>
                            </div>
                        {/if}
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">Metode Pembayaran</label>
                        <div class="space-y-2">
                            <button
                                onclick={() => paymentMethod = "tunai"}
                                class="w-full py-3 px-4 rounded-xl border-2 font-medium transition flex items-center gap-3 {paymentMethod === 'tunai' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                            >
                                <Banknote class="w-5 h-5" />
                                Tunai
                            </button>
                            <button
                                onclick={() => paymentMethod = "qris"}
                                class="w-full py-3 px-4 rounded-xl border-2 font-medium transition flex items-center gap-3 {paymentMethod === 'qris' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                            >
                                <CreditCard class="w-5 h-5" />
                                QRIS
                            </button>
                            <button
                                onclick={() => paymentMethod = "transfer"}
                                class="w-full py-3 px-4 rounded-xl border-2 font-medium transition flex items-center gap-3 {paymentMethod === 'transfer' ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400'}"
                            >
                                <Wallet class="w-5 h-5" />
                                Transfer
                            </button>
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Catatan</label>
                        <textarea
                            bind:value={notes}
                            rows="3"
                            class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white resize-none"
                            placeholder="Catatan untuk lab/kasir"
                        ></textarea>
                    </div>

                    <button
                        onclick={submitOrder}
                        disabled={isSubmitting || cart.length === 0}
                        class="w-full py-4 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-bold text-lg shadow-lg shadow-teal-500/30 transition"
                    >
                        {#if isSubmitting}
                            Menyimpan...
                        {:else}
                            Simpan & Masuk Lab
                        {/if}
                    </button>
                </div>
            </div>
        </div>
    {/if}
</div>
