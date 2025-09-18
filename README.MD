# 🗄️ Go Database Documentation

## 🏊‍♂️ Database Pooling

Database pooling memungkinkan kita untuk membuat beberapa koneksi yang dapat digunakan secara bersamaan, meningkatkan performa aplikasi dengan mengurangi overhead pembuatan koneksi baru.

### ⚙️ Konfigurasi Connection Pool

```go
db.SetMaxIdleConns(10)                  // Jumlah koneksi idle yang siap digunakan
db.SetMaxOpenConns(100)                 // Koneksi maksimal, jika request >100 maka akan menunggu
db.SetConnMaxIdleTime(5 * time.Minute)  // Koneksi idle akan bertahan selama 5 menit
db.SetConnMaxLifetime(30 * time.Minute) // Setelah 30 menit, koneksi akan dibuat ulang
```

**📝 Penjelasan:**
- **MaxIdleConns**: Koneksi yang tetap terbuka meskipun tidak digunakan
- **MaxOpenConns**: Batas maksimal koneksi yang bisa dibuka bersamaan
- **ConnMaxIdleTime**: Waktu maksimal koneksi idle sebelum ditutup
- **ConnMaxLifetime**: Waktu maksimal koneksi hidup sebelum dibuat ulang

## 🔄 Data Type Mapping

Mapping tipe data antara MySQL dan Go:

| MySQL Type | Go Type |
|------------|---------|
| VARCHAR, CHAR | string |
| INT, BIGINT | int32, int64 |
| FLOAT, DOUBLE | float32, float64 |
| BOOLEAN | bool |
| DATE, DATETIME, TIME, TIMESTAMP | time.Time |

### ⏰ Parsing Time Data

Untuk parsing data waktu, tambahkan `?parseTime=true` pada connection string:

```go
db, err := sql.Open("mysql", "root:12345@tcp(127.0.0.1:3306)/golang-database?parseTime=true")
```

### 🔧 Handling NULL Values

Data yang bisa NULL tidak dapat langsung di-mapping ke tipe data Go biasa. Gunakan `sql.Null*` types:

```go
func TestTypeData(t *testing.T) {
    db := GetConnection()
    defer db.Close()

    ctx := context.Background()
    rows, err := db.QueryContext(ctx,
        "SELECT id, name, email, balance, rating, created_at, birth_date, married FROM users")

    if err != nil {
        panic(err)
    }
    defer rows.Close()

    for rows.Next() {
        var id, name string
        var email sql.NullString // Untuk mengatasi data yang NULL
        var balance int32
        var rating float32
        var createdAt, birthDate time.Time
        var married bool

        err := rows.Scan(&id, &name, &email, &balance, &rating, &createdAt, &birthDate, &married)
        if err != nil {
            panic(err)
        }

        // Akses data NULL dengan .String, .Valid untuk mengecek apakah NULL
        fmt.Println(id, name, email.String, balance, rating, createdAt, birthDate, married)
    }
}
```

## ✏️ Insert, Update, Delete dengan Exec

Gunakan `db.ExecContext()` untuk operasi yang tidak mengembalikan data (INSERT, UPDATE, DELETE).

### 📊 Karakteristik ExecContext:
- Tidak mengembalikan data, hanya metadata
- Dapat mengembalikan `LastInsertId()` untuk INSERT
- Tidak perlu menutup koneksi secara manual
- Setiap pemanggilan menggunakan koneksi yang berbeda

### 💡 Contoh Penggunaan:

```go
// Insert sederhana
query := "INSERT INTO members (username, password) VALUES (?, ?)"
_, err := db.ExecContext(ctx, query, username, password)

// Insert dengan mengambil ID
query := "INSERT INTO comments (email, comment) VALUES (?, ?)"
result, err := db.ExecContext(ctx, query, email, comment)
if err != nil {
    panic(err)
}

id, err := result.LastInsertId() // Ambil last insert ID
if err != nil {
    panic(err)
}
```

**⚠️ Penting:** Selalu gunakan parameter placeholder (`?`) untuk mencegah SQL injection, jangan hardcode nilai langsung dalam query.

## 🔍 Query Data dengan QueryContext

Gunakan `db.QueryContext()` untuk operasi yang mengembalikan data (SELECT).

### 📋 Karakteristik QueryContext:
- Mengembalikan `*sql.Rows`
- Perlu loop dengan `rows.Next()`
- Perlu mapping dengan `rows.Scan()`
- **Wajib** menutup dengan `rows.Close()`

### 💡 Contoh Penggunaan:

```go
func TestQuerySQL(t *testing.T) {
    db := GetConnection()
    defer db.Close()
    ctx := context.Background()

    rows, err := db.QueryContext(ctx, "SELECT id, name FROM customer WHERE id = ?", customerID)
    if err != nil {
        panic(err)
    }
    defer rows.Close() // Wajib di-close

    for rows.Next() {
        var id, name string
        // Gunakan pointer untuk Scan
        err := rows.Scan(&id, &name)
        if err != nil {
            panic(err)
        }
        fmt.Println(id, ":", name)
    }
}
```

## 🚀 Prepare Statement

Prepare statement meningkatkan efisiensi ketika menjalankan query yang sama berkali-kali dengan parameter berbeda.

### ✅ Keuntungan:
- Menggunakan satu koneksi untuk multiple executions
- Query di-parse sekali, dieksekusi berkali-kali
- Lebih efisien untuk operasi batch
- Mencegah SQL injection

### 💡 Contoh Penggunaan:

```go
func TestPrepareStatement(t *testing.T) {
    db := GetConnection()
    defer db.Close()

    ctx := context.Background()
    // Buat blueprint query
    query := "INSERT INTO comments(email, comment) VALUES (?, ?)"
    statement, err := db.PrepareContext(ctx, query)
    if err != nil {
        panic(err)
    }
    defer statement.Close() // Jangan lupa close statement

    // Eksekusi berkali-kali dengan 1 koneksi
    for i := 0; i < 10; i++ {
        email := "test" + strconv.Itoa(i) + "@gmail.com"
        comment := "comment ke-" + strconv.Itoa(i)

        result, err := statement.ExecContext(ctx, email, comment)
        if err != nil {
            panic(err)
        }

        id, err := result.LastInsertId()
        if err != nil {
            panic(err)
        }

        fmt.Println("Result Data Of ID:", id)
    }
}
```

## 🔐 Transaction

Transaction memastikan beberapa operasi database berjalan sebagai satu unit yang atomik (semua berhasil atau semua gagal).

### 🔄 Komponen Transaction:
- **Begin**: Memulai transaction
- **Commit**: Menyimpan semua perubahan
- **Rollback**: Membatalkan semua perubahan

### 💡 Contoh Penggunaan:

```go
func TestTransaction(t *testing.T) {
    db := GetConnection()
    defer db.Close()

    ctx := context.Background()
    
    // Mulai transaction
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        panic(err)
    }

    query := "INSERT INTO comments(email, comment) VALUES (?, ?)"

    for i := 0; i < 10; i++ {
        email := "test" + strconv.Itoa(i) + "@gmail.com"
        comment := "comment ke-" + strconv.Itoa(i)

        // Gunakan tx untuk eksekusi, bukan db
        result, err := tx.ExecContext(ctx, query, email, comment)
        if err != nil {
            tx.Rollback() // Rollback jika ada error
            panic(err)
        }

        id, err := result.LastInsertId()
        if err != nil {
            tx.Rollback()
            panic(err)
        }

        fmt.Println("Result Data Of ID:", id)
    }

    // Commit transaction
    err = tx.Commit()
    if err != nil {
        tx.Rollback() // Rollback jika commit gagal
        panic(err)
    }
}
```

## 🏛️ Repository Pattern

Repository Pattern adalah design pattern yang memisahkan logika akses data dari business logic. Pattern ini menyediakan interface yang konsisten untuk mengakses data, terlepas dari sumber data yang digunakan.

### 🎯 Keuntungan Repository Pattern:
1. **🔍 Separation of Concerns**: Memisahkan logika database dari business logic
2. **🧪 Testability**: Mudah untuk membuat mock dan unit testing
3. **🔧 Maintainability**: Perubahan struktur database tidak mempengaruhi business logic
4. **⚡ Consistency**: Interface yang konsisten untuk semua operasi data
5. **🔄 Flexibility**: Mudah untuk mengganti implementasi database

### 🏗️ Struktur Repository Pattern:

#### 1. 📦 Entity (Model Data)

```go
package entity

type Comment struct {
    Id      int32
    Email   string
    Comment string
}
```

#### 2. 📋 Repository Interface

Interface mendefinisikan kontrak operasi data yang harus diimplementasikan:

```go
package repository

import (
    "context"
    "go-database/entity"
)

type CommentRepository interface {
    Insert(ctx context.Context, comment entity.Comment) (entity.Comment, error)
    FindById(ctx context.Context, id int32) (entity.Comment, error)
    FindAll(ctx context.Context) ([]entity.Comment, error)
    Update(ctx context.Context, comment entity.Comment) (entity.Comment, error)
    Delete(ctx context.Context, id int32) error
}
```

#### 3. ⚙️ Repository Implementation

Implementasi konkret dari interface repository:

```go
package repository

import (
    "context"
    "database/sql"
    "errors"
    "go-database/entity"
    "strconv"
)

type CommentRepositoryImpl struct {
    DB *sql.DB
}

// Constructor function
func NewCommentRepository(db *sql.DB) CommentRepository {
    return &CommentRepositoryImpl{DB: db}
}

func (repository *CommentRepositoryImpl) Insert(ctx context.Context, comment entity.Comment) (entity.Comment, error) {
    query := "INSERT INTO comments(email, comment) VALUES (?, ?)"
    result, err := repository.DB.ExecContext(ctx, query, comment.Email, comment.Comment)
    if err != nil {
        return comment, err
    }

    id, err := result.LastInsertId()
    if err != nil {
        return comment, err
    }

    comment.Id = int32(id)
    return comment, nil
}

func (repository *CommentRepositoryImpl) FindById(ctx context.Context, id int32) (entity.Comment, error) {
    query := "SELECT id, email, comment FROM comments WHERE id = ? LIMIT 1"
    rows, err := repository.DB.QueryContext(ctx, query, id)
    if err != nil {
        return entity.Comment{}, err
    }
    defer rows.Close()

    comment := entity.Comment{}
    if rows.Next() {
        err := rows.Scan(&comment.Id, &comment.Email, &comment.Comment)
        if err != nil {
            return entity.Comment{}, err
        }
        return comment, nil
    } else {
        return entity.Comment{}, errors.New("comment not found with id: " + strconv.Itoa(int(id)))
    }
}

func (repository *CommentRepositoryImpl) FindAll(ctx context.Context) ([]entity.Comment, error) {
    query := "SELECT id, email, comment FROM comments"
    rows, err := repository.DB.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []entity.Comment
    for rows.Next() {
        comment := entity.Comment{}
        err := rows.Scan(&comment.Id, &comment.Email, &comment.Comment)
        if err != nil {
            return nil, err
        }
        comments = append(comments, comment)
    }

    return comments, nil
}
```

#### 4. 🚀 Penggunaan Repository

```go
package go_database

import (
    "context"
    "fmt"
    _ "github.com/go-sql-driver/mysql"
    "go-database/entity"
    "go-database/repository"
    "testing"
)

func TestInsertComment(t *testing.T) {
    commentRepository := repository.NewCommentRepository(GetConnection())

    ctx := context.Background()
    comment := entity.Comment{
        Email:   "test@example.com",
        Comment: "This is a test comment",
    }

    result, err := commentRepository.Insert(ctx, comment)
    if err != nil {
        panic(err)
    }

    fmt.Printf("Inserted comment with ID: %d\n", result.Id)
}

func TestFindCommentById(t *testing.T) {
    commentRepository := repository.NewCommentRepository(GetConnection())

    ctx := context.Background()
    result, err := commentRepository.FindById(ctx, 1)
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("Found comment: %+v\n", result)
}

func TestGetAllComment(t *testing.T) {
    commentRepository := repository.NewCommentRepository(GetConnection())

    ctx := context.Background()
    comments, err := commentRepository.FindAll(ctx)
    if err != nil {
        panic(err)
    }

    fmt.Printf("Found %d comments:\n", len(comments))
    for _, comment := range comments {
        fmt.Printf("ID: %d, Email: %s, Comment: %s\n", 
            comment.Id, comment.Email, comment.Comment)
    }
}
```

### 📋 Best Practices Repository Pattern:

1. **📄 Gunakan Interface**: Selalu definisikan interface terlebih dahulu
2. **💉 Dependency Injection**: Inject repository ke dalam service layer
3. **⚠️ Error Handling**: Handle error dengan proper dan konsisten
4. **⏱️ Context**: Selalu gunakan context untuk timeout dan cancellation
5. **🔐 Transaction Support**: Implementasikan transaction di repository jika diperlukan
6. **🧪 Testing**: Buat mock implementation untuk unit testing

### 🏢 Contoh dengan Service Layer:

```go
type CommentService struct {
    repository repository.CommentRepository
}

func NewCommentService(repo repository.CommentRepository) *CommentService {
    return &CommentService{repository: repo}
}

func (service *CommentService) CreateComment(ctx context.Context, email, text string) (entity.Comment, error) {
    // Business logic validation
    if email == "" || text == "" {
        return entity.Comment{}, errors.New("email and comment cannot be empty")
    }

    comment := entity.Comment{
        Email:   email,
        Comment: text,
    }

    return service.repository.Insert(ctx, comment)
}
```

Repository Pattern membantu menciptakan kode yang lebih clean, testable, dan maintainable dengan memisahkan concerns antara data access dan business logic. 🎯✨