# Go SDK для модулей Doctor

Пакет `sdk` берёт на себя операции `describe` и `check`, кодирование JSON и подстановку версии API. Каждый модуль собирается в отдельную команду WASI. Публиковать нужно только её файл `.wasm`.

SDK — самостоятельный Go-модуль с версией `v0.1.0`. Для сборки проверки достаточно Go 1.21 или новее. Используется только стандартная библиотека. Установка CLI, wazero и библиотек интерфейса не требуется.

## Подключение к своему проекту

Создайте каталог проверки, сохраните пример ниже в `main.go` и выполните команды в этом каталоге.

```bash
go mod init example.org/reserve
go get github.com/Hecatoncheir/doctor/sdk@v0.1.0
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

### Дополнения в ветке main

После SDK v0.1.0 в `Result` добавлено необязательное поле `Details []string`. Каждая строка должна содержать печатный текст. Для фактов `hardware.sensors` и `storage.nvme.smart` используйте `sdk.Fact[[]sdk.Temperature]` и `sdk.Fact[[]sdk.NVMeHealth]`. Для этих возможностей нужна ревизия SDK из корневого `go.mod` и хост с поддержкой новых фактов. Существующие модули с числовым массивом `hardware.temperatures` продолжают работать.

## Разработка SDK

В репозитории Doctor файл `go.work` объединяет корневой модуль и `./sdk`. Чтобы проверить SDK в изоляции, из корня выполните `make test-sdk`. Для внешней проверки можно временно подставить локальный SDK в её собственном `go.mod`.

```bash
go mod edit -replace github.com/Hecatoncheir/doctor/sdk=/path/to/doctor/sdk
go mod tidy
GOOS=wasip1 GOARCH=wasm go build -trimpath -o reserve.wasm .
go mod edit -dropreplace github.com/Hecatoncheir/doctor/sdk
go mod tidy
```

В тегах репозитория у версий SDK есть префикс `sdk/`, например `sdk/v0.1.0`. В команде `go get` указывается только `@v0.1.0`. Поле `Version` в описании проверки относится к самой проверке. Версия формата обмена `api` задаётся отдельно в `sdk/protocol`.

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
