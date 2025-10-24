package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/AbhinavG786/mongo/model"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const connectionString="mongodb+srv://Abhinav:sunil786@cluster0.rk5cmdr.mongodb.net/?appName=Cluster0"
const dbName="netflix"
const colName="watchlist"

var collection *mongo.Collection

//connect with mongo db

func init(){
	clientOption:=options.Client().ApplyURI(connectionString)

//connect to mongo db
client,err:=mongo.Connect(context.TODO(),clientOption)
if err!=nil{
	log.Fatal(err)
}
fmt.Println("MongoDB connection success")
collection=client.Database(dbName).Collection(colName)
fmt.Println("Collection instance is ready")
}

//mongo db helper-file
//insert 1 record
func insertOneMovie(movie model.Netflix){
	inserted,err:=collection.InsertOne(context.Background(),movie)
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("Inserted a single document with id: ", inserted.InsertedID)
}

//update 1 record
func updateOneMovie(movieId string){
	id, err := primitive.ObjectIDFromHex(movieId)
	if err!=nil {
		log.Fatal(err)
	}
	filter:=bson.M{"_id":id}
	update:=bson.M{"$set":bson.M{"watched":true}}
	result,err:=collection.UpdateOne(context.Background(),filter,update)
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("Matched count: ", result.MatchedCount)
	fmt.Println("Modified count: ", result.ModifiedCount)
}

//delete 1 record
func deleteOneMovie(movieId string){
	id, err := primitive.ObjectIDFromHex(movieId)
	if err!=nil {
		log.Fatal(err)
	}
	filter:=bson.M{"_id":id}
	result,err:=collection.DeleteOne(context.Background(),filter)
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("Deleted count: ", result.DeletedCount)
}

//delete all records
func deleteAllMovies() int64 {
	result,err:=collection.DeleteMany(context.Background(),bson.D{{}})
	if err!=nil {
		log.Fatal(err)
	}
	fmt.Println("Deleted count: ", result.DeletedCount)
	return result.DeletedCount
}

//get all movies
func getAllMovies() []primitive.M{
	cur,err:=collection.Find(context.Background(),bson.D{{}})
	if err!=nil{
		log.Fatal(err)
	}
	defer cur.Close(context.Background())
	var movies []primitive.M

	for cur.Next(context.Background()){
		var movie bson.M
		err:=cur.Decode(&movie)
		if err!=nil{
			log.Fatal(err)
		}
		movies=append(movies,movie)
	}
	return movies
}

//Actual controller-file

func GetMyAllMovies(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/x-www-form-urlencode")
	allMovies:=getAllMovies()
	json.NewEncoder(w).Encode(allMovies)
}

func CreateMovie(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","POST")

	var movie model.Netflix
	_=json.NewDecoder(r.Body).Decode(&movie)
	insertOneMovie(movie)
	json.NewEncoder(w).Encode(movie)
}

func MarkAsWatched(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","PUT")

	params:=mux.Vars(r)
	updateOneMovie(params["id"])
	json.NewEncoder(w).Encode(params["id"])
}

func DeleteAMovie(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","DELETE")

	params:=mux.Vars(r)
	deleteOneMovie(params["id"])
	json.NewEncoder(w).Encode(params["id"])
}

func DeleteAllMovies(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","DELETE")

	count:=deleteAllMovies()
	json.NewEncoder(w).Encode(count)
}