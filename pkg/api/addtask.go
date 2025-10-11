package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/MutantNinjaTurtle/go_my_final_project/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if r.Header.Get("Content-Type") != "application/json" {
		//http.Error(w, "Expected JSON content", http.StatusBadRequest)
		sendJSONResponse(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Expected JSON content"})
		return
	}
	defer r.Body.Close()
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		//http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Invalid JSON: ", err)})
		return
	}
	//fmt.Println(task)
	// Проверить, что поле task.Title не пустое.
	if task.Title == "" {
		//http.Error(w, "Title is required", http.StatusBadRequest)
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": "Title is required"})
		return
	}
	// Проверить на корректность полученное значение task.Date.
	if checkDate(&task) != nil {
		//http.Error(w, "Format date wrong", http.StatusBadRequest)
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": "Format date wrong"})
		return
	}
	// Пришла очередь вызвать функцию db.AddTask(task), чтобы добавить задачу в базу данных.
	id, err := db.AddTask(&task)
	if err != nil {
		//http.Error(w, "Fail add task", http.StatusBadRequest)
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": "Fail add task"})
		return
	}
	// Осталось возвратить идентификатор добавленной задачи в виде JSON.
	sendJSONResponse(w, http.StatusCreated, map[string]int64{"id": id})
}

func checkDate(task *db.Task) error {
	var next string
	//now := time.Now()
	now := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Now().Location())
	nowStr := now.Format(dateFormat)
	if task.Date == "" {
		task.Date = nowStr
	}
	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return err
	}
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = nowStr
		} else {
			next, err = NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = next
		}
	}
	return nil
}

func sendJSONResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	//log.Printf("Response: %+v", data)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		log.Printf("Error serial JSON response: %+v", err)
		http.Error(w, "Error serial response", http.StatusForbidden)
	}
}
