package main

import(
	"github.com/julienschmidt/httprouter"
	"gopkg.in/mmgo.v2"
	"net/http"
	"github.com/prensmatt/mongolang/controllers"
)

func main(){

	r := httprouter.New()

	uc := controllers.NewUserController(getSession())  //new user controller

	r.GET("/user/:id", uc.GetUser)
	r.POST("/user", uc.CreateUser)
	r.DELETE("/user/:id", uc.DeleteUser)

	http.ListenAndServe("localhost:9000", r)

}


func getSession() *mgo.Session{
	s, err := mgo.Dial("mongodb://localhost:27107")
	if err != nil{
		panic(err)
	}
	return s
}