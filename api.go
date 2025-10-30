package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	
)

type User struct{
	ID int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
}

var users=[]User{
	{ID:1,Name:"Alice",Email:"alice@mail.com"},
	{ID:2,Name:"Bob",Email:"bob@mail.com"},
}

type ApiResponse struct{
	Success bool `json:"success"`
	Data interface{} `json:"data,omitempty"`
	Error string `json:"error,omnitempty"`
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc{
	return func(w http.ResponseWriter,r *http.Request){
		defer func(){
			if r:=recover();r!=nil{
				fmt.Printf("Panic recovered: %v\n",r)
				sendErrorResponse(w,"Internal server error",http.StatusInternalServerError)

			}
		}()
		fmt.Printf("%s %s\n",r.Method,r.URL.Path)
		next(w,r)
	}
}

func sendJSONResponse(w http.ResponseWriter,data interface{},statusCode int){
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(statusCode)

	response:=ApiResponse{
		Success:true,
		Data:data,
	}

	json.NewEncoder(w).Encode(response)
}

func sendErrorResponse(w http.ResponseWriter,message string,statusCode int){
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(statusCode)

	response:=ApiResponse{
		Success:false,
		Error:message,
	}

	json.NewEncoder(w).Encode(response)
}

var getUsers=loggingMiddleware(func(w http.ResponseWriter,r *http.Request){
	if r.Method !=http.MethodGet{
		sendErrorResponse(w,"Method not allowed",http.StatusMethodNotAllowed)
		return
	}
	sendJSONResponse(w,users,http.StatusOK)
})

var getUserById=loggingMiddleware(func(w http.ResponseWriter,r *http.Request){
	if r.Method !=http.MethodGet{
		sendErrorResponse(w,"Method not allowed",http.StatusMethodNotAllowed)
		return
	}

	idStr:=r.URL.Query().Get("id")
	if idStr==""{
		sendErrorResponse(w,"ID parameter is required",http.StatusBadRequest)
		return
	}
	id, err:=strconv.Atoi(idStr)
	if err != nil{
		sendErrorResponse(w,"Invalid ID format",http.StatusBadRequest)
		return
	}

	findUser:=func(userID int)(*User,error){
		for _,user:=range users{
			if user.ID==userID{
				return &user,nil
			}
		}
		return nil,fmt.Errorf("user not found")
	}

	user,err :=findUser(id)
	if err !=nil{
		sendErrorResponse(w,err.Error(),http.StatusNotFound)
		return
	}
	sendJSONResponse(w,user,http.StatusOK)
})

var createUser=loggingMiddleware(func(w http.ResponseWriter,r *http.Request){
	if r.Method != http.MethodPost{
		sendErrorResponse(w,"Method not allowed",http.StatusBadRequest)
		return 
	}
	var newUser User 
	if err :=json.NewDecoder(r.Body).Decode(&newUser);err !=nil{
		sendErrorResponse(w,"Invalid JSON",http.StatusBadRequest)
		return
	}

	isValid,message:=validateUser(newUser)
	if !isValid{
		sendErrorResponse(w,message,http.StatusBadRequest)
		return
	}

	newUser.ID=len(users)+1
	users=append(users,newUser)

	sendJSONResponse(w,newUser,http.StatusCreated)
})

func validateUser(user User)(isValid bool,message string){
	if user.Name==""{
		return false, "Name is required"
	}

	if user.Email==""{
		return false,"Email is required"
	}

	return true,""
}


func main(){
	http.HandleFunc("/users",getUsers)
	http.HandleFunc("/user",getUserById)
	http.HandleFunc("/users/create",createUser)

	if err :=http.ListenAndServe(":8080",nil); err!=nil{
		fmt.Printf("Server error : %v\n",err)
	}
}
