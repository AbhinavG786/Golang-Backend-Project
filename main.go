package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/AbhinavG786/mongo/router"
)

func main() {
	fmt.Println("Mongo API")
	fmt.Println("Server is getting started....")
	r:=router.Router()
	log.Fatal(http.ListenAndServe(":4000",r))
	fmt.Println("Server started at port 4000")
}
