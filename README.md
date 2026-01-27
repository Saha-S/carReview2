# Car Viewer

---

This is a sample Go web application built using only the Go standard library(`net/http` and `html/template`).

The project acts as a viewer layer that consumes data from a local REST API service and renders HTML pages on the server side.

## 📁 Project Structure

---

├── api/ 
├── static/
│ └── css/
│ └── style.css 
├── templates/
│ ├── index.html 
│ ├── detail.html
│ ├── compare.html 
│ └── 500.html 
├── main.go 
├── go.mod 
└── README.md 

## 🚀 Features

---

### ✅ Home Page 

---

- Displays a list of cars as cards
- Supports filtering by:
  - Manufacturer
  - Category
- Each car card allows:
  - Viewing detailed information
  - Selecting the car for comparison

### ✅ Car Detail Page 

---

- Shows detailed information for a single car
- Includes:
  - Year
  - Manufacturer
  - Category
  - Technical specifications
  - Car image

### ✅ Compare Page 

---

- Allows comparison of **two or more cars**
- Displays cars side by side in a table
- Each column represents a car
- Each row represents a car attribute

### ✅ Error Handling 

---

- When an internal error occurs (e.g. API failure)
- A custom `500.html` page is rendered
- Improves user experience compared to plain text errors

## ▶️ How to Run

---

### 1. Clone the repository

```bash
git clone https://gitea.kood.tech/ruiliu/viewer.git
```

### 2. Start the API Service

You can check the README in /api and start the api manually.
Example (depends on your API implementation):

```bash
make run
```

### 3. Run the Go server

```bash
go run main.go
```