# 0001 — Ajan ve sunucu Go ile yazılır

**Durum:** Kabul · **Tarih:** 2026-12-08

## Bağlam

Ajan hem Windows hem Linux'ta, ek çalışma zamanı (runtime) gerektirmeden çalışmalı. Sunucu 1000 kalıcı ajan bağlantısını tek makinede taşımalı.

## Karar

Ajan ve sunucu Go ile yazılır.

## Sonuçlar

- Tek statik binary; .NET, Python veya Java kurulumu gerekmez. Aynı koddan Windows ve Linux için çapraz derleme.
- Goroutine'ler sayesinde 1000 bağlantı tek sunucuda rahatça taşınır; ajan boşta 15–30 MB bellek kullanır.
- Windows API'leri (WMI, Windows Update Agent COM) C#'a göre daha zahmetli; `go-ole` / WMI kütüphaneleri veya gerektiğinde PowerShell ile çözülür. F0'da Windows Update API için deneme yapılır.
- İmzasız Go binary'leri antivirüslerde yanlış alarm üretebilir; bkz. 0004.
