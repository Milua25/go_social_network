-- teachers.class must be unique so students.class can reference it
ALTER TABLE teachers
    ADD CONSTRAINT uq_teachers_class UNIQUE (class);

-- FK: student class must match an existing teacher class
-- RESTRICT delete (can't remove teacher while students are enrolled)
-- CASCADE update (renaming teacher class propagates to students)
ALTER TABLE students
    ADD CONSTRAINT fk_students_class
    FOREIGN KEY (class) REFERENCES teachers (class)
    ON DELETE RESTRICT
    ON UPDATE CASCADE;