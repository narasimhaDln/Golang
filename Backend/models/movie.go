package models

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Movie struct {
	ID     primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Movie  string             `json:"movie"`
	Actors []string           `json:"actors"`
}

func InsertMovie(movie Movie) error {
	collection := mongoCLient.Database(db).Collection(collName)
	inserted, err := collection.InsertOne(context.TODO(), movie)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted a record with id:", inserted.InsertedID)
	return err
}
func InsertMany(movies []Movie) error {
	newMovies := make([]interface{}, len(movies))
	for i, movie := range movies {
		newMovies[i] = movie
	}

	collection := mongoCLient.Database(db).Collection(collName)
	result, err := collection.InsertOne(context.TODO(), newMovies)
	if err != nil {
		panic(err)
	}
	log.Println(result)
	return err
}
func UpdateMovie(movieId string, movie Movie) error {
	id, err := primitive.ObjectIDFromHex(movieId)
	if err != nil {
		return err
	}
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"movie": movie.Movie, "actors": movie.Actors}}
	collection := mongoCLient.Database(db).Collection(collName)
	result, err := collection.UpdateMany(context.TODO(), filter, update)
	if err != nil {
		return err
	}
	fmt.Println("New Record", result)
	return nil
}
func DeleteMovie(movieId string) error {
	id, err := primitive.ObjectIDFromHex(movieId)
	if err != nil {
		return err
	}
	filter := bson.M{"_id": id}
	collection := mongoCLient.Database(db).Collection(collName)
	result, err := collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return err
	}
	fmt.Println("Delete result", result)
	return nil
}
func Find(movieName string) Movie {
	var result Movie
	filter := bson.D{{"movie", movieName}}
	collection := mongoCLient.Database(db).Collection(collName)
	err := collection.FindOne(context.TODO(), filter).Decode(&result)
	if err != nil {
		log.Fatal(err)
	}
	return result
}

func FindAll(movieName string) []Movie {
	var results []Movie
	filter := bson.D{{"movie", movieName}}
	collection := mongoCLient.Database(db).Collection(collName)
	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		log.Fatal(err)
	}
	err = cursor.All(context.TODO(), results)
	if err != nil {
		log.Fatal(err)
	}
	return results
}
func ListAll(movieName string) []Movie {
	var results []Movie

	collection := mongoCLient.Database(db).Collection(collName)
	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		log.Fatal(err)
	}
	err = cursor.All(context.TODO(), results)
	if err != nil {
		log.Fatal(err)
	}
	return results
}
func DelteAll() error {
	collection := mongoCLient.Database(db).Collection(collName)
	delResult, err := collection.DeleteMany(context.TODO(), bson.D{{}}, nil)
	if err != nil {
		return err
	}
	fmt.Println("Records Deleted", delResult.DeletedCount)
	return err
}
