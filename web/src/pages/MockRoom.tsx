import { useState, useEffect, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation } from '@tanstack/react-query';
import Editor from '@monaco-editor/react';
import api, { type MockSession, type Problem } from '../api/client';
import { useAuthStore } from '../store/authStore';
import styles from './MockRoom.module.css';

interface ChatMessage {
  username: string;
  text: string;
  timestamp: string;
}

export default function MockRoom() {
  const { code } = useParams<{ code: string }>();
  const navigate = useNavigate();
  const { user } = useAuthStore();

  // State
  const [editorCode, setEditorCode] = useState('');
  const [language, setLanguage] = useState('python');
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [chatInput, setChatInput] = useState('');
  const [showFeedbackModal, setShowFeedbackModal] = useState(false);
  const [feedbackError, setFeedbackError] = useState('');

  // Scores state
  const [communication, setCommunication] = useState(5);
  const [problemSolving, setProblemSolving] = useState(5);
  const [codeQuality, setCodeQuality] = useState(5);
  const [overall, setOverall] = useState(5);
  const [comments, setComments] = useState('');

  // WebSocket Ref
  const ws = useRef<WebSocket | null>(null);

  // Fetch mock session
  const { data: sessionData, isLoading, refetch } = useQuery<{
    session: MockSession;
    feedback: any[];
    clients: number;
  }>({
    queryKey: ['mockSession', code],
    queryFn: async () => {
      const { data } = await api.get(`/mock/sessions/${code}`);
      return data;
    },
    refetchInterval: 5000, // Regular sync to keep client count and status updated
  });

  const session = sessionData?.session;

  // Fetch active problem
  const { data: problem } = useQuery<Problem>({
    queryKey: ['mockProblem', session?.problem_id],
    queryFn: async () => {
      const { data } = await api.get(`/problems`);
      const allProbs: Problem[] = data.data || [];
      return allProbs.find((p) => p.id === session?.problem_id) as Problem;
    },
    enabled: !!session?.problem_id,
  });

  // End Session Mutation
  const endSessionMutation = useMutation({
    mutationFn: async () => {
      if (!session) return;
      const { data } = await api.post(`/mock/sessions/${session.id}/end`);
      return data;
    },
    onSuccess: () => {
      refetch();
      setShowFeedbackModal(true);
    },
  });

  // Submit Feedback Mutation
  const feedbackMutation = useMutation({
    mutationFn: async () => {
      if (!session) return;
      setFeedbackError('');
      const { data } = await api.post(`/mock/sessions/${session.id}/feedback`, {
        communication_score: communication,
        problem_solving_score: problemSolving,
        code_quality_score: codeQuality,
        overall_score: overall,
        comments,
      });
      return data;
    },
    onSuccess: () => {
      setShowFeedbackModal(false);
      navigate('/dashboard');
    },
    onError: (err: any) => {
      setFeedbackError(err.response?.data?.message || err.message || 'Failed to submit feedback');
    },
  });

  // WebSocket Connection Lifecycle
  useEffect(() => {
    if (!session || !user) return;

    const token = localStorage.getItem('access_token');
    const wsProto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsHost = import.meta.env.VITE_API_URL
      ? import.meta.env.VITE_API_URL.replace(/^http(s)?:\/\//, '')
      : 'localhost:8080';
    
    const wsUrl = `${wsProto}//${wsHost}/api/ws/mock/${code}?token=${token}`;

    ws.current = new WebSocket(wsUrl);

    ws.current.onopen = () => {
      console.log('WS Connection Established');
    };

    ws.current.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        if (msg.type === 'code_update') {
          const payload = JSON.parse(atob(msg.payload));
          if (payload.code !== undefined) {
            setEditorCode(payload.code);
          }
        } else if (msg.type === 'chat_message') {
          const payload = JSON.parse(atob(msg.payload));
          setMessages((prev) => [
            ...prev,
            {
              username: msg.username,
              text: payload.text,
              timestamp: new Date(msg.timestamp).toLocaleTimeString(),
            },
          ]);
        } else if (msg.type === 'user_joined') {
          setMessages((prev) => [
            ...prev,
            {
              username: 'System',
              text: `${msg.username} joined the room`,
              timestamp: new Date().toLocaleTimeString(),
            },
          ]);
        } else if (msg.type === 'user_left') {
          setMessages((prev) => [
            ...prev,
            {
              username: 'System',
              text: `${msg.username} left the room`,
              timestamp: new Date().toLocaleTimeString(),
            },
          ]);
        }
      } catch (err) {
        console.error('Failed to parse WS message', err);
      }
    };

    ws.current.onclose = () => {
      console.log('WS Connection Closed');
    };

    return () => {
      if (ws.current) {
        ws.current.close();
      }
    };
  }, [session, user]);

  // Sync editor changes
  const handleEditorChange = (value: string | undefined) => {
    const nextCode = value || '';
    setEditorCode(nextCode);

    if (ws.current && ws.current.readyState === WebSocket.OPEN) {
      const payload = btoa(JSON.stringify({ code: nextCode }));
      ws.current.send(
        JSON.stringify({
          type: 'code_update',
          payload,
        })
      );
    }
  };

  // Send Chat message
  const handleSendChat = (e: React.FormEvent) => {
    e.preventDefault();
    if (!chatInput.trim() || !user) return;

    const text = chatInput.trim();
    setMessages((prev) => [
      ...prev,
      {
        username: user.username,
        text,
        timestamp: new Date().toLocaleTimeString(),
      },
    ]);

    if (ws.current && ws.current.readyState === WebSocket.OPEN) {
      const payload = btoa(JSON.stringify({ text }));
      ws.current.send(
        JSON.stringify({
          type: 'chat_message',
          payload,
        })
      );
    }

    setChatInput('');
  };

  if (isLoading) {
    return (
      <div className="page flex items-center justify-center">
        <div className="skeleton" style={{ width: '90%', height: '80vh' }} />
      </div>
    );
  }

  if (!session || !user) {
    return (
      <div className="page flex items-center justify-center">
        <div className="card text-center">
          <h2>Room Not Found</h2>
        </div>
      </div>
    );
  }

  const isInterviewer = session.interviewer_id === user.id;
  const isCompleted = session.status === 'completed';

  return (
    <div className={styles.mockContainer}>
      {/* Top Header */}
      <div className={styles.topHeader}>
        <div className={styles.roomMeta}>
          <span className={styles.roomCode}>Room: {session.room_code}</span>
          <span className={`badge ${isInterviewer ? 'badge-medium' : 'badge-easy'}`}>
            Your Role: {isInterviewer ? 'Interviewer' : 'Candidate'}
          </span>
          <span className={styles.activeClients}>Connected: {sessionData?.clients || 0}</span>
        </div>

        <div className={styles.roomActions}>
          {!isCompleted ? (
            <button className="btn btn-danger btn-sm" onClick={() => endSessionMutation.mutate()}>
              End Interview
            </button>
          ) : (
            <button className="btn btn-primary btn-sm" onClick={() => setShowFeedbackModal(true)}>
              Submit Feedback
            </button>
          )}
        </div>
      </div>

      {/* Main Workspace Grid */}
      <div className={styles.workspace}>
        {/* Left Pane: Problem (Candidate sees it, Interviewer sees it + editorial/notes) */}
        <div className={styles.leftPane}>
          <div className={styles.panePadding}>
            {problem ? (
              <>
                <h2>{problem.title}</h2>
                <div className={styles.badgeRow}>
                  <span className={`badge badge-${problem.difficulty}`}>{problem.difficulty}</span>
                </div>
                <div
                  className={styles.descContent}
                  dangerouslySetInnerHTML={{ __html: problem.description }}
                />

                {isInterviewer && problem.editorial && (
                  <div className={styles.editorialSection}>
                    <h3>Interviewer Guide & Solutions</h3>
                    <div
                      className={styles.editorialContent}
                      dangerouslySetInnerHTML={{ __html: problem.editorial }}
                    />
                  </div>
                )}
              </>
            ) : (
              <p className="text-muted">Loading problem...</p>
            )}
          </div>
        </div>

        {/* Center Pane: Monaco Collaborative Editor */}
        <div className={styles.centerPane}>
          <div className={styles.editorCtrl}>
            <select
              value={language}
              onChange={(e) => setLanguage(e.target.value)}
              className="input"
              style={{ maxWidth: 120 }}
            >
              <option value="python">Python</option>
              <option value="javascript">JavaScript</option>
              <option value="go">Go</option>
              <option value="cpp">C++</option>
              <option value="java">Java</option>
            </select>
          </div>

          <div className={styles.editor}>
            <Editor
              height="100%"
              language={language}
              theme="vs-dark"
              value={editorCode}
              onChange={handleEditorChange}
              options={{
                minimap: { enabled: false },
                fontSize: 14,
                readOnly: isCompleted,
                automaticLayout: true,
              }}
            />
          </div>
        </div>

        {/* Right Pane: Live Chat Panel */}
        <div className={styles.rightPane}>
          <div className={styles.chatHeader}>Live Communication</div>
          <div className={styles.chatMessages}>
            {messages.map((m, idx) => (
              <div
                key={idx}
                className={`${styles.chatMsgRow} ${
                  m.username === 'System'
                    ? styles.systemMsg
                    : m.username === user.username
                    ? styles.myMsg
                    : styles.peerMsg
                }`}
              >
                <div className={styles.chatMsgMeta}>
                  <span className={styles.chatUser}>{m.username}</span>
                  <span className={styles.chatTime}>{m.timestamp}</span>
                </div>
                <div className={styles.chatText}>{m.text}</div>
              </div>
            ))}
          </div>

          <form onSubmit={handleSendChat} className={styles.chatForm}>
            <input
              type="text"
              className="input"
              placeholder="Send message..."
              value={chatInput}
              onChange={(e) => setChatInput(e.target.value)}
            />
            <button type="submit" className="btn btn-primary btn-sm">
              Send
            </button>
          </form>
        </div>
      </div>

      {/* Feedback Modal */}
      {showFeedbackModal && (
        <div className={styles.modalOverlay}>
          <div className={`card ${styles.modalCard}`}>
            <h2>Submit Peer Feedback</h2>
            <p className="text-muted">Rate your interview peer to help them improve.</p>

            {feedbackError && <div className={styles.error}>{feedbackError}</div>}

            <div className={styles.feedbackForm}>
              <div className={styles.ratingField}>
                <label className="label">Communication (1-5)</label>
                <input
                  type="number"
                  min="1"
                  max="5"
                  className="input"
                  value={communication}
                  onChange={(e) => setCommunication(Number(e.target.value))}
                />
              </div>

              <div className={styles.ratingField}>
                <label className="label">Problem Solving (1-5)</label>
                <input
                  type="number"
                  min="1"
                  max="5"
                  className="input"
                  value={problemSolving}
                  onChange={(e) => setProblemSolving(Number(e.target.value))}
                />
              </div>

              <div className={styles.ratingField}>
                <label className="label">Code Quality (1-5)</label>
                <input
                  type="number"
                  min="1"
                  max="5"
                  className="input"
                  value={codeQuality}
                  onChange={(e) => setCodeQuality(Number(e.target.value))}
                />
              </div>

              <div className={styles.ratingField}>
                <label className="label">Overall Score (1-5)</label>
                <input
                  type="number"
                  min="1"
                  max="5"
                  className="input"
                  value={overall}
                  onChange={(e) => setOverall(Number(e.target.value))}
                />
              </div>

              <div className={styles.field} style={{ gridColumn: 'span 2' }}>
                <label className="label">Constructive Comments</label>
                <textarea
                  rows={4}
                  className="input"
                  placeholder="What did they do well? What could be improved?"
                  value={comments}
                  onChange={(e) => setComments(e.target.value)}
                />
              </div>
            </div>

            <div className={styles.modalActions}>
              <button className="btn btn-secondary" onClick={() => setShowFeedbackModal(false)}>
                Skip for now
              </button>
              <button
                className="btn btn-primary"
                onClick={() => feedbackMutation.mutate()}
                disabled={feedbackMutation.isPending}
              >
                Submit Feedback
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
