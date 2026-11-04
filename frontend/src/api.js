const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:5000/api';

async function request(path, { method = 'GET', body, token } = {}) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(`${API_URL}${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined
  });

  const payload = await res.json().catch(() => ({}));

  if (!res.ok) {
    throw new Error(payload.error || 'Something went wrong');
  }

  // The backend wraps every successful response as { data, error }.
  return payload.data !== undefined ? payload.data : payload;
}

export const api = {
  login: (email, password) => request('/auth/login', { method: 'POST', body: { email, password } }),
  register: (token, payload) => request('/auth/register', { method: 'POST', body: payload, token }),
  changePassword: (token, current_password, new_password) =>
    request('/auth/change-password', { method: 'POST', body: { current_password, new_password }, token }),

  getStudents: (token) => request('/students', { token }),
  getMyProfile: (token) => request('/students/me', { token }),
  getStudent: (token, id) => request(`/students/${id}`, { token }),
  createStudent: (token, payload) => request('/students', { method: 'POST', body: payload, token }),
  updateStudent: (token, id, payload) => request(`/students/${id}`, { method: 'PUT', body: payload, token }),
  deleteStudent: (token, id) => request(`/students/${id}`, { method: 'DELETE', token }),

  getClasses: (token) => request('/classes', { token }),
  createClass: (token, payload) => request('/classes', { method: 'POST', body: payload, token }),
  deleteClass: (token, id) => request(`/classes/${id}`, { method: 'DELETE', token }),
  getSubjects: (token, classId) => request(`/classes/${classId}/subjects`, { token }),
  createSubject: (token, classId, name) =>
    request(`/classes/${classId}/subjects`, { method: 'POST', body: { name }, token }),

  markAttendance: (token, payload) => request('/attendance', { method: 'POST', body: payload, token }),
  getClassAttendance: (token, classId, date) => request(`/attendance/class/${classId}?date=${date}`, { token }),
  getStudentAttendance: (token, studentId) => request(`/attendance/student/${studentId}`, { token }),

  addGrade: (token, payload) => request('/grades', { method: 'POST', body: payload, token }),
  getStudentGrades: (token, studentId, term) =>
    request(`/grades/student/${studentId}${term ? `?term=${encodeURIComponent(term)}` : ''}`, { token }),

  getClassTimetable: (token, classId) => request(`/timetable/class/${classId}`, { token }),
  addTimetableEntry: (token, payload) => request('/timetable', { method: 'POST', body: payload, token }),

  getAnnouncements: (token) => request('/announcements', { token }),
  postAnnouncement: (token, payload) => request('/announcements', { method: 'POST', body: payload, token }),

  // New: all four dashboard totals in one request
  getStats: (token) => request('/stats', { token })
};
