package models

import "gopkg.in/mgo.v2/bson"

type User struct {
	Id     bson.ObjectId `josn:"id" bson:"_id"`
	Name   string        `json:"namae" bson:"name"`
	Gender string        `json:"gender" bson:"gender"`
	Age    int           `json:"age" bson:"age"`
}
