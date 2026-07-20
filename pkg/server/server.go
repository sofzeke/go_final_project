package server

import (
	"log"
	"net/http"
	"os"
	"github.com/sofzeke/go_final_project/pkg/api"
)

func Run(webDir string) error {
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		log.Fatalf("Директория %s не найдена", webDir)
	}
	port := "7540"
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}
	api.Init()
	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)
	log.Printf("Сервер запущен на http://localhost:%s", port)
	return http.ListenAndServe(":"+port, nil)
}