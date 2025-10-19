package model

import (
	"net"
	"strings"
)

type WorkerStatus = string

const (
	kWorkerStatusRunning WorkerStatus = "running"
	kWorkerStatusStopped WorkerStatus = "stopped"
)

type Worker struct {
	IP     string       `json:"ip"`
	Status WorkerStatus `json:"status"`
}

func NewWorker() (*Worker, error) {
	ip, err := getLocalIP()
	if err != nil {
		return nil, err
	}
	return &Worker{
		IP:     ip,
		Status: kWorkerStatusRunning,
	}, nil
}

func getLocalIP() (string, error) {
	// 使用UDP连接到一个外部地址（Google的全球DNS服务器），但不实际发送数据
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

func ExtractWorkerIP(jobStr []byte, dirPrefix string) string {
	return strings.TrimPrefix(string(jobStr), dirPrefix)
}
