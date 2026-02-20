# Product Requirement Document: Todo-CLI (Go Edition)

## 1. Overview
این پروژه یک ابزار مدیریت وظایف (Task Management) مبتنی بر خط فرمان (CLI) است که با استفاده از زبان Go توسعه می‌یابد.

* **Problem Statement:** توسعه‌دهندگان و کاربران حرفه‌ای ترمینال برای یادداشت‌برداری سریع، تمایلی به خروج از محیط Shell و استفاده از ابزارهای GUI یا وب ندارند.
* **Goal:** ساخت یک ابزار پرسرعت، سبک (Lightweight) و تک-فایلی (Single Binary) برای مدیریت وظایف روزانه با پشتیبانی از اولویت‌بندی.

---

## 2. Scope & Out of Scope

### In Scope (MVP):
* **Core CRUD:** ایجاد، نمایش، ویرایش و حذف وظایف.
* **Persistence:** ذخیره دائمی داده‌ها در یک فایل JSON در دایرکتوری Home کاربر.
* **Status Management:** امکان تغییر وضعیت تسک به `Done` یا `Pending`.
* **Priority System:** تعیین اولویت (Low, Medium, High) با استفاده از رنگ‌های استاندارد ANSI در ترمینال.
* **Filtering:** فیلتر کردن خروجی بر اساس وضعیت تسک‌ها.

### Out of Scope:
* اشتراک‌گذاری آنلاین یا Sync شدن با سرور.
* پشتیبانی از فایل‌های ضمیمه.
* رابط کاربری گرافیکی (GUI).

---

## 3. User Personas & Use Cases

### Personas:
* **Backend Developer:** کاربری که ترجیح می‌دهد تمام کارهای خود را بدون لمس موس و از طریق کیبورد مدیریت کند.

### Use Cases:

**UC-1: Add a New Task**
* **ID:** UC-1
* **Title:** افزودن وظیفه جدید
* **Pre-conditions:** ابزار در Path سیستم تعریف شده باشد.
* **Main Flow:**
    1. کاربر دستور `todo add "Finish the report" --priority high` را وارد می‌کند.
    2. سیستم ورودی را اعتبارسنجی می‌کند.
    3. تسک با یک ID منحصربه‌فرد و Timestamp ذخیره می‌شود.
    4. پیام تایید به کاربر نمایش داده می‌شود.

**UC-2: List Pending Tasks**
* **ID:** UC-2
* **Title:** مشاهده لیست کارهای انجام نشده
* **Main Flow:**
    1. کاربر دستور `todo list` را اجرا می‌کند.
    2. سیستم فایل داده را خوانده و فقط موارد `Pending` را به صورت یک جدول مرتب نمایش می‌دهد.

---

## 4. Functional Requirements

* **FR-1:** سیستم باید از زیردستورات (Sub-commands) مثل `add`, `list`, `do`, `rm` پشتیبانی کند.
* **FR-2:** هر تسک باید شامل فیلدهای: `ID` (Auto-increment), `Title`, `Status`, `Priority`, `CreatedAt` باشد.
* **FR-3:** سیستم باید قابلیت پاک‌سازی خودکار تسک‌های انجام شده را داشته باشد (`todo clean`).
* **FR-4:** خروجی لیست باید در صورت خالی بودن، پیام "No tasks found" را نمایش دهد.

---

## 5. Non-Functional Requirements

* **Performance:** اجرای هر دستور باید زیر ۵۰ میلی‌ثانیه باشد (به دلیل ماهیت Go و دسترسی مستقیم به فایل).
* **Security:** فایل داده‌ها (`.todo.json`) باید دارای Permission های محدود (مثلاً 600) باشد تا سایر کاربران سیستم به آن دسترسی نداشته باشند.
* **Observability:** سیستم باید در صورت بروز خطای I/O (مثل نبود فضای دیسک)، خطا را با کد خروج (Exit Code) غیر صفر نمایش دهد.
* **Portability:** کد باید به گونه‌ای باشد که هم در Linux/macOS و هم در Windows بدون تغییر کامپایل شود.

---

## 6. Integration & API Hints (CLI Interface)

از آنجایی که این یک ابزار CLI است، رابط کاربری همان Syntax دستورات است:

| Command | Arguments | Flags | Description |
| :--- | :--- | :--- | :--- |
| `add` | `[string]` | `--p` (low/med/high) | افزودن تسک جدید |
| `list` | - | `--all`, `--done` | نمایش لیست تسک‌ها |
| `do` | `[id]` | - | تغییر وضعیت به انجام شده |
| `rm` | `[id]` | - | حذف فیزیکی یک تسک |

**Data Structure (JSON):**
```json
{
  "id": 1,
  "title": "Buy milk",
  "done": false,
  "priority": "high",
  "created_at": "2023-10-27T10:00:00Z"
}