# Copilot Instructions for api-simple-crud

## Project Overview
This is a simple Go REST API for managing movies using an in-memory data store. The entire application is contained in `main.go` with Gorilla Mux for routing.

## Architecture & Patterns

### Single-File Architecture
- All code lives in `main.go` - types, handlers, routing, and main function
- Uses global `movies []Movie` slice as in-memory database
- No separate packages or layers - keep this simplicity when adding features

### Data Models
```go
type Movie struct {
    ID       int64    `json:"id"`
    Isbn     string   `json:"isbn"`
    Title    string   `json:"title"`
    Director Director `json:"director"`
}
```
- All struct fields use JSON tags with camelCase
- ID is `int64` and converted to string for URL params using `strconv.FormatInt(item.ID, 10)`
- Nested `Director` struct follows same JSON tag pattern

### Handler Patterns
All handlers follow this exact pattern:
```go
func handlerName(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    // handler logic
    w.WriteHeader(http.StatusXXX) // Set status AFTER writing response body
}
```

### ID Handling Convention
- URL params: Extract with `params := mux.Vars(r)`, access as `params["id"]`
- Comparison: Convert movie ID to string with `strconv.FormatInt(item.ID, 10)`
- Creation: Generate random ID with `int64(rand.Intn(1000))`

### Update Pattern
Updates use delete-then-append pattern:
```go
movies = append(movies[:index], movies[index+1:]...)  // Remove
movies = append(movies, movie)                        // Add updated
```

**IMPORTANT**: Current `updateMovie` has inconsistent ID handling - it compares `item.ID == movie.ID` from request body instead of using URL parameter. For REST compliance, updates should:
1. Extract ID from URL: `params := mux.Vars(r)` 
2. Compare with: `strconv.FormatInt(item.ID, 10) == params["id"]`
3. Set movie.ID from URL parameter before updating

## Development Workflow

### Running the API
```bash
go run main.go
```
Server starts on port 8000. No configuration files or environment variables.

### API Endpoints (see main() routing)
- `GET /movies` - List all movies
- `GET /movies/{id}` - Get single movie  
- `POST /movies` - Create movie (returns new ID)
- `PUT /movies/{id}` - Update movie (currently expects ID in body, should use URL param)
- `DELETE /movies/{id}` - Delete movie

**Note**: There's a duplicate DELETE route in main() - one without ID parameter that won't work correctly.

### Error Handling
- Use `log.Fatal(err.Error())` for JSON decode errors
- Return `http.StatusNotFound` when movie not found
- Return `http.StatusBadRequest` for malformed JSON
- Set status codes AFTER writing response body

## Dependencies
- Only external dependency: `github.com/gorilla/mux` for routing
- Uses standard library for JSON, HTTP, logging

## Testing
Run basic functionality test:
```bash
curl -X GET http://localhost:8000/movies
```

When adding features, maintain the single-file structure and follow the established patterns for handlers, ID conversion, and error responses.