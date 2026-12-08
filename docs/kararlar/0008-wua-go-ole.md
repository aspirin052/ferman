# 0008 — Windows Update ve WMI'ye go-ole ile COM üzerinden erişim

**Durum:** Önerildi · **Tarih:** 2026-12-08

## Bağlam

Windows Update Agent API (WUA) ve WMI, COM otomasyon (IDispatch) arayüzleridir. Go standart kütüphanesi COM çağıramaz. Seçenekler:

1. PowerShell'i alt süreç olarak çalıştırıp çıktısını ayrıştırmak.
2. IDispatch çağrılarını `syscall` ile elle yazmak.
3. `github.com/go-ole/go-ole` kütüphanesini kullanmak.

## Karar

`github.com/go-ole/go-ole` v1.3.0 (MIT lisansı) ve onun gerektirdiği `golang.org/x/sys` kullanılır. COM erişimi yalnızca `_windows.go` dosyalarında bulunur.

- PowerShell alt süreci yavaştır, dil ve sürüm farklarına göre çıktısı değişir, hata kodları kaybolur ve PowerShell kısıtlı (Constrained Language Mode) sunucularda çalışmayabilir.
- Elle IDispatch yazmak, go-ole'nin yıllardır sahada denenmiş kodunu yeniden yazmak demektir; VARIANT bellek yönetimindeki hatalar ajanı SYSTEM yetkisiyle çökertir.
- go-ole, WMI kütüphanelerinin de temelidir; F2 envanter fazında aynı bağımlılık kullanılır.
- `golang.org/x/sys` Go ekibinin yarı-standart paketidir; Windows sürümünü okumak (`RtlGetVersion`) ve ileride servis yönetimi için gereklidir.

## Sonuçlar

- go.mod'a iki dış bağımlılık eklendi. go-ole'nin son sürümü 2023 tarihli; bakımı yavaş ama API'si kararlı. Gerekirse depoya alınıp (fork) bakımı üstlenilebilir.
- Karar, F0 Windows Update denemesinin sonuçlarına bağlıdır: [docs/deneyler/windows-update-api.md](../deneyler/windows-update-api.md). Deneme Server 2016–2025 ve Windows 11'de başarılı olursa "Kabul"e çekilir.
