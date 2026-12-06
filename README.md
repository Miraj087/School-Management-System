# School Management Backend (Go + Gin + GORM + SQLite)

## চালানো
1. `.env` না থাকলে `.env.example` কপি করে `.env` বানান। `.env` আগে থেকেই থাকলে সেটি overwrite করবেন না—প্রয়োজনীয় variable-গুলো যোগ করুন।
2. `JWT_SECRET`-এ কমপক্ষে ৩২ byte-এর secret, এবং প্রথমবার চালালে `INITIAL_ADMIN_EMAIL` ও কমপক্ষে ১২ অক্ষরের `INITIAL_ADMIN_PASSWORD` দিন।
3. এই folder থেকে `go run .` চালান, তারপর `http://localhost:8081` খুলুন।

প্রথম run-এ admin account environment variable থেকে তৈরি হয়। Existing database-এ user থাকলে নতুন admin তৈরি হয় না। পুরনো database-এ আগে থেকে default password ব্যবহার হয়ে থাকলে তা অবিলম্বে বদলান।
Frontend-এ setup, student/teacher, attendance, marks, fees ও routine-এর basic workflow আছে। শুরুতে admin-এর Setup menu থেকে class, year, shift, subject ও exam type তৈরি করুন। Teacher Assignment-এ teacher, class ও subject বেছে দিন; optional group/shift দিলে assignment সেটির মধ্যেই সীমাবদ্ধ থাকবে। শিক্ষক নিজের profile-এ assignment দেখতে পাবেন, আর marks entry-তে শুধু সেই অনুযায়ী class ও subject বেছে নিতে পারবেন।
Admin শিক্ষার্থী যোগ বা edit করার সময় Date of Birth ও Guardian Blood Group দিতে পারবেন। Student ID ও অন্তত ৮ অক্ষরের login password দিলে শিক্ষার্থী account চালু হবে। শিক্ষার্থী Student ID ও password দিয়ে login করে শুধু নিজের profile, marks, attendance, fees এবং class routine দেখতে পারবে; password পরিবর্তনের সুবিধাও আছে।

## Bulk student import
`data/students.json`-এ থাকা ১০০ জনের তথ্য database-এ যোগ করতে আগে backup নিয়ে এই folder থেকে চালান:

    go run . backup
    go run . import-students

Import command শুধু অনুপস্থিত Student ID যোগ করে; একই Student ID আগে থাকলে record overwrite না করে skip করে। এটি Class 1–10 ও Year 2026 নিশ্চিত করে, Class 9–10-এর group বসায়, এবং প্রতি class-এ odd roll-কে Morning ও even roll-কে Day shift দেয়। Existing `Morining` shift থাকলে সেটির নাম `Morning` করে দেয়। এই তালিকার student account-এ login password তৈরি হয় না।

## Security
- JWT secret ছোট হলে server start হবে না।
- Frontend একই origin-এ serve হয়; অন্য origin থেকে API দরকার হলে `CORS_ALLOWED_ORIGINS`-এ comma-separated origin দিন।
- `.env`, SQLite database ও backup folder `.gitignore`-এ বাদ আছে। এগুলো public repository-তে commit করবেন না।

## Database backup
এই folder থেকে `go run . backup` চালান; Windows-এ `.\backup.ps1`-ও ব্যবহার করা যায়। Backup `BACKUP_DIR`-এ timestamp-সহ SQLite snapshot হিসেবে তৈরি হয় (default: `backups\`)।

Restore করার আগে server বন্ধ করুন, backup file-টি `DB_PATH`-এর database file হিসেবে রাখুন, তারপর server চালু করুন।

## API tests
    go test ./...

এর মধ্যে HTTP-level login/authorization tests, frontend static asset tests, CORS tests এবং SQLite backup test আছে।

## Fees
Admin বা accountant token দিয়ে:
- `GET /api/fees` — `student_id`, `period`, `status` filter সমর্থিত (`unpaid`, `partial`, `paid`)
- `POST /api/fees` — `student_id`, `title`, `period`, `amount`, optional `paid_amount`
- `PUT /api/fees/:id` — fee info বা `paid_amount` update
- `DELETE /api/fees/:id`

## Weekly routine
Login করা user routine দেখতে পারে:
- `GET /api/routines` — optional `class_id`, `day`, `teacher_id` filter
- Admin: `POST`, `PUT /api/routines/:id`, `DELETE /api/routines/:id`

Routine JSON-এ `class_id`, `subject_id`, `teacher_id`, `day`, `start_time`, `end_time` দিন। Day Monday-Sunday এবং time `HH:MM` format-এ হতে হবে। একই class-এর overlapping routine গ্রহণ করা হবে না।
