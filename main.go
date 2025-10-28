package main
import (
	"fmt"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"github.com/gorilla/mux"
)




type User struct{
	ID int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
}


var users=[]User{
	{ID: 1,Name:"John Doe",Email:"frimp@mail.com"},
	{ID: 1,Name: "Jane smith",Email:"degraft@mail.com"},
}

func main(){
r:=mux.NewRouter()

	r.HandleFunc("/",homeHandler)
	r.HandleFunc("/users",usersHandler)
	r.HandleFunc("/users",getUsers).Methods("GET")
	// r.HandleFunc("/users/",getUserHandler)
	r.HandleFunc("/users",createser).Methods("POST")
	r.HandleFunc("/users/{id}",getUser).Methods("GET")
	r.HandleFunc("/users/{id}",updateUser).Methods("PUT")
	r.HandleFunc("/users/{id}",deleteUser).Methods("DELETE")


	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080",r))
	
	
}

func getUsers(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(users)
}

// get users
func getUser(w http.ResponseWriter,r *http.Request){
	params := mux.Vars(r)
	id, _ :=strconv.Atoi(params["id"])

	for _, user :=range users{
		if user.ID==id{
			w.Header().Set("Content-Type","application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}
	http.NotFound(w,r)
}

// create user
func createser(w http.ResponseWriter,r *http.Request){
	var newUser User
	if err :=json.NewDecoder(r.Body).Decode(&newUser); err != nil{
		http.Error(w,err.Error(),http.StatusBadRequest)
		return
	}

	newUser.ID=len(users) + 1
	users=append(users,newUser)
	w.Header().Set("Content-Type","applicatoin/json")
	json.NewEncoder(w).Encode(newUser)
}

func updateUser(w http.ResponseWriter,r *http.Request){
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var updatedUser User
	if err := json.NewDecoder(r.Body).Decode(&updatedUser);err !=nil {
		http.Error(w,err.Error(),http.StatusBadRequest)
		return
	}

	for i,user :=range users{
		if user.ID==id{
			updatedUser.ID=id
			users[i]=updatedUser
			w.Header().Set("Content-Type","application/json")
			json.NewEncoder(w).Encode(updatedUser)
			return
		}
	}

	http.NotFound(w,r)
}

func deleteUser(w http.ResponseWriter,r *http.Request){
	params := mux.Vars(r)
	id,_:=strconv.Atoi(params["id"])

	for i,user := range users{
		if user.ID==id{
			users=append(users[:i],users[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.NotFound(w,r)

}


func homeHandler(w http.ResponseWriter,r *http.Request){
	if r.URL.Path != "/"{
		http.NotFound(w,r)
		return
	}
	fmt.Fprintf(w,"Welcome to our api")
}

func usersHandler(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(users)
	case "POST":
		var newUser User
		if err :=json.NewDecoder(r.Body).Decode(&newUser);err !=nil{
			http.Error(w,err.Error(),http.StatusBadRequest)
			return
		}

		newUser.ID=len(users) + 1
		users=append(users,newUser)
		json.NewEncoder(w).Encode(newUser)
	default:
		http.Error(w,"Method not allowed",http.StatusMethodNotAllowed)
	}
}

func getUserHandler(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	if r.Method != "GET"{
		http.Error(w,"Method not allowed",http.StatusMethodNotAllowed)
		return
	}

	idStr:=r.URL.Path[len("/users/"):]
	id,err := strconv.Atoi(idStr)
	if err != nil{
		http.Error(w,"Invalid user ID",http.StatusBadRequest)
		return
	}

	for _, user :=range users{
		if user.ID==id{
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.NotFound(w,r)
}