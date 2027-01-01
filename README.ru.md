# Pinball Trilogy Native

[English](README.md) | **Русский**

**Pinball Dreams**, **Pinball Fantasies** и **Pinball Illusions** в одной нативной программе для Windows, Linux и macOS. У них общий лончер и общий импорт, и работает любая одна игра, две или все три.

<p align="center"><img src="docs/screenshots/launcher.png" alt="Лончер, все три игры импортированы" width="640"></p>

| Pinball Dreams | Pinball Fantasies | Pinball Illusions |
|:---:|:---:|:---:|
| <img src="docs/screenshots/dreams.png" alt="Pinball Dreams: Ignition" width="260"> | <img src="docs/screenshots/fantasies.png" alt="Pinball Fantasies: Party Land" width="260"> | <img src="docs/screenshots/illusions.png" alt="Pinball Illusions: Law 'n Justice" width="260"> |

Сами игры — нативные реализации [Pinball Dreams Native](https://github.com/voobrazimoe/pinball-dreams-native), [Pinball Fantasies Native](https://github.com/voobrazimoe/pinball-fantasies-native) и [Pinball Illusions Native](https://github.com/voobrazimoe/pinball-illusions-native). Управление и настройки каждой игры описаны на её странице.

> **Важно:** файлов игр здесь нет, кроме официальной 10-минутной демоверсии Pinball Fantasies. Нужны ваши собственные легальные копии, подходят издания GOG.

## Быстрый старт

1. Скачайте сборку для своей системы на [странице релизов](https://github.com/voobrazimoe/pinball-native-trilogy/releases). В Windows достаточно одного файла `pinballtrilogy.exe`.
2. Запустите её и выберите **Import from a folder**. Достаточно одной папки с установщиками GOG `setup_….exe`, запускать их не нужно. Подходят и установленные копии, образы CD и папки DOS, в том числе вперемешку.
3. Лончер возьмёт все игры, которые найдёт. Файлы копируются один раз, оригиналы не меняются.

Чтобы импортировать одну игру, выберите её полосу. Пока игра не импортирована, на полосе её название приглушённым цветом, после импорта — логотип самой игры.

| Игра | Что можно импортировать |
|---|---|
| Pinball Dreams | Установщик или установленная копия GOG, CD Dreams Deluxe, папка DOS с `PD.EXE` (Dreams) или `PD2.EXE` (Dreams II) |
| Pinball Fantasies | Установщик или установленная копия GOG, CD, папка DOS |
| Pinball Illusions | Установщик или установленная копия GOG, версия DOS на CD или дискетах (образ диска или папка с `ILLUSION.EXE`), диск Amiga CD32 (`.cue` со всеми файлами `.bin`), образы четырёх дискет Амиги (ADF или IPF). [Сравнение версий](https://github.com/voobrazimoe/pinball-illusions-native/blob/main/README.ru.md) |

## Управление в лончере

| Клавиша | Действие |
|---|---|
| Стрелки, `Enter` | Выбрать и открыть |
| `F1`–`F3` | Запустить Dreams, Fantasies или Illusions |
| `I` | Импортировать выбранную игру заново |
| `A` | О программе |
| `Esc` | Выход |
| `Alt+Enter`, в macOS `Command+F` | Полный экран |

Мышь и геймпады тоже работают. Выход из игры возвращает в лончер. На столе `V` во всех трёх играх переключает полный вид стола и прокрутку, а `H` мягкое стерео для наушников.

**Rotate** поворачивает картинку на 90 градусов для монитора, поставленного на бок, если рабочий стол остаётся широким. Поворот действует и в лончере, и во всех трёх играх, строка `ROTATE` в настройках игры меняет то же самое. Если система сама показывает рабочий стол вертикально, оставьте его выключенным.

Если система закроет программу в фоне во время партии, следующий запуск один раз продолжит эту партию. Это не сохранение игры.

## Где лежат файлы

- **Windows и Linux:** импортированные игры, настройки и рекорды лежат в `userdata/` рядом с программой или, если туда нельзя писать, в папке настроек пользователя.
- **macOS:** `~/Library/Application Support/Pinball Trilogy/`.

Настройки и рекорды у каждой игры свои, общий только **Rotate**.

```text
pinballtrilogy -game dreams      сразу запустить игру (или fantasies, illusions)
pinballtrilogy -import ПАПКА     импортировать, не открывая окно
```

Нужна macOS 13 или новее. Приложение для Mac подписано ad-hoc и не нотаризовано. Пакет для Linux содержит свою SDL2: сделайте AppImage исполняемым и запустите или распакуйте `tar.xz` и запустите `./AppRun`.

Это бета. Сборка для macOS пока мало проверена на настоящих компьютерах.

## Сборка

См. [docs/building.md](docs/building.md) (на английском).

## Лицензия и данные игр

Собственный код и материалы проекта распространяются по [лицензии MIT](LICENSE), copyright (c) 2026 voobrazimoe.

На оригинальные игры эта лицензия не распространяется. Их данные, графика, музыка и товарные знаки принадлежат правообладателям, проект на них не претендует.
