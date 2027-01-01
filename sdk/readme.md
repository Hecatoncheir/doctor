# Go SDK для модулей Doctor

Пакет `sdk` берёт на себя операции `describe` и `check`, кодирование JSON и подстановку версии API. Каждый модуль собирается в отдельную команду WASI. Публиковать нужно только её файл `.wasm`.

SDK — самостоятельный Go-модуль с версией `v0.2.0`. Для сборки проверки достаточно Go 1.21 или новее. Используется только стандартная библиотека. Установка CLI, wazero и библиотек интерфейса не требуется.

## Подключение к своему проекту

Создайте каталог проверки, сохраните пример ниже в `main.go` и выполните команды в этом каталоге.

```bash
go mod init example.org/reserve
go get github.com/Hecatoncheir/doctor/sdk@v0.2.0
GOOS=wasip1 GOARCH=wasm go build -trimpath -o reserve.wasm .
```

Скопируйте `reserve.wasm` в `checks/storage/` рядом с исполняемым файлом Doctor или в пользовательский каталог проверок. Запустите `doctor storage.reserve`.

## Первая проверка

```go
package main

import "github.com/Hecatoncheir/doctor/sdk"

func main() {
    sdk.Register(sdk.Check{
        ID:       "storage.reserve",
        Name:     "Резерв для сборки",
        Version:  "1.0.0",
        Requires: []string{"storage.space"},
        Run:      check,
    })
}

func check(in sdk.Input) sdk.Result {
    disk, err := sdk.Fact[sdk.Capacity](in, "storage.space")
    if err != nil {
        return sdk.Unknown(err.Error())
    }
    if disk.Available < 20<<30 {
        return sdk.Warn("Для сборки нужно 20 ГиБ")
    }
    return sdk.Pass("Для сборки достаточно места")
}
```

[Этот пример](../examples/sdk/main.go) можно собрать из корня Doctor.

```bash
mkdir -p checks/storage
GOOS=wasip1 GOARCH=wasm go build -trimpath -o checks/storage/reserve.wasm ./examples/sdk
./doctor check storage.reserve --json
```

### Подробности и новые источники данных

В SDK v0.2.0 в `Result` добавлено необязательное поле `Details []string`. Каждая строка должна содержать печатный текст. Для фактов `hardware.sensors` и `storage.nvme.smart` используйте `sdk.Fact[[]sdk.Temperature]` и `sdk.Fact[[]sdk.NVMeHealth]`. Для этих возможностей нужны SDK v0.2.0 и хост с поддержкой новых фактов. Существующие модули с числовым массивом `hardware.temperatures` продолжают работать.

### Переводы внутри WASM

Переводы поддерживаются с SDK v0.2.0. В [примере проверки](../examples/sdk/main.go) файл [translations.json](../examples/sdk/translations.json) встраивается через `go:embed`. Пользователь устанавливает один файл `.wasm`.

Поле `Check.Translations` имеет тип `sdk.Translations`. Ключ первого уровня — ID языка. Пример словаря для модуля, сообщающего о нехватке места.

```json
{
  "en": {
    "name": "Build reserve",
    "low": "The build needs {0} GiB"
  }
}
```

Для формирования результата используйте `in.Text`.

```go
return sdk.Warn(in.Text("low", "Для сборки нужно {0} ГиБ", "20"))
```

Метод подставляет строковые аргументы вместо `{0}`, `{1}` и следующих номеров. Перевод может менять их порядок. Если строка отсутствует или хост старый, используется текст второго аргумента. Для описания зависимости зарезервирован ключ `tool.<binary>`, например `tool.sensors`. Имя проверки задаётся ключом `name`. Остальные ключи выбирает модуль. Весь ответ `describe` вместе со словарями ограничен 64 КиБ.

На других языках достаточно включить объект `translations` в манифест и прочитать `language` и `messages` из входного JSON операции `check`. Пользователь может дополнить словарь в файле языка Doctor через `modules["storage.reserve"]`. Сам модуль не может изменить перевод других проверок или меню.

Необязательное поле результата `UsedPercent` принимает указатель на число от 0 до 100 для шкалы занятого объёма. Оставьте `nil`, если такой показатель к проверке неприменим.

## Разработка SDK

В репозитории Doctor файл `go.work` объединяет корневой модуль и `./sdk`. Чтобы проверить SDK в изоляции, из корня выполните `make test-sdk`. Для внешней проверки можно временно подставить локальный SDK в её собственном `go.mod`.

```bash
go mod edit -replace github.com/Hecatoncheir/doctor/sdk=/path/to/doctor/sdk
go mod tidy
GOOS=wasip1 GOARCH=wasm go build -trimpath -o reserve.wasm .
go mod edit -dropreplace github.com/Hecatoncheir/doctor/sdk
go mod tidy
```

В тегах репозитория у версий SDK есть префикс `sdk/`, например `sdk/v0.2.0`. В команде `go get` указывается только `@v0.2.0`. Поле `Version` в описании проверки относится к самой проверке. Версия формата обмена `api` задаётся отдельно в `sdk/protocol`.

## Контракт

- `ID` состоит из двух и более частей через точку. Начинайте каждую со строчной латинской буквы. Допускаются цифры, дефис и подчёркивание. Пример — `storage.reserve`.
- `Name` и `Version` обязательны. `Platforms` можно ограничить до `[]string{"linux"}` или `[]string{"arch"}`. Пустой список подходит всем ОС.
- `Input.OS`, `Input.Arch` и `Input.Distro` относятся к компьютеру пользователя. Внутри WASM значения runtime.GOOS и runtime.GOARCH описывают среду WASI.
- `Requires` перечисляет ключи [фактов](../architecture.md). `sdk.Fact[T]` возвращает значение или ошибку. Отсутствие данных не означает, что измеренное значение равно нулю.
- `Tools` описывает внешние программы. Хост проверяет их наличие до вызова `Run`. Пакет с неподходящим именем будет отклонён.
- Возвращайте `sdk.Pass`, `Info`, `Warn`, `Fail`, `Critical`, `Skip` или `Unknown` с непустым однострочным сообщением. Не печатайте отладочные данные в stdout.

Пример поля зависимости из проверки температур

```go
Tools: []sdk.Tool{{
    Binary:      "sensors",
    Description: "Читать показания температурных датчиков",
    Packages:    map[string]string{"arch": "lm_sensors"},
}},
```

Doctor ищет пакет по названию для текущей системы. При отсутствии сопоставления используется имя программы. Объявление программы позволяет рекомендовать её установку. Системные команды выполняет только соответствующий поставщик данных хоста. Произвольные команды из модуля недоступны.

Для модульных тестов вызывайте функцию проверки непосредственно, передавая `sdk.Input` с тестовыми данными. Для проверки интеграции соберите WASM и задайте временный каталог `DOCTOR_CHECKS`.

## Профили, расписание и метрики

В SDK v0.2.0 доступны необязательные поля WASI v1. Пример фрагмента описания проверки.

```go
Category:   "cpu",
Profiles:   []string{"hardware", "performance"},
Monitoring: &sdk.Monitoring{Supported: true, Interval: 2},
Execution:  &sdk.Execution{Cost: "light"},
```

- `Category` задаёт группу в терминале и Doctor Desktop. Например, `Category: "storage"` добавляет проверку в «Накопители». Без категории она попадёт в «Прочее». Для своей категории можно добавить перевод `group.<категория>` в словарь интерфейса. Если перевода нет, Doctor покажет сам идентификатор.
- Категория и идентификаторы профилей начинаются со строчной латинской буквы. Допускаются строчные буквы, цифры, дефис и подчёркивание. Длина до 48 символов. В массиве до 32 уникальных профилей.
- `Monitoring.Interval` указывается в секундах от 1 до 3600. При отсутствии `Monitoring` автоматического повтора нет. Для `periodic` нижняя граница — 300 секунд.
- `light` допускает частые замеры. `heavy` требует явного ID и несовместим с автоматическим повтором. `Network` требует согласия в настройках. `Privileged` несовместим с мониторингом и пока блокирует запуск. Доступ к ОС определяют провайдеры хоста.
- Старый флаг `Recommended` соответствует профилю `recommended`. Хост добавляет к списку профилей ID из манифестов сторонних модулей.

Пример заполнения измерений для результата.

```go
r := sdk.Info("CPU")
r.Metrics = []sdk.Metric{
    sdk.Percent("total", in.Text("total", "Всего"), 27.5),
    {Key: "load.1m", Label: "1 min", Value: 1.25, Kind: "gauge"},
}
return r
```

Ключ `Key` уникален внутри ответа. `Label` можно переводить. `Value` — число, `Unit` — единица измерения. Используйте `gauge` для текущего значения и `counter` для накопительного счётчика. Границы `Min` и `Max` задаются парой. Значение должно находиться внутри диапазона. Допускается до 256 метрик при общем лимите 64 КиБ на ответ. Примеры — [загрузка CPU](../modules/cpu-usage/main.go) и [PSI](../modules/system-pressure/main.go).

## Графика и накопители Linux

Факты и их единицы перечислены в [каталоге API 1](../architecture.md#каталог-фактов-api-1). Для показаний видеокарт используйте `sdk.Fact[[]sdk.GPUReading](in, "gpu.telemetry")`. Отсутствующий показатель представлен `nil`. Для списка активных ограничений частот `nil` означает отсутствие данных, пустой массив означает отсутствие активных причин. PID процессов доступны отдельным запросом `gpu.processes`.

Факт `storage.mounts` декодируется в `[]sdk.Mount`. Если `Inodes.Total == 0`, долю свободных inode вычислять нельзя. Факт `storage.io` декодируется в `sdk.DiskSample`. Используйте фактическое время `Seconds` между снимками. Пример обработки отключённых дисков и сброшенных счётчиков есть в [модуле дисковой активности](../modules/storage-io/main.go).

Для SATA используйте `[]sdk.ATAHealth`, для NVMe — `[]sdk.NVMeHealth`. Даже при заполненном поле `Error` у NVMe могут быть доступны `State`, `Temperature`, `Max` и `Critical`. Температуры передаются в °C. При обработке `storage.trim` проверяйте `sdk.TrimVolume.DiscardMax` на `nil`, прежде чем сравнивать его с нулём.

Для проверки локальных монтирований доступен `[]sdk.FstabEntry`. События `storage.errors` передаются как `map[string]int` без строк журнала. Для Btrfs доступны `[]sdk.BtrfsHealth` и `[]sdk.Snapshots`. Отсутствующий `Exclusive` при известном числе снимков означает, что полная оценка размера недоступна.

Тип `sdk.Memory` расширяет `sdk.Capacity` дополнительными счётчиками кеша. Для `memory.swap` используйте `sdk.Swap`, где In и Out содержат байты за интервал Seconds. У `sdk.ZRAM` поле Allocated включает накладные расходы. При обработке `sdk.OOM` учитывайте, что Kills относится ко всей загрузке, а Recent — к выборке журнала. Для `memory.ecc` и `memory.modules` доступны `[]sdk.ECC` и `[]sdk.DIMM`.

Факт `memory.growth` возвращает `sdk.Growth` с пятью значениями RSS для каждого сопоставленного процесса. Вне мониторинга Samples равен нулю. Для фактов `storage.deleted` и `storage.large` используется `sdk.DiskUsage`. Запрос `storage.large` без `Execution.Cost = "heavy"` отклоняется ещё при загрузке модуля.
