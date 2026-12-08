# CLAUDE.md — FERMAN proje hafızası

Bu dosya, FERMAN üzerinde çalışan Claude oturumları için kalıcı bağlamdır. Claude oturumlar arasında hafıza tutmaz; projeyle ilgili her önemli karar burada ya da `docs/kararlar/` altında yazılı olmalıdır.

## Proje özeti

- **Ne:** SCCM'e hafif, açık kaynak alternatif. 1000 uç noktaya kadar Windows ve Linux yönetimi.
- **Kim:** Proje sahibi @aspirin052 (karar, gözden geçirme, test; haftada ~30 saat) + Claude (kodun çoğunu yazar).
- **Pilot:** ARD şirketi: ~350 Windows Server, ~50 Linux sunucu (çoğu Ubuntu 22.04/24.04, yeniler 26.04), ~100 Windows 11 istemci. Tüm Windows makineler Active Directory'de.
- **Dil:** Kullanıcıyla Türkçe konuşulur. Kod, tanımlayıcılar ve commit mesajları İngilizce; kullanıcıya dönük metinler (konsol, belgeler) Türkçe.

## Temel kararlar (ayrıntı: docs/kararlar)

| Konu | Karar |
|---|---|
| Dil | Go (ajan + sunucu), tek statik binary |
| Sunucu işletim sistemi | Ubuntu; KOBİ'lere hazır sanal makine imajı (Hyper-V VHDX, VMware OVA) |
| Veritabanı | PostgreSQL |
| Lisans | AGPL-3.0, tek lisans; dış katkılar CLA ile |
| Windows imzası | SignPath Foundation (ücretsiz OSS programı); yedek plan OV sertifika |
| Güncelleme güveni | Kendi Ed25519 anahtarımız; ajan doğrulayamadığı hiçbir şeyi çalıştırmaz |
| İmza biçimi | Ayrık `DOSYA.sig` JSON zarfı; ad+sürüm+SHA-256+boyut imzalanır; release + çevrimdışı recovery anahtarı (0007, önerildi) |
| Linux paket imzası | Kendi GPG anahtarımız |
| Platform önceliği | Windows (istemci + Server 2016–2025) önce; Pardus, Debian, Ubuntu resmi; Red Hat ailesi sonra |
| Windows COM (WUA, WMI) | `go-ole` + `golang.org/x/sys` (0008, önerildi; WUA denemesine bağlı) |
| Domain katılımı | Offline domain join; dosyayı domain'e üye bir Windows sunucudaki ajan üretir |

## Yol haritası

MVP (v0.1) 30 hafta, 8 faz:

| Faz | Hafta | İçerik |
|---|---|---|
| F0 Hazırlık | 1–2 | Depo, CI, güncelleme imza anahtarı, Windows Update API denemesi |
| F1 Temel bağlantı | 3–6 | Ajan kaydı, mTLS, konsol iskeleti, giriş |
| F2 Envanter | 7–10 | WMI, sunucu rolleri, Linux toplayıcı, cihaz grupları |
| F3 Komut ve sorgu | 11–13 | PowerShell/bash, anlık sorgu |
| F4 Yazılım dağıtımı | 14–18 | Paket deposu, MSI, winget, Office, apt |
| F5 Yama yönetimi | 19–23 | Windows Update, apt, halkalar, sunucu bakım pencereleri |
| F6 Kurulum şablonları | 24–27 | Provisioning USB, uygulama seti, domain, AD grupları, yazıcılar |
| F7 Pilot hazırlığı | 28–30 | Ubuntu kurulumu, sanal makine imajı, ajan MSI, belgeler |

MVP sonrası: Faz 2 İmaj (PXE), Faz 3 Güvenlik (CVE, CIS/KVKK), Faz 4 Operasyon (Red Hat, uzak masaüstü), Faz 5 Ölçek ve zekâ.

**Şu anki durum:** F0 sürüyor. Depo iskeleti kuruldu. Ed25519 imza paketi (`internal/signing`) ve `ferman-sign` aracı yazıldı; üretim anahtarı henüz üretilmedi (`docs/guncelleme-anahtari.md`), gömülü anahtar listesi boş olduğundan ajan her imzayı reddeder. Windows Update denemesi için `ferman-wuaprobe` yazıldı; gerçek Windows makinelerde çalıştırılması bekleniyor (`docs/deneyler/windows-update-api.md`).

## Kod kuralları

- Go 1.24+. Dış bağımlılık eklemeden önce gerekçesini PR açıklamasına yaz; standart kütüphane öncelikli.
- `cmd/` altında yalnızca giriş noktaları; mantık `internal/` altında.
- Platforma özel kod `_windows.go` / `_linux.go` dosya son ekleriyle ayrılır.
- Her paket testli; `go vet ./...` ve `go test ./...` temiz olmadan PR açılmaz.
- Güvenlik: ajan root/SYSTEM ile çalışır. Ağdan gelen hiçbir komut, paket veya güncelleme imza doğrulaması olmadan çalıştırılmaz. Gizli bilgiler (şifre, token) loglara yazılmaz.
- Üretim sunucularını etkileyen her özellik (yama, yeniden başlatma) varsayılan olarak güvenli tarafta olmalı: onay ve bakım penceresi olmadan yeniden başlatma yok.

## Çalışma şekli

- İlk iskelet commit'i dışında tüm işler dal + pull request ile gönderilir; @aspirin052 inceleyip birleştirir.
- Yeni bir mimari karar alındığında `docs/kararlar/` altına numaralı bir kayıt eklenir ve yukarıdaki tablo güncellenir.
- Plan belgesi ve Whiteboard claude.ai üzerinde tutuluyor; bu dosya depodaki doğruluk kaynağıdır.
