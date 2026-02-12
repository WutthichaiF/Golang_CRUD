คู่มือนี้อธิบาย “ขั้นตอนการรันโปรแกรม” เท่านั้น (Golang + Air)

## 1) Requirements
- Go (แนะนำ 1.20+)
- PostgreSQL (ถ้าใช้โหมด Database)
- Air (สำหรับ hot reload)

## 2) ติดตั้ง Dependencies
รันที่โฟลเดอร์โปรเจกต์:

```bash
go mod tidy
ติดตั้ง Air
go install github.com/air-verse/air@latest
