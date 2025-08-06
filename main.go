package main

import (
	"encoding/json" // For converting between JSON and Go data
	"fmt"
	"github.com/gorilla/mux" // Third-party router for cleaner route handling
	"log"                    // For logging fatal errors (like server crashing)
	"math/rand"              // To generate random numbers
	"net/http"               // Core package to create HTTP servers
	"strconv"                // To convert integers to strings
)

// Movie struct represents a movie object
type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"` // Embedded struct for director details
}

// Director struct holds director information
type Director struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") // Set response type as JSON

	// Encode movies slice to JSON and send it in the response
	if err := json.NewEncoder(w).Encode(movies); err != nil {
		http.Error(w, "Failed to encode movies", http.StatusInternalServerError)
	}
}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract path parameter {id}
	params := mux.Vars(r)
	id := params["id"]

	// If no ID is provided in URL
	if id == "" {
		http.Error(w, "Missing movie ID", http.StatusBadRequest)
		return
	}

	// Search for the movie by ID and remove it
	for index, item := range movies {
		if item.ID == id {
			// Remove the movie from the slice
			movies = append(movies[:index], movies[index+1:]...)

			// Respond with success message
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Movie deleted successfully",
			})
			return
		}
	}

	// Movie not found
	http.Error(w, "Movie not found", http.StatusNotFound)
}

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	id := params["id"]
	if id == "" {
		http.Error(w, "Missing movie ID", http.StatusBadRequest)
		return
	}

	// Search for the movie and return it if found
	for _, item := range movies {
		if item.ID == id {
			json.NewEncoder(w).Encode(item)
			return
		}
	}

	// If movie is not found
	http.Error(w, "Movie not found", http.StatusNotFound)
}

func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id := params["id"]

	// Search for the movie to update
	for index, item := range movies {
		if item.ID == id {
			var updatedMovie Movie

			// Decode new movie data from request body
			err := json.NewDecoder(r.Body).Decode(&updatedMovie)
			if err != nil {
				http.Error(w, "Invalid request body", http.StatusBadRequest)
				return
			}

			// Preserve the original movie ID
			updatedMovie.ID = id

			// Replace old movie with updated movie
			movies[index] = updatedMovie

			// Return updated movie
			json.NewEncoder(w).Encode(updatedMovie)
			return
		}
	}

	http.Error(w, "Movie not found", http.StatusNotFound)
}

func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var movie Movie

	// Decode movie data from request body
	err := json.NewDecoder(r.Body).Decode(&movie)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Generate a random ID and assign it
	movie.ID = strconv.Itoa(rand.Intn(100000000)) // Convert int to string

	// Add the new movie to the list
	movies = append(movies, movie)

	// Return the newly created movie
	json.NewEncoder(w).Encode(movie)
}

// movies slice stores all movie data in-memory (not using a database)
var movies []Movie

func main() {
	r := mux.NewRouter() // Create a new router using gorilla/mux

	// Add some sample movies at startup
	movies = append(movies, Movie{
		ID: "1", Isbn: "438227", Title: "Movie One",
		Director: &Director{Firstname: "Thamod", Lastname: "Thisara"},
	})
	movies = append(movies, Movie{
		ID: "2", Isbn: "438677", Title: "Movie Two",
		Director: &Director{Firstname: "Saman", Lastname: "Kumara"},
	})
	movies = append(movies, Movie{
		ID: "3", Isbn: "438657", Title: "Movie Three",
		Director: &Director{Firstname: "Tharindu", Lastname: "Lakshan"},
	})

	// Route setup
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server at port 8000\n")

	// Start the HTTP server
	log.Fatal(http.ListenAndServe(":8000", r))
}
