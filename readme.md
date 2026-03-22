# 🚀 Go vs JavaScript Load Testing Demo

A simple yet powerful demonstration comparing:
- 🐢 Sequential execution (Go normal)
- ⚡ Concurrent execution (Go goroutines)
- 🌐 JavaScript async load testing

---

## 📂 Project Structure


.
├── main.go
├── load_normal.go
├── lod_con.go
├── jsload.js
├── js_load.png
├── load_go_normal_vs_goConcruency.png
└── README.md


---

## 🎯 Objective

To visualize and compare how different approaches handle multiple HTTP requests:

- **Go Normal** → Sequential requests  
- **Go Concurrency** → Goroutines (parallel execution)  
- **JavaScript** → Async requests  

---

## 🧠 How It Works

### 🟢 1. Go Normal (Sequential)
- Sends requests **one by one**
- Slow but predictable

### ⚡ 2. Go Concurrency
- Uses **goroutines + channels**
- Processes multiple requests **in parallel**

### 🌐 3. JavaScript Load
- Uses async behavior (`fetch` / promises)
- Browser/Node-driven concurrency

---

## 📊 Results Comparison

### 🔥 Go Normal vs Go Concurrency

![Go Comparison](./load_go_normal_vs_goConcruency.png)

👉 Clearly shows:
- Concurrent version handles load **much faster**
- Sequential version becomes a bottleneck

---

### 🌐 JavaScript Load Test

![JS Load](./js_load.png)

👉 Observations:
- JS performs well but depends on event loop & environment
- Not as controlled as Go concurrency

---

## 🖥️ Running the Project

### 1️⃣ Start Server
```bash
go run main.go

Server runs at:

http://localhost:8080
2️⃣ Run Go Normal Test
go run load_normal.go
3️⃣ Run Go Concurrency Test
go run lod_con.go
4️⃣ Run JavaScript Test
node jsload.js
