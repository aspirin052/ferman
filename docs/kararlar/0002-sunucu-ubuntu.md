# 0002 — FERMAN sunucusu Ubuntu'da çalışır

**Durum:** Kabul · **Tarih:** 2026-12-08

## Bağlam

Hedef müşteriler (ilk olarak ARD) Windows ağırlıklı. WMI gibi Windows'a özgü işlemler ajan tarafında yapılır; sunucunun Windows olması teknik olarak gerekmez. Windows'a özgü tek sunucu işi, yeni PC'nin domain'e katılması için offline domain join dosyası üretmektir.

## Karar

- FERMAN sunucusu yalnızca Ubuntu Server'da (22.04 / 24.04 / 26.04 LTS) çalışır. Windows Server kurulum paketi yapılmaz.
- Kurulum yolları: .deb paketi, Docker Compose ve hazır sanal makine imajı (Hyper-V VHDX, VMware OVA).
- Offline domain join dosyalarını, domain'e üye bir Windows sunucuda çalışan FERMAN ajanı "Windows yardımcı" rolüyle üretir. Ayrı bir proxy sunucu gerekmez.

## Sonuçlar

- Tek sunucu işletim sistemi: test yükü yarıya iner, Windows Server lisansı gerekmez.
- Linux bilmeyen KOBİ, hazır sanal makineyi Hyper-V'ye aktarır ve kurulumu tarayıcıdan bitirir.
