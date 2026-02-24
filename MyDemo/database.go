package main

//go get github.com/microsoft/go-mssqldb
import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/microsoft/go-mssqldb"
)

//const connString = "Server=tcp:azuredbservermiguelanselmo.database.windows.net,1433;Initial Catalog=AzureDatabaseSQL;Persist Security Info=False;User ID=azuredbuser;Password=azureuserdb9.;MultipleActiveResultSets=False;Encrypt=True;TrustServerCertificate=False;Connection Timeout=30;"

type Database struct {
	SqlDb *sql.DB
}

var (
	connectionString string
	password         string
)

type Book struct {
	Id          int64
	Title       string
	Author      string
	Description string
}

type BookDb struct {
	Id          sql.NullInt64
	Title       sql.NullString
	Author      sql.NullString
	Description sql.NullString
}

func getConfig() (err error) {
	err = godotenv.Load("local.env")
	if err != nil {
		log.Fatalf("Error loading .env file")
	}
	connectionString = os.Getenv("MSSQL_DB_CONNECTIONSTRING")
	password = os.Getenv("MSSQL_DB_PASSWORD")
	return
}

func getDatabase() (db *sql.DB, err error) {
	//connectionString := //fmt.Sprintf("user id=%s;password=%s;port=%s;database=%s", user, password, port, database)
	/*
		sqlObj, connectionError := sql.Open("mssql", database.ConnectionString); if connectionError != nil {
		   fmt.Println(fmt.Errorf("error opening database: %v", connectionError))
		}
		data := database.Database{
		   SqlDb: sqlObj,
		}
	*/
	//fmt.Println(connectionString)
	// Create connection pool
	db, err = sql.Open("sqlserver", connectionString)
	if err != nil {
		log.Fatal("Error creating connection pool: ", err.Error())
	}
	ctx := context.Background()
	err = db.PingContext(ctx)
	if err != nil {
		log.Fatal(err.Error())
	}
	//fmt.Printf("Connected!\n")
	return
}

func readBooks() (*Book, error) {
	var db, err = getDatabase()
	if err != nil {
		return nil, err
	}

	querySql := fmt.Sprintf("SELECT Id, Title, Author, Description FROM Books;")
	// Execute query
	rows, err := db.QueryContext(context.Background(), querySql)
	//rows, err := db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books = []Book{}
	//var book := &Book{}
	// Iterate through the result set.
	for rows.Next() {
		// Get values from row.
		var bookDb BookDb
		err := rows.Scan(&bookDb.Id, &bookDb.Title, &bookDb.Author, &bookDb.Description)
		if err != nil {
			return nil, err
		} else {
			var book = Book{}
			if bookDb.Id.Valid {
				value, err := bookDb.Id.Value()
				if err != nil {
					log.Println(err)
				} else {
					book.Id = value.(int64)
				}
			}
			if bookDb.Title.Valid {
				value, err := bookDb.Title.Value()
				if err != nil {
					log.Println(err)
				} else {
					book.Title = value.(string)
				}
			}
			if bookDb.Author.Valid {
				value, err := bookDb.Author.Value()
				if err != nil {
					log.Println(err)
				} else {
					book.Author = value.(string)
				}
			}
			if bookDb.Description.Valid {
				value, err := bookDb.Description.Value()
				if err != nil {
					log.Println(err)
				} else {
					book.Description = value.(string)
				}
			}
			fmt.Printf("ID: %d, Title: %s, Author: %s, Description: %s\n", book.Id, book.Title, book.Author, book.Description)
			books = append(books, book)
		}
	}
	return nil, nil
}

func createBook(book *Book) (int64, error) {
	var db, err = getDatabase()
	if err != nil {
		return -1, err
	}

	querySql := fmt.Sprintf("INSERT INTO Books (Title, Author, Description) VALUES(@Title, @Author, @Description);select isNull(SCOPE_IDENTITY(), -1);")
	stmt, err := db.Prepare(querySql)
	if err != nil {
		return -1, err
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(
		context.Background(),
		sql.Named("Title", book.Title),
		sql.Named("Author", book.Author),
		sql.Named("Description", book.Description))
	var newID int64
	err = row.Scan(&newID)
	if err != nil {
		return -1, err
	}
	return newID, nil
}

func main() {
	var err1 = getConfig()
	fmt.Println(err1)

	var _, err = getDatabase()
	//fmt.Println(db.Stats().OpenConnections)
	fmt.Println(err)

	newBook := Book{
		Title:       "aaaaaaa",
		Author:      "bbbbbbbbbb",
		Description: "ccccccccccccc",
	}
	_, err = createBook(&newBook)
	fmt.Println(err)

	_, err = readBooks()
	fmt.Println(err)

}

