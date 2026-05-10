package controllers

import (
	"fmt"
	"encoding/json"
	"github.com/narasimhaDln/httprouter"
	"gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
	"net/http"

)
type UserController struct{
	session *mgo.Session
}
func NewUserController(s *mgo.Session)*UserController{
return &UserController{s}
}

func (uc UserController) GetUser(w http.ResponseWriter,r*p){
	id:=i.ByName("id")
	if !bson.IsObjectIdHex(id){
		w.WriteHeader(http.StatusNotFound)
	}
 oid:=bson.ObjectId(id)
 u:=models.User{}
 uc.Session.DB("mongo-golang").C("users").findById(oid)

}
func createUser(){
	
}
func Deleteuser(){
	
}