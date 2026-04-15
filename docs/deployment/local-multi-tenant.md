# Local Multi-Tenant Development Setup

## Problem

OpticFlow menggunakan subdomain-based routing untuk multi-tenant architecture:
- Production: `toko-gajah.opticflow.app`
- Development: `toko-gajah.opticflow.test`

Di local development, domain subdomain tidak otomatis resolve ke `127.0.0.1`. Setelah create tenant baru, browser akan loading selamanya karena DNS resolution failed.

## Solution

Gunakan **managed `/etc/hosts` entries** untuk development. Script `manage-hosts.sh` mengotomatisasi penambahan dan pengelolaan domain tenant.

## Quick Start

### 1. Initialize `/etc/hosts`

```bash
sudo ./scripts/manage-hosts.sh init
```

Ini akan menambahkan marker section di `/etc/hosts`:
```
# OpticFlow Dev Domains - START
# OpticFlow Dev Domains - END
```

### 2. Add Tenant Domain

Setelah create tenant baru (misal: `toko-gajah`):

```bash
sudo ./scripts/manage-hosts.sh add toko-gajah
```

Output:
```
✓ Added toko-gajah.opticflow.test to /etc/hosts
  You can now access: http://toko-gajah.opticflow.test
```

### 3. Access Your Tenant

Buka browser: `http://toko-gajah.opticflow.test/pos`

## All Commands

```bash
# Initialize hosts file (one-time setup)
sudo ./scripts/manage-hosts.sh init

# Add a new tenant domain
sudo ./scripts/manage-hosts.sh add <tenant-slug>

# List all registered domains
./scripts/manage-hosts.sh list

# Remove a specific tenant
sudo ./scripts/manage-hosts.sh remove <tenant-slug>

# Remove all OpticFlow domains
sudo ./scripts/manage-hosts.sh cleanup

# Show help
./scripts/manage-hosts.sh help
```

## Examples

```bash
# Add multiple tenants
sudo ./scripts/manage-hosts.sh add optik-banjarbaru
sudo ./scripts/manage-hosts.sh add optik-martapura
sudo ./scripts/manage-hosts.sh add optik-barito

# List all domains
./scripts/manage-hosts.sh list
# Output:
# OpticFlow domains in /etc/hosts:
#   http://optik-banjarbaru.opticflow.test
#   http://optik-barito.opticflow.test
#   http://optik-martapura.opticflow.test

# Remove a tenant you no longer need
sudo ./scripts/manage-hosts.sh remove optik-barito
```

## How It Works

1. Script menambahkan entry ke `/etc/hosts` dengan format:
   ```
   127.0.0.1       <slug>.opticflow.test
   ```

2. Entry ditempatkan di antara marker comments:
   ```
   # OpticFlow Dev Domains - START
   127.0.0.1       toko-gajah.opticflow.test
   # OpticFlow Dev Domains - END
   ```

3. Browser resolve domain ke localhost → Go Fiber handle subdomain routing

## Why Not Path-Based Routing?

Kami memilih untuk **tidak** menggunakan path-based routing di development karena:

1. **100% parity dengan production** - Behavior di dev sama persis dengan production
2. **No code duplication** - Tidak perlu maintain 2 routing logic terpisah
3. **Real testing** - Testing subdomain routing secara real, bukan mock
4. **Simpler codebase** - Codebase lebih clean tanpa conditional routing

Trade-off: Perlu jalankan script `add` setiap kali create tenant baru (1 command, 2 detik).

## Troubleshooting

### "Permission denied" error

Script butuh sudo access untuk edit `/etc/hosts`. Jalankan dengan:
```bash
sudo ./scripts/manage-hosts.sh add <slug>
```

### Domain still not working

1. Flush DNS cache:
   ```bash
   # macOS
   sudo dscacheutil -flushcache
   sudo killall -HUP mDNSResponder
   
   # Linux
   sudo systemctl restart systemd-resolved
   ```

2. Verify entry exists:
   ```bash
   grep "opticflow.test" /etc/hosts
   ```

3. Test with curl:
   ```bash
   curl http://toko-gajah.opticflow.test:8080
   ```

### Accidentally added wrong slug

Remove dan add ulang:
```bash
sudo ./scripts/manage-hosts.sh remove wrong-slug
sudo ./scripts/manage-hosts.sh add correct-slug
```

## Alternative: Wildcard DNS Services

Jika tidak mau manual add domain setiap kali, bisa pakai layanan eksternal:

### ngrok (Recommended for sharing)
```bash
ngrok http 8080 --host-header="localhost:8080"
```

Akan dapat URL seperti: `abc123.ngrok.io` → semua subdomain `*.abc123.ngrok.io` otomatis resolve.

**Kekurangan**: Butuh internet, URL berubah tiap restart (free tier).

### dnsmasq (Advanced, macOS/Linux)
```bash
brew install dnsmasq

# Configure wildcard resolution
echo "address=/.opticflow.test/127.0.0.1" > /usr/local/etc/dnsmasq.conf
sudo brew services restart dnsmasq
```

**Keuntungan**: Semua `*.opticflow.test` otomatis resolve tanpa manual add.
**Kekurangan**: Setup lebih kompleks, butuh service running di background.

## Best Practices

1. **Use meaningful slugs** - Gunakan nama yang mudah diingat: `optik-banjarbaru` bukan `test-123`
2. **Cleanup regularly** - Hapus tenant testing yang sudah tidak dipakai: `./scripts/manage-hosts.sh cleanup`
3. **Document tenants** - Catat slug yang sudah dibuat di README local atau notes
4. **Backup before cleanup** - Jika ragu, export list dulu: `./scripts/manage-hosts.sh list > tenants-backup.txt`
