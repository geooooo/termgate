.PHONY: app

app:
	go run app/main.go

mq:
	docker run -it -p 1883:1883 eclipse-mosquitto    

mq-sh:
	docker exec -it $$(docker ps -q --filter ancestor=eclipse-mosquitto) sh