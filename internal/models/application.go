package models

import "time"

type Application struct {
	ID          int       `json:"id" db:"id"`
	CompanyName string    `json:"company_name" db:"company_name"`
	VacancyUrl  string    `json:"vacancy_url" db:"vacancy_url"`
	MinSalary   int       `json:"min_salary" db:"min_salary"`
	MaxSalary   int       `json:"max_salary" db:"max_salary"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type CreateApplicationInput struct {
	CompanyName string `json:"company_name" db:"company_name"`
	VacancyUrl  string `json:"vacancy_url" db:"vacancy_url"`
	MinSalary   int    `json:"min_salary" db:"min_salary"`
	MaxSalary   int    `json:"max_salary" db:"max_salary"`
}

type UpdateApplicationInput struct {
	CompanyName *string `json:"company_name" db:"company_name"`
	VacancyUrl  *string `json:"vacancy_url" db:"vacancy_url"`
	MinSalary   *int    `json:"min_salary" db:"min_salary"`
	MaxSalary   *int    `json:"max_salary" db:"max_salary"`
}

type DeleteApplicationInput struct {
	ID int `json:"id" db:"id"`
}
