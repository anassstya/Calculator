package calculationService

import (
	"database/sql"
	"fmt"
)

type CalculationRepository interface {
	CreateCalculation(calc Calculation) error
	GetAllCalculations() ([]Calculation, error)
	GetCalculationByID(id string) (Calculation, error)
	UpdateCalculation(calc Calculation) error
	DeleteCalculation(id string) error
}

type сalcRepository struct {
	db *sql.DB
}

func NewCalculationRepository(db *sql.DB) CalculationRepository {
	return &сalcRepository{db: db}
}

func (c *сalcRepository) CreateCalculation(calc Calculation) error {
	_, err := c.db.Exec(
		"INSERT INTO calculations (id, expression, result) VALUES ($1, $2, $3)",
		calc.ID, calc.Expression, calc.Result,
	)
	if err != nil {
		return err
	}

	return nil
}

func (c *сalcRepository) GetAllCalculations() ([]Calculation, error) {
	var calculations []Calculation

	rows, err := c.db.Query(
		"SELECT * FROM calculations",
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var calc Calculation
		if err := rows.Scan(&calc.ID, &calc.Expression, &calc.Result); err != nil {
			return nil, err
		}
		calculations = append(calculations, calc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return calculations, nil
}

func (c *сalcRepository) GetCalculationByID(id string) (Calculation, error) {
	calc := Calculation{}
	row := c.db.QueryRow(
		"SELECT * FROM calculations WHERE id = $1",
		id,
	)

	if err := row.Scan(&calc.ID, &calc.Expression, &calc.Result); err != nil {
		if err == sql.ErrNoRows {
			return calc, fmt.Errorf("calculation not found")
		}
		return calc, err
	}

	return calc, nil
}

func (c *сalcRepository) UpdateCalculation(calc Calculation) error {
	result, err := c.db.Exec(
		"UPDATE calculations SET expression=$1, result=$2 WHERE id=$3",
		calc.Expression, calc.Result, calc.ID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("calculation with id=%s not found", calc.ID)
	}

	return nil
}

func (c *сalcRepository) DeleteCalculation(id string) error {
	result, err := c.db.Exec("DELETE FROM calculations WHERE id=$1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("calculation with id=%s not found", id)
	}

	return nil
}
