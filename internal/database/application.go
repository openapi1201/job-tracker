package database

import (
	"database/sql"
	"fmt"
	"github.com/jmoiron/sqlx"
	"job-tracker/internal/models"
)

type ApplicationStore struct {
	db *sqlx.DB
}

func NewApplicationStore(db *sqlx.DB) *ApplicationStore {
	return &ApplicationStore{db: db}
}

func (s *ApplicationStore) GetAll() ([]models.Application, error) {
	var apps []models.Application

	query := `
SELECT id, company_name, vacancy_url, min_salary, max_salary, created_at, udated_at 
FROM application
order by created_at desc;`

	err := s.db.Select(&apps, query)
	if err != nil {
		return nil, err
	}

	return apps, nil
}

func (s *ApplicationStore) GetByID(id int) (*models.Application, error) {
	var app models.Application

	query := `
SELECT id, company_name, vacancy_url, min_salary, max_salary, created_at, udated_at 
FROM application
WHERE id = $1;`

	err := s.db.Get(&app, query, id)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no application with id %d found", id)
	}

	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (s *ApplicationStore) Create(input *models.CreateApplicationInput) (*models.Application, error) {
	var app models.Application

	query := `INSERT INTO applicaton(company_name, vacancy_url, min_salary, max_salary) VALUES ($1, $2, $3, $4)
	returning id, company_name, vacancy_url, min_salary, max_salary, created_at, updated_at;`

	err := s.db.QueryRowx(query, input.CompanyName, input.VacancyUrl, input.MinSalary, input.MaxSalary).StructScan(&app)

	if err != nil {
		return nil, err
	}

	return &app, nil
}

func (s *ApplicationStore) Update(id int, input *models.UpdateApplicationInput) (*models.Application, error) {
	app, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.CompanyName != nil {
		app.CompanyName = *input.CompanyName
	}

	if input.VacancyUrl != nil {
		app.VacancyUrl = *input.VacancyUrl
	}

	if input.MinSalary != nil {
		app.MinSalary = *input.MinSalary
	}

	if input.MaxSalary != nil {
		app.MaxSalary = *input.MaxSalary
	}

	query := `UPDATE applicaton
              SET company_name = $1, vacancy_url = $2, min_salary = $3, max_salary = $4 WHERE id = $5;
			  returning id, company_name, vacancy_url, min_salary, max_salary, created_at, updated_at;`

	var updatedApp models.Application

	err := s.db.QueryRowx(query, app.CompanyName, app.VacancyUrl, app.MinSalary, app.MaxSalary, id).StructScan(&updatedApp)
	if err != nil {
		return nil, err
	}

	return &updatedApp, nil
}

func (s *ApplicationStore) Delete(id int) error {
	query := `DELETE FROM application WHERE id = $1;`
	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("no application with id %d found", id)
	}

	return nil
}
