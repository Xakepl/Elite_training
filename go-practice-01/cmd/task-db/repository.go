package main

import (
	"context"
	"errors"
	"gorm.io/gorm"
)

var errTODO = errors.New("TODO: реализуйте операцию через GORM")

// TODO: список проектов, сортировка по ID (Find).
func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) { return nil, errTODO }

// TODO: список задач с предварительной загрузкой Project (Preload).
func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) { return nil, errTODO }

// TODO: фильтр project_id и сортировка; самостоятельная часть.
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	return nil, errTODO
}

// TODO: поиск задачи по ID, отдельно обрабатывать ErrRecordNotFound.
func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) { return Task{}, errTODO }

// TODO: validateNewTask, проверка существования Project, Create.
func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	return Task{}, errTODO
}

// TODO: Update("status","done"), проверка RowsAffected.
func completeTask(ctx context.Context, db *gorm.DB, id int64) error { return errTODO }

// TODO: Delete, проверка RowsAffected; самостоятельная часть.
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error { return errTODO }
