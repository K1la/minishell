# Minishell

Простой интерпретатор командной строки, написанный на Go.

## Возможности

### Встроенные команды
- `cd <path>` - смена текущей директории
- `pwd` - вывод текущей директории  
- `echo [args]` - вывод аргументов (поддерживает флаг `-n` для подавления переноса строки)
- `kill <pid>` - послать сигнал завершения процессу с заданным PID
- `ps` - вывести список запущенных процессов
- `env` - вывести переменные окружения
- `help` - показать справку по командам
- `exit` - выход из shell

### Внешние команды
- Запуск внешних команд через `os/exec`
- Поддержка Windows и Unix-систем
- Автоматическое определение команды в PATH

### Пайплайны
- Поддержка оператора `|` для объединения команд
- Пример: `ps | grep myprocess | wc -l`

### Условное выполнение
- `&&` - выполнить следующую команду только если предыдущая успешна
- `||` - выполнить следующую команду только если предыдущая неуспешна
- Пример: `echo "success" && echo "next" || echo "failed"`

### Переменные окружения
- Поддержка подстановки переменных `$VAR` и `${VAR}`
- Пример: `echo $PATH`

### Редиректы
- `>` - перенаправление вывода в файл (перезапись)
- `>>` - перенаправление вывода в файл (добавление)
- `<` - перенаправление ввода из файла
- Пример: `echo "text" > file.txt`

### Обработка сигналов
- `Ctrl+C` - прерывание текущей команды без закрытия shell
- `Ctrl+D` (Unix) / `Ctrl+Z+Enter` (Windows) - завершение shell

### Дополнительные возможности
- Поддержка кавычек (одинарных и двойных)
- Экранирование символов
- Корректная обработка пробелов в аргументах

## Сборка и запуск

### Сборка
```bash
go build -o minishell.exe cmd/minishell/main.go
```

### Запуск
```bash
./minishell.exe
```

### Запуск из исходного кода
```bash
go run cmd/minishell/main.go
```

## Структура проекта

```
minshell/
├── cmd/
│   └── minishell/
│       └── main.go          # Точка входа
├── internal/
│   ├── builtins/            # Встроенные команды
│   │   ├── builtins.go
│   │   ├── cd.go
│   │   ├── echo.go
│   │   ├── env.go
│   │   ├── help.go
│   │   ├── kill.go
│   │   ├── ps.go
│   │   └── pwd.go
│   ├── executor/            # Исполнитель команд
│   │   ├── conditional.go   # Условное выполнение
│   │   ├── environment.go   # Переменные окружения
│   │   ├── executor.go      # Основной исполнитель
│   │   ├── pipeline.go      # Пайплайны
│   │   └── redirects.go     # Редиректы
│   └── minishell/           # Интерактивный режим
│       └── shell.go
├── go.mod
└── README.md
```

## Примеры использования

### Базовые команды
```bash
> pwd
C:\Users\username\project

> echo Hello World
Hello World

> cd ..
> pwd
C:\Users\username
```

### Пайплайны
```bash
> echo "Hello World" | findstr "World"
Hello World

> ps | findstr "chrome"
```

### Условное выполнение
```bash
> echo "success" && echo "next command"
success
next command

> nonexistentcommand || echo "command failed"
command failed
```

### Редиректы
```bash
> echo "Hello" > output.txt
> echo "World" >> output.txt
> type output.txt
Hello
World
```

### Переменные окружения
```bash
> echo $PATH
C:\Windows\system32;C:\Windows;C:\Program Files\Go\bin

> echo "Current user: $USERNAME"
Current user: username
```

## Требования

- Go 1.24.2 или выше
- Windows 10+ или Unix-подобная система

