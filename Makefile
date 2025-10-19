all: master worker swagger

.PHONY: run_master
run_master:
	@echo "run master"
	@go run master/main/main.go master/main/init.go -config master/master.yaml

.PHONY: run_worker
run_worker:
	@echo "run worker"

.PHONY: clean
clean:
	@echo "clean"
	@rm -f master.exe worker.exe

.PHONY: master
master:
	@echo "build master"
	@swag init -o master/docs -d master/main,master/server,common/model
	@go build -o master.exe ./master/main/main.go master/main/init.go

.PHONY: swagger
swagger:
	@echo "build swagger"
	@swag init -g ./master/main/main.go -o ./master/server/static/swagger

.PHONY: worker
worker:
	@echo "build worker"
	@go build -o worker.exe ./worker/main/main.go