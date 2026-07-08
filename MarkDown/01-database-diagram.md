```mermaid
erDiagram
    PATIENTS ||--o{ APPOINTMENTS : "books"
    PATIENTS ||--o{ ADMISSIONS : "admitted_to"
    PATIENTS ||--o{ BILLS : "receives"
    DOCTORS ||--o{ APPOINTMENTS : "attends"
    DOCTORS ||--o{ MEDICAL_RECORDS : "writes"
    DEPARTMENTS ||--o{ DOCTORS : "employs"
    DEPARTMENTS ||--o{ ROOMS : "contains"
    ROOMS ||--o{ ADMISSIONS : "occupies"
    MEDICAL_RECORDS ||--o{ DIAGNOSES : "has"
    MEDICAL_RECORDS ||--o{ LAB_REPORTS : "results_in"
    MEDICAL_RECORDS ||--o{ PRESCRIPTIONS : "includes"
    PRESCRIPTIONS ||--|{ PRESCRIPTION_ITEMS : "contains"
    MEDICINES ||--o{ PRESCRIPTION_ITEMS : "dispensed_as"
    BILLS ||--o{ PAYMENTS : "paid_by"
    INSURANCE_PROVIDERS ||--o{ PATIENTS : "covers"
    SUPPLIERS ||--o{ MEDICINES : "supplies"

    PATIENTS {
        int id PK
        string name
        string phone
        string insurance_id FK
    }
    DOCTORS {
        int id PK
        string name
        string license_id
        int dept_id FK
    }
    MEDICAL_RECORDS {
        int id PK
        int patient_id FK
        int doctor_id FK
        datetime created_at
    }
    PRESCRIPTION_ITEMS {
        int id PK
        int prescription_id FK
        int medicine_id FK
        int qty
    }
    BILLS {
        int id PK
        int patient_id FK
        decimal amount
        string status
    }