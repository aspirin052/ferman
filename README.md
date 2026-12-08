# FERMAN

**FERMAN**, 1000 uç noktaya kadar Windows ve Linux cihazları tek bir web konsolundan yöneten, açık kaynak ve hafif bir uç nokta yönetim sistemidir. Microsoft Configuration Manager (SCCM) için KOBİ'lere uygun bir alternatif olmayı hedefler.

> **Durum:** Erken geliştirme (Faz 0). Henüz üretimde kullanıma uygun değildir.

## Neden FERMAN?

| | SCCM | FERMAN |
|---|---|---|
| Kurulum | SQL Server, IIS, WSUS, birden çok site sistemi | Tek sunucu, tek binary veya hazır sanal makine; hedef 30 dakika |
| Geri bildirim | İstemciler politikayı aralıklarla çeker | Ajanla kalıcı bağlantı, saniyeler içinde cevap |
| Platform | Ağırlıklı olarak Windows | Windows ve Linux aynı konsolda |
| Lisans | Ticari | AGPL-3.0, açık kaynak |

## Desteklenen platformlar (hedef)

- **Ajan:** Windows 10/11, Windows Server 2016–2025, Pardus, Debian 12/13, Ubuntu 22.04/24.04/26.04 LTS
- **Sunucu:** Ubuntu Server (.deb paketi, Docker Compose veya hazır sanal makine imajı)
- **Sonraki fazlar:** Red Hat ailesi (Rocky Linux, AlmaLinux)

## MVP (v0.1) kapsamı

1. Ajan kaydı ve mTLS ile güvenli kalıcı bağlantı
2. Envanter (donanım, yazılım, servisler, Windows Server rolleri)
3. Cihaz grupları (statik ve kurallı)
4. Uzaktan komut (PowerShell, bash) ve anlık sorgu
5. Yazılım dağıtımı (MSI/EXE, winget, Office Deployment Tool, .deb/apt)
6. Yama yönetimi (Windows Update, apt), halkalar ve sunucular için bakım pencereleri
7. Yeni PC kurulum şablonları: uygulama seti, domain'e katılma, AD grupları, yazıcılar
8. Türkçe web konsolu, Active Directory / LDAP ile giriş

Ayrıntılı plan ve alınan kararlar için [`docs/kararlar`](docs/kararlar) klasörüne bakın.

## Depo yapısı

```
cmd/ferman-server   FERMAN sunucusu (Ubuntu)
cmd/ferman-agent    Uç noktalarda çalışan ajan (Windows ve Linux)
internal/           Paylaşılan iç paketler
docs/kararlar       Mimari karar kayıtları (ADR)
```

## Derleme

Go 1.24 veya üstü gerekir.

```sh
go build ./...
go test ./...

# Windows ajanı (Linux'tan çapraz derleme)
GOOS=windows GOARCH=amd64 go build -o ferman-agent.exe ./cmd/ferman-agent
```

## Katkı

Katkılarınızı memnuniyetle karşılıyoruz. İlk pull request'inizden önce lütfen [CLA.md](CLA.md) belgesini okuyun ve onaylayın. Güvenlik açıklarını herkese açık issue olarak değil, [SECURITY.md](SECURITY.md) içindeki yolla bildirin.

## Lisans

FERMAN, [GNU Affero General Public License v3.0](LICENSE) ile lisanslanmıştır. FERMAN'ı kendi kurumunuzda serbestçe kullanabilirsiniz. Değiştirilmiş bir sürümü başkalarına (ağ üzerinden kullandırmak dahil) sunarsanız, değişikliklerinizin kaynak kodunu da aynı lisansla paylaşmanız gerekir.

---

### English summary

FERMAN is an open-source, lightweight endpoint management system for up to 1,000 Windows and Linux devices, aimed at small and medium businesses as an alternative to Microsoft Configuration Manager (SCCM). It is in early development. Licensed under AGPL-3.0.
