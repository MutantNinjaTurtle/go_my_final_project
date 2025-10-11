package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/MutantNinjaTurtle/go_my_final_project/pkg/db"
)

type TaskResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}
	}
	sendJSONResponse(w, http.StatusOK, TaskResp{Tasks: tasks})
}

// Получаем задачу по id
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	//Получаем id из параметров
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Id is null")})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Invalid id")})
		return
	}
	task, err := db.GetTask(idStr)
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	err = json.NewEncoder(w).Encode(task)
	//sendJSONResponse(w, http.StatusBadRequest, string{task})
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
}

// Обновляем задачу
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if r.Header.Get("Content-Type") != "application/json" {
		sendJSONResponse(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Expected JSON content"})
		return
	}
	defer r.Body.Close()
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Invalid JSON: ", err)})
		return
	}
	fmt.Println(task)
	// Проверить, что поле task.Title не пустое.
	if task.Title == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": "Title is required"})
		return
	}
	// Проверить на корректность полученное значение task.Date.
	if checkDate(&task) != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": "Format date wrong"})
		return
	}
	// Пришла очередь вызвать функцию db.AddTask(task), чтобы добавить задачу в базу данных.
	err = db.UpdateTask(&task)
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": "Fail add task"})
		return
	}
	// Осталось вернуть пустой JSON.
	sendJSONResponse(w, http.StatusNoContent, map[string]interface{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Id is null")})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Invalid id")})
		return
	}
	err = db.DeleteTask(idStr)
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("%w", err)})
		return
	}
	sendJSONResponse(w, http.StatusNoContent, map[string]interface{}{})
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSONResponse(w, http.StatusMethodNotAllowed, map[string]string{"error": fmt.Sprintf("Expected POST")})
		return
	}
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Id is null")})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Invalid id")})
		return
	}
	task, err := db.GetTask(idStr)
	if err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if task.Repeat != "" {
		next, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		//task.Date = next
		err = db.UpdateDate(next, idStr)
		if err != nil {
			sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	} else {
		err = db.DeleteTask(idStr)
		if err != nil {
			sendJSONResponse(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}
	sendJSONResponse(w, http.StatusNoContent, map[string]interface{}{})
}
