# Тестовое задание - Сервис чтения и публикации данных температуры датчиков

## Стек

* Golang
* CGO
* MQTT

## Как посмотреть локально

Tmux или несколько вкладок консоли:

* `make app`
* `make mq`
* `make mq-sh`

чтобы смотреть и дебажить очередь.

Заготовки для работы с очередью в `mq-sh`:

* `mosquitto_sub -h localhost -t "gateway/data" -v`
* `mosquitto_sub -h localhost -t "gateway/batch" -v`
* `mosquitto_pub -h localhost -p 1883 -t "gateway/control/read" -m '{"action":"read","sensor_id":2}'`

## Что можно улучшить (но упрощено)

* Разделять .env файлы на стейджи (в git должен попадать только .env.example)
* C-файлы скорее всего будут лежать в другом репозитории
* Unit-тесты
* DDD
* Доработать логирование
