# Планировщик задач
Веб-приложение для управления задачами с возможностью повторения по расписанию. Фронтенд на HTML/CSS/JS, бэкенд на Go, база данных SQLite.

## Функциональность
- Добавление задач с указанием даты, заголовка, комментария и правила повторения
- Просмотр списка ближайших задач с сортировкой по дате
- Поиск задач по заголовку/комментарию или по конкретной дате
- Редактирование параметров задачи
- Отметка задачи как выполненной:
  - обычные задачи удаляются
  - повторяющиеся задачи переносятся на следующую дату согласно правилу
- Удаление задачи
- Аутентификация по паролю (опционально)

## Структура проекта
├── main.go 
├── pkg/
│ ├── api/ 
│ │ ├── api.go
│ │ ├── nextdate.go
│ │ ├── addtask.go
│ │ ├── gettask.go
│ │ ├── updatetask.go
│ │ ├── deletetask.go
│ │ ├── done.go
│ │ ├── tasks.go
│ │ ├── signin.go
│ │ ├── auth.go
│ │ └── response.go
│ ├── db/
│ │ ├── db.go
│ │ └── task.go
│ └── server/
│ └── server.go
├── web/
│ ├── index.html
│ ├── login.html
│ ├── css/
│ └── js/
├── tests/
│ └── settings.go
├── go.mod
└── go.sum


## Инструкция по запуску

git clone https://github.com/sofzeke/go_final_project/go_final_project.git
cd go_final_project
go mod tidy
go run main.go

Пароля нет. Чтобы запустить с паролем 
TODO_PASSWORD=12345 go run main.go



## Другое
Главная страница: http://localhost:7540/
Страница входа: http://localhost:7540/login.html


С уважением, ваш sofzeke(ilyaivanenko)