<div align="center">

# Kosmika

Строит карту на момент вопроса и показывает положения планет, аспекты и достоинства. Расчёты выполняются внутри программы, без сетевых запросов.

[English](README.md) · **Русский**

[![CI](https://img.shields.io/github/actions/workflow/status/xydojhuk/Kosmika/ci.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=CI)](https://github.com/xydojhuk/Kosmika/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](LICENSE)
[![Release](https://img.shields.io/github/v/release/xydojhuk/Kosmika?include_prereleases&style=for-the-badge&logo=github)](https://github.com/xydojhuk/Kosmika/releases)

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000?style=flat-square&logo=wails&logoColor=white)](https://wails.io/)
[![React](https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?style=flat-square&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-7-646CFF?style=flat-square&logo=vite&logoColor=white)](https://vite.dev/)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen?style=flat-square)](CONTRIBUTING.md)


</div>

---

## О проекте

Kosmika — программа для хорарной астрологии. Вы указываете дату, время и город, а она строит карту, считает положения планет и разбирает аспекты, достоинства и рецепции.

Все расчёты выполняет собственный движок на Go. Эфемериды, часовые пояса и база городов встроены в приложение, поэтому расчёты и поиск городов работают офлайн после установки необходимых системных компонентов. Аккаунт не нужен.

Версия 0.1.0 — первый публичный релиз. Основные сценарии уже доступны, а набор функций будет постепенно развиваться.

## Скриншоты

<div align="center">

<img src="docs/screenshots/chart.png" alt="Главный экран с картой" width="820" />

<br />

<div style="display: flex; gap: 10px; align-items: flex-start;">
  <img src="docs/screenshots/ephemeris.png" alt="Вкладка «Эфемериды»" style="width: 49%; height: auto;" />
  <img src="docs/screenshots/aspects.png" alt="Вкладка «Аспекты»" style="width: 49%; height: auto;" />
</div>

<br />

<img src="docs/screenshots/new-chart.png" alt="Окно создания карты" width="820" />

</div>

## Возможности

**Карта**
- Колесо карты со шкалой градусов, знаками зодиака, глифами планет и линиями аспектов
- Дома по системе Коха, углы карты (ASC, MC, DSC, IC), управители домов
- Ретроградность и скорость каждого тела

**Что считается**
- Солнце и планеты от Меркурия до Нептуна — по теории VSOP87
- Луна — по теории Жана Мёса
- Плутон и Хирон — по элементам орбиты
- Лунные узлы, Чёрная Луна (Лилит), Колесо Фортуны и Лот Духа
- Нутация, звёздное время, ΔT, високосные секунды и данные IERS о вращении Земли

**Хорарный разбор**
- Аспекты с орбисами: сходящиеся и расходящиеся
- Перфекция между сигнификаторами
- В «Обзоре» — точные аспекты семи традиционных планет. Для пары Юпитер — Сатурн поиск охватывает шесть календарных месяцев до и после момента карты. Для остальных пар он ограничен текущим прохождением знака более быстрой планетой по традиционному порядку (Луна, Меркурий, Венера, Солнце, Марс, Юпитер, Сатурн). Например, Луна — Юпитер ограничена знаком Луны, Марс — Сатурн — знаком Марса. Показаны местное время, интервал и угловое отклонение на момент карты (− прошлое, + будущее).
- Эссенциальные достоинства (египетские границы) и взаимные рецепции
- Производные дома

**Приложение**
- Поиск по ~238 000 населённых пунктов с часовыми поясами
- Лёгкое нативное окно на [Wails](https://wails.io/), без Electron
- Интерфейс на русском/английском

## Установка

Готовые сборки лежат на странице [Releases](https://github.com/xydojhuk/Kosmika/releases).

В Windows требуется Microsoft Edge WebView2 Runtime. Обычно он уже установлен в Windows 11 и во многих системах Windows 10. Если компонента нет, Wails предложит скачать и установить его с серверов Microsoft — для этого понадобится интернет. В Linux нужны системные библиотеки GTK 3 и WebKit2GTK 4.1. Сборка для macOS в первом релизе не подписана и не нотарифицирована, поэтому при первом запуске macOS может потребовать вручную разрешить открытие приложения.

### Обновления

Распакуйте ZIP в папку, доступную для записи. На macOS перенесите целиком `Kosmika.app` из архива. В первой версии `v0.1.0` встроенного обновления нет, поэтому переход с неё выполняется вручную.

В **Настройках** нажмите **Проверить обновления**. Приложение обратится к GitHub Releases и покажет последнюю стабильную версию и описание изменений. Сохраните работу перед нажатием **Обновить**. Загрузку можно отменить до проверки файла. После проверки SHA-256 и установки приложение перезапустится автоматически. На Windows для установки требуется системный Windows PowerShell. [Механизм обновления и проверка релиза](docs/updates.md).

### Сборка из исходников

Понадобятся [Go](https://go.dev/dl/) 1.26.0, [Node.js](https://nodejs.org/) 22 LTS и [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2.17.1:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

Сначала установите зависимости и соберите интерфейс, который встраивается в Go-приложение:

```bash
cd frontend
npm ci
npm run build
cd ..
```

Запуск и сборка:

```bash
wails dev      # запуск в режиме разработки
wails build    # готовая программа появится в build/bin/
```

Если что-то не запускается, `wails doctor` покажет, чего не хватает в системе.

Проверки движка и приложения (после сборки frontend):

```bash
go vet ./...
go test ./...
```

## Структура проекта

```
main.go, app.go     точка входа и методы, доступные из интерфейса
assets/             встроенные данные: города, параметры вращения Земли
astro/              расчётный движок
  ephemeris/          планеты, Луна, нутация, узлы, Лилит
  houses/             дома и углы карты
  aspects/            аспекты и перфекция
  dignity/            достоинства и управители
  horary/             аспекты Луны, рецепции
  timescale/ eop/     шкалы времени и данные IERS
  api/                слой между движком и интерфейсом
frontend/           интерфейс на React + TypeScript
docs/               скриншоты
```

## Участие

Баги, идеи, переводы и код — всё приветствуется. Подробности в [CONTRIBUTING.md](CONTRIBUTING.md), правила общения — в [Кодексе поведения](CODE_OF_CONDUCT.md). О найденных уязвимостях сообщайте по инструкции из [SECURITY.md](SECURITY.md).

## Лицензия

Код распространяется по лицензии [MIT](LICENSE). У встроенных данных свои условия, они описаны в [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Источники

- P. Bretagnon, G. Francou — теория VSOP87
- Jean Meeus — *Astronomical Algorithms*
- IERS — таблицы нутации и параметры вращения Земли
