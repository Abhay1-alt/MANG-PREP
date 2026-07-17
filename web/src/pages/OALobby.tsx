import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useQuery, useMutation } from '@tanstack/react-query';
import api, { type OASession, type PaginatedResponse } from '../api/client';
import styles from './OALobby.module.css';

export default function OALobby() {
  const navigate = useNavigate();
  const [title, setTitle] = useState('');
  const [difficulty, setDifficulty] = useState<'easy' | 'medium' | 'hard'>('medium');
  const [numProblems, setNumProblems] = useState<number>(3);
  const [durationMinutes, setDurationMinutes] = useState<number>(60);
  const [error, setError] = useState('');

  // Fetch past OA sessions
  const { data: pastSessions, isLoading } = useQuery<PaginatedResponse<OASession>>({
    queryKey: ['oaSessions'],
    queryFn: async () => {
      const { data } = await api.get('/oa/sessions?page=1&page_size=20');
      return data;
    },
  });

  // Create new session mutation
  const startMutation = useMutation({
    mutationFn: async () => {
      setError('');
      const { data } = await api.post('/oa/sessions', {
        title,
        difficulty,
        num_problems: numProblems,
        duration_minutes: durationMinutes,
      });
      return data;
    },
    onSuccess: (data) => {
      navigate(`/oa/${data.id}`);
    },
    onError: (err: any) => {
      setError(err.response?.data?.message || err.message || 'Failed to start session');
    },
  });

  const handleStartSession = (e: React.FormEvent) => {
    e.preventDefault();
    startMutation.mutate();
  };

  return (
    <div className="page">
      <div className="container">
        <div className={styles.header}>
          <h1 className={styles.title}>Online Assessment Practice</h1>
          <p className={styles.subtitle}>
            Simulate timed corporate online assessments to prepare for technical screenings.
          </p>
        </div>

        <div className={`grid grid-2 ${styles.mainGrid}`}>
          {/* Configure New OA Section */}
          <div className="card">
            <h3 className={styles.sectionTitle}>Configure New Assessment</h3>
            {error && <div className={styles.error}>{error}</div>}

            <form onSubmit={handleStartSession} className={styles.form}>
              <div className={styles.field}>
                <label className="label" htmlFor="oa-title">Assessment Title (Optional)</label>
                <input
                  id="oa-title"
                  type="text"
                  className="input"
                  placeholder="e.g. Meta Mock OA"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                />
              </div>

              <div className={styles.field}>
                <label className="label">Difficulty</label>
                <div className={styles.difficultySelector}>
                  {(['easy', 'medium', 'hard'] as const).map((d) => (
                    <button
                      key={d}
                      type="button"
                      className={`btn ${difficulty === d ? 'btn-primary' : 'btn-secondary'} btn-sm`}
                      onClick={() => setDifficulty(d)}
                    >
                      {d.toUpperCase()}
                    </button>
                  ))}
                </div>
              </div>

              <div className={styles.row}>
                <div className={styles.field}>
                  <label className="label" htmlFor="num-problems">Number of Problems</label>
                  <select
                    id="num-problems"
                    className="input"
                    value={numProblems}
                    onChange={(e) => setNumProblems(Number(e.target.value))}
                  >
                    {[1, 2, 3, 4, 5].map((n) => (
                      <option key={n} value={n}>{n} {n === 1 ? 'Problem' : 'Problems'}</option>
                    ))}
                  </select>
                </div>

                <div className={styles.field}>
                  <label className="label" htmlFor="duration">Duration (Minutes)</label>
                  <select
                    id="duration"
                    className="input"
                    value={durationMinutes}
                    onChange={(e) => setDurationMinutes(Number(e.target.value))}
                  >
                    {[15, 30, 45, 60, 90, 120, 180].map((m) => (
                      <option key={m} value={m}>{m} Minutes</option>
                    ))}
                  </select>
                </div>
              </div>

              <button
                type="submit"
                className="btn btn-primary btn-lg"
                style={{ width: '100%', marginTop: 'var(--space-4)' }}
                disabled={startMutation.isPending}
              >
                {startMutation.isPending ? 'Starting Assessment...' : 'Start Assessment →'}
              </button>
            </form>
          </div>

          {/* Past Sessions List */}
          <div className="card">
            <h3 className={styles.sectionTitle}>Past Assessments</h3>

            {isLoading ? (
              <div className="skeleton" style={{ height: 200, width: '100%' }} />
            ) : pastSessions?.data && pastSessions.data.length > 0 ? (
              <div className={styles.sessionList}>
                {pastSessions.data.map((sess) => (
                  <div key={sess.id} className={styles.sessionItem}>
                    <div className={styles.sessionMeta}>
                      <h4 className={styles.sessionTitleText}>{sess.title}</h4>
                      <span className={styles.sessionTime}>
                        {new Date(sess.started_at).toLocaleDateString()}
                      </span>
                    </div>
                    <div className={styles.sessionStatusRow}>
                      <span className={`badge ${
                        sess.status === 'completed' ? 'badge-easy' :
                        sess.status === 'in_progress' ? 'badge-medium' : 'badge-hard'
                      }`}>
                        {sess.status.replace('_', ' ')}
                      </span>
                      <Link to={`/oa/${sess.id}`} className="btn btn-ghost btn-sm">
                        View Details
                      </Link>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div className={styles.emptyPast}>
                <p className="text-muted">You haven't taken any online assessments yet.</p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
