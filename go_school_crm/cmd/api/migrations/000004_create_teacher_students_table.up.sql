CREATE TABLE IF NOT EXISTS teacher_students (
    teacher_id INT NOT NULL,
    student_id INT NOT NULL,
    assigned_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (teacher_id, student_id),
    CONSTRAINT fk_teacher_students_teacher FOREIGN KEY (teacher_id) REFERENCES teachers (id) ON DELETE CASCADE,
    CONSTRAINT fk_teacher_students_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
);
