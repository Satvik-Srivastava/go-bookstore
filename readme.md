# 📚 Go Bookstore Backend

A **production-ready REST API** built with **Golang** for managing a bookstore system.
This project demonstrates clean architecture, modular design, and scalable backend practices.

---

## 🚀 Features

* 📖 Create, Read, Update, Delete (CRUD) Books
* 🧩 Structured project architecture (MVC-like pattern)
* ⚡ Fast and lightweight REST API using Go
* 🗄️ Database integration (used MySQL in my case)
* 🔍 Clean routing and controller handling
* 📦 Modular and scalable codebase

---

## 🧠 Architecture Overview

```
Client → Routes → Controllers → Models → Database
```

This separation ensures:

* Maintainability
* Scalability
* Easy debugging

---

## 📂 Project Structure

```
go-bookstore/
│
├── cmd/
│   └── main.go              # Entry point
│
├── pkg/
│   ├── config/              # DB connection & configuration
│   ├── models/              # Book schema & DB logic
│   ├── controller/          # Business logic
│   ├── routes/              # API routes
│
├── go.mod
├── go.sum
```

---

## ⚙️ Installation & Setup

### 1️⃣ Clone the repository

```bash
git clone https://github.com/Satvik-Srivastava/go-bookstore.git
cd go-bookstore
```

---

### 2️⃣ Install dependencies

```bash
go mod tidy
```

---

### 3️⃣ Run the server

```bash
go run cmd/main.go
```

---

## 📡 API Endpoints

### 📘 Books

| Method | Endpoint     | Description       |
| ------ | ------------ | ----------------- |
| POST   | `/book`      | Create a new book |
| GET    | `/book`      | Get all books     |
| GET    | `/book/{id}` | Get book by ID    |
| PUT    | `/book/{id}` | Update book       |
| DELETE | `/book/{id}` | Delete book       |

---

## 🧾 Book Model Example

```json
{
  "name": "Atomic Habits",
  "author": "James Clear",
  "publication": "Penguin"
}
```

---

## 🛠️ Tech Stack

* **Language:** Go (Golang)
* **Router:** Gorilla Mux (or similar)
* **Database:** MongoDB / MySQL
* **Architecture:** MVC-inspired

---

## 📌 Key Learnings

This project helps you understand:

* Building REST APIs in Go
* Structuring large backend projects
* Database handling in Go
* Clean code practices
* Real-world backend workflow

---

## 🤝 Contributing

Contributions are welcome!

1. Fork the repo
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Open a Pull Request

---

## 📄 License

This project is open-source and available under the **MIT License**.

---

## 🌟 Show Your Support

If you found this project helpful:

⭐ Star the repository
🍴 Fork it
📢 Share it with others

---

## 👨‍💻 Author

**Satvik Srivastava**

---

> Built with ❤️ using Go
