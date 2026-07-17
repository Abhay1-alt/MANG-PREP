import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

// Detect if we should use local client-side mock fallback
let isLocalMode = localStorage.getItem('local_mode') === 'true';

const api = axios.create({
  baseURL: API_URL + '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor — attach JWT token
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Response interceptor — handle token refresh & toggle local mode on connection failure
api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;

    // Connection failure or server error
    if (!error.response || error.response.status >= 500) {
      if (!isLocalMode) {
        console.warn("Backend API unreachable. Activating local client-side mode.");
        isLocalMode = true;
        localStorage.setItem('local_mode', 'true');
        window.location.reload(); // Reload to initialize mock client
      }
    }

    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;

      const refreshToken = localStorage.getItem('refresh_token');
      if (refreshToken) {
        try {
          const { data } = await axios.post(`${API_URL}/api/auth/refresh`, {
            refresh_token: refreshToken,
          });
          localStorage.setItem('access_token', data.access_token);
          localStorage.setItem('refresh_token', data.refresh_token);
          originalRequest.headers.Authorization = `Bearer ${data.access_token}`;
          return api(originalRequest);
        } catch {
          localStorage.removeItem('access_token');
          localStorage.removeItem('refresh_token');
          window.location.href = '/auth';
        }
      }
    }

    return Promise.reject(error);
  }
);

// If local mode is active, intercept all HTTP calls with client-side mocks
if (isLocalMode) {
  setupMockInterceptors(api);
}

export default api;

// ---- Local Client Mock Service ----

function setupMockInterceptors(instance: any) {
  // Mock Database Initializer
  const getStorage = (key: string, def: any) => {
    const val = localStorage.getItem(key);
    return val ? JSON.parse(val) : def;
  };
  const setStorage = (key: string, val: any) => {
    localStorage.setItem(key, JSON.stringify(val));
  };

  // Seed default local problems
  const defaultProblems = [
    {
      id: "prob-1",
      title: "Two Sum",
      slug: "two-sum",
      description: "<p>Given an array of integers <code>nums</code> and an integer <code>target</code>, return <i>indices of the two numbers such that they add up to <code>target</code></i>.</p>",
      difficulty: "easy",
      tags: ["arrays", "hash-maps"],
      constraints: "<p><code>2 <= nums.length <= 10<sup>4</sup></code></p>",
      starter_code: {
        python: "def twoSum(nums, target):\n    # Write code here\n    pass",
        javascript: "function twoSum(nums, target) {\n    // Write code here\n}"
      }
    },
    {
      id: "prob-2",
      title: "Valid Parentheses",
      slug: "valid-parentheses",
      description: "<p>Given a string <code>s</code> containing just brackets, determine if it is valid.</p>",
      difficulty: "easy",
      tags: ["stacks", "strings"],
      constraints: "<p><code>1 <= s.length <= 10<sup>4</sup></code></p>",
      starter_code: {
        python: "def isValid(s):\n    # Write code here\n    pass",
        javascript: "function isValid(s) {\n    // Write code here\n}"
      }
    },
    {
      id: "prob-3",
      title: "Maximum Subarray",
      slug: "maximum-subarray",
      description: "<p>Find the contiguous subarray with the largest sum.</p>",
      difficulty: "medium",
      tags: ["arrays", "dynamic-programming"],
      constraints: "<p><code>1 <= nums.length <= 10<sup>5</sup></code></p>",
      starter_code: {
        python: "def maxSubArray(nums):\n    # Write code here\n    pass",
        javascript: "function maxSubArray(nums) {\n    // Write code here\n}"
      }
    }
  ];

  // Intercept requests
  instance.interceptors.request.use(async (config: any) => {
    const url = config.url || '';
    const method = (config.method || 'get').toLowerCase();

    // Prevent making actual network requests
    config.adapter = async () => {
      // Mock Users
      if (url.includes('/auth/login') && method === 'post') {
        const body = JSON.parse(config.data);
        const user = { id: "user-1", email: body.email, username: "devplayer", display_name: "Mock Developer", avatar_url: "", bio: "Client fallback profile" };
        localStorage.setItem('access_token', 'mock-access-token');
        localStorage.setItem('refresh_token', 'mock-refresh-token');
        return { data: { user, tokens: { access_token: 'mock-access', refresh_token: 'mock-refresh', expires_at: Date.now() + 1000000 } }, status: 200 };
      }

      if (url.includes('/auth/register') && method === 'post') {
        const body = JSON.parse(config.data);
        const user = { id: "user-1", email: body.email, username: body.username, display_name: body.display_name || body.username, avatar_url: "", bio: "Client fallback profile" };
        localStorage.setItem('access_token', 'mock-access-token');
        return { data: { user, tokens: { access_token: 'mock-access' } }, status: 201 };
      }

      if (url.includes('/auth/me') && method === 'get') {
        const user = { id: "user-1", email: "demo@mangoprep.dev", username: "devplayer", display_name: "Mock Developer", avatar_url: "", bio: "Running in local client mode" };
        return { data: user, status: 200 };
      }

      // Mock user stats
      if (url.includes('/users/me/stats') && method === 'get') {
        const stats = {
          total_submissions: getStorage('mock_subs', []).length,
          accepted_count: getStorage('mock_subs', []).filter((s: any) => s.status === 'accepted').length,
          easy_solved: 1,
          medium_solved: 0,
          hard_solved: 0,
          mock_sessions_count: getStorage('mock_sessions', []).length,
          avg_mock_rating: 4.8
        };
        return { data: stats, status: 200 };
      }

      // Mock Problems List
      if (url.includes('/problems') && method === 'get') {
        const slug = url.split('/problems/')[1];
        if (slug) {
          const problem = defaultProblems.find(p => p.slug === slug) || defaultProblems[0];
          const testCases = [
            { id: "tc-1", problem_id: problem.id, input: "2 7 11 15\n9", expected_output: "0 1", is_hidden: false, order_index: 0 },
            { id: "tc-2", problem_id: problem.id, input: "3 2 4\n6", expected_output: "1 2", is_hidden: false, order_index: 1 }
          ];
          return { data: { problem, test_cases: testCases }, status: 200 };
        }
        return { data: { data: defaultProblems, total: defaultProblems.length, page: 1, page_size: 20, total_pages: 1 }, status: 200 };
      }

      // Mock Code Run
      if (url.includes('/run') && method === 'post') {
        const body = JSON.parse(config.data);
        const result = {
          stdout: "Case check success: " + body.stdin,
          stderr: "",
          exit_code: 0,
          runtime_ms: 12,
          memory_kb: 1044
        };
        return { data: result, status: 200 };
      }

      // Mock Submissions
      if (url.includes('/submissions') && method === 'post') {
        const body = JSON.parse(config.data);
        const sub = {
          id: "sub-" + Math.random().toString(36).substr(2, 9),
          user_id: "user-1",
          problem_id: body.problem_id,
          language: body.language,
          code: body.code,
          status: "accepted",
          runtime_ms: 15,
          memory_kb: 1250,
          stdout: "Mock execution passed.",
          stderr: "",
          test_results: [
            { test_case_id: "tc-1", passed: true, input: "2 7 11 15\n9", expected: "0 1", actual: "0 1", runtime_ms: 8 },
            { test_case_id: "tc-2", passed: true, input: "3 2 4\n6", expected: "1 2", actual: "1 2", runtime_ms: 7 }
          ],
          created_at: new Date().toISOString()
        };
        const subs = getStorage('mock_subs', []);
        subs.push(sub);
        setStorage('mock_subs', subs);
        return { data: sub, status: 201 };
      }

      if (url.includes('/submissions') && method === 'get') {
        const subs = getStorage('mock_subs', []);
        return { data: { data: subs }, status: 200 };
      }

      // Mock OA sessions
      if (url.includes('/oa/sessions') && method === 'post') {
        const body = JSON.parse(config.data);
        const session = {
          id: "oa-sess-" + Math.random().toString(36).substr(2, 9),
          user_id: "user-1",
          title: body.title || "Local Mock OA",
          duration_minutes: body.duration_minutes || 60,
          problem_ids: ["prob-1", "prob-2"],
          status: "in_progress",
          started_at: new Date().toISOString(),
          ended_at: null,
          created_at: new Date().toISOString()
        };
        const sessions = getStorage('oa_sessions', []);
        sessions.push(session);
        setStorage('oa_sessions', sessions);
        return { data: session, status: 201 };
      }

      if (url.includes('/oa/sessions/') && method === 'get') {
        const sessId = url.split('/oa/sessions/')[1];
        const sessions = getStorage('oa_sessions', []);
        const session = sessions.find((s: any) => s.id === sessId) || {
          id: sessId,
          user_id: "user-1",
          title: "Local Mock OA",
          duration_minutes: 60,
          problem_ids: ["prob-1", "prob-2"],
          status: "in_progress",
          started_at: new Date().toISOString(),
          ended_at: null,
          created_at: new Date().toISOString()
        };
        const results = [
          { problem_id: "prob-1", submission_id: null, score: 0, solved_at: null },
          { problem_id: "prob-2", submission_id: null, score: 0, solved_at: null }
        ];
        return { data: { session, results }, status: 200 };
      }

      if (url.includes('/oa/sessions') && method === 'get') {
        const sessions = getStorage('oa_sessions', []);
        return { data: { data: sessions }, status: 200 };
      }

      // Mock interview queue
      if (url.includes('/mock/queue/status') && method === 'get') {
        return { data: { in_queue: false }, status: 200 };
      }

      if (url.includes('/mock/queue') && method === 'post') {
        const body = JSON.parse(config.data);
        const session = {
          id: "mock-sess-" + Math.random().toString(36).substr(2, 9),
          interviewer_id: "user-1",
          interviewee_id: "peer-1",
          problem_id: "prob-1",
          room_code: Math.random().toString(36).substr(2, 8),
          status: "pending",
          started_at: null,
          ended_at: null,
          created_at: new Date().toISOString()
        };
        const sessions = getStorage('mock_sessions', []);
        sessions.push(session);
        setStorage('mock_sessions', sessions);
        return { data: { queue_entry: { id: "entry-1", preferred_role: body.preferred_role, difficulty_pref: body.difficulty_pref, topics: body.topics, status: "matched" }, matched: true, session }, status: 200 };
      }

      if (url.includes('/mock/sessions/') && method === 'get') {
        const roomCode = url.split('/mock/sessions/')[1];
        const sessions = getStorage('mock_sessions', []);
        const session = sessions.find((s: any) => s.room_code === roomCode || s.id === roomCode) || {
          id: "mock-sess-1",
          interviewer_id: "user-1",
          interviewee_id: "peer-1",
          problem_id: "prob-1",
          room_code: roomCode,
          status: "active",
          started_at: new Date().toISOString(),
          ended_at: null,
          created_at: new Date().toISOString()
        };
        return { data: { session, feedback: [], clients: 2 }, status: 200 };
      }

      if (url.includes('/mock/sessions') && method === 'get') {
        const sessions = getStorage('mock_sessions', []);
        return { data: { data: sessions }, status: 200 };
      }

      // Default fallback
      return { data: {}, status: 200 };
    };

    return config;
  });
}

// ---- WS Mock Client for Local Sandbox Experience ----
if (isLocalMode) {
  // @ts-ignore
  window.WebSocket = function (url: string) {
    console.log("Mock WebSocket upgrading connection: ", url);
    const mockSocket = {
      readyState: 1, // OPEN
      onopen: null as any,
      onmessage: null as any,
      onclose: null as any,
      send: function (data: string) {
        console.log("Mock WebSocket received client send: ", data);
        try {
          const msg = JSON.parse(data);
          if (msg.type === 'chat_message') {
            const payload = JSON.parse(atob(msg.payload));
            console.log("Parsed mock WS message:", payload);
            // Simulate Peer typing back automatically after 2 seconds!
            setTimeout(() => {
              if (mockSocket.onmessage) {
                const botPayload = btoa(JSON.stringify({ text: "Hey! That sounds good, let's try working on Two Sum using Hash Map." }));
                mockSocket.onmessage({
                  data: JSON.stringify({
                    type: "chat_message",
                    username: "Peer Interviewer",
                    payload: botPayload,
                    timestamp: Date.now()
                  })
                });
              }
            }, 2000);
          }
        } catch(e) {}
      },
      close: function () {
        console.log("Mock WebSocket connection closed");
      }
    };

    // Auto trigger open
    setTimeout(() => {
      if (mockSocket.onopen) mockSocket.onopen();
      // Simulate peer joining
      if (mockSocket.onmessage) {
        mockSocket.onmessage({
          data: JSON.stringify({
            type: "user_joined",
            username: "Alice",
            timestamp: Date.now()
          })
        });
      }
    }, 500);

    return mockSocket;
  };
}

// ---- API Type Definitions ----

export interface User {
  id: string;
  email: string;
  username: string;
  display_name: string;
  avatar_url: string;
  bio: string;
  created_at: string;
  updated_at: string;
}

export interface UserStats {
  total_submissions: number;
  accepted_count: number;
  easy_solved: number;
  medium_solved: number;
  hard_solved: number;
  mock_sessions_count: number;
  avg_mock_rating: number;
}

export interface Problem {
  id: string;
  title: string;
  slug: string;
  description: string;
  difficulty: 'easy' | 'medium' | 'hard';
  tags: string[];
  constraints: string;
  starter_code: Record<string, string>;
  editorial: string;
  created_at: string;
}

export interface TestCase {
  id: string;
  problem_id: string;
  input: string;
  expected_output: string;
  is_hidden: boolean;
  order_index: number;
}

export interface Submission {
  id: string;
  user_id: string;
  problem_id: string;
  language: string;
  code: string;
  status: string;
  runtime_ms: number | null;
  memory_kb: number | null;
  stdout: string;
  stderr: string;
  test_results: TestResult[];
  created_at: string;
}

export interface TestResult {
  test_case_id: string;
  passed: boolean;
  input: string;
  expected: string;
  actual: string;
  runtime_ms: number;
}

export interface OASession {
  id: string;
  user_id: string;
  title: string;
  duration_minutes: number;
  problem_ids: string[];
  status: 'in_progress' | 'completed' | 'expired';
  started_at: string;
  ended_at: string | null;
  created_at: string;
}

export interface MockSession {
  id: string;
  interviewer_id: string;
  interviewee_id: string;
  problem_id: string;
  room_code: string;
  status: 'pending' | 'active' | 'completed' | 'cancelled';
  started_at: string | null;
  ended_at: string | null;
  created_at: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface TokenPair {
  access_token: string;
  refresh_token: string;
  expires_at: number;
}
