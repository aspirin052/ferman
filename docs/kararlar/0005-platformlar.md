# 0005 — Desteklenen platformlar ve öncelik

**Durum:** Kabul · **Tarih:** 2026-12-08

## Bağlam

Pilot müşteri ARD'de ~350 Windows Server, ~50 Linux sunucu (çoğu Ubuntu) ve ~100 Windows 11 istemci var. Pardus, Debian tabanlı olduğu için Debian ve Ubuntu desteği düşük maliyetlidir.

## Karar

- **Öncelik Windows:** Windows 10/11 ve Windows Server 2016, 2019, 2022, 2025.
- **Resmi Linux desteği (MVP):** Pardus güncel sürüm, Debian 12/13, Ubuntu 22.04/24.04/26.04 LTS.
- **Sonraki fazlar:** Red Hat ailesi (Rocky Linux, AlmaLinux).

## Sonuçlar

- Linux ajanı dpkg/apt, snap ve systemd'yi destekler; Ubuntu'nun unattended-upgrades aracıyla çakışmamalıdır.
- ARD'deki makinelerin %80'i sunucu olduğu için yama ve yeniden başlatma en yüksek risktir: pilot sırası istemciler → test sunucuları → üretim; bakım penceresi dışında ve onaysız yeniden başlatma yok.
