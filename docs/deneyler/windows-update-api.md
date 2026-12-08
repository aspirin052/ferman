# F0 denemesi: Windows Update API

## Amaç

F5 yama yönetimine başlamadan önce şu soruları yanıtlamak:

1. Go'dan Windows Update Agent (WUA) COM API'si Server 2016, 2019, 2022, 2025 ve Windows 11'de sorunsuz çağrılabiliyor mu?
2. Bir arama ne kadar sürüyor? (Ajan tasarımında zaman aşımı ve eşzamanlılık bunu belirler.)
3. ARD makineleri güncellemeyi Microsoft'tan mı, WSUS'tan mı alıyor?
4. Bekleyen yeniden başlatma bilgisi ve güncellemelerin "yeniden başlatma gerektirebilir" bilgisi güvenilir mi? (Sunucu bakım pencereleri buna dayanacak.)

## Araç

`ferman-wuaprobe` yalnızca **okur**: arama yapar ve raporlar. Hiçbir şey indirmez, kurmaz, gizlemez veya onaylamaz. Arama, makinenin ayarlı güncelleme kaynağıyla (Microsoft Update veya WSUS) konuşur; bu ağ trafiği dışında makinede bir değişiklik olmaz. Yine de ilk denemeyi bir test sanal makinesinde yapın.

Derleme (macOS veya Linux'ta):

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/ferman-wuaprobe.exe ./cmd/ferman-wuaprobe
```

Çalıştırma (Windows'ta, yönetici PowerShell'de):

```powershell
.\ferman-wuaprobe.exe -json "$env:COMPUTERNAME-wua.json"
```

Seçenekler:

- `-offline`: güncelleme kaynağına gitmeden, WUA'nın önbelleğindeki veriyle arar. Hızlıdır ama eski olabilir.
- `-criteria "..."`: WUA arama ölçütü. Varsayılan: `IsInstalled=0 and IsHidden=0 and Type='Software'`.
- `-timeout 30m`: arama bu süreyi aşarsa araç çıkar (çıkış kodu 3).

Binary henüz imzasız olduğu için SmartScreen veya antivirüs uyarı verebilir.

## Test matrisi

Her satır için JSON çıktısını saklayın ve tabloyu doldurun. Mümkünse aynı makinede bir kez çevrimiçi, bir kez `-offline` çalıştırın.

| Makine | Sürüm | Kaynak (WSUS/MU) | Çevrimiçi süre | Offline süre | Güncelleme sayısı | Bekleyen restart | Sonuç / hata |
|---|---|---|---|---|---|---|---|
| | Server 2016 | | | | | | |
| | Server 2019 | | | | | | |
| | Server 2022 | | | | | | |
| | Server 2025 | | | | | | |
| | Windows 11 | | | | | | |
| | Server Core (herhangi) | | | | | | |

Ek olarak denenecekler:

- **SYSTEM hesabıyla:** ajan SYSTEM olarak çalışacak. `psexec -s` ile veya zamanlanmış görevle bir kez çalıştırın.
- **Proxy arkasındaki bir sunucu:** hata kodu `0x8024402C` / `0x80072EE2` bekleniyor; çıktının bu kodu gösterdiğini doğrulayın.
- **Windows Update servisi durdurulmuşken:** aracın anlaşılır bir hata verip vermediği.

## Sonuçlar

_Deneme yapıldıktan sonra doldurulacak._ Sonuçlara göre karar 0008 (go-ole) "Kabul"e çekilir veya yeniden değerlendirilir.
