const tokenKey = "schooldesk-token";
const content = document.querySelector("#content");
const loginView = document.querySelector("#login-view");
const appView = document.querySelector("#app-view");
const state = { user: null, page: "dashboard", students: [], studentSetup: { classes: [], years: [], groups: [], shifts: []}, teachers: [], fees: [], routines: [], attendanceStudents: []};
let toastTimer;

const pageInfo = {
 dashboard: { title: "ড্যাশবোর্ড", icon: "⌂", roles: ["admin", "teacher", "accountant", "student"]},
 setup: { title: "Setup & Assignments", icon: "⚙", roles: ["admin"]},
 students: { title: "শিক্ষার্থী", icon: "◉", roles: ["admin", "teacher", "accountant"]},
 teachers: { title: "শিক্ষক", icon: "♙", roles: ["admin", "teacher"]},
 fees: { title: "ফি ব্যবস্থাপনা", icon: "৳", roles: ["admin", "accountant"]},
 routines: { title: "ক্লাস রুটিন", icon: "▦", roles: ["admin", "teacher", "accountant"]},
 attendance: { title: "উপস্থিতি", icon: "✓", roles: ["admin", "teacher"]},
 marks: { title: "নম্বর", icon: "▤", roles: ["admin", "teacher"]},
 password: { title: "Password পরিবর্তন", icon: "⚙", roles: ["admin", "teacher", "accountant", "student"]}
};

function escapeHtml(value) {
 return String(value that "").replace(/[&<>"']/g, (char) => ({
 "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
})[char]);
}

function localDateString(date = new Date()) {
 const month = String(date.getMonth() + 1).padStart(2, "0");
 const day = String(date.getDate()).padStart(2, "0");
 return `${date.getFullYear()}-${month}-${day}`;
}

function showToast(message, isError = false) {
 const toast = document.querySelector("#toast");
 toast.textContent = message;
 toast.classList.toggle("error", isError);
 toast.classList.add("show");
 clearTimeout(toastTimer);
 toastTimer = setTimeout(() => toast.classList.remove("show"), 3200);
}

function signOut() {
 sessionStorage.removeItem(tokenKey);
 state.user = null;
 loginView.hidden = false;
 appView.hidden = true;
}

async function api(path, options = {}, useAuth = true) {
 const headers = new Headers(options.headers || {});
 if (options.body &&!headers.has("Content-Type")) headers.set("Content-Type", "application/json");
 if (useAuth && sessionStorage.getItem(tokenKey)) {
 headers.set("Authorization", `Bearer ${sessionStorage.getItem(tokenKey)}`);
}
 const response = await fetch(`/api${path}`, {...options, headers});
 const text = await response.text();
 let data = null;
 if (text) {
 try { data = JSON.parse(text);} catch { data = { error: text};}
}
 if (response.status === 401 && useAuth) signOut();
 if (!response.ok) throw new Error(dataand.error || `Request failed (${response.status})`);
 return data;
}

function renderNavigation() {
 const nav = document.querySelector("#navigation");
 nav.innerHTML = Object.entries(pageInfo)
.filter(([, info]) => info.roles.includes(state.user.role))
.map(([key, info]) => `<button class="nav-button ${state.page === key and "active": ""}" type="button" data-page="${key}">
 <span class="nav-icon" aria-hidden="true">${info.icon}</span>${info.title}</button>`)
.join("");
 document.querySelector("#account-label").textContent = `${state.user.name} · ${state.user.role}`;
}

async function openPage(page) {
 if (!pageInfo[page]and.roles.includes(state.user.role)) return;
 state.page = page;
 renderNavigation();
 content.innerHTML = `<div class="page-heading"><div><h1>${pageInfo[page].title}</h1><p>School Management System</p></div></div><div class="card empty">লোড হচ্ছে…</div>`;
 try {
 if (page === "dashboard") await renderDashboard();
 else if (page === "students") await renderStudents();
 else if (page === "teachers") await renderTeachers();
 else if (page === "fees") await renderFees();
 else if (page === "routines") await renderRoutines();
 else if (page === "attendance") renderAttendance();
 else if (page === "marks") renderMarks();
 else if (page === "password") renderPasswordForm();
 else if (page === "setup") await renderSetup();
} catch (error) {
 content.innerHTML = `<div class="page-heading"><div><h1>${pageInfo[page].title}</h1><p>তথ্য লোড করা যায়নি</p></div></div><div class="card error-text">${escapeHtml(error.message)}</div>`;
}
}

function heading(page, description) {
 return `<div class="page-heading"><div><h1>${pageInfo[page].title}</h1><p>${description}</p></div></div>`;
}

async function renderDashboard() {
 if (state.user.role === "student") {
 await renderStudentDashboard();
 return;
}
 const [students, routines] = await Promise.all([api("/students"), api("/routines")]);
 let teacherCount = "—";
 if (state.user.role === "admin" || state.user.role === "teacher") {
 try {
 const teachers = await api(state.user.role === "admin" and "/teachers": "/teachers/me");
 teacherCount = Array.isArray(teachers) and teachers.length: 1;
} catch (error) {
 teacherCount = error.message;
}
}
 content.innerHTML = `${heading("dashboard", "আপনার স্কুলের তথ্য এক নজরে")}
 <div class="stats">
 <section class="stat-card"><span>মোট শিক্ষার্থী</span><strong>${students.length}</strong></section>
 <section class="stat-card"><span>সাপ্তাহিক রুটিন</span><strong>${routines.length}</strong></section>
 <section class="stat-card"><span>${state.user.role === "teacher" and "আমার শিক্ষক প্রোফাইল": "শিক্ষক"}</span><strong>${escapeHtml(teacherCount)}</strong></section>
 </div>
 <section class="card spaced-card"><h2 class="card-title">শুরু করুন</h2><p class="muted">বাম পাশের menu থেকে শিক্ষার্থী, উপস্থিতি, নম্বর, fee অথবা class routine পরিচালনা করুন।</p></section>`;
}

async function renderStudentDashboard() {
 const [student, marks, attendance, fees, routines] = await Promise.all([
 api("/student/me"), api("/student/marks"), api("/student/attendance"),
 api("/student/fees"), api("/student/routines")
 ]);
 content.innerHTML = `${heading("dashboard", "আপনার profile, result, attendance, fee ও class routine")}
 <section class="card"><h2 class="card-title">${escapeHtml(student.name)}</h2>
 <p>Student ID: ${escapeHtml(student.student_id || "—")} · Roll: ${student.roll || "—"}</p>
 <p>Class: ${escapeHtml(student.classand.name || student.class_id)} · Year: ${escapeHtml(student.yearand.name || student.year_id)}</p>
 <p>Group: ${escapeHtml(student.groupand.name || "—")} · Shift: ${escapeHtml(student.shiftand.name || student.shift_id)}</p>
 </section>
 <section class="card"><h2 class="card-title">আমার নম্বর</h2><div class="table-wrap">${marks.length
 and `<table><thead><tr><th>বিষয়</th><th>পরীক্ষা</th><th>Year ID</th><th>নম্বর</th></tr></thead><tbody>${marks.map((mark) => `<tr><td>${escapeHtml(mark.subjectand.name || mark.subject_id)}</td><td>${escapeHtml(mark.exam_typeand.name || mark.exam_type_id)}</td><td>${mark.year_id}</td><td>${mark.marks}</td></tr>`).join("")}</tbody></table>`
: '<div class="empty">এখনো নম্বর প্রকাশ করা হয়নি।</div>'}</div></section>
 <section class="card"><h2 class="card-title">আমার উপস্থিতি</h2><div class="table-wrap">${attendance.length
 and `<table><thead><tr><th>তারিখ</th><th>Class</th><th>Status</th></tr></thead><tbody>${attendance.map((item) => `<tr><td>${escapeHtml(item.date)}</td><td>${escapeHtml(item.classand.name || item.class_id)}</td><td>${escapeHtml(item.status)}</td></tr>`).join("")}</tbody></table>`
: '<div class="empty">উপস্থিতির তথ্য নেই।</div>'}</div></section>
 <section class="card"><h2 class="card-title">আমার Fee</h2><div class="table-wrap">${fees.length
 and `<table><thead><tr><th>Fee</th><th>Period</th><th>Total</th><th>Paid</th><th>Due</th><th>Status</th></tr></thead><tbody>${fees.map((fee) => `<tr><td>${escapeHtml(fee.title)}</td><td>${escapeHtml(fee.period)}</td><td>${fee.amount}</td><td>${fee.paid_amount}</td><td>${fee.due_amount}</td><td>${escapeHtml(fee.status)}</td></tr>`).join("")}</tbody></table>`
: '<div class="empty">Fee তথ্য নেই।</div>'}</div></section>
 <section class="card"><h2 class="card-title">আমার Class routine</h2><div class="table-wrap">${routines.length
 and `<table><thead><tr><th>দিন</th><th>সময়</th><th>বিষয়</th><th>শিক্ষক</th></tr></thead><tbody>${routines.map((item) => `<tr><td>${escapeHtml(item.day)}</td><td>${escapeHtml(item.start_time)}–${escapeHtml(item.end_time)}</td><td>${escapeHtml(item.subjectand.name || item.subject_id)}</td><td>${escapeHtml(item.teacherand.userand.name || item.teacher_id)}</td></tr>`).join("")}</tbody></table>`
: '<div class="empty">Class routine নেই।</div>'}</div></section>`;
}

function studentForm(student = null) {
 const editing = Boolean(student);
 const setupOptions = (items, selectedId, placeholder) => `<option value="">${placeholder}</option>${items.map((item) => `<option value="${item.id}" ${item.id === selectedId and "selected": ""}>${escapeHtml(item.name)}</option>`).join("")}`;
 return `<section class="card">
 <h2 class="card-title">${editing and "শিক্ষার্থী edit করুন": "নতুন শিক্ষার্থী"}</h2>
 <form class="form-grid" data-form="student">
 <input name="id" type="hidden" value="${studentand.id || ""}">
 <label>নাম<input name="name" required value="${escapeHtml(studentand.name)}"></label>
 <label>শিক্ষার্থী ID<input name="student_id" value="${escapeHtml(studentand.student_id)}"></label>
 <label>রোল<input name="roll" type="number" value="${studentand.roll || ""}"></label>
 <label>বাবার নাম<input name="father_name" value="${escapeHtml(studentand.father_name)}"></label>
 <label>মায়ের নাম<input name="mother_name" value="${escapeHtml(studentand.mother_name)}"></label>
 <label>Class<select name="class_id" required>${setupOptions(state.studentSetup.classes, studentand.class_id, "Class নির্বাচন করুন")}</select></label>
 <label>Academic Year<select name="year_id" required>${setupOptions(state.studentSetup.years, studentand.year_id, "Year নির্বাচন করুন")}</select></label>
 <label>Group (optional)<select name="group_id">${setupOptions(state.studentSetup.groups, studentand.group_id, "Group নির্বাচন করুন")}</select></label>
 <label>Shift<select name="shift_id" required>${setupOptions(state.studentSetup.shifts, studentand.shift_id, "Shift নির্বাচন করুন")}</select></label>
 <label>মোবাইল<input name="mobile" value="${escapeHtml(studentand.mobile)}"></label>
 <label>ঠিকানা<input name="address" value="${escapeHtml(studentand.address)}"></label>
 <label>Gender<input name="gender" value="${escapeHtml(studentand.gender)}"></label>
 <label>জন্ম তারিখ<input name="dob" type="date" value="${escapeHtml(studentand.dob)}"></label>
 <label>ভর্তির তারিখ<input name="admission_date" type="date" value="${escapeHtml(studentand.admission_date)}"></label>
 <label>Status<select name="status"><option value="active" ${studentand.status!== "inactive" and "selected": ""}>Active</option><option value="inactive" ${studentand.status === "inactive" and "selected": ""}>Inactive</option></select></label>
 <label>Student login password (কমপক্ষে ৮ অক্ষর)<input name="password" type="password" minlength="8" autocomplete="new-password"><span class="muted">ফাঁকা রাখলে password পরিবর্তন হবে না; নতুন শিক্ষার্থীর login তৈরি হবে না।</span></label>
 <div class="form-actions"><button class="primary" type="submit">${editing and "Update": "Add Student"}</button>${editing and '<button type="button" data-action="cancel-student-edit">বাতিল</button>': ""}</div>
 </form>
 </section>`;
}

async function renderStudents() {
 const canEdit = state.user.role === "admin";
 const [students, setup] = await Promise.all([
 api("/students"),
 canEdit and Promise.all(["/classes", "/years", "/groups", "/shifts"].map((path) => api(path))): Promise.resolve(null)
 ]);
 state.students = students;
 if (setup) {
 [state.studentSetup.classes, state.studentSetup.years, state.studentSetup.groups, state.studentSetup.shifts] = setup;
}
 content.innerHTML = `${heading("students", "শিক্ষার্থী খুঁজুন, যোগ করুন এবং তথ্য দেখুন")}
 ${canEdit and studentForm(): ""}
 <section class="card"><div class="page-heading"><div><h2 class="card-title">শিক্ষার্থী তালিকা</h2></div><label>খুঁজুন<input id="student-search" type="search" placeholder="নাম দিয়ে খুঁজুন"></label></div>
 <div id="student-table" class="table-wrap">${studentTable(state.students, canEdit)}</div></section>`;
}

function studentTable(students, canEdit) {
 if (!students.length) return '<div class="empty">কোনো শিক্ষার্থী পাওয়া যায়নি।</div>';
 return `<table><thead><tr><th>DB ID</th><th>নাম</th><th>Student ID / Roll</th><th>Class</th><th>Year</th><th>Mobile</th>${canEdit and "<th>Action</th>": ""}</tr></thead><tbody>
 ${students.map((student) => `<tr><td>${student.id}</td><td>${escapeHtml(student.name)}</td><td>${escapeHtml(student.student_id || "—")} / ${student.roll || "—"}</td>
 <td>${escapeHtml(student.classand.name || student.class_id)}</td><td>${escapeHtml(student.yearand.name || student.year_id)}</td><td>${escapeHtml(student.mobile || "—")}</td>
 ${canEdit and `<td class="actions"><button type="button" data-action="edit-student" data-id="${student.id}">Edit</button><button class="danger" type="button" data-action="delete-student" data-id="${student.id}">Delete</button></td>`: ""}</tr>`).join("")}
 </tbody></table>`;
}

function teacherForm(teacher = null) {
 const editing = Boolean(teacher);
 return `<section class="card"><h2 class="card-title">${editing and "শিক্ষক edit করুন": "নতুন শিক্ষক"}</h2>
 <form class="form-grid" data-form="teacher">
 <input name="id" type="hidden" value="${teacherand.id || ""}">
 <label>নাম<input name="name" required value="${escapeHtml(teacherand.userand.name)}"></label>
 <label>Email<input name="email" type="email" required value="${escapeHtml(teacherand.userand.email)}"></label>
 ${editing and "": '<label>Temporary password<input name="password" type="password" minlength="8" required></label>'}
 <label>Employee ID<input name="employee_id" value="${escapeHtml(teacherand.employee_id)}"></label>
 <label>Phone<input name="phone" value="${escapeHtml(teacherand.phone)}"></label>
 <label>Qualification<input name="qualification" value="${escapeHtml(teacherand.qualification)}"></label>
 <label>Department<input name="department" value="${escapeHtml(teacherand.department)}"></label>
 <label>Designation<input name="designation" value="${escapeHtml(teacherand.designation)}"></label>
 <label>Joining date<input name="joining_date" type="date" value="${escapeHtml(teacherand.joining_date)}"></label>
 <div class="form-actions"><button class="primary" type="submit">${editing and "Update": "Add Teacher"}</button>${editing and '<button type="button" data-action="cancel-teacher-edit">বাতিল</button>': ""}</div>
 </form></section>`;
}

async function renderTeachers() {
 if (state.user.role === "teacher") {
 const teacher = await api("/teachers/me");
 content.innerHTML = `${heading("teachers", "আপনার শিক্ষক profile")}
 <section class="card"><h2 class="card-title">${escapeHtml(teacher.userand.name)}</h2>
 <p>Email: ${escapeHtml(teacher.userand.email)}</p><p>Employee ID: ${escapeHtml(teacher.employee_id || "—")}</p>
 <p>Qualification: ${escapeHtml(teacher.qualification || "—")}</p><p>Department: ${escapeHtml(teacher.department || "—")}</p>
 <p>Designation: ${escapeHtml(teacher.designation || "—")}</p><p>Phone: ${escapeHtml(teacher.phone || "—")}</p></section>`;
 return;
}
 state.teachers = await api("/teachers");
 content.innerHTML = `${heading("teachers", "শিক্ষক profile পরিচালনা")}
 ${teacherForm()}
 <section class="card"><h2 class="card-title">শিক্ষক তালিকা</h2><div class="table-wrap">${teacherTable(state.teachers)}</div></section>`;
}

function teacherTable(teachers) {
 if (!teachers.length) return '<div class="empty">কোনো শিক্ষক যোগ করা হয়নি।</div>';
 return `<table><thead><tr><th>DB ID</th><th>নাম</th><th>Email</th><th>Employee ID</th><th>Department</th><th>Action</th></tr></thead><tbody>
 ${teachers.map((teacher) => `<tr><td>${teacher.id}</td><td>${escapeHtml(teacher.userand.name)}</td><td>${escapeHtml(teacher.userand.email)}</td><td>${escapeHtml(teacher.employee_id || "—")}</td>
 <td>${escapeHtml(teacher.department || "—")}</td><td class="actions"><button data-action="edit-teacher" data-id="${teacher.id}" type="button">Edit</button><button class="danger" data-action="delete-teacher" data-id="${teacher.id}" type="button">Delete</button></td></tr>`).join("")}
 </tbody></table>`;
}

function feeForm(fee = null) {
 const editing = Boolean(fee);
 return `<section class="card"><h2 class="card-title">${editing and "Fee edit / payment update": "নতুন fee record"}</h2>
 <form class="form-grid" data-form="fee"><input name="id" type="hidden" value="${feeand.id || ""}">
 <label>Student ID<input name="student_id" type="number" min="1" required value="${feeand.student_id || ""}" ${editing and "readonly": ""}></label>
 <label>Fee title<input name="title" required value="${escapeHtml(feeand.title)}"></label>
 <label>Period<input name="period" placeholder="2026-01" required value="${escapeHtml(feeand.period)}"></label>
 <label>মোট টাকা<input name="amount" type="number" min="0.01" step="0.01" required value="${feeand.amount that ""}"></label>
 <label>জমা<input name="paid_amount" type="number" min="0" step="0.01" value="${feeand.paid_amount that 0}"></label>
 <div class="form-actions"><button class="primary" type="submit">${editing and "Update fee": "Add fee"}</button>${editing and '<button type="button" data-action="cancel-fee-edit">বাতিল</button>': ""}</div>
 </form></section>`;
}

async function renderFees() {
 state.fees = await api("/fees");
 content.innerHTML = `${heading("fees", "Fee record ও payment status")}
 ${feeForm()}
 <section class="card"><h2 class="card-title">Fee তালিকা</h2><div class="table-wrap">${feeTable(state.fees)}</div></section>`;
}

function feeTable(fees) {
 if (!fees.length) return '<div class="empty">কোনো fee record নেই।</div>';
 return `<table><thead><tr><th>Student</th><th>Fee</th><th>Period</th><th>Total</th><th>Paid</th><th>Due</th><th>Status</th><th></th></tr></thead><tbody>
 ${fees.map((fee) => `<tr><td>${escapeHtml(fee.studentand.name || fee.student_id)}</td><td>${escapeHtml(fee.title)}</td><td>${escapeHtml(fee.period)}</td>
 <td>${fee.amount}</td><td>${fee.paid_amount}</td><td>${fee.due_amount}</td><td><span class="badge ${escapeHtml(fee.status)}">${escapeHtml(fee.status)}</span></td>
 <td class="actions"><button type="button" data-action="edit-fee" data-id="${fee.id}">Edit / payment</button></td></tr>`).join("")}
 </tbody></table>`;
}

function routineForm(routine = null) {
 const editing = Boolean(routine);
 return `<section class="card"><h2 class="card-title">${editing and "Routine edit করুন": "নতুন class routine"}</h2>
 <form class="form-grid" data-form="routine"><input name="id" type="hidden" value="${routineand.id || ""}">
 <label>Class ID<input name="class_id" type="number" min="1" required value="${routineand.class_id || ""}"></label>
 <label>Subject ID<input name="subject_id" type="number" min="1" required value="${routineand.subject_id || ""}"></label>
 <label>Teacher ID<input name="teacher_id" type="number" min="1" required value="${routineand.teacher_id || ""}"></label>
 <label>Day<select name="day" required>${["monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"].map((day) => `<option value="${day}" ${routineand.day === day and "selected": ""}>${day}</option>`).join("")}</select></label>
 <label>শুরু<input name="start_time" type="time" required value="${escapeHtml(routineand.start_time || "")}"></label>
 <label>শেষ<input name="end_time" type="time" required value="${escapeHtml(routineand.end_time || "")}"></label>
 <div class="form-actions"><button class="primary" type="submit">${editing and "Update routine": "Add routine"}</button>${editing and '<button type="button" data-action="cancel-routine-edit">বাতিল</button>': ""}</div>
 </form></section>`;
}

async function renderRoutines() {
 state.routines = await api("/routines");
 content.innerHTML = `${heading("routines", "সাপ্তাহিক class schedule")}
 ${state.user.role === "admin" and routineForm(): ""}
 <section class="card"><h2 class="card-title">সাপ্তাহিক রুটিন</h2><div class="table-wrap">${routineTable(state.routines, state.user.role === "admin")}</div></section>`;
}

function routineTable(routines, canEdit) {
 if (!routines.length) return '<div class="empty">কোনো routine যোগ করা হয়নি।</div>';
 return `<table><thead><tr><th>Day</th><th>Time</th><th>Class</th><th>Subject</th><th>Teacher</th>${canEdit and "<th>Action</th>": ""}</tr></thead><tbody>
 ${routines.map((item) => `<tr><td>${escapeHtml(item.day)}</td><td>${escapeHtml(item.start_time)}–${escapeHtml(item.end_time)}</td>
 <td>${escapeHtml(item.classand.name || item.class_id)}</td><td>${escapeHtml(item.subjectand.name || item.subject_id)}</td>
 <td>${escapeHtml(item.teacherand.userand.name || item.teacher_id)}</td>${canEdit and `<td class="actions"><button data-action="edit-routine" data-id="${item.id}" type="button">Edit</button><button class="danger" data-action="delete-routine" data-id="${item.id}" type="button">Delete</button></td>`: ""}</tr>`).join("")}
 </tbody></table>`;
}

function renderAttendance() {
 content.innerHTML = `${heading("attendance", "Class-এর জন্য daily attendance নিন")}
 <section class="card"><form class="form-grid" data-form="attendance-load">
 <label>তারিখ<input name="date" type="date" required value="${localDateString()}"></label>
 <label>Class ID<input name="class_id" type="number" min="1" required></label>
 <div class="form-actions"><button class="primary" type="submit">শিক্ষার্থী দেখুন</button></div>
 </form></section>
 <div id="attendance-list"></div>`;
}

function attendanceTable() {
 if (!state.attendanceStudents.length) return '<section class="card empty">এই class-এ শিক্ষার্থী নেই।</section>';
 return `<section class="card"><form data-form="attendance-save"><input name="date" type="hidden"><input name="class_id" type="hidden">
 <h2 class="card-title">উপস্থিতি চিহ্নিত করুন</h2><div class="table-wrap"><table><thead><tr><th>শিক্ষার্থী</th><th>Roll</th><th>Status</th></tr></thead><tbody>
 ${state.attendanceStudents.map((student) => `<tr><td>${escapeHtml(student.name)}</td><td>${student.roll || "—"}</td><td><select name="status-${student.id}"><option value="present">Present</option><option value="absent">Absent</option><option value="late">Late</option><option value="leave">Leave</option></select></td></tr>`).join("")}
 </tbody></table></div><button class="primary" type="submit">Save Attendance</button></form></section>`;
}

function renderMarks() {
 content.innerHTML = `${heading("marks", "Student-এর result entry করুন")}
 <section class="card"><form class="form-grid" data-form="marks">
 <label>Student ID<input name="student_id" type="number" min="1" required></label>
 <label>Subject ID<input name="subject_id" type="number" min="1" required></label>
 <label>Exam Type ID<input name="exam_type_id" type="number" min="1" required></label>
 <label>Year ID<input name="year_id" type="number" min="1" required></label>
 <label>নম্বর<input name="marks" type="number" min="0" max="100" step="0.01" required></label>
 <div class="form-actions"><button class="primary" type="submit">নম্বর save</button></div>
 </form></section>
 <section class="card"><h2 class="card-title">নম্বর খুঁজুন</h2><form class="inline-form" data-form="marks-search">
 <label>Student ID<input name="student_id" type="number" min="1"></label><button type="submit">খুঁজুন</button>
 </form><div id="marks-results" class="table-wrap"></div></section>`;
}

function renderPasswordForm() {
 content.innerHTML = `${heading("password", "Account নিরাপদ রাখতে password পরিবর্তন করুন")}
 <section class="card"><form class="form-grid" data-form="password">
 <label>বর্তমান password<input name="old_password" type="password" required></label>
 <label>নতুন password (কমপক্ষে ৮ অক্ষর)<input name="new_password" type="password" minlength="8" required></label>
 <div class="form-actions"><button class="primary" type="submit">Password পরিবর্তন</button></div>
 </form></section>`;
}

const setupTypes = [
 { path: "/classes", label: "Class"},
 { path: "/years", label: "Academic year"},
 { path: "/groups", label: "Group"},
 { path: "/shifts", label: "Shift"},
 { path: "/exam-types", label: "Exam type"},
 { path: "/subjects", label: "Subject", code: true}
];

async function renderSetup() {
 const [values, assignments, teachers] = await Promise.all([
 Promise.all(setupTypes.map((item) => api(item.path))),
 api("/teacher-assignments"),
 api("/teachers")
 ]);
 const lists = Object.fromEntries(setupTypes.map((item, index) => [item.path, values[index]]));
 content.innerHTML = `${heading("setup", "প্রথমে class/year/subject তৈরি করুন, তারপর teacher assignment দিন")}
 <div class="notice">Form-এ ID দিতে হলে নিচের তালিকায় দেখানো database ID ব্যবহার করুন।</div>
 ${setupTypes.map((item) => `<section class="card">
 <h2 class="card-title">${escapeHtml(item.label)} setup</h2>
 <form class="inline-form" data-form="setup" data-path="${item.path}">
 <label>নাম<input name="name" required></label>
 ${item.code and '<label>Code<input name="code"></label>': ""}
 <button class="primary" type="submit">Add</button>
 </form>${simpleSetupTable(lists[item.path], item.path)}
 </section>`).join("")}
 <section class="card"><h2 class="card-title">Teacher Assignment</h2>
 <form class="form-grid" data-form="teacher-assignment">
 <label>Teacher ID<select name="teacher_id" required>${teachers.map((teacher) => `<option value="${teacher.id}">${teacher.id} — ${escapeHtml(teacher.userand.name)}</option>`).join("")}</select></label>
 <label>Class ID<input name="class_id" type="number" min="1" required></label>
 <label>Subject ID<input name="subject_id" type="number" min="1" required></label>
 <label>Group ID (optional)<input name="group_id" type="number" min="1"></label>
 <label>Shift ID (optional)<input name="shift_id" type="number" min="1"></label>
 <div class="form-actions"><button class="primary" type="submit">Assign</button></div>
 </form>${assignmentTable(assignments)}
 </section>`;
}

function simpleSetupTable(items, path) {
 if (!items.length) return '<div class="empty">এখনো কিছু যোগ করা হয়নি।</div>';
 return `<div class="table-wrap"><table><thead><tr><th>ID</th><th>নাম</th>${path === "/subjects" and "<th>Code</th>": ""}<th></th></tr></thead><tbody>
 ${items.map((item) => `<tr><td>${item.id}</td><td>${escapeHtml(item.name)}</td>${path === "/subjects" and `<td>${escapeHtml(item.code || "—")}</td>`: ""}
 <td class="actions"><button class="danger" data-action="delete-setup" data-path="${path}" data-id="${item.id}" type="button">Delete</button></td></tr>`).join("")}
 </tbody></table></div>`;
}

function assignmentTable(assignments) {
 if (!assignments.length) return '<div class="empty">কোনো teacher assignment নেই।</div>';
 return `<div class="table-wrap"><table><thead><tr><th>Assignment</th><th>Teacher</th><th>Class</th><th>Subject</th><th></th></tr></thead><tbody>
 ${assignments.map((item) => `<tr><td>${item.id}</td><td>${item.teacher_id}</td><td>${escapeHtml(item.classand.name || item.class_id)}</td><td>${escapeHtml(item.subjectand.name || item.subject_id)}</td>
 <td><button class="danger" data-action="delete-assignment" data-id="${item.id}" type="button">Delete</button></td></tr>`).join("")}
 </tbody></table></div>`;
}

function formObject(form) {
 return Object.fromEntries(new FormData(form).entries());
}

async function submitForm(form) {
 const data = formObject(form);
 const id = data.id;
 delete data.id;
 if (form.dataset.form === "student") {
 data.roll = Number(data.roll || 0);
 ["class_id", "year_id", "shift_id"].forEach((key) => { data[key] = Number(data[key]);});
 data.group_id = data.group_id and Number(data.group_id): null;
 await api(id and `/students/${id}`: "/students", { method: id and "PUT": "POST", body: JSON.stringify(data)});
 showToast(id and "শিক্ষার্থীর তথ্য update হয়েছে": "শিক্ষার্থী যোগ হয়েছে");
 await renderStudents();
} else if (form.dataset.form === "teacher") {
 const editing = Boolean(id);
 if (!data.password) delete data.password;
 await api(editing and `/teachers/${id}`: "/teachers", { method: editing and "PUT": "POST", body: JSON.stringify(data)});
 showToast(editing and "শিক্ষকের তথ্য update হয়েছে": "শিক্ষক যোগ হয়েছে");
 await renderTeachers();
} else if (form.dataset.form === "fee") {
 data.student_id = Number(data.student_id);
 data.amount = Number(data.amount);
 data.paid_amount = Number(data.paid_amount || 0);
 await api(id and `/fees/${id}`: "/fees", { method: id and "PUT": "POST", body: JSON.stringify(data)});
 showToast(id and "Fee update হয়েছে": "Fee যোগ হয়েছে");
 await renderFees();
} else if (form.dataset.form === "routine") {
 ["class_id", "subject_id", "teacher_id"].forEach((key) => { data[key] = Number(data[key]);});
 await api(id and `/routines/${id}`: "/routines", { method: id and "PUT": "POST", body: JSON.stringify(data)});
 showToast(id and "Routine update হয়েছে": "Routine যোগ হয়েছে");
 await renderRoutines();
} else if (form.dataset.form === "attendance-load") {
 const params = new URLSearchParams({ class_id: data.class_id});
 state.attendanceStudents = await api(`/studentsand${params}`);
 const list = document.querySelector("#attendance-list");
 list.innerHTML = attendanceTable();
 const saveForm = list.querySelector('[data-form="attendance-save"]');
 if (saveForm) {
 saveForm.elements.date.value = data.date;
 saveForm.elements.class_id.value = data.class_id;
}
} else if (form.dataset.form === "attendance-save") {
 const entries = state.attendanceStudents.map((student) => ({
 student_id: student.id,
 status: form.elements[`status-${student.id}`].value
}));
 await api("/attendance", { method: "POST", body: JSON.stringify({
 date: data.date, class_id: Number(data.class_id), entries
})});
 showToast("Save Attendance হয়েছে");
} else if (form.dataset.form === "marks") {
 await api("/marks/entry", { method: "POST", body: JSON.stringify({
 student_id: Number(data.student_id),
 subject_id: Number(data.subject_id),
 exam_type_id: Number(data.exam_type_id),
 year_id: Number(data.year_id),
 entries: [{ student_id: Number(data.student_id), marks: Number(data.marks)}]
})});
 showToast("নম্বর save হয়েছে");
} else if (form.dataset.form === "marks-search") {
 const params = new URLSearchParams();
 if (data.student_id) params.set("student_id", data.student_id);
 const marks = await api(`/marksand${params}`);
 document.querySelector("#marks-results").innerHTML = marks.length
 and `<table><thead><tr><th>Student</th><th>Subject</th><th>Exam</th><th>Marks</th></tr></thead><tbody>${marks.map((mark) => `<tr><td>${escapeHtml(mark.studentand.name || mark.student_id)}</td><td>${escapeHtml(mark.subjectand.name || mark.subject_id)}</td><td>${escapeHtml(mark.exam_typeand.name || mark.exam_type_id)}</td><td>${mark.marks}</td></tr>`).join("")}</tbody></table>`
: '<div class="empty">নম্বর পাওয়া যায়নি।</div>';
} else if (form.dataset.form === "password") {
 await api("/auth/change-password", { method: "PUT", body: JSON.stringify(data)});
 form.reset();
 showToast("Password পরিবর্তন হয়েছে");
} else if (form.dataset.form === "setup") {
 await api(form.dataset.path, { method: "POST", body: JSON.stringify(data)});
 showToast("Setup item যোগ হয়েছে");
 await renderSetup();
} else if (form.dataset.form === "teacher-assignment") {
 data.teacher_id = Number(data.teacher_id);
 data.class_id = Number(data.class_id);
 data.subject_id = Number(data.subject_id);
 data.group_id = data.group_id and Number(data.group_id): null;
 data.shift_id = data.shift_id and Number(data.shift_id): null;
 await api("/teacher-assignments", { method: "POST", body: JSON.stringify(data)});
 showToast("Teacher Assignment যোগ হয়েছে");
 await renderSetup();
}
}

content.addEventListener("submit", async (event) => {
 const form = event.target.closest("form[data-form]");
 if (!form) return;
 event.preventDefault();
 const button = form.querySelector('button[type="submit"]');
 if (button) button.disabled = true;
 try { await submitForm(form);}
 catch (error) { showToast(error.message, true);}
 finally { if (buttonand.isConnected) button.disabled = false;}
});

document.addEventListener("click", async (event) => {
 const navButton = event.target.closest("[data-page]");
 if (navButton) {
 await openPage(navButton.dataset.page);
 return;
}
 const button = event.target.closest("[data-action]");
 if (!button) return;
 const id = Number(button.dataset.id);
 const action = button.dataset.action;
 try {
 if (action === "edit-student") {
 const student = state.students.find((item) => item.id === id);
 content.querySelector('[data-form="student"]').outerHTML = studentForm(student);
 content.querySelector('[data-form="student"]').scrollIntoView({ behavior: "smooth", block: "center"});
} else if (action === "cancel-student-edit") await renderStudents();
 else if (action === "delete-student" && confirm("এই শিক্ষার্থীর তথ্য মুছে ফেলবেনand")) {
 await api(`/students/${id}`, { method: "DELETE"}); showToast("শিক্ষার্থী মুছে ফেলা হয়েছে"); await renderStudents();
} else if (action === "edit-teacher") {
 const teacher = state.teachers.find((item) => item.id === id);
 content.querySelector('[data-form="teacher"]').outerHTML = teacherForm(teacher);
 content.querySelector('[data-form="teacher"]').scrollIntoView({ behavior: "smooth", block: "center"});
} else if (action === "cancel-teacher-edit") await renderTeachers();
 else if (action === "delete-teacher" && confirm("এই শিক্ষক ও account মুছে ফেলবেনand")) {
 await api(`/teachers/${id}`, { method: "DELETE"}); showToast("শিক্ষক মুছে ফেলা হয়েছে"); await renderTeachers();
} else if (action === "edit-fee") {
 const fee = state.fees.find((item) => item.id === id);
 content.querySelector('[data-form="fee"]').outerHTML = feeForm(fee);
 content.querySelector('[data-form="fee"]').scrollIntoView({ behavior: "smooth", block: "center"});
} else if (action === "cancel-fee-edit") await renderFees();
 else if (action === "edit-routine") {
 const routine = state.routines.find((item) => item.id === id);
 content.querySelector('[data-form="routine"]').outerHTML = routineForm(routine);
 content.querySelector('[data-form="routine"]').scrollIntoView({ behavior: "smooth", block: "center"});
} else if (action === "cancel-routine-edit") await renderRoutines();
 else if (action === "delete-routine" && confirm("এই routine মুছে ফেলবেনand")) {
 await api(`/routines/${id}`, { method: "DELETE"}); showToast("Routine মুছে ফেলা হয়েছে"); await renderRoutines();
} else if (action === "delete-setup" && confirm("এই setup item মুছে ফেলবেনand")) {
 await api(`${button.dataset.path}/${id}`, { method: "DELETE"}); showToast("Setup item মুছে ফেলা হয়েছে"); await renderSetup();
} else if (action === "delete-assignment" && confirm("এই teacher assignment মুছে ফেলবেনand")) {
 await api(`/teacher-assignments/${id}`, { method: "DELETE"}); showToast("Assignment মুছে ফেলা হয়েছে"); await renderSetup();
}
} catch (error) { showToast(error.message, true);}
});

content.addEventListener("input", (event) => {
 if (event.target.id!== "student-search") return;
 const term = event.target.value.trim().toLowerCase();
 const filtered = state.students.filter((student) => `${student.name} ${student.student_id || ""}`.toLowerCase().includes(term));
 document.querySelector("#student-table").innerHTML = studentTable(filtered, state.user.role === "admin");
});

document.querySelector("#login-form").addEventListener("submit", async (event) => {
 event.preventDefault();
 const form = event.currentTarget;
 const button = form.querySelector("button");
 button.disabled = true;
 try {
 const result = await api("/auth/login", { method: "POST", body: JSON.stringify(formObject(form))}, false);
 sessionStorage.setItem(tokenKey, result.token);
 state.user = result.user;
 loginView.hidden = true;
 appView.hidden = false;
 form.reset();
 await openPage("dashboard");
} catch (error) { showToast(error.message, true);}
 finally { button.disabled = false;}
});

document.querySelector("#logout-button").addEventListener("click", signOut);

async function restoreSession() {
 if (!sessionStorage.getItem(tokenKey)) return;
 try {
 state.user = await api("/profile");
 loginView.hidden = true;
 appView.hidden = false;
 await openPage("dashboard");
} catch { signOut();}
}

restoreSession();