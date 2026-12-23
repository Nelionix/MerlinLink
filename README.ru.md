<div align="center">
  <img src="ui/logo.svg" width="72" alt="">
  <h1>Merlin Link</h1>
  <p><a href="README.md">English</a> · <strong>Русский</strong></p>
  <p><strong>ASUS в UniFi Network для домашней лаборатории</strong></p>
  <p>
    <a href="https://github.com/Nelionix/MerlinLink/releases/tag/v0.1.0"><img alt="v0.1.0" src="https://img.shields.io/badge/release-v0.1.0-087ff5"></a>
    <a href="LICENSE"><img alt="GPL-3.0-or-later" src="https://img.shields.io/badge/license-GPL--3.0--or--later-17855a"></a>
    <img alt="ARMv7 и ARM64" src="https://img.shields.io/badge/Linux-ARMv7%20%7C%20ARM64-34435a">
    <img alt="Русский, English, Deutsch" src="https://img.shields.io/badge/WebUI-RU%20%C2%B7%20EN%20%C2%B7%20DE-087ff5">
  </p>
  <p><a href="https://github.com/Nelionix/MerlinLink/releases/download/v0.1.0/merlin-link-router.tar.gz"><strong>Скачать для роутера</strong></a> · <a href="docs/guide.ru.md">Установка и откат</a> · <a href="#деморежим">Запустить демо</a></p>
</div>

Merlin Link запускается на роутере ASUS и представляет его в UniFi Network как отдельную точку **U6 Pro**. В контроллере видны состояние точки и клиенты Wi-Fi. На самом роутере остаются прошивка ASUS, маршрутизация и штатная панель управления.

![Обзор Merlin Link с демонстрационными данными](docs/overview.png)

## Что можно делать

- **В UniFi** привязать точку через Adopt, проверить подключение и найти нужный роутер с помощью Locate.
- **В локальной панели** посмотреть клиентов и диапазоны, выбрать профиль Wi-Fi и вручную применить его на ASUS. Запись настроек по умолчанию выключена.
- **На прошивке 388** создать гостевую сеть с таймером или отдельную сеть IoT на 2,4 ГГц. Профили используют штатные гостевые сети. Автоматические VLAN и полный Guest Network Pro из 3006 не поддерживаются.

| Клиенты Wi-Fi | Профили сетей |
|:---:|:---:|
| [![Список клиентов](docs/clients.png)](docs/clients.png) | [![Настройки сетей](docs/networks.png)](docs/networks.png) |

## Совместимость

| Роутер | Условия запуска |
|---|---|
| ASUS RT-AX88U без Pro | Asuswrt-Merlin 3004.388, пользовательские скрипты JFFS и SSH из локальной сети |
| ASUS TUF Gaming AX5400 | [Asuswrt-Merlin by GNUton](https://gnuton.asuswrt-merlin.net/) · [3004.388.11_1-gnuton1](https://github.com/Asuswrt-Merlin/asuswrt-merlin.ng-3004.gnuton/releases/tag/3004.388.11_1-gnuton1) для TUF-AX5400, скрипты JFFS и SSH из локальной сети |

> [!IMPORTANT]
> Проект экспериментальный. На стенде две виртуальные точки прошли привязку к UniFi Network 10.0.162 с имитацией утилит ASUS. На физических роутерах работа ещё не проверена. Перед записью настроек сохраните резервную копию. Проверьте изоляцию гостевых клиентов и таймер на своём оборудовании.

## Деморежим

На компьютере с Go 1.23 или новее выполните команды ниже. Демо использует тестовые данные и работает без роутера и контроллера.

```sh
git clone https://github.com/Nelionix/MerlinLink.git
cd MerlinLink
go run . -demo
```

Откройте [127.0.0.1:8787](http://127.0.0.1:8787/). Чтобы посмотреть TUF-AX5400, остановите демо сочетанием Ctrl+C и выполните `go run . -demo -demo-model TUF-AX5400`.

## Установка на ASUS

1. Скачайте [архив](https://github.com/Nelionix/MerlinLink/releases/download/v0.1.0/merlin-link-router.tar.gz) и [SHA256SUMS](https://github.com/Nelionix/MerlinLink/releases/download/v0.1.0/SHA256SUMS). В Linux выполните `sha256sum -c SHA256SUMS` в папке загрузки.
2. Следуйте [руководству по установке](docs/guide.ru.md#установка-на-роутер). Архив устанавливается через SSH. Не загружайте его в форму обновления прошивки ASUS.
3. Откройте панель через SSH-туннель и укажите адрес локального контроллера. В UniFi Devices сверьте виртуальный MAC и нажмите **Adopt**. Сначала проверьте статистику в режиме чтения.

Контроллер не управляет маршрутизацией, портами и межсетевым экраном ASUS. Отключите автоматические обновления эмулируемой точки в UniFi.

## Сборка

```sh
go test ./...
go vet ./...
sh build.sh
```

Один архив `dist/merlin-link-router.tar.gz` содержит обе архитектуры. Установщик сам выберет нужную. [Проверка интерфейса и описание стенда](docs/guide.ru.md#сборка-и-проверка-из-исходников).

## Лицензия

Copyright © Nik (Nelionix). Merlin Link можно распространять и изменять на условиях [GNU GPL версии 3](LICENSE) или любой более поздней версии по вашему выбору (`GPL-3.0-or-later`). Программа предоставляется без гарантий. В бинарные сборки входит код [Go](GO-LICENSE).

Независимый проект. ASUS и Ubiquiti не участвуют в разработке и поддержке Merlin Link.

Фотографии устройств © ASUS. [RT-AX88U](https://dlcdnwebimgs.asus.com/gain/a89e4c03-5c2f-4393-a66b-274500da184f/w600) · [TUF Gaming AX5400](https://dlcdnwebimgs.asus.com/gain/2f77c780-f669-4351-b5de-f5521ba5b3b1/w600). Права на изображения и товарные знаки принадлежат их владельцам.
