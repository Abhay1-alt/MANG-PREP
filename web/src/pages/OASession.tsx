import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation } from '@tanstack/react-query';
import Editor from '@monaco-editor/react';
import api, { type OASession, type Problem, type Submission } from '../api/client';
import styles from './OASession.module.css';

interface SessionResultItem {
  problem_id: string;
  submission_id: string | null;
  score: number;
  solved_at: string | null;
}

interface OAResponse {
  session: OASession;
  results: SessionResultItem[];
}

export default function OASessionPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  // State
  const [activeProblemIdx, setActiveProblemIdx] = useState<number>(0);
  const [timeLeft, setTimeLeft] = useState<number>(0);
  const [language, setLanguage] = useState<string>('python');
  const [codes, setCodes] = useState<Record<string, string>>({}); // problem_id -> code
  const [isRunning, setIsRunning] = useState(false);
  const [verdict, setVerdict] = useState<string>('');
  
  // Fetch OA session details
  const { data: sessionData, isLoading, refetch } = useQuery<OAResponse>({
    queryKey: ['oaSessionDetail', id],
    queryFn: async () => {
      const { data } = await api.get(`/oa/sessions/${id}`);
      return data;
    },
  });

  const session = sessionData?.session;
  const results = sessionData?.results || [];

  // Fetch details of all problems in the session
  const { data: problemsData, isLoading: problemsLoading } = useQuery<Problem[]>({
    queryKey: ['oaProblems', session?.problem_ids],
    queryFn: async () => {
      const promises = (session?.problem_ids || []).map(async (pid) => {
        const { data } = await api.get(`/problems`);
        // In a real database we would fetch it by ID. 
        // For convenience we fetch all problems and find the matching ID, or fetch problem detail.
        // Let's call /problems and filter
        const allProbs: Problem[] = data.data || [];
        return allProbs.find((p) => p.id === pid);
      });
      const resolved = await Promise.all(promises);
      return resolved.filter(Boolean) as Problem[];
    },
    enabled: !!session?.problem_ids,
  });

  const problems = problemsData || [];
  const activeProblem = problems[activeProblemIdx];

  // Set initial codes state when problems are fetched
  useEffect(() => {
    if (problems.length > 0) {
      const initialCodes: Record<string, string> = {};
      problems.forEach((p) => {
        const defaultLang = Object.keys(p.starter_code)[0] || 'python';
        initialCodes[p.id] = p.starter_code[defaultLang] || '';
      });
      setCodes(initialCodes);
    }
  }, [problems]);

  // Countdown timer logic
  useEffect(() => {
    if (!session || session.status !== 'in_progress') return;

    const calculateTimeLeft = () => {
      const startTime = new Date(session.started_at).getTime();
      const endTime = startTime + session.duration_minutes * 60 * 1000;
      const now = Date.now();
      const difference = endTime - now;
      return difference > 0 ? Math.floor(difference / 1000) : 0;
    };

    setTimeLeft(calculateTimeLeft());

    const timer = setInterval(() => {
      const left = calculateTimeLeft();
      setTimeLeft(left);
      if (left <= 0) {
        clearInterval(timer);
        // Auto-end session
        endSessionMutation.mutate();
      }
    }, 1000);

    return () => clearInterval(timer);
  }, [session]);

  // Format time (seconds -> HH:MM:SS)
  const formatTime = (seconds: number) => {
    const hrs = Math.floor(seconds / 3600);
    const mins = Math.floor((seconds % 3600) / 60);
    const secs = seconds % 60;
    return [
      hrs.toString().padStart(2, '0'),
      mins.toString().padStart(2, '0'),
      secs.toString().padStart(2, '0'),
    ].join(':');
  };

  // Run/Submit mutation for the active problem
  const submitMutation = useMutation({
    mutationFn: async () => {
      if (!activeProblem) return;
      setIsRunning(true);
      setVerdict('Submitting...');
      const { data } = await api.post('/submissions', {
        problem_id: activeProblem.id,
        language,
        code: codes[activeProblem.id] || '',
      });
      return data;
    },
    onSuccess: (data: Submission) => {
      setIsRunning(false);
      setVerdict(data.status.replace('_', ' ').toUpperCase());
      refetch(); // Refresh session results
    },
    onError: (err: any) => {
      setIsRunning(false);
      setVerdict('SUBMISSION FAILED');
      alert(err.response?.data?.message || err.message || 'Submission failed');
    },
  });

  // End Session Mutation
  const endSessionMutation = useMutation({
    mutationFn: async () => {
      const { data } = await api.post(`/oa/sessions/${id}/end`);
      return data;
    },
    onSuccess: () => {
      refetch();
    },
  });

  if (isLoading || problemsLoading) {
    return (
      <div className="page flex items-center justify-center">
        <div className="skeleton" style={{ width: '90%', height: '80vh' }} />
      </div>
    );
  }

  if (!session) {
    return (
      <div className="page flex items-center justify-center">
        <div className="card text-center">
          <h2>Session Not Found</h2>
        </div>
      </div>
    );
  }

  const isCompleted = session.status === 'completed' || session.status === 'expired' || timeLeft <= 0;

  return (
    <div className={styles.oaContainer}>
      {/* Session Header / Info Bar */}
      <div className={styles.sessionHeader}>
        <div className={styles.sessionMeta}>
          <span className={styles.sessionTitle}>{session.title}</span>
          <span className={`badge ${isCompleted ? 'badge-easy' : 'badge-medium'}`}>
            {session.status.replace('_', ' ')}
          </span>
        </div>

        <div className={styles.timerActions}>
          {!isCompleted ? (
            <>
              <div className={styles.timer}>
                Time Remaining: <span className={styles.countdown}>{formatTime(timeLeft)}</span>
              </div>
              <button
                className="btn btn-danger btn-sm"
                onClick={() => {
                  if (confirm('Are you sure you want to end this Online Assessment? Your active submissions will be evaluated.')) {
                    endSessionMutation.mutate();
                  }
                }}
              >
                Finish Test
              </button>
            </>
          ) : (
            <button className="btn btn-secondary btn-sm" onClick={() => navigate('/oa')}>
              Back to Lobby
            </button>
          )}
        </div>
      </div>

      {isCompleted ? (
        /* Results View */
        <div className={`container ${styles.resultsContainer}`}>
          <div className="card text-center" style={{ maxWidth: 640, margin: '0 auto' }}>
            <h2 className={styles.resultsTitle}>Assessment Summary</h2>
            <div className={styles.scoreSummary}>
              <div className={styles.scoreVal}>
                {results.reduce((acc, curr) => acc + curr.score, 0)} / {results.length * 100}
              </div>
              <div className={styles.scoreLabel}>Final Score</div>
            </div>

            <div className={styles.resultsTable}>
              {problems.map((p, idx) => {
                const res = results.find((r) => r.problem_id === p.id);
                return (
                  <div key={p.id} className={styles.resultRow}>
                    <div className={styles.resultProb}>
                      <span className={styles.probIndex}>P{idx + 1}</span>
                      <span className={styles.probTitle}>{p.title}</span>
                    </div>
                    <div className={styles.resultVerdict}>
                      <span className={`badge ${res && res.score === 100 ? 'badge-easy' : 'badge-hard'}`}>
                        {res && res.score === 100 ? 'ACCEPTED' : 'NOT SOLVED'}
                      </span>
                      <span className={styles.resultPoints}>{res?.score || 0} pts</span>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      ) : (
        /* Interactive Coding View */
        <div className={styles.workspace}>
          {/* Sidebar / Problem Selector */}
          <div className={styles.sidebar}>
            {problems.map((p, idx) => {
              const res = results.find((r) => r.problem_id === p.id);
              const isSolved = res && res.score === 100;
              return (
                <button
                  key={p.id}
                  className={`${styles.sidebarItem} ${activeProblemIdx === idx ? styles.activeSidebarItem : ''}`}
                  onClick={() => setActiveProblemIdx(idx)}
                >
                  <div className={styles.sidebarHeader}>
                    <span>Problem {idx + 1}</span>
                    {isSolved && <span className={styles.solvedCheck}>✓</span>}
                  </div>
                  <div className={styles.sidebarTitle}>{p.title}</div>
                </button>
              );
            })}
          </div>

          {/* Active Problem Workspace (Split Pane style) */}
          {activeProblem && (
            <div className={styles.workspaceSplit}>
              {/* Description Pane */}
              <div className={styles.descPane}>
                <div className={styles.panePadding}>
                  <h2>{activeProblem.title}</h2>
                  <div className={styles.badgeRow}>
                    <span className={`badge badge-${activeProblem.difficulty}`}>
                      {activeProblem.difficulty}
                    </span>
                  </div>
                  <div
                    className={styles.descContent}
                    dangerouslySetInnerHTML={{ __html: activeProblem.description }}
                  />
                  {activeProblem.constraints && (
                    <div className={styles.constraintsBox}>
                      <h4>Constraints</h4>
                      <div dangerouslySetInnerHTML={{ __html: activeProblem.constraints }} />
                    </div>
                  )}
                </div>
              </div>

              {/* Coding & Judgement Pane */}
              <div className={styles.editorPane}>
                <div className={styles.editorCtrl}>
                  <select
                    value={language}
                    onChange={(e) => setLanguage(e.target.value)}
                    className="input"
                    style={{ maxWidth: 150 }}
                  >
                    {Object.keys(activeProblem.starter_code).map((lang) => (
                      <option key={lang} value={lang}>
                        {lang.toUpperCase()}
                      </option>
                    ))}
                  </select>
                  
                  {verdict && <span className={styles.verdictText}>Verdict: {verdict}</span>}

                  <button
                    className="btn btn-primary btn-sm"
                    onClick={() => submitMutation.mutate()}
                    disabled={isRunning}
                  >
                    Submit Code
                  </button>
                </div>

                <div className={styles.editor}>
                  <Editor
                    height="100%"
                    language={language}
                    theme="vs-dark"
                    value={codes[activeProblem.id] || ''}
                    onChange={(val) => {
                      setCodes((prev) => ({
                        ...prev,
                        [activeProblem.id]: val || '',
                      }));
                    }}
                    options={{
                      minimap: { enabled: false },
                      fontSize: 14,
                      readOnly: isRunning,
                      automaticLayout: true,
                    }}
                  />
                </div>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
