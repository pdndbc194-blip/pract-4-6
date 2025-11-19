package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Структура студента
type Student struct {
	FirstName string
	LastName  string
	Marks     []int
}

// Метод для вычисления среднего балла студента
func (s *Student) AverageMark() float64 {
	if len(s.Marks) == 0 {
		return 0.0
	}
	
	sum := 0
	for _, mark := range s.Marks {
		sum += mark
	}
	return float64(sum) / float64(len(s.Marks))
}

// Метод для добавления оценки студенту
func (s *Student) AddMark(mark int) {
	s.Marks = append(s.Marks, mark)
}

// Метод для получения полного имени студента
func (s *Student) FullName() string {
	return s.LastName + " " + s.FirstName
}

// Структура для управления списком студентов
type StudentManager struct {
	students map[string]*Student // ключ - полное имя студента
}

// Конструктор для StudentManager
func NewStudentManager() *StudentManager {
	return &StudentManager{
		students: make(map[string]*Student),
	}
}

// Метод для добавления студента
func (sm *StudentManager) AddStudent(firstName, lastName string) {
	fullName := lastName + " " + firstName
	if _, exists := sm.students[fullName]; !exists {
		sm.students[fullName] = &Student{
			FirstName: firstName,
			LastName:  lastName,
			Marks:     []int{},
		}
		fmt.Printf("Студент %s добавлен.\n", fullName)
	} else {
		fmt.Printf("Студент %s уже существует.\n", fullName)
	}
}

// Метод для добавления оценки студенту
func (sm *StudentManager) AddMarkToStudent(firstName, lastName string, mark int) {
	fullName := lastName + " " + firstName
	if student, exists := sm.students[fullName]; exists {
		student.AddMark(mark)
		fmt.Printf("Оценка %d добавлена студенту %s.\n", mark, fullName)
	} else {
		fmt.Printf("Студент %s не найден.\n", fullName)
	}
}

// Метод для фильтрации студентов по среднему баллу
func (sm *StudentManager) FilterByAverageMark(min, max float64) []*Student {
	var filtered []*Student
	for _, student := range sm.students {
		average := student.AverageMark()
		if average >= min && average <= max {
			filtered = append(filtered, student)
		}
	}
	return filtered
}

// Метод для вывода всех студентов с их средним баллом
func (sm *StudentManager) PrintAllStudents() {
	fmt.Println("\n=== Список всех студентов ===")
	if len(sm.students) == 0 {
		fmt.Println("Студентов нет.")
		return
	}
	
	for _, student := range sm.students {
		fmt.Printf("%s: средний балл = %.2f, оценки = %v\n", 
			student.FullName(), student.AverageMark(), student.Marks)
	}
}

// Метод для вывода студентов с низким средним баллом (ниже 4)
func (sm *StudentManager) PrintStudentsWithLowMarks() {
	fmt.Println("\n=== Студенты со средним баллом ниже 4 ===")
	lowMarkStudents := sm.FilterByAverageMark(0, 3.99)
	
	if len(lowMarkStudents) == 0 {
		fmt.Println("Студентов со средним баллом ниже 4 нет.")
		return
	}
	
	for _, student := range lowMarkStudents {
		fmt.Printf("%s: средний балл = %.2f, оценки = %v\n", 
			student.FullName(), student.AverageMark(), student.Marks)
	}
}

// Вспомогательная функция для чтения ввода пользователя
func readInput(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

// Функция для отображения меню
func displayMenu() {
	fmt.Println("\n=== Система учета успеваемости студентов ===")
	fmt.Println("1. Добавить студента")
	fmt.Println("2. Добавить оценку студенту")
	fmt.Println("3. Показать всех студентов")
	fmt.Println("4. Показать студентов со средним баллом ниже 4")
	fmt.Println("5. Выйти")
	fmt.Print("Выберите действие: ")
}

func main() {
	manager := NewStudentManager()
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		displayMenu()
		
		if !scanner.Scan() {
			break
		}
		
		choice := strings.TrimSpace(scanner.Text())
		
		switch choice {
		case "1":
			firstName := readInput("Введите имя студента: ")
			lastName := readInput("Введите фамилию студента: ")
			manager.AddStudent(firstName, lastName)
			
		case "2":
			firstName := readInput("Введите имя студента: ")
			lastName := readInput("Введите фамилию студента: ")
			markStr := readInput("Введите оценку: ")
			
			mark, err := strconv.Atoi(markStr)
			if err != nil || mark < 1 || mark > 5 {
				fmt.Println("Ошибка: оценка должна быть числом от 1 до 5")
				continue
			}
			
			manager.AddMarkToStudent(firstName, lastName, mark)
			
		case "3":
			manager.PrintAllStudents()
			
		case "4":
			manager.PrintStudentsWithLowMarks()
			
		case "5":
			fmt.Println("Выход из программы...")
			return
			
		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}