.PHONY: all clean

all: master worker

clean:
	@echo "clean"
	@rm -f master.exe worker.exe

.PHONY: master
master:
	@echo "build master"
	@go build -o master.exe ./master/main/main.go

.PHONY: worker
worker:
	@echo "build worker"
	@go build -o worker.exe ./worker/main/main.go