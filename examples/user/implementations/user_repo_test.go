package user

import (
	"os"
	"testing"
)

func TestUserRepo(t *testing.T) {
	dbPath := "./test_users.db"
	os.Remove(dbPath)
	repo, err := NewUserRepo(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dbPath)
	defer repo.db.Close()
	if err = repo.Create(&UserDTO{ID: "1", Name: "Test User", Age: 30}); err != nil {
		t.Fatal(err)
	}
	user, err := repo.Get("1")
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Test User" || user.Age != 30 {
		t.Fatalf("Expected user 'Test User' with age 30, got '%s' with age %d", user.Name, user.Age)
	}
	if err = repo.Update(&UserDTO{ID: "1", Name: "Updated User", Age: 31}); err != nil {
		t.Fatal(err)
	}
	if err = repo.Delete("1"); err != nil {
		t.Fatal(err)
	}
}
