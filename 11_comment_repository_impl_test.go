package go_database

import (
	"context"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"go-database/entity"
	"go-database/repository"
	"testing"
)

// Insert
func TestInsertComment(t *testing.T) {
	commentRepository := repository.NewCommentRepository(GetConnection())

	ctx := context.Background()
	comment := entity.Comment{
		Email:   "My Email",
		Comment: "Dataku",
	}

	result, err := commentRepository.Insert(ctx, comment)
	if err != nil {
		panic(err)
	}

	fmt.Println(result)
}

func TestFindCommentById(t *testing.T) {
	commentRepository := repository.NewCommentRepository(GetConnection())

	ctx := context.Background()
	result, err := commentRepository.FindById(ctx, 6)
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestGetAllComment(t *testing.T) {
	commentRepository := repository.NewCommentRepository(GetConnection())

	ctx := context.Background()
	all, err := commentRepository.FindAll(ctx)
	if err != nil {
		panic(err)
	}

	for _, comment := range all {
		fmt.Println(comment.Id)
		fmt.Println(comment.Email)
		fmt.Println(comment.Comment)
	}
}
