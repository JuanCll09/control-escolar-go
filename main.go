package main

import (
	"encoding/json"
	"log"
	"net/http"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Estructura de la base de datos

type Student struct {
	ID    uint   `gorm:"primaryKey" json:"student_id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	Email string `json:"email"`
}

type Subject struct {
	ID   uint   `gorm:"primaryKey" json:"subject_id"`
	Name string `json:"name"`
}

type Grade struct {
	ID        uint    `gorm:"primaryKey" json:"grade_id"`
	StudentID uint    `json:"student_id"`
	SubjectID uint    `json:"subject_id"`
	Grade     float64 `json:"grade"`

	// Relaciones (extra)
	Student Student `gorm:"foreignKey:StudentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Subject Subject `gorm:"foreignKey:SubjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

var DB *gorm.DB

// Conf Base de datos

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("escolar.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Fallo al conectar a la base de datos:", err)
	}

	// Activar llaves foraneas
	DB.Exec("PRAGMA foreign_keys = ON")

	// Crea las tablas automáticamente
	DB.AutoMigrate(&Student{}, &Subject{}, &Grade{})
}

// Logica

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// Estudiantes
func createStudent(w http.ResponseWriter, r *http.Request) {
	var student Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if result := DB.Create(&student); result.Error != nil {
		http.Error(w, result.Error.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusCreated, student)
}

func getStudents(w http.ResponseWriter, r *http.Request) {
	var students []Student
	DB.Find(&students)
	respondJSON(w, http.StatusOK, students)
}

func getStudentByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var student Student
	if result := DB.First(&student, id); result.Error != nil {
		http.Error(w, "Estudiante no encontrado", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, student)
}

func updateStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var student Student
	if err := DB.First(&student, id).Error; err != nil {
		http.Error(w, "Estudiante no encontrado", http.StatusNotFound)
		return
	}
	json.NewDecoder(r.Body).Decode(&student)
	DB.Save(&student)
	respondJSON(w, http.StatusOK, student)
}

func deleteStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if result := DB.Delete(&Student{}, id); result.Error != nil {
		http.Error(w, "Error al eliminar", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Estudiante eliminado"})
}

// Materias
func createSubject(w http.ResponseWriter, r *http.Request) {
	var subject Subject
	if err := json.NewDecoder(r.Body).Decode(&subject); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	DB.Create(&subject)
	respondJSON(w, http.StatusCreated, subject)
}

func getSubjectByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var subject Subject
	if result := DB.First(&subject, id); result.Error != nil {
		http.Error(w, "Materia no encontrada", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, subject)
}

func updateSubject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var subject Subject
	if err := DB.First(&subject, id).Error; err != nil {
		http.Error(w, "Materia no encontrada", http.StatusNotFound)
		return
	}
	json.NewDecoder(r.Body).Decode(&subject)
	DB.Save(&subject)
	respondJSON(w, http.StatusOK, subject)
}

func deleteSubject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	DB.Delete(&Subject{}, id)
	respondJSON(w, http.StatusOK, map[string]string{"message": "Materia eliminada"})
}

// Calificaciones
func createGrade(w http.ResponseWriter, r *http.Request) {
	var grade Grade
	if err := json.NewDecoder(r.Body).Decode(&grade); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if result := DB.Create(&grade); result.Error != nil {
		http.Error(w, "Error: Verifique que el estudiante y la materia existan.", http.StatusBadRequest)
		return
	}
	respondJSON(w, http.StatusCreated, grade)
}

func updateGrade(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var grade Grade
	if err := DB.First(&grade, id).Error; err != nil {
		http.Error(w, "Calificación no encontrada", http.StatusNotFound)
		return
	}
	json.NewDecoder(r.Body).Decode(&grade)
	DB.Save(&grade)
	respondJSON(w, http.StatusOK, grade)
}

func deleteGrade(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	DB.Delete(&Grade{}, id)
	respondJSON(w, http.StatusOK, map[string]string{"message": "Calificación eliminada"})
}

// Consultas especificas
func getStudentGrades(w http.ResponseWriter, r *http.Request) {
	studentID := r.PathValue("student_id")
	var grades []Grade
	if result := DB.Where("student_id = ?", studentID).Preload("Subject").Find(&grades); result.Error != nil {
		http.Error(w, "Error al buscar calificaciones", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, grades)
}

func getGradeByStudentAndSubject(w http.ResponseWriter, r *http.Request) {
	gradeID := r.PathValue("grade_id")
	studentID := r.PathValue("student_id")

	var grade Grade
	if err := DB.Where("id = ? AND student_id = ?", gradeID, studentID).First(&grade).Error; err != nil {
		http.Error(w, "Calificación no encontrada para este estudiante", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, grade)
}

// Main

func main() {
	InitDB()

	mux := http.NewServeMux()

	// Rutas estudiantes
	mux.HandleFunc("POST /api/students", createStudent)
	mux.HandleFunc("GET /api/students", getStudents)
	mux.HandleFunc("GET /api/students/{id}", getStudentByID)
	mux.HandleFunc("PUT /api/students/{id}", updateStudent)
	mux.HandleFunc("DELETE /api/students/{id}", deleteStudent)

	// Rutas materias
	mux.HandleFunc("POST /api/subjects", createSubject)
	mux.HandleFunc("GET /api/subjects/{id}", getSubjectByID)
	mux.HandleFunc("PUT /api/subjects/{id}", updateSubject)
	mux.HandleFunc("DELETE /api/subjects/{id}", deleteSubject)

	// Rutas calificaciones
	mux.HandleFunc("POST /api/grades", createGrade)
	mux.HandleFunc("PUT /api/grades/{id}", updateGrade)
	mux.HandleFunc("DELETE /api/grades/{id}", deleteGrade)

	mux.HandleFunc("GET /api/grades/student/{student_id}", getStudentGrades)
	mux.HandleFunc("GET /api/grades/{grade_id}/student/{student_id}", getGradeByStudentAndSubject)

	log.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
