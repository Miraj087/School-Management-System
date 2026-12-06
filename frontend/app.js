const tokenKey = "schooldesk-token";
const content = document.querySelector("#content");
const loginView = document.querySelector("#login-view");
const appView = document.querySelector("#app-view");
const state = {
  user: null,
  page: "dashboard",
  students: [],
  studentSetup: { classes: [], years: [], groups: [], shifts: [] },
  teachers: [],
  fees: [],
  routines: [],
  routineOptions: { classes: [], subjects: [], teachers: [] }
};
let attendanceStudents = [];
let marksAssignments = [];
let marksStudents = [];
let marksSubjects = [];
let toastTimer;

const pageInfo = {
  dashboard: { title: "Dashboard", icon: "⌂", roles: ["admin", "teacher", "accountant", "student"] },
  setup: { title: "Setup & Assignments", icon: "⚙", roles: ["admin"] },
  students: { title: "Students", icon: "◉", roles: ["admin", "teacher", "accountant"] },
  teachers: { title: "Teachers", icon: "♙", roles: ["admin", "teacher"] },
  fees: { title: "Fee Management", icon: "৳", roles: ["admin", "accountant"] },
  routines: { title: "Class Routines", icon: "▦", roles: ["admin", "teacher", "accountant"] },
  attendance: { title: "Attendance", icon: "✓", roles: ["admin", "teacher"] },
  marks: { title: "Marks", icon: "▤", roles: ["admin", "teacher"] },
  password: { title: "Change Password", icon: "⚙", roles: ["admin", "teacher", "accountant", "student"] }
};

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, (char) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
  })[char]);
}

function localDateString(date = new Date()) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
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
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (useAuth) {
    const token = sessionStorage.getItem(tokenKey);
    if (token) headers.set("Authorization", `Bearer ${token}`);
  }
  const response = await fetch(`/api${path}`, { ...options, headers });
  const text = await response.text();
  let data = null;
  if (text) {
    try { data = JSON.parse(text); } catch { data = { error: text }; }
  }
  if (response.status === 401 && useAuth) signOut();
  if (!response.ok) throw new Error(data?.error || `Request failed (${response.status})`);
  return data;
}

function heading(page, description) {
  return `<div class="page-heading"><div><h1>${pageInfo[page].title}</h1><p>${description}</p></div></div>`;
}

function renderNavigation() {
  const nav = document.querySelector("#navigation");
  nav.innerHTML = Object.entries(pageInfo)
    .filter(([, info]) => info.roles.includes(state.user.role))
    .map(([key, info]) => `<button class="nav-button ${state.page === key ? "active" : ""}" type="button" data-page="${key}">
      <span class="nav-icon" aria-hidden="true">${info.icon}</span>${info.title}</button>`)
    .join("");
  document.querySelector("#account-label").textContent = `${state.user.name} · ${state.user.role}`;
}

async function openPage(page) {
  if (!pageInfo[page]?.roles.includes(state.user.role)) return;
  state.page = page;
  renderNavigation();
  content.innerHTML = `${heading(page, "Loading...")}<div class="card empty">Loading...</div>`;
  try {
    if (page === "dashboard") await renderDashboard();
    else if (page === "students") await renderStudents();
    else if (page === "teachers") await renderTeachers();
    else if (page === "fees") await renderFees();
    else if (page === "routines") await renderRoutines();
    else if (page === "attendance") await renderAttendance();
    else if (page === "marks") await renderMarks();
    else if (page === "password") renderPasswordForm();
    else if (page === "setup") await renderSetup();
  } catch (error) {
    content.innerHTML = `${heading(page, "Information could not be loaded")}<div class="card error-text">${escapeHtml(error.message)}</div>`;
  }
}

async function renderDashboard() {
  if (state.user.role === "student") {
    await renderStudentDashboard();
    return;
  }
  const [students, routines] = await Promise.all([api("/students"), api("/routines")]);
  let thirdStat;
  if (state.user.role === "admin") {
    const teachers = await api("/teachers");
    thirdStat = { icon: "👩‍🏫", label: "Teachers", value: teachers.length, detail: "Teaching staff" };
  } else if (state.user.role === "teacher") {
    const teacher = await api("/teachers/me");
    const assignments = teacher.assignments || [];
    thirdStat = { icon: "📚", label: "My Assignments", value: assignments.length, detail: "Classes and subjects" };
  } else {
    const fees = await api("/fees");
    thirdStat = { icon: "💳", label: "Fee Records", value: fees.length, detail: "Student fee entries" };
  }
  const quickActions = [
    { page: "students", icon: "🎓", detail: "Student records and classes" },
    { page: "attendance", icon: "✅", detail: "Daily attendance" },
    { page: "marks", icon: "📝", detail: "Results and marks" },
    { page: "routines", icon: "📅", detail: "Class schedules" },
    { page: "fees", icon: "💳", detail: "Payments and dues" },
    { page: "setup", icon: "⚙️", detail: "School settings" }
  ].filter(action => pageInfo[action.page].roles.includes(state.user.role));

  content.innerHTML = `${heading("dashboard", "Overview of your school information")}
    <section class="dashboard-hero">
      <div class="hero-copy">
        <span class="hero-kicker">YOUR SCHOOL, AT A GLANCE</span>
        <h2>Welcome back, ${escapeHtml(state.user.name)}!</h2>
        <p>Keep your school day organized from one simple workspace.</p>
        <span class="hero-chip"><span class="online-dot"></span> School workspace</span>
      </div>
      <div class="hero-art" aria-hidden="true">
        <span class="hero-orbit"></span><span class="hero-book">📚</span>
        <span class="hero-cap">🎓</span><span class="hero-star">✦</span>
      </div>
    </section>
    <div class="stats">
      ${dashboardStat("🎓", "Total Students", students.length, "Student records")}
      ${dashboardStat("📅", "Weekly Routines", routines.length, "Scheduled classes")}
      ${dashboardStat(thirdStat.icon, thirdStat.label, thirdStat.value, thirdStat.detail)}
    </div>
    <section class="quick-section">
      <div class="section-heading">
        <div><span class="section-kicker">JUMP RIGHT IN</span><h2>Quick access</h2></div>
        <p>Open the tools you use most.</p>
      </div>
      <div class="quick-grid">${quickActions.map(action => `
        <button class="quick-card" type="button" data-page="${action.page}">
          <span class="quick-icon" aria-hidden="true">${action.icon}</span>
          <span class="quick-copy"><strong>${pageInfo[action.page].title}</strong><small>${action.detail}</small></span>
          <span class="quick-arrow" aria-hidden="true">→</span>
        </button>`).join("")}
      </div>
    </section>`;
}

function dashboardStat(icon, label, value, detail) {
  return `<section class="stat-card">
    <span class="stat-icon" aria-hidden="true">${icon}</span>
    <div class="stat-copy"><span>${escapeHtml(label)}</span><strong>${escapeHtml(value)}</strong><small>${escapeHtml(detail)}</small></div>
  </section>`;
}

async function renderStudentDashboard() {
  const [student, marks, attendance, fees, routines] = await Promise.all([
    api("/student/me"), api("/student/marks"), api("/student/attendance"),
    api("/student/fees"), api("/student/routines")
  ]);
  content.innerHTML = `${heading("dashboard", "Your profile, results, attendance, fees, and routines")}
    <section class="dashboard-hero student-hero">
      <div class="hero-copy">
        <span class="hero-kicker">STUDENT PORTAL</span>
        <h2>Welcome, ${escapeHtml(student.name)}!</h2>
        <p>Here is your learning overview. Keep up the great work.</p>
        <div class="hero-tags">
          <span>Class ${escapeHtml(student.class?.name || student.class_id)}</span>
          <span>Year ${escapeHtml(student.year?.name || student.year_id)}</span>
          <span>ID ${escapeHtml(student.student_id || "—")}</span>
        </div>
      </div>
      <div class="hero-art" aria-hidden="true"><span class="hero-orbit"></span><span class="hero-cap">🎓</span><span class="hero-star">✦</span></div>
    </section>
    <div class="stats student-stats">
      ${dashboardStat("📝", "Marks", marks.length, "Published results")}
      ${dashboardStat("✅", "Attendance", attendance.length, "Attendance records")}
      ${dashboardStat("💳", "Fees", fees.length, "Fee records")}
      ${dashboardStat("📅", "Routines", routines.length, "Scheduled classes")}
    </div>
    <section class="card"><h2 class="card-title">My Marks</h2>${marks.length
      ? `<div class="table-wrap"><table><thead><tr><th>Subject</th><th>Exam</th><th>Year</th><th>Marks</th></tr></thead><tbody>${marks.map(mark => `<tr><td>${escapeHtml(mark.subject?.name || mark.subject_id)}</td><td>${escapeHtml(mark.exam_type?.name || mark.exam_type_id)}</td><td>${mark.year_id}</td><td>${mark.marks}</td></tr>`).join("")}</tbody></table></div>`
      : '<div class="empty">No marks have been published.</div>'}</section>
    <section class="card"><h2 class="card-title">My Attendance</h2>${attendance.length
      ? `<div class="table-wrap"><table><thead><tr><th>Date</th><th>Class</th><th>Status</th></tr></thead><tbody>${attendance.map(item => `<tr><td>${escapeHtml(item.date)}</td><td>${escapeHtml(item.class?.name || item.class_id)}</td><td>${escapeHtml(item.status)}</td></tr>`).join("")}</tbody></table></div>`
      : '<div class="empty">No attendance information is available.</div>'}</section>
    <section class="card"><h2 class="card-title">My Fees</h2>${fees.length
      ? `<div class="table-wrap"><table><thead><tr><th>Fee</th><th>Period</th><th>Total</th><th>Paid</th><th>Due</th><th>Status</th></tr></thead><tbody>${fees.map(fee => `<tr><td>${escapeHtml(fee.title)}</td><td>${escapeHtml(fee.period)}</td><td>${fee.amount}</td><td>${fee.paid_amount}</td><td>${fee.due_amount}</td><td>${escapeHtml(fee.status)}</td></tr>`).join("")}</tbody></table></div>`
      : '<div class="empty">No fee information is available.</div>'}</section>
    <section class="card"><h2 class="card-title">My Class Routine</h2>${routines.length
      ? `<div class="table-wrap"><table><thead><tr><th>Day</th><th>Time</th><th>Subject</th><th>Teacher</th></tr></thead><tbody>${routines.map(item => `<tr><td>${escapeHtml(item.day)}</td><td>${escapeHtml(item.start_time)}-${escapeHtml(item.end_time)}</td><td>${escapeHtml(item.subject?.name || item.subject_id)}</td><td>${escapeHtml(item.teacher?.user?.name || item.teacher_id)}</td></tr>`).join("")}</tbody></table></div>`
      : '<div class="empty">No class routine is available.</div>'}</section>`;
}

async function renderStudents() {
  const canEdit = state.user.role === "admin";
  const [students, setup] = await Promise.all([
    api("/students"),
    canEdit ? Promise.all(["/classes", "/years", "/groups", "/shifts"].map(path => api(path))) : Promise.resolve(null)
  ]);
  state.students = students;
  if (setup) {
    [state.studentSetup.classes, state.studentSetup.years, state.studentSetup.groups, state.studentSetup.shifts] = setup;
  }
  content.innerHTML = `${heading("students", "Search, add, and manage students")}
    ${canEdit ? studentForm() : ""}
    <section class="card"><div class="page-heading"><div><h2 class="card-title">Student List</h2></div>
      <label>Search<input id="student-search" type="search" placeholder="Search by name"></label></div>
      <div id="student-table" class="table-wrap">${studentTable(students, canEdit)}</div>
    </section>`;
}

function studentForm(student = null) {
  const editing = Boolean(student);
  const options = (items, selected, placeholder) => `<option value="">${placeholder}</option>${items.map(item =>
    `<option value="${item.id}" ${item.id === selected ? "selected" : ""}>${escapeHtml(item.name)}</option>`).join("")}`;
  const bloodGroups = ["A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"];
  return `<section class="card"><h2 class="card-title">${editing ? "Edit Student" : "New Student"}</h2>
    <form class="form-grid" data-form="student">
      <input name="id" type="hidden" value="${student?.id || ""}">
      <label>Name<input name="name" required value="${escapeHtml(student?.name)}"></label>
      <label>Student ID<input name="student_id" value="${escapeHtml(student?.student_id)}"></label>
      <label>Roll<input name="roll" type="number" value="${student?.roll || ""}"></label>
      <label>Date of Birth<input name="dob" type="date" max="${localDateString()}" value="${escapeHtml(student?.dob)}"></label>
      <label>Father Name<input name="father_name" value="${escapeHtml(student?.father_name)}"></label>
      <label>Mother Name<input name="mother_name" value="${escapeHtml(student?.mother_name)}"></label>
      <label>Guardian Blood Group<select name="guardian_blood_group">
        <option value="">Select blood group</option>
        ${bloodGroups.map(group => `<option value="${group}" ${student?.guardian_blood_group === group ? "selected" : ""}>${group}</option>`).join("")}
      </select></label>
      <label>Class<select name="class_id" required>${options(state.studentSetup.classes, student?.class_id, "Select class")}</select></label>
      <label>Academic Year<select name="year_id" required>${options(state.studentSetup.years, student?.year_id, "Select year")}</select></label>
      <label>Group<select name="group_id">${options(state.studentSetup.groups, student?.group_id, "Select group")}</select></label>
      <label>Shift<select name="shift_id" required>${options(state.studentSetup.shifts, student?.shift_id, "Select shift")}</select></label>
      <label>Mobile<input name="mobile" value="${escapeHtml(student?.mobile)}"></label>
      <label>Address<input name="address" value="${escapeHtml(student?.address)}"></label>
      <label>Status<select name="status"><option value="active" ${student?.status !== "inactive" ? "selected" : ""}>Active</option><option value="inactive" ${student?.status === "inactive" ? "selected" : ""}>Inactive</option></select></label>
      <label>Login Password<input name="password" type="password" minlength="8" autocomplete="new-password"></label>
      <div class="form-actions"><button class="primary" type="submit">${editing ? "Update" : "Add Student"}</button>${editing ? '<button type="button" data-action="cancel-student-edit">Cancel</button>' : ""}</div>
    </form></section>`;
}

function studentTable(students, canEdit) {
  if (!students.length) return '<div class="empty">No students found.</div>';
  return `<table><thead><tr><th>ID</th><th>Name</th><th>Student ID / Roll</th><th>Class</th><th>Year</th><th>Mobile</th>${canEdit ? "<th>Action</th>" : ""}</tr></thead><tbody>
    ${students.map(student => `<tr><td>${student.id}</td><td>${escapeHtml(student.name)}</td><td>${escapeHtml(student.student_id || "—")} / ${student.roll || "—"}</td>
      <td>${escapeHtml(student.class?.name || student.class_id)}</td><td>${escapeHtml(student.year?.name || student.year_id)}</td><td>${escapeHtml(student.mobile || "—")}</td>
      ${canEdit ? `<td class="actions"><button type="button" data-action="edit-student" data-id="${student.id}">Edit</button><button class="danger" type="button" data-action="delete-student" data-id="${student.id}">Delete</button></td>` : ""}</tr>`).join("")}</tbody></table>`;
}

async function renderTeachers() {
  if (state.user.role === "teacher") {
    const teacher = await api("/teachers/me");
    const assignments = teacher.assignments || [];
    content.innerHTML = `${heading("teachers", "Your teacher profile")}
      <section class="card"><h2 class="card-title">${escapeHtml(teacher.user?.name)}</h2>
        <p>Email: ${escapeHtml(teacher.user?.email)}</p><p>Employee ID: ${escapeHtml(teacher.employee_id || "—")}</p>
        <p>Department: ${escapeHtml(teacher.department || "—")}</p><p>Designation: ${escapeHtml(teacher.designation || "—")}</p>
        <p>Phone: ${escapeHtml(teacher.phone || "—")}</p></section>
      <section class="card"><h2 class="card-title">My Teaching Assignments</h2>
      ${assignments.length ? `<div class="table-wrap"><table><thead><tr><th>Class</th><th>Subject</th><th>Group</th><th>Shift</th></tr></thead><tbody>
        ${assignments.map(item => `<tr><td>${escapeHtml(item.class?.name || item.class_id)}</td><td>${escapeHtml(item.subject?.name || item.subject_id)}</td>
          <td>${escapeHtml(item.group?.name || "All groups")}</td><td>${escapeHtml(item.shift?.name || "All shifts")}</td></tr>`).join("")}
      </tbody></table></div>` : '<div class="empty">No classes or subjects are assigned yet. Ask an admin to add your teaching assignments.</div>'}
      </section>`;
    return;
  }
  const teachers = await api("/teachers");
  state.teachers = teachers;
  content.innerHTML = `${heading("teachers", "Manage teacher profiles")}
    ${teacherForm()}<section class="card"><h2 class="card-title">Teacher List</h2>
      <div class="table-wrap">${teachers.length ? `<table><thead><tr><th>ID</th><th>Name</th><th>Email</th><th>Employee ID</th><th>Department</th><th>Action</th></tr></thead><tbody>${teachers.map(teacher => `<tr><td>${teacher.id}</td><td>${escapeHtml(teacher.user?.name)}</td><td>${escapeHtml(teacher.user?.email)}</td><td>${escapeHtml(teacher.employee_id || "—")}</td><td>${escapeHtml(teacher.department || "—")}</td><td class="actions"><button data-action="edit-teacher" data-id="${teacher.id}" type="button">Edit</button><button class="danger" data-action="delete-teacher" data-id="${teacher.id}" type="button">Delete</button></td></tr>`).join("")}</tbody></table>` : '<div class="empty">No teachers found.</div>'}</div>
    </section>`;
}

function teacherForm(teacher = null) {
  const editing = Boolean(teacher);
  return `<section class="card"><h2 class="card-title">${editing ? "Edit Teacher" : "New Teacher"}</h2>
    <form class="form-grid" data-form="teacher" autocomplete="off">
      <input name="id" type="hidden" value="${teacher?.id || ""}">
      <label>Name<input name="name" required value="${escapeHtml(teacher?.user?.name)}"></label>
      <label>Email<input name="email" type="email" autocomplete="off" required value="${escapeHtml(teacher?.user?.email)}"></label>
      ${editing ? "" : '<label>Temporary Password<input name="password" type="password" minlength="8" autocomplete="new-password" required></label>'}
      <label>Employee ID<input name="employee_id" value="${escapeHtml(teacher?.employee_id)}"></label>
      <label>Phone<input name="phone" value="${escapeHtml(teacher?.phone)}"></label>
      <label>Department<input name="department" value="${escapeHtml(teacher?.department)}"></label>
      <label>Designation<input name="designation" value="${escapeHtml(teacher?.designation)}"></label>
      <div class="form-actions"><button class="primary" type="submit">${editing ? "Update" : "Add Teacher"}</button>${editing ? '<button type="button" data-action="cancel-teacher-edit">Cancel</button>' : ""}</div>
    </form></section>`;
}

async function renderFees() {
  const [fees, classes] = await Promise.all([api("/fees"), api("/classes")]);
  state.fees = fees;
  content.innerHTML = `${heading("fees", "Fee records and payment status")}
    ${feeForm(null, classes)}<section class="card"><h2 class="card-title">Fee List</h2>
      <div class="table-wrap">${fees.length ? `<table><thead><tr><th>Student ID / Name</th><th>Fee</th><th>Period</th><th>Total</th><th>Paid</th><th>Due</th><th>Status</th><th>Action</th></tr></thead><tbody>${fees.map(fee => `<tr><td>${escapeHtml(feeStudentLabel(fee))}</td><td>${escapeHtml(fee.title)}</td><td>${escapeHtml(fee.period)}</td><td>${fee.amount}</td><td>${fee.paid_amount}</td><td>${fee.due_amount}</td><td><span class="badge ${escapeHtml(fee.status)}">${escapeHtml(fee.status)}</span></td><td><button type="button" data-action="edit-fee" data-id="${fee.id}">Edit</button></td></tr>`).join("")}</tbody></table>` : '<div class="empty">No fee records found.</div>'}</div>
    </section>`;
}

function feeForm(fee = null, classes = []) {
  const editing = Boolean(fee);
  const classOptions = `<option value="" selected disabled>${classes.length ? "Select class" : "No classes found"}</option>${classes.map(item =>
    `<option value="${item.id}">${escapeHtml(item.name)}</option>`
  ).join("")}`;
  const studentField = editing
    ? `<label>Student<input value="${escapeHtml(feeStudentLabel(fee))}" readonly><input name="student_id" type="hidden" value="${fee.student_id}"></label>`
    : `<label>Class<select name="class_id" required ${classes.length ? "" : "disabled"}>${classOptions}</select></label>
      <label>Student<select name="student_id" required disabled><option value="" selected disabled>Select class first</option></select></label>`;
  return `<section class="card"><h2 class="card-title">${editing ? "Edit Fee" : "New Fee"}</h2>
    <form class="form-grid" data-form="fee">
      <input name="id" type="hidden" value="${fee?.id || ""}">
      ${editing ? "" : '<p class="muted">Choose a class first, then select the student by ID and name.</p>'}
      ${studentField}
      <label>Fee Title<input name="title" required value="${escapeHtml(fee?.title)}"></label>
      <label>Period<input name="period" placeholder="2026-01" required value="${escapeHtml(fee?.period)}"></label>
      <label>Total Amount<input name="amount" type="number" min="0.01" step="0.01" required value="${fee?.amount ?? ""}"></label>
      <label>Paid Amount<input name="paid_amount" type="number" min="0" step="0.01" value="${fee?.paid_amount ?? 0}"></label>
      <div class="form-actions"><button class="primary" type="submit">${editing ? "Update Fee" : "Add Fee"}</button>${editing ? '<button type="button" data-action="cancel-fee-edit">Cancel</button>' : ""}</div>
    </form></section>`;
}

function feeStudentLabel(fee) {
  const student = fee.student;
  return student
    ? `${student.student_id || `Record ${student.id}`} · ${student.name}`
    : `Record ${fee.student_id}`;
}

function feeStudentOptions(students, placeholder) {
  return `<option value="" selected disabled>${escapeHtml(placeholder)}</option>${students.map(student => {
    const studentID = student.student_id || `Record ${student.id}`;
    const roll = student.roll ? ` · Roll ${student.roll}` : "";
    return `<option value="${student.id}">${escapeHtml(`${studentID} · ${student.name}${roll}`)}</option>`;
  }).join("")}`;
}

async function loadFeeStudents(form, classID) {
  const studentSelect = form.elements.student_id;
  studentSelect.disabled = true;
  studentSelect.innerHTML = '<option value="" selected disabled>Loading students...</option>';

  const params = new URLSearchParams({ class_id: classID });
  const students = await api(`/students?${params}`);
  if (!form.isConnected || form.elements.class_id.value !== String(classID)) return;
  studentSelect.innerHTML = feeStudentOptions(
    students,
    students.length ? "Select student" : "No students in this class"
  );
  studentSelect.disabled = students.length === 0;
}

async function renderRoutines() {
  const [routines, options] = await Promise.all([
    api("/routines"),
    state.user.role === "admin"
      ? Promise.all([api("/classes"), api("/subjects"), api("/teachers")])
      : Promise.resolve(null)
  ]);
  state.routines = routines;
  if (options) {
    state.routineOptions = {
      classes: options[0],
      subjects: options[1],
      teachers: options[2]
    };
  }
  content.innerHTML = `${heading("routines", "Weekly class schedule")}
    ${state.user.role === "admin" ? routineForm(null, state.routineOptions) : ""}
    <section class="card"><h2 class="card-title">Routine List</h2>
      <div class="table-wrap">${routines.length ? `<table><thead><tr><th>Day</th><th>Time</th><th>Class</th><th>Subject</th><th>Teacher</th>${state.user.role === "admin" ? "<th>Action</th>" : ""}</tr></thead><tbody>${routines.map(item => `<tr><td>${escapeHtml(item.day)}</td><td>${escapeHtml(item.start_time)}-${escapeHtml(item.end_time)}</td><td>${escapeHtml(item.class?.name || item.class_id)}</td><td>${escapeHtml(item.subject?.name || item.subject_id)}</td><td>${escapeHtml(item.teacher?.user?.name || item.teacher_id)}</td>${state.user.role === "admin" ? `<td><button data-action="edit-routine" data-id="${item.id}" type="button">Edit</button><button class="danger" data-action="delete-routine" data-id="${item.id}" type="button">Delete</button></td>` : ""}</tr>`).join("")}</tbody></table>` : '<div class="empty">No routines found.</div>'}</div>
    </section>`;
}

function routineForm(routine = null, options = state.routineOptions) {
  const editing = Boolean(routine);
  const days = ["monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"];
  const selectOptions = (items, selectedId, labelFor) => {
    const hasSelection = items.some(item => item.id === Number(selectedId));
    return `<option value="" disabled ${hasSelection ? "" : "selected"}>Select...</option>${items.map(item =>
      `<option value="${item.id}" ${item.id === Number(selectedId) ? "selected" : ""}>${escapeHtml(labelFor(item))}</option>`
    ).join("")}`;
  };
  return `<section class="card"><h2 class="card-title">${editing ? "Edit Routine" : "New Routine"}</h2>
    <form class="form-grid" data-form="routine">
      <input name="id" type="hidden" value="${routine?.id || ""}">
      <label>Class<select name="class_id" required>${selectOptions(options.classes, routine?.class_id, item => item.name)}</select></label>
      <label>Subject<select name="subject_id" required>${selectOptions(options.subjects, routine?.subject_id, item => item.code ? `${item.name} (${item.code})` : item.name)}</select></label>
      <label>Teacher<select name="teacher_id" required>${selectOptions(options.teachers, routine?.teacher_id, item => item.employee_id ? `${item.user?.name} (${item.employee_id})` : item.user?.name || `Teacher ${item.id}`)}</select></label>
      <label>Day<select name="day" required>${days.map(day => `<option value="${day}" ${routine?.day === day ? "selected" : ""}>${day}</option>`).join("")}</select></label>
      <label>Start Time<input name="start_time" type="time" required value="${escapeHtml(routine?.start_time || "")}"></label>
      <label>End Time<input name="end_time" type="time" required value="${escapeHtml(routine?.end_time || "")}"></label>
      <div class="form-actions"><button class="primary" type="submit">${editing ? "Update" : "Add Routine"}</button>${editing ? '<button type="button" data-action="cancel-routine-edit">Cancel</button>' : ""}</div>
    </form></section>`;
}

async function renderAttendance() {
  const classes = await api("/classes");
  content.innerHTML = `${heading("attendance", "Take daily attendance")}
    <section class="card"><form class="form-grid" data-form="attendance-load">
      <label>Date<input name="date" type="date" required value="${localDateString()}"></label>
      <label>Class<select name="class_id" required>
        <option value="" selected disabled>Select class</option>
        ${classes.map(item => `<option value="${item.id}">${escapeHtml(item.name)}</option>`).join("")}
      </select></label>
      <div class="form-actions"><button class="primary" type="submit">Load Students</button></div>
    </form></section><div id="attendance-list"></div>`;
}

async function renderMarks() {
  let entryForm = "";
  let searchForm = "";
  marksSubjects = [];
  marksAssignments = [];
  if (state.user.role === "teacher") {
    const [examTypes, years] = await Promise.all([
      api("/exam-types"),
      api("/years")
    ]);
    marksAssignments = await api("/teacher-assignments/me");
    const classes = Array.from(new Map(marksAssignments
      .filter(assignment => assignment.class)
      .map(assignment => [assignment.class_id, assignment.class])).values());
    marksSubjects = Array.from(new Map(marksAssignments
      .filter(assignment => assignment.subject)
      .map(assignment => [assignment.subject_id, assignment.subject])).values());
    const options = (items, placeholder) => `<option value="" selected disabled>${escapeHtml(placeholder)}</option>${items.map(item =>
      `<option value="${item.id}">${escapeHtml(item.name)}</option>`
    ).join("")}`;
    entryForm = `<section class="card"><form class="form-grid" data-form="marks">
      <p class="muted">Choose an assigned class and student. The subject list is limited to your assignments for that student.</p>
      <label>Class<select name="class_id" required>${options(classes, classes.length ? "Select class" : "No assigned classes")}</select></label>
      <label>Student ID<select name="student_id" required disabled>${options([], "Select class first")}</select></label>
      <label>Subject<select name="subject_id" required disabled>${options([], "Select student first")}</select></label>
      <label>Exam Type<select name="exam_type_id" required>${options(examTypes, "Select exam type")}</select></label>
      <label>Academic Year<select name="year_id" required>${options(years, "Select year")}</select></label>
      <label>Marks<input name="marks" type="number" min="0" max="100" step="0.01" required></label>
      <div class="form-actions"><button class="primary" type="submit">Save Marks</button></div>
    </form></section>`;
    searchForm = `<label>Student ID<input name="student_id" type="text" autocomplete="off"></label>`;
  } else {
    const classes = await api("/classes");
    searchForm = `<label>Class<select name="class_id" required>
        <option value="" selected disabled>${classes.length ? "Select class" : "No classes found"}</option>
        ${classes.map(item => `<option value="${item.id}">${escapeHtml(item.name)}</option>`).join("")}
      </select></label>
      <label>Student ID<select name="student_id" required disabled>
        <option value="" selected disabled>Select class first</option>
      </select></label>`;
  }
  content.innerHTML = `${heading("marks", state.user.role === "teacher" ? "Enter and search student marks" : "Search student marks")}
    ${entryForm}
    <section class="card"><h2 class="card-title">Search Marks</h2><form class="inline-form" data-form="marks-search">
      ${searchForm}<button type="submit">Search</button>
    </form><div id="marks-results"></div></section>`;
}

function markStudentOptions(students, placeholder) {
  return `<option value="" selected disabled>${escapeHtml(placeholder)}</option>${students.map(student => {
    const displayedID = student.student_id || `Record ${student.id}`;
    const roll = student.roll ? ` · Roll ${student.roll}` : "";
    return `<option value="${student.id}" data-student-code="${escapeHtml(student.student_id || "")}">${escapeHtml(displayedID)} · ${escapeHtml(student.name)}${roll}</option>`;
  }).join("")}`;
}

async function loadMarksStudents(form, classID) {
  const studentSelect = form.elements.student_id;
  const subjectSelect = form.elements.subject_id;
  studentSelect.disabled = true;
  subjectSelect.disabled = true;
  studentSelect.innerHTML = '<option value="" selected disabled>Loading students...</option>';
  subjectSelect.innerHTML = '<option value="" selected disabled>Select student first</option>';

  const params = new URLSearchParams({ class_id: classID });
  marksStudents = await api(`/students?${params}`);
  studentSelect.innerHTML = markStudentOptions(marksStudents, marksStudents.length ? "Select student" : "No students in this class");
  studentSelect.disabled = marksStudents.length === 0;
}

async function loadMarksSearchStudents(form, classID) {
  const studentSelect = form.elements.student_id;
  studentSelect.disabled = true;
  studentSelect.innerHTML = '<option value="" selected disabled>Loading students...</option>';

  const params = new URLSearchParams({ class_id: classID });
  const students = await api(`/students?${params}`);
  studentSelect.innerHTML = markStudentOptions(students, students.length ? "Select student" : "No students in this class");
  studentSelect.disabled = students.length === 0;
}

function updateMarksSubjects(form) {
  const classID = Number(form.elements.class_id.value);
  const studentID = Number(form.elements.student_id.value);
  const student = marksStudents.find(item => item.id === studentID);
  const subjectSelect = form.elements.subject_id;
  if (!student) {
    subjectSelect.innerHTML = '<option value="" selected disabled>Select student first</option>';
    subjectSelect.disabled = true;
    return;
  }

  const assignments = state.user.role === "admin"
    ? null
    : marksAssignments.filter(assignment =>
      assignment.class_id === classID &&
      (!assignment.group_id || assignment.group_id === student.group_id) &&
      (!assignment.shift_id || assignment.shift_id === student.shift_id));
  const allowedSubjectIDs = assignments && new Set(assignments.map(assignment => assignment.subject_id));
  const subjects = assignments
    ? marksSubjects.filter(subject => allowedSubjectIDs.has(subject.id))
    : marksSubjects;
  subjectSelect.innerHTML = `<option value="" selected disabled>${subjects.length ? "Select subject" : "No assigned subjects for this student"}</option>${subjects.map(subject =>
    `<option value="${subject.id}">${escapeHtml(subject.name)}</option>`
  ).join("")}`;
  subjectSelect.disabled = subjects.length === 0;
}

function renderPasswordForm() {
  content.innerHTML = `${heading("password", "Change your account password")}
    <section class="card"><form class="form-grid" data-form="password">
      <label>Current Password<input name="old_password" type="password" required></label>
      <label>New Password<input name="new_password" type="password" minlength="8" required></label>
      <div class="form-actions"><button class="primary" type="submit">Change Password</button></div>
    </form></section>`;
}

async function renderSetup() {
  const setupTypes = [
    { path: "/classes", label: "Class", nameLabel: "Class" },
    { path: "/years", label: "Academic Year" },
    { path: "/groups", label: "Group" },
    { path: "/shifts", label: "Shift" },
    { path: "/exam-types", label: "Exam Type" },
    { path: "/subjects", label: "Subject", code: true }
  ];
  const [values, assignments, teachers] = await Promise.all([
    Promise.all(setupTypes.map(item => api(item.path))),
    api("/teacher-assignments"),
    api("/teachers")
  ]);
  const lists = Object.fromEntries(setupTypes.map((item, index) => [item.path, values[index]]));
  const teacherById = new Map(teachers.map(teacher => [teacher.id, teacher]));
  const selectOptions = (items, placeholder) => `<option value="" selected disabled>${placeholder}</option>${items.map(item =>
    `<option value="${item.id}">${escapeHtml(item.name)}</option>`
  ).join("")}`;
  const optionalSelectOptions = (items, label) => `<option value="">All ${label.toLowerCase()}s</option>${items.map(item =>
    `<option value="${item.id}">${escapeHtml(item.name)}</option>`
  ).join("")}`;
  content.innerHTML = `${heading("setup", "Create classes, subjects, and teacher assignments")}
    ${setupTypes.map(item => `<section class="card"><h2 class="card-title">${item.label}</h2>
      <form class="inline-form" data-form="setup" data-path="${item.path}">
        <label>${item.nameLabel || "Name"}<input name="name" required></label>${item.code ? '<label>Code<input name="code"></label>' : ""}
        <button class="primary" type="submit">Add</button>
      </form><div class="table-wrap">${lists[item.path].length ? `<table><thead><tr><th>ID</th><th>${item.nameLabel || "Name"}</th>${item.code ? "<th>Code</th>" : ""}<th>Action</th></tr></thead><tbody>${lists[item.path].map(entry => `<tr><td>${entry.id}</td><td>${escapeHtml(entry.name)}</td>${item.code ? `<td>${escapeHtml(entry.code || "—")}</td>` : ""}<td><button class="danger" type="button" data-action="delete-setup" data-path="${item.path}" data-id="${entry.id}">Delete</button></td></tr>`).join("")}</tbody></table>` : '<div class="empty">No items found.</div>'}</div>
    </section>`).join("")}
    <section class="card"><h2 class="card-title">Teacher Assignment</h2>
      <form class="form-grid" data-form="teacher-assignment">
        <label>Teacher<select name="teacher_id" required>${selectOptions(teachers.map(teacher => ({ id: teacher.id, name: teacher.user?.name || `Teacher ${teacher.id}` })), "Select teacher")}</select></label>
        <label>Class<select name="class_id" required>${selectOptions(lists["/classes"], "Select class")}</select></label>
        <label>Subject<select name="subject_id" required>${selectOptions(lists["/subjects"], "Select subject")}</select></label>
        <label>Group (optional)<select name="group_id">${optionalSelectOptions(lists["/groups"], "group")}</select></label>
        <label>Shift (optional)<select name="shift_id">${optionalSelectOptions(lists["/shifts"], "shift")}</select></label>
        <div class="form-actions"><button class="primary" type="submit">Assign</button></div>
      </form>
      <div class="table-wrap">${assignments.length ? `<table><thead><tr><th>Teacher</th><th>Class</th><th>Subject</th><th>Group</th><th>Shift</th><th>Action</th></tr></thead><tbody>${assignments.map(item => `<tr><td>${escapeHtml(teacherById.get(item.teacher_id)?.user?.name || item.teacher_id)}</td><td>${escapeHtml(item.class?.name || item.class_id)}</td><td>${escapeHtml(item.subject?.name || item.subject_id)}</td><td>${escapeHtml(item.group?.name || "All groups")}</td><td>${escapeHtml(item.shift?.name || "All shifts")}</td><td><button class="danger" type="button" data-action="delete-assignment" data-id="${item.id}">Delete</button></td></tr>`).join("")}</tbody></table>` : '<div class="empty">No assignments found.</div>'}</div>
    </section>`;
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
    ["class_id", "year_id", "shift_id"].forEach(key => { data[key] = Number(data[key]); });
    data.group_id = data.group_id ? Number(data.group_id) : null;
    await api(id ? `/students/${id}` : "/students", { method: id ? "PUT" : "POST", body: JSON.stringify(data) });
    showToast(id ? "Student updated" : "Student added");
    await renderStudents();
  } else if (form.dataset.form === "teacher") {
    if (!data.password) delete data.password;
    await api(id ? `/teachers/${id}` : "/teachers", { method: id ? "PUT" : "POST", body: JSON.stringify(data) });
    showToast(id ? "Teacher updated" : "Teacher added");
    await renderTeachers();
  } else if (form.dataset.form === "fee") {
    const studentID = Number(data.student_id);
    if (!Number.isInteger(studentID) || studentID < 1) {
      throw new Error("Choose a class and student first.");
    }
    data.student_id = studentID;
    delete data.class_id;
    data.amount = Number(data.amount);
    data.paid_amount = Number(data.paid_amount || 0);
    await api(id ? `/fees/${id}` : "/fees", { method: id ? "PUT" : "POST", body: JSON.stringify(data) });
    showToast(id ? "Fee updated" : "Fee added");
    await renderFees();
  } else if (form.dataset.form === "routine") {
    ["class_id", "subject_id", "teacher_id"].forEach(key => { data[key] = Number(data[key]); });
    await api(id ? `/routines/${id}` : "/routines", { method: id ? "PUT" : "POST", body: JSON.stringify(data) });
    showToast(id ? "Routine updated" : "Routine added");
    await renderRoutines();
  } else if (form.dataset.form === "attendance-load") {
    const params = new URLSearchParams({ class_id: data.class_id });
    const attendanceParams = new URLSearchParams({ class_id: data.class_id, date: data.date });
    const [students, existingAttendance] = await Promise.all([
      api(`/students?${params}`),
      api(`/attendance?${attendanceParams}`)
    ]);
    attendanceStudents = students;
    const statusByStudent = new Map(existingAttendance.map(item => [item.student_id, item.status]));
    const list = document.querySelector("#attendance-list");
    list.innerHTML = attendanceStudents.length
      ? `<section class="card"><form data-form="attendance-save"><input name="date" type="hidden" value="${data.date}"><input name="class_id" type="hidden" value="${data.class_id}">
          <h2 class="card-title">Mark Attendance</h2><div class="table-wrap"><table><thead><tr><th>Student</th><th>Roll</th><th>Status</th></tr></thead><tbody>${attendanceStudents.map(student => {
            const status = statusByStudent.get(student.id);
            return `<tr><td>${escapeHtml(student.name)}</td><td>${student.roll || "—"}</td><td><select name="status-${student.id}" required>
              <option value="" disabled ${status ? "" : "selected"}>Select status</option>
              <option value="present" ${status === "present" ? "selected" : ""}>Present</option>
              <option value="absent" ${status === "absent" ? "selected" : ""}>Absent</option>
              <option value="late" ${status === "late" ? "selected" : ""}>Late</option>
              <option value="leave" ${status === "leave" ? "selected" : ""}>Leave</option>
            </select></td></tr>`;
          }).join("")}</tbody></table></div><button class="primary" type="submit">Save Attendance</button></form></section>`
      : '<section class="card empty">No students found in this class.</section>';
  } else if (form.dataset.form === "attendance-save") {
    const entries = attendanceStudents.map(student => ({
      student_id: student.id,
      status: form.elements[`status-${student.id}`].value
    }));
    await api("/attendance", { method: "POST", body: JSON.stringify({ date: data.date, class_id: Number(data.class_id), entries }) });
    showToast("Attendance saved");
  } else if (form.dataset.form === "marks") {
    const selectedStudent = form.elements.student_id.selectedOptions[0];
    const entry = {
      marks: Number(data.marks)
    };
    if (selectedStudent.dataset.studentCode) {
      entry.student_code = selectedStudent.dataset.studentCode;
    } else {
      entry.student_id = Number(data.student_id);
    }
    await api("/marks/entry", { method: "POST", body: JSON.stringify({
      subject_id: Number(data.subject_id),
      exam_type_id: Number(data.exam_type_id), year_id: Number(data.year_id),
      entries: [entry]
    }) });
    showToast("Marks saved");
  } else if (form.dataset.form === "marks-search") {
    const params = new URLSearchParams();
    if (data.student_id) {
      if (state.user.role === "admin") {
        const selectedStudent = form.elements.student_id.selectedOptions[0];
        if (selectedStudent.dataset.studentCode) {
          params.set("student_code", selectedStudent.dataset.studentCode);
        } else {
          params.set("student_id", data.student_id);
        }
      } else {
        params.set("student_code", data.student_id.trim());
      }
    }
    const marks = await api(`/marks${params.size ? `?${params}` : ""}`);
    document.querySelector("#marks-results").innerHTML = marks.length
      ? `<div class="table-wrap"><table><thead><tr><th>Student</th><th>Subject</th><th>Exam</th><th>Marks</th></tr></thead><tbody>${marks.map(mark => `<tr><td>${escapeHtml(mark.student?.name || mark.student_id)}</td><td>${escapeHtml(mark.subject?.name || mark.subject_id)}</td><td>${escapeHtml(mark.exam_type?.name || mark.exam_type_id)}</td><td>${mark.marks}</td></tr>`).join("")}</tbody></table></div>`
      : '<div class="empty">No marks found.</div>';
  } else if (form.dataset.form === "password") {
    await api("/auth/change-password", { method: "PUT", body: JSON.stringify(data) });
    form.reset();
    showToast("Password changed");
  } else if (form.dataset.form === "setup") {
    await api(form.dataset.path, { method: "POST", body: JSON.stringify(data) });
    showToast("Setup item added");
    await renderSetup();
  } else if (form.dataset.form === "teacher-assignment") {
    data.teacher_id = Number(data.teacher_id);
    data.class_id = Number(data.class_id);
    data.subject_id = Number(data.subject_id);
    data.group_id = data.group_id ? Number(data.group_id) : null;
    data.shift_id = data.shift_id ? Number(data.shift_id) : null;
    await api("/teacher-assignments", { method: "POST", body: JSON.stringify(data) });
    showToast("Teacher assignment added");
    await renderSetup();
  }
}

content.addEventListener("submit", async event => {
  const form = event.target.closest("form[data-form]");
  if (!form) return;
  event.preventDefault();
  const button = form.querySelector('button[type="submit"]');
  if (button) button.disabled = true;
  try { await submitForm(form); }
  catch (error) { showToast(error.message, true); }
  finally { if (button?.isConnected) button.disabled = false; }
});

content.addEventListener("change", async event => {
  const feeEntryForm = event.target.closest('form[data-form="fee"]');
  if (feeEntryForm && event.target.name === "class_id") {
    try {
      await loadFeeStudents(feeEntryForm, event.target.value);
    } catch (error) {
      showToast(error.message, true);
    }
    return;
  }

  const entryForm = event.target.closest('form[data-form="marks"]');
  if (entryForm) {
    try {
      if (event.target.name === "class_id") {
        await loadMarksStudents(entryForm, event.target.value);
      } else if (event.target.name === "student_id") {
        updateMarksSubjects(entryForm);
      }
    } catch (error) {
      showToast(error.message, true);
    }
    return;
  }

  const searchForm = event.target.closest('form[data-form="marks-search"]');
  if (searchForm && event.target.name === "class_id") {
    try {
      await loadMarksSearchStudents(searchForm, event.target.value);
    } catch (error) {
      showToast(error.message, true);
    }
  }
});

document.addEventListener("click", async event => {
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
      const student = state.students.find(item => item.id === id);
      content.querySelector('[data-form="student"]').outerHTML = studentForm(student);
    } else if (action === "cancel-student-edit") await renderStudents();
    else if (action === "delete-student" && confirm("Delete this student?")) {
      await api(`/students/${id}`, { method: "DELETE" });
      showToast("Student deleted");
      await renderStudents();
    } else if (action === "edit-teacher") {
      const teacher = state.teachers.find(item => item.id === id);
      content.querySelector('[data-form="teacher"]').outerHTML = teacherForm(teacher);
    } else if (action === "cancel-teacher-edit") await renderTeachers();
    else if (action === "delete-teacher" && confirm("Delete this teacher and account?")) {
      await api(`/teachers/${id}`, { method: "DELETE" });
      showToast("Teacher deleted");
      await renderTeachers();
    } else if (action === "edit-fee") {
      const fee = state.fees.find(item => item.id === id);
      content.querySelector('[data-form="fee"]').outerHTML = feeForm(fee);
    } else if (action === "cancel-fee-edit") await renderFees();
    else if (action === "edit-routine") {
      const routine = state.routines.find(item => item.id === id);
      content.querySelector('[data-form="routine"]').outerHTML = routineForm(routine, state.routineOptions);
    } else if (action === "cancel-routine-edit") await renderRoutines();
    else if (action === "delete-routine" && confirm("Delete this routine?")) {
      await api(`/routines/${id}`, { method: "DELETE" });
      showToast("Routine deleted");
      await renderRoutines();
    } else if (action === "delete-setup" && confirm("Delete this setup item?")) {
      await api(`${button.dataset.path}/${id}`, { method: "DELETE" });
      showToast("Setup item deleted");
      await renderSetup();
    } else if (action === "delete-assignment" && confirm("Delete this teacher assignment?")) {
      await api(`/teacher-assignments/${id}`, { method: "DELETE" });
      showToast("Assignment deleted");
      await renderSetup();
    }
  } catch (error) { showToast(error.message, true); }
});

content.addEventListener("input", event => {
  if (event.target.id !== "student-search") return;
  const term = event.target.value.trim().toLowerCase();
  const filtered = state.students.filter(student =>
    `${student.name} ${student.student_id || ""}`.toLowerCase().includes(term));
  document.querySelector("#student-table").innerHTML = studentTable(filtered, state.user.role === "admin");
});

document.querySelector("#login-form").addEventListener("submit", async event => {
  event.preventDefault();
  const form = event.currentTarget;
  const button = form.querySelector("button");
  button.disabled = true;
  try {
    const result = await api("/auth/login", { method: "POST", body: JSON.stringify(formObject(form)) }, false);
    sessionStorage.setItem(tokenKey, result.token);
    state.user = result.user;
    loginView.hidden = true;
    appView.hidden = false;
    form.reset();
    await openPage("dashboard");
  } catch (error) { showToast(error.message, true); }
  finally { button.disabled = false; }
});

document.querySelector("#logout-button").addEventListener("click", signOut);

async function restoreSession() {
  if (!sessionStorage.getItem(tokenKey)) return;
  try {
    state.user = await api("/profile");
    loginView.hidden = true;
    appView.hidden = false;
    await openPage("dashboard");
  } catch { signOut(); }
}

restoreSession();
