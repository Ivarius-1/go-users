package main
import (
	"server/app/controllers"
	"log"
	"net/http"
	"github.com/julienschmidt/httprouter"
)

func main() {
	router := httprouter.New()

	router.GET("/", controllers.FirstPage)
	router.GET("/second_page", controllers.SecondPage)
	router.GET("/third_page", controllers.ThirdPage)

	router.GET("/users", controllers.ListUsers)

	router.POST("/users/addUser", controllers.AddUser)

	log.Fatal(http.ListenAndServe(":8080", router))
}