package main

import (
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/prensmatt/mongolang/config"
	"github.com/prensmatt/mongolang/controllers"
)

func main() {
	_, err := config.ConnectDB()
	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	router := httprouter.New()

	uc := controllers.NewUserController()

	router.GET("/user/:id", uc.GetUser)
	router.POST("/user", uc.CreateUser)
	router.DELETE("/user/:id", uc.DeleteUser)

	log.Println("Server running on :9000")
	log.Fatal(http.ListenAndServe(":9000", router))
}