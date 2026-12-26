<p align="center">
  <img src="docs/images/logo.png" width="140" alt="Phoenix VPN">
</p>

<h1 align="center">🔥 Phoenix VPN</h1>

<p align="center">
  <a href="https://github.com/mahyarjafary61270-beep/mahis/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/mahyarjafary61270-beep/mahis/build.yml?branch=main&label=Build&logo=github&logoColor=white" alt="Build"></a>
  <a href="https://github.com/mahyarjafary61270-beep/mahis/releases/latest"><img src="https://img.shields.io/github/v/release/mahyarjafary61270-beep/mahis?label=Version&logo=github&logoColor=white&color=e8590c" alt="Version"></a>
  <img src="https://img.shields.io/badge/Platform-Windows%20x64-0078d4?logo=windows11&logoColor=white" alt="Windows x64">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-8250df" alt="GPL-3.0"></a>
  <img src="https://img.shields.io/badge/Made%20by-Mehyar-e8590c?logo=apacheSpark&logoColor=white" alt="Made by Mehyar">
</p>

<p align="center">
  کلاینت VPN مدرن، سریع و شیشه‌ای برای ویندوز — ساخته شده توسط <b>مهیار</b> 🔥<br>
  A modern, fast, glassy VPN client for Windows — built by <b>Mehyar</b>
</p>

---

## 🇮🇷 فارسی

**Phoenix VPN** یک کلاینت VPN رایگان و متن‌باز برای **ویندوز x64** است که از طریق سرورهای Mozilla (روی زیرساخت Fastly) با تونل‌های HTTP/1.1، HTTP/2 و HTTP/3 متصل می‌شود. رابط کاربری با تم تیره‌ی «شب آتشین»، شیشه‌ای و مدرن طراحی شده است.

### ویژگی‌ها

- 🔥 رابط کاربری مدرن شیشه‌ای با تم شب آتشین و پشتیبانی کامل از **فارسی و انگلیسی**
- 🚀 اتصال سریع با تونل‌های HTTP/1.1، HTTP/2 و HTTP/3 و اثر انگشت TLS شبیه فایرفاکس
- 🌍 انتخاب سرور بین کشورها با تست پینگ و مسیریابی هوشمند (Split Tunneling)
- 🧩 قطعه‌قطعه‌سازی TLS، پروکسی SOCKS5، DNS رمزنگاری‌شده (DoH) و حالت رله
- 🖥️ حالت TUN با سرویس اختصاصی و پروکسی سیستمی
- 📦 نصب‌کننده‌ی رسمی + نسخه‌ی پرتابل (بدون نصب)
- 🔄 به‌روزرسانی خودکار از طریق GitHub Releases

### دانلود

<table>
<thead>
<tr><th>نوع</th><th>دانلود</th></tr>
</thead>
<tbody>
<tr><td>نصب‌کننده</td><td><a href="https://github.com/mahyarjafary61270-beep/mahis/releases/latest/download/Phoenix-VPN-Windows-Setup-x64.exe"><img src="https://img.shields.io/badge/Setup-x64-0550ae?logo=windows&logoColor=white" alt="Setup x64"></a></td></tr>
<tr><td>پرتابل</td><td><a href="https://github.com/mahyarjafary61270-beep/mahis/releases/latest/download/Phoenix-VPN-Windows-x64.zip"><img src="https://img.shields.io/badge/Portable-x64-0969da" alt="Portable x64"></a></td></tr>
</tbody>
</table>

همه‌ی نسخه‌ها در صفحه‌ی [Releases](https://github.com/mahyarjafary61270-beep/mahis/releases) هستند. با هر تگ جدید (`v1.0.1` مثلاً)، GitHub Actions خودش فایل‌ها را می‌سازد و منتشر می‌کند.

### نصب

1. فایل `Phoenix-VPN-Windows-Setup-x64.exe` را دانلود و اجرا کنید (ویندوز ۱۰ نسخه‌ی 1607 یا جدیدتر).
2. حساب Mozilla/Firefox خود را وارد کنید (۴۰ گیگ رایگان در ماه).
3. دکمه‌ی اتصال را بزنید. تمام!

---

## 🇬🇧 English

**Phoenix VPN** is a free, open-source VPN client for **Windows x64** that routes traffic through Mozilla's servers on Fastly's infrastructure using HTTP/1.1, HTTP/2, and HTTP/3 tunnels. The UI is a modern dark-glass "ember night" theme, fully bilingual (Persian + English).

### Features

- 🔥 Modern glassy UI with an ember-night theme; **Persian and English** built in
- 🚀 Fast HTTP/1.1, HTTP/2, and HTTP/3 tunnels with a Firefox-like TLS fingerprint (uTLS)
- 🌍 Server locations with ping testing, smart routing and split tunneling
- 🧩 TLS fragmentation, SOCKS5 proxy, encrypted DNS (DoH), relay mode
- 🖥️ TUN mode with a dedicated service, and system-proxy mode
- 📦 Official installer + portable build
- 🔄 Automatic updates from GitHub Releases

### Build from source

Requirements on Windows: [Flutter](https://docs.flutter.dev/get-started/install/windows) (stable), [Go](https://go.dev), and [Inno Setup 6](https://jrsoftware.org/isinfo.php).

```powershell
git clone https://github.com/mahyarjafary61270-beep/mahis.git
cd phoenix-vpn
./scripts/build-windows.ps1
# output: dist\Phoenix-VPN-<version>\ + portable zip + installer
```

Or simply push a tag like `v1.0.0` — GitHub Actions builds the exe and publishes the release automatically (see [`.github/workflows/build.yml`](.github/workflows/build.yml)).

---

## ℹ️ Notes

- This is an **unofficial** client and is not affiliated with Mozilla; it needs a Firefox account and Mozilla's free tier (50 GB per month).
- Based on an open-source VPN client; rebranded and redesigned as **Phoenix VPN** by **Mehyar**.
- Licensed under [GPL-3.0](LICENSE).
