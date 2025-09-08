# Распределённая CLI-утилита grep

Распределённая реализация утилиты grep с поддержкой кворума и параллелизма на Go.

## Особенности

- Распределённый поиск по нескольким серверам
- Параллельная обработка запросов
- Поддержка кворума (N/2+1) для отказоустойчивости
- Таймауты и обработка ошибок
- Сетевое взаимодействие по TCP

## Структура проекта

```
CLI-utily/
├── client/
│   └── client.go          # Клиентская часть
├── server/
│   └── server.go          # Серверная часть
├── data1.txt              # Тестовые данные
├── data2.txt              # Тестовые данные
├── data3.txt              # Тестовые данные
├── go.mod                 # Модуль Go
├── mygrep                 # Исполняемый файл клиента
└── mygrepserver           # Исполняемый файл сервера
```

## Установка и сборка

```bash
# Клонирование репозитория
git clone github.com/veylin2175/CLI-utily
cd CLI-utily

# Сборка клиента и сервера
go build -o mygrep ./client/
go build -o mygrepserver ./server/
```

## Использование

### Запуск серверов

```bash
# Terminal 1: Запуск сервера на порту 8001 с data1.txt
./mygrepserver -port 8001 -file data1.txt

# Terminal 2: Запуск сервера на порту 8002 с data2.txt
./mygrepserver -port 8002 -file data2.txt

# Terminal 3: Запуск сервера на порту 8003 с data3.txt
./mygrepserver -port 8003 -file data3.txt
```

### Запуск клиента

```bash
# Поиск паттерна "error" на всех серверах
./mygrep -pattern "error" -servers "localhost:8001,localhost:8002,localhost:8003"

# Поиск паттерна "warning" 
./mygrep -pattern "warning" -servers "localhost:8001,localhost:8002,localhost:8003"

# Поиск паттерна "info"
./mygrep -pattern "info" -servers "localhost:8001,localhost:8002,localhost:8003"
```

### Параметры командной строки

**Сервер:**
- `-port` - порт для прослушивания (по умолчанию: 8000)
- `-file` - файл для поиска (по умолчанию: data.txt)

**Клиент:**
- `-pattern` - паттерн для поиска (обязательный)
- `-servers` - список серверов через запятую (обязательный)

## Пример работы

```bash
# Ввод
./mygrep -pattern "error" -servers "localhost:8001,localhost:8002,localhost:8003"

# Вывод
error: database unavailable
error: connection timeout
```

## Механизм кворума

Система использует кворум для обеспечения отказоустойчивости:
- Для 3 серверов кворум = 2 (N/2+1)
- Клиент ожидает ответы от кворума серверов
- При достижении кворума результаты выводятся immediately
- Если кворум не достигнут - ошибка

## Сравнение с оригинальным grep

```bash
# Оригинальный grep (полные результаты)
cat data1.txt data2.txt data3.txt | grep "error"

# Вывод:
error: file not found
error: permission denied
error: connection timeout
error: database unavailable

# Распределённый grep (результаты по кворуму)
./mygrep -pattern "error" -servers "localhost:8001,localhost:8002,localhost:8003"

# Вывод:
error: database unavailable
error: connection timeout
```

## Тестирование

### Создание тестовых данных

```bash
# Генерация тестовых файлов
echo "error: file not found
warning: disk space low
info: system started
error: permission denied
success: operation completed" > data1.txt

echo "info: user logged in
error: connection timeout
debug: processing data
warning: high CPU usage" > data2.txt

echo "warning: memory usage high
error: database unavailable
info: backup completed
debug: cache cleared" > data3.txt
```

### Тест отказоустойчивости

```bash
# Запуск только двух серверов из трёх
./mygrepserver -port 8001 -file data1.txt
./mygrepserver -port 8002 -file data2.txt

# Клиент всё равно работает (кворум достигнут)
./mygrep -pattern "error" -servers "localhost:8001,localhost:8002,localhost:8003"
```

## Производительность

Система обеспечивает:
- Параллельный запрос ко всем серверам
- Таймаут 3 секунды на получение ответов
- Быстрое завершение при достижении кворума
- Обработку сетевых ошибок и таймаутов

## Ограничения

- Поиск по точному совпадению подстроки (аналог `grep -F`)
- Нет поддержки регулярных выражений
- Максимальный размер ответа ограничен буфером сканера