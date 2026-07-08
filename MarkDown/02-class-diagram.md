```mermaid
classDiagram
    %% Entities
    class User
    class Patient
    class Doctor
    class Nurse
    class Pharmacist
    class Admin
    class Appointment
    class MedicalRecord
    class Prescription
    class Medicine
    class Laboratory
    class Room
    class Ward
    class Bill
    class Payment
    class Insurance

    %% Inheritance (Pewarisan)
    User <|-- Patient
    User <|-- Doctor
    User <|-- Nurse
    User <|-- Pharmacist
    User <|-- Admin

    %% Association & Composition (Hubungan Antar Objek)
    Doctor "1" --> "*" Patient : treats
    Patient "1" -- "*" Appointment : schedules
    Doctor "1" -- "*" Appointment : attends
    Appointment "1" ..> "1" MedicalRecord : creates
    MedicalRecord "1" *-- "*" Prescription : contains
    MedicalRecord "1" *-- "*" Laboratory : requests
    Prescription "1" --> "*" Medicine : prescribes
    Pharmacist "1" ..> "*" Medicine : manages
    Patient "*" -- "1" Ward : stays_in
    Ward "1" *-- "*" Room : consists_of
    Patient "1" -- "*" Bill : pays
    Bill "1" -- "1" Payment : processed_via
    Patient "*" -- "1" Insurance : covered_by
    Admin "1" --> "*" User : manages
    Nurse "*" --> "1" Ward : monitors