package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	// определите запрос
	if db == nil {
		return 0, fmt.Errorf("Database connection is not init")
	}
	query := `INSERT INTO scheduler (date, title, comment, repeat) 
	VALUES (:date, :title, :comment, :repeat);`
	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	/*передайте параметры task.Date, task.Title и т.д.*/
	if err != nil {
		return 0, err
	}
	id, err = res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, err
}

func Tasks(limit int) ([]*Task, error) {
	var result []*Task
	if db == nil {
		return nil, fmt.Errorf("Database connection is not init")
	}

	rows, err := db.Query("SELECT * FROM scheduler ORDER BY date")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		result = append(result, task)
	}
	fmt.Println(result)
	if err = rows.Err(); err != nil {
		return nil, err
	}
	fmt.Println(result)
	return result, nil
}

func GetTask(id string) (*Task, error) {
	var task Task
	if db == nil {
		return nil, fmt.Errorf("Database connection is not init")
	}
	query := `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE id = $1
	`
	err := db.QueryRow(query, id).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func UpdateTask(task *Task) error {
	// параметры пропущены, не забудьте указать WHERE
	query := `UPDATE scheduler 
	SET date = :date, title = :title, comment = :comment, repeat = :repeat
	WHERE id = :id;
	`
	fmt.Println("BEGIN UPDATE")
	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID))
	fmt.Println(res)
	if err != nil {
		return err
	}
	// метод RowsAffected() возвращает количество записей, к которым
	// была применена SQL команда
	count, err := res.RowsAffected()
	fmt.Println("BD COUNT")
	fmt.Println(count)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("Incorrect id for updating task")
	}
	return nil
}

func DeleteTask(id string) error {
	if db == nil {
		return fmt.Errorf("Database connection is not init")
	}
	query := `DELETE FROM scheduler WHERE id = $1`

	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffect, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffect == 0 {
		return fmt.Errorf("Task not found")
	}
	return nil
}

func UpdateDate(next, id string) error {
	if db == nil {
		return fmt.Errorf("Database connection is not init")
	}
	query := `UPDATE scheduler 
	SET date = :date
	WHERE id = :id;
	`
	res, err := db.Exec(query,
		sql.Named("date", next),
		sql.Named("id", id))
	if err != nil {
		return err
	}
	// метод RowsAffected() возвращает количество записей к которым
	// был применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("Incorrect id for updating task")
	}
	return nil
}
