# 0006 — MVP kapsamı ve kurulum şablonları

**Durum:** Kabul · **Tarih:** 2026-12-08

## Bağlam

Teknik ekibin en çok zaman harcadığı işlerden biri yeni PC hazırlamak: Windows kurulumu, uygulamalar, domain'e katılma, gruplar ve yazıcılar. PXE ile sıfırdan imaj ayrı ve zor bir iştir; uygulama, domain ve yazıcı adımları ise MVP'deki dağıtım altyapısının üzerine kurulabilir.

## Karar

MVP (v0.1), 30 haftada şunları içerir: ajan kaydı ve mTLS, envanter, cihaz grupları, uzaktan komut ve anlık sorgu, yazılım dağıtımı, yama yönetimi, **yeni PC kurulum şablonları** (provisioning USB ile ajan, uygulama seti, bilgisayar adı kuralı, offline domain join ile OU'ya katılma, AD grupları, yazıcılar), Türkçe web konsolu ve AD/LDAP girişi.

PXE ile sıfırdan Windows kurulumu MVP'den hemen sonraki fazdır (Faz 2).

## Sonuçlar

- MVP tamam sayılır: ARD'de 50+ cihazda 2 hafta envanter güncel kalıyor, bir uygulama ve bir aylık Windows yaması FERMAN ile dağıtılıyor, en az bir yeni PC şablonla elle müdahalesiz domain'e katılıp kullanıma hazır oluyorsa.
- Ücretli uygulama lisansları MVP kapsamında değildir; lisans gerektiren ayarlar elle yapılır.
