# Конфигурационное управление. Вариант №19

Программа на Go читает конфигурацию на учебном языке из стандартного ввода,
подставляет значения констант и печатает один документ YAML в стандартный вывод.
Для синтаксического разбора используется [Participle v2](https://github.com/alecthomas/participle),
для записи YAML — [go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3).

## Сборка и запуск

Нужен Go 1.22 или новее. Команды выполняются из корня проекта.
При первом запуске Go загрузит зависимости из `go.mod`.

```sh
make build
./bin/dz-confa < examples/greenhouse.conf > greenhouse.yaml
make run < examples/mixer.conf
make test
```

Без Make:

```sh
go build -o bin/dz-confa ./src
go run ./src < examples/orbit.conf
go test ./...
```

`make build` собирает исполняемый файл, `make run` собирает и запускает его.
При ручном вводе завершите документ сочетанием Ctrl+D в Linux или macOS.
Флагов и файлов настроек нет. Отступ в YAML — два пробела. Порядок ключей сохраняется.

Код завершения программы — 0 при успехе и 1 при ошибке.
Ошибки разбора и подстановки выводятся в stderr с номером строки и столбца.
В этих случаях программа не печатает частичный YAML.

```sh
printf '(define n 5)\n{bad = ^(N)}\n' | ./bin/dz-confa
```

```text
stdin:2:8: undefined constant "N"
```

## Синтаксис

В начале документа можно объявить константы. За объявлениями должно следовать
ровно одно значение: число, массив, словарь или ссылка на константу.
Пробелы, табуляция и переводы строк между элементами синтаксиса незначимы.

- Число: `-?(\d+|\d+\.\d*|\.\d+)([eE][-+]?\d+)?`. Примеры: `-8`, `12.`, `.5`, `-3.1E+2`.
  Ведущие нули не меняют основание: `012` записывается как десятичное `12`.
- Имя: `[a-zA-Z][_a-zA-Z0-9]*`. Регистр важен: `x` и `X` — разные имена.
- Массив: `[1, 2, [3, 4]]`. Запятые ставятся только между значениями.
- Словарь: `{x = 1 y = {z = 2}}`. Между парами нет запятых.
  В одном словаре ключи не должны повторяться.
- Массивы и словари можно вкладывать друг в друга. Допустимы `[]` и `{}`.
- Объявление: `(define имя значение)`. Имя объявляется один раз, само объявление в YAML не попадает.
- Подстановка: `^(имя)`. Ссылка разрешена в любой позиции значения, в том числе
  внутри следующего объявления. Ссылаться можно только на ранее объявленные константы.

## Как устроена программа

- [src/main.go](src/main.go): `main` передаёт потоки ввода и вывода в `config.Translate`
  и сообщает об ошибках.
- [src/config/parser.go](src/config/parser.go): `tokens` задаёт лексемы, а `parser` строит
  дерево документа по правилам Participle в тегах структур Go.
- [src/config/translate.go](src/config/translate.go): `Translate` разбирает входной поток,
  вычисляет корневое значение и записывает YAML. Метод `document.resolve` заполняет таблицу констант
  по порядку. Метод `value.resolve` выбирает тип значения или ищет имя в таблице.
  Методы `array.resolve` и `dictionary.resolve` рекурсивно собирают узлы YAML.
  Функция `number` убирает лишние ведущие нули и задаёт числовой тип без округления через float64.
- [tests/translate_test.go](tests/translate_test.go): тесты декодируют полученный YAML и сравнивают
  значения и типы. Отдельно проверяются ошибки синтаксиса, повторные объявления и неизвестные имена.

## Примеры

### 1. Теплица: дневной и ночной диапазоны температуры

[examples/greenhouse.conf](examples/greenhouse.conf)

```text
(define day [22, 26])
(define night [16, 19])
{
  temperatureC = { day = ^(day) night = ^(night) }
  humidityPercent = [60, 75]
}
```

```sh
./bin/dz-confa < examples/greenhouse.conf
```

```yaml
temperatureC:
  day:
    - 22
    - 26
  night:
    - 16
    - 19
humidityPercent:
  - 60
  - 75
```

### 2. Аудиомикшер: повторное использование настроек канала

[examples/mixer.conf](examples/mixer.conf)

```text
(define mono { gainDb = -3.5 pan = 0 })
{
  sampleRateHz = 48000
  channels = [^(mono), ^(mono), { gainDb = -6 pan = .75 }]
}
```

```sh
./bin/dz-confa < examples/mixer.conf
```

```yaml
sampleRateHz: 48000
channels:
  - gainDb: -3.5
    pan: 0
  - gainDb: -3.5
    pan: 0
  - gainDb: -6
    pan: .75
```

### 3. Орбитальная модель: начальные условия движения

[examples/orbit.conf](examples/orbit.conf)

```text
(define earthMu 3.986e14)
{
  mu = ^(earthMu)
  positionM = [7e6, 0, 0]
  velocityMps = [0, 7546, 0]
  stepS = .5
}
```

```sh
./bin/dz-confa < examples/orbit.conf
```

```yaml
mu: 3.986e14
positionM:
  - 7e6
  - 0
  - 0
velocityMps:
  - 0
  - 7546
  - 0
stepS: .5
```
