package seed

import (
	"fmt"
	"strings"
	"time"

	"github.com/Milua25/go_school_crm/internal/models"
)

var TeachersSlice = []*models.Teacher{
	{FirstName: "John", LastName: "Doe", Email: "john.doe@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 30, Subject: "Math", Class: "Class-1"},
	{FirstName: "Jane", LastName: "Smith", Email: "jane.smith@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 28, Subject: "Science", Class: "Class-2"},
	{FirstName: "Michael", LastName: "Johnson", Email: "michael.johnson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 45, Subject: "English", Class: "Class-3"},
	{FirstName: "Sarah", LastName: "Williams", Email: "sarah.williams@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 35, Subject: "History", Class: "Class-4"},
	{FirstName: "David", LastName: "Brown", Email: "david.brown@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 42, Subject: "Physics", Class: "Class-5"},
	{FirstName: "Emily", LastName: "Davis", Email: "emily.davis@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 29, Subject: "Chemistry", Class: "Class-6"},
	{FirstName: "James", LastName: "Martinez", Email: "james.martinez@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 38, Subject: "Biology", Class: "Class-7"},
	{FirstName: "Maria", LastName: "Garcia", Email: "maria.garcia@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 33, Subject: "Spanish", Class: "Class-8"},
	{FirstName: "Robert", LastName: "Anderson", Email: "robert.anderson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 50, Subject: "Geography", Class: "Class-9"},
	{FirstName: "Jennifer", LastName: "Thomas", Email: "jennifer.thomas@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 31, Subject: "Art", Class: "Class-10"},
	{FirstName: "William", LastName: "Jackson", Email: "william.jackson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 44, Subject: "Music", Class: "Class-11"},
	{FirstName: "Linda", LastName: "White", Email: "linda.white@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 36, Subject: "PE", Class: "Class-12"},
	{FirstName: "Richard", LastName: "Harris", Email: "richard.harris@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 41, Subject: "Computer Science", Class: "Class-13"},
	{FirstName: "Patricia", LastName: "Clark", Email: "patricia.clark@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 27, Subject: "French", Class: "Class-14"},
	{FirstName: "Charles", LastName: "Lewis", Email: "charles.lewis@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 39, Subject: "Economics", Class: "Class-15"},
	{FirstName: "Barbara", LastName: "Robinson", Email: "barbara.robinson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 34, Subject: "Math", Class: "Class-16"},
	{FirstName: "Joseph", LastName: "Walker", Email: "joseph.walker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 47, Subject: "Science", Class: "Class-17"},
	{FirstName: "Susan", LastName: "Hall", Email: "susan.hall@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 32, Subject: "English", Class: "Class-18"},
	{FirstName: "Thomas", LastName: "Allen", Email: "thomas.allen@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 43, Subject: "History", Class: "Class-19"},
	{FirstName: "Nancy", LastName: "Young", Email: "nancy.young@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 26, Subject: "Physics", Class: "Class-20"},
	{FirstName: "Daniel", LastName: "King", Email: "daniel.king@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 37, Subject: "Chemistry", Class: "Class-21"},
	{FirstName: "Betty", LastName: "Wright", Email: "betty.wright@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 40, Subject: "Biology", Class: "Class-22"},
	{FirstName: "Paul", LastName: "Scott", Email: "paul.scott@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 29, Subject: "Geography", Class: "Class-23"},
	{FirstName: "Margaret", LastName: "Green", Email: "margaret.green@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 46, Subject: "Art", Class: "Class-24"},
	{FirstName: "Mark", LastName: "Adams", Email: "mark.adams@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 33, Subject: "Music", Class: "Class-25"},
	{FirstName: "Dorothy", LastName: "Baker", Email: "dorothy.baker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 51, Subject: "PE", Class: "Class-26"},
	{FirstName: "Steven", LastName: "Nelson", Email: "steven.nelson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 28, Subject: "Computer Science", Class: "Class-27"},
	{FirstName: "Lisa", LastName: "Carter", Email: "lisa.carter@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 35, Subject: "Spanish", Class: "Class-28"},
	{FirstName: "Kenneth", LastName: "Mitchell", Email: "kenneth.mitchell@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 42, Subject: "French", Class: "Class-29"},
	{FirstName: "Sandra", LastName: "Perez", Email: "sandra.perez@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 38, Subject: "Economics", Class: "Class-30"},
}

var ExecutivesSlice = []*models.Executive{
	{FirstName: "Arthur", LastName: "Pemberton", Email: "arthur.pemberton@school.com", Username: "apemberton", Password: "password123", Role: "Principal", InactiveStatus: false, Age: 54, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Diana", LastName: "Holloway", Email: "diana.holloway@school.com", Username: "dholloway", Password: "password123", Role: "Vice Principal", InactiveStatus: false, Age: 47, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Marcus", LastName: "Everett", Email: "marcus.everett@school.com", Username: "meverett", Password: "password123", Role: "Dean of Students", InactiveStatus: false, Age: 43, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Fiona", LastName: "Blackwood", Email: "fiona.blackwood@school.com", Username: "fblackwood", Password: "password123", Role: "Director of Curriculum", InactiveStatus: false, Age: 50, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Gerald", LastName: "Ashford", Email: "gerald.ashford@school.com", Username: "gashford", Password: "password123", Role: "CFO", InactiveStatus: false, Age: 58, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Helena", LastName: "Stirling", Email: "helena.stirling@school.com", Username: "hsterling", Password: "password123", Role: "HR Manager", InactiveStatus: false, Age: 41, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Ivan", LastName: "Cromwell", Email: "ivan.cromwell@school.com", Username: "icromwell", Password: "password123", Role: "IT Director", InactiveStatus: false, Age: 39, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Julia", LastName: "Hartley", Email: "julia.hartley@school.com", Username: "jhartley", Password: "password123", Role: "Admissions Coordinator", InactiveStatus: false, Age: 36, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Kevin", LastName: "Wyndham", Email: "kevin.wyndham@school.com", Username: "kwyndham", Password: "password123", Role: "Superintendent", InactiveStatus: true, Age: 62, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{FirstName: "Laura", LastName: "Sinclair", Email: "laura.sinclair@school.com", Username: "lsinclair", Password: "password123", Role: "Operations Manager", InactiveStatus: false, Age: 45, CreatedAt: time.Now(), UpdatedAt: time.Now()},
}

var StudentsSlice []*models.Student

func init() {
	firstNames := []string{
		"Emma", "Liam", "Olivia", "Noah", "Ava",
		"Ethan", "Sophia", "Mason", "Isabella", "Logan",
		"Mia", "Lucas", "Charlotte", "Alexander", "Amelia",
		"Benjamin", "Harper", "Henry", "Evelyn", "Sebastian",
	}
	lastNames := []string{
		"Wilson", "Moore", "Taylor", "Lee", "Martin",
		"Thompson", "White", "Harris", "Clark", "Lewis",
		"Robinson", "Walker", "Hall", "Allen", "Young",
		"King", "Wright", "Scott", "Green", "Adams",
	}

	for c := 1; c <= 30; c++ {
		class := fmt.Sprintf("Class-%d", c)
		for n := 0; n < 20; n++ {
			fn := firstNames[n]
			ln := lastNames[n]
			email := fmt.Sprintf("%s.%s.c%d@example.com", strings.ToLower(fn), strings.ToLower(ln), c)
			StudentsSlice = append(StudentsSlice, &models.Student{
				FirstName: fn,
				LastName:  ln,
				Email:     email,
				Password:  "password123",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Age:       14 + (n % 4),
				Class:     class,
			})
		}
	}
}
