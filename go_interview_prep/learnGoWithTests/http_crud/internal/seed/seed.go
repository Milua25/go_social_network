package seed

import (
	"time"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
)

// slice of teachers and students
// slice of teachers and students
var TeachersSlice = []*models.Teacher{
	{ID: 1, FirstName: "John", LastName: "Doe", Email: "john.doe@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 30, Subject: "Math", Class: "10th"},
	{ID: 2, FirstName: "Jane", LastName: "Smith", Email: "jane.smith@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 28, Subject: "Science", Class: "9th"},
	{ID: 3, FirstName: "Michael", LastName: "Johnson", Email: "michael.johnson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 45, Subject: "English", Class: "11th"},
	{ID: 4, FirstName: "Sarah", LastName: "Williams", Email: "sarah.williams@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 35, Subject: "History", Class: "12th"},
	{ID: 5, FirstName: "David", LastName: "Brown", Email: "david.brown@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 42, Subject: "Physics", Class: "11th"},
	{ID: 6, FirstName: "Emily", LastName: "Davis", Email: "emily.davis@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 29, Subject: "Chemistry", Class: "10th"},
	{ID: 7, FirstName: "James", LastName: "Martinez", Email: "james.martinez@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 38, Subject: "Biology", Class: "9th"},
	{ID: 8, FirstName: "Maria", LastName: "Garcia", Email: "maria.garcia@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 33, Subject: "Spanish", Class: "10th"},
	{ID: 9, FirstName: "Robert", LastName: "Anderson", Email: "robert.anderson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 50, Subject: "Geography", Class: "12th"},
	{ID: 10, FirstName: "Jennifer", LastName: "Thomas", Email: "jennifer.thomas@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 31, Subject: "Art", Class: "9th"},
	{ID: 11, FirstName: "William", LastName: "Jackson", Email: "william.jackson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 44, Subject: "Music", Class: "11th"},
	{ID: 12, FirstName: "Linda", LastName: "White", Email: "linda.white@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 36, Subject: "PE", Class: "10th"},
	{ID: 13, FirstName: "Richard", LastName: "Harris", Email: "richard.harris@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 41, Subject: "Computer Science", Class: "12th"},
	{ID: 14, FirstName: "Patricia", LastName: "Clark", Email: "patricia.clark@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 27, Subject: "French", Class: "9th"},
	{ID: 15, FirstName: "Charles", LastName: "Lewis", Email: "charles.lewis@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 39, Subject: "Economics", Class: "11th"},
	{ID: 16, FirstName: "Barbara", LastName: "Robinson", Email: "barbara.robinson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 34, Subject: "Math", Class: "9th"},
	{ID: 17, FirstName: "Joseph", LastName: "Walker", Email: "joseph.walker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 47, Subject: "Science", Class: "12th"},
	{ID: 18, FirstName: "Susan", LastName: "Hall", Email: "susan.hall@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 32, Subject: "English", Class: "10th"},
	{ID: 19, FirstName: "Thomas", LastName: "Allen", Email: "thomas.allen@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 43, Subject: "History", Class: "11th"},
	{ID: 20, FirstName: "Nancy", LastName: "Young", Email: "nancy.young@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 26, Subject: "Physics", Class: "9th"},
	{ID: 21, FirstName: "Daniel", LastName: "King", Email: "daniel.king@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 37, Subject: "Chemistry", Class: "12th"},
	{ID: 22, FirstName: "Betty", LastName: "Wright", Email: "betty.wright@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 40, Subject: "Biology", Class: "10th"},
	{ID: 23, FirstName: "Paul", LastName: "Scott", Email: "paul.scott@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 29, Subject: "Geography", Class: "9th"},
	{ID: 24, FirstName: "Margaret", LastName: "Green", Email: "margaret.green@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 46, Subject: "Art", Class: "11th"},
	{ID: 25, FirstName: "Mark", LastName: "Adams", Email: "mark.adams@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 33, Subject: "Music", Class: "10th"},
	{ID: 26, FirstName: "Dorothy", LastName: "Baker", Email: "dorothy.baker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 51, Subject: "PE", Class: "12th"},
	{ID: 27, FirstName: "Steven", LastName: "Nelson", Email: "steven.nelson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 28, Subject: "Computer Science", Class: "9th"},
	{ID: 28, FirstName: "Lisa", LastName: "Carter", Email: "lisa.carter@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 35, Subject: "Spanish", Class: "11th"},
	{ID: 29, FirstName: "Kenneth", LastName: "Mitchell", Email: "kenneth.mitchell@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 42, Subject: "French", Class: "10th"},
	{ID: 30, FirstName: "Sandra", LastName: "Perez", Email: "sandra.perez@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 38, Subject: "Economics", Class: "12th"},
}

var StudentsSlice = []*models.Student{
	{ID: 1, FirstName: "Emma", LastName: "Wilson", Email: "emma.wilson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 2, FirstName: "Liam", LastName: "Moore", Email: "liam.moore@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 3, FirstName: "Olivia", LastName: "Taylor", Email: "olivia.taylor@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 4, FirstName: "Noah", LastName: "Lee", Email: "noah.lee@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 5, FirstName: "Ava", LastName: "Martin", Email: "ava.martin@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 6, FirstName: "Ethan", LastName: "Thompson", Email: "ethan.thompson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 7, FirstName: "Sophia", LastName: "White", Email: "sophia.white@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 8, FirstName: "Mason", LastName: "Harris", Email: "mason.harris@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 9, FirstName: "Isabella", LastName: "Clark", Email: "isabella.clark@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 10, FirstName: "Logan", LastName: "Lewis", Email: "logan.lewis@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 11, FirstName: "Mia", LastName: "Robinson", Email: "mia.robinson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 12, FirstName: "Lucas", LastName: "Walker", Email: "lucas.walker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 13, FirstName: "Charlotte", LastName: "Hall", Email: "charlotte.hall@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 14, FirstName: "Alexander", LastName: "Allen", Email: "alexander.allen@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 15, FirstName: "Amelia", LastName: "Young", Email: "amelia.young@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 16, FirstName: "Benjamin", LastName: "King", Email: "benjamin.king@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 17, FirstName: "Harper", LastName: "Wright", Email: "harper.wright@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 18, FirstName: "Henry", LastName: "Scott", Email: "henry.scott@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 19, FirstName: "Evelyn", LastName: "Green", Email: "evelyn.green@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 20, FirstName: "Sebastian", LastName: "Adams", Email: "sebastian.adams@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 21, FirstName: "Abigail", LastName: "Baker", Email: "abigail.baker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 22, FirstName: "Jack", LastName: "Nelson", Email: "jack.nelson@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 23, FirstName: "Emily", LastName: "Carter", Email: "emily.carter@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 24, FirstName: "Aiden", LastName: "Mitchell", Email: "aiden.mitchell@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 25, FirstName: "Elizabeth", LastName: "Perez", Email: "elizabeth.perez@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 26, FirstName: "Owen", LastName: "Roberts", Email: "owen.roberts@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
	{ID: 27, FirstName: "Sofia", LastName: "Turner", Email: "sofia.turner@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 17, Class: "11th"},
	{ID: 28, FirstName: "Samuel", LastName: "Phillips", Email: "samuel.phillips@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 18, Class: "12th"},
	{ID: 29, FirstName: "Avery", LastName: "Campbell", Email: "avery.campbell@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 15, Class: "9th"},
	{ID: 30, FirstName: "Joseph", LastName: "Parker", Email: "joseph.parker@example.com", Password: "password123", CreatedAt: time.Now(), UpdatedAt: time.Now(), Age: 16, Class: "10th"},
}
