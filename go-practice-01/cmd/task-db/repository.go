package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var errTODO = errors.New("TODO: реализуйте операцию через GORM")

func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project
	err := db.WithContext(ctx).Order("id").Find(&projects).Error
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).Preload("Project").Order("id").Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).Preload("Project").Where("project_id = ?", id).Order("id").Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task
	err := db.WithContext(ctx).Preload("Project").First(&task, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, errors.New("task not found")
		}
		return Task{}, err
	}
	return task, nil
}

func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	title, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, err
	}
	var project Project
	err = db.WithContext(ctx).First(&project, projectID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("project %d not found", projectID)
		}
		return Task{}, err
	}
	task := Task{
		ProjectID: projectID,
		Title:     title,
		Status:    "new",
		Priority:  priority,
	}
	err = db.WithContext(ctx).Create(&task).Error
	if err != nil {
		return Task{}, err
	}
	return task, nil
}

func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	res := db.WithContext(ctx).Model(&Task{}).Where("id = ?", id).Update("status", "done")
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("task %d not found", id)
	}
	return nil
}

// TODO: Delete, проверка RowsAffected; самостоятельная часть.
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	task := Task{ID: id}
	res := db.WithContext(ctx).Delete(&task)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("task %d not found", id)
	}
	return nil
}
