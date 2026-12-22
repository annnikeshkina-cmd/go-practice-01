package main

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var errTODO = errors.New("TODO: реализуйте операцию через GORM")

func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project

	err := db.WithContext(ctx).
		Order("id ASC").
		Find(&projects).Error

	if err != nil {
		return nil, err
	}

	return projects, nil
}

func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task

	err := db.WithContext(ctx).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error

	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task

	err := db.WithContext(ctx).
		Where("project_id = ?", id).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error

	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task

	err := db.WithContext(ctx).
		Where("id = ?", id).
		Preload("Project").
		First(&task).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Task{}, errors.New("задача не найдена")
	}

	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	cleanTitle, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, err
	}

	var project Project
	err = db.WithContext(ctx).First(&project, projectID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Task{}, errors.New("проект не найден")
	}

	if err != nil {
		return Task{}, err
	}

	task := Task{
		ProjectID: projectID,
		Title:     cleanTitle,
		Status:    "new",
		Priority:  priority,
	}

	if err := db.WithContext(ctx).Create(&task).Error; err != nil {
		return Task{}, err
	}

	return task, nil
}

func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).
		Model(&Task{}).
		Where("id = ?", id).
		Update("status", "done")

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("задача не найдена")
	}

	return nil
}

func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).
		Delete(&Task{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("задача не найдена")
	}

	return nil
}
