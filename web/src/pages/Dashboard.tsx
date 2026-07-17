import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import api, { type UserStats } from '../api/client';
import { useAuthStore } from '../store/authStore';
import styles from './Dashboard.module.css';

export default function Dashboard() {
  const { user } = useAuthStore();

  const { data: stats } = useQuery<UserStats>({
    queryKey: ['userStats'],
    queryFn: async () => {
      const { data } = await api.get('/users/me/stats');
      return data;
    },
  });

  const acceptRate = stats && stats.total_submissions > 0
    ? ((stats.accepted_count / stats.total_submissions) * 100).toFixed(1)
    : '0';

  return (
    <div className="page">
      <div className="container">
        <div className={styles.header}>
          <div>
            <h1 className={styles.greeting}>
              Welcome back, <span className={styles.name}>{user?.display_name || user?.username}</span>
            </h1>
            <p className={styles.subtitle}>Here's your practice overview</p>
          </div>
        </div>

        {/* Stats Cards */}
        <div className={`grid grid-4 ${styles.statsGrid}`}>
          <div className={`card ${styles.statCard}`}>
            <div className={styles.statIcon}>📝</div>
            <div className={styles.statValue}>{stats?.total_submissions || 0}</div>
            <div className={styles.statLabel}>Total Submissions</div>
          </div>
          <div className={`card ${styles.statCard}`}>
            <div className={styles.statIcon}>✅</div>
            <div className={styles.statValue}>{acceptRate}%</div>
            <div className={styles.statLabel}>Acceptance Rate</div>
          </div>
          <div className={`card ${styles.statCard}`}>
            <div className={styles.statIcon}>👥</div>
            <div className={styles.statValue}>{stats?.mock_sessions_count || 0}</div>
            <div className={styles.statLabel}>Mock Interviews</div>
          </div>
          <div className={`card ${styles.statCard}`}>
            <div className={styles.statIcon}>⭐</div>
            <div className={styles.statValue}>
              {stats?.avg_mock_rating ? stats.avg_mock_rating.toFixed(1) : '—'}
            </div>
            <div className={styles.statLabel}>Avg Rating</div>
          </div>
        </div>

        {/* Difficulty Breakdown */}
        <div className={`grid grid-2 ${styles.sectionGrid}`}>
          <div className="card">
            <h3 className={styles.sectionTitle}>Problems Solved</h3>
            <div className={styles.difficultyBars}>
              <div className={styles.diffRow}>
                <span className="badge badge-easy">Easy</span>
                <div className={styles.bar}>
                  <div className={styles.barFill} style={{
                    width: `${Math.min((stats?.easy_solved || 0) * 10, 100)}%`,
                    background: 'var(--color-success)'
                  }} />
                </div>
                <span className={styles.diffCount}>{stats?.easy_solved || 0}</span>
              </div>
              <div className={styles.diffRow}>
                <span className="badge badge-medium">Medium</span>
                <div className={styles.bar}>
                  <div className={styles.barFill} style={{
                    width: `${Math.min((stats?.medium_solved || 0) * 10, 100)}%`,
                    background: 'var(--color-warning)'
                  }} />
                </div>
                <span className={styles.diffCount}>{stats?.medium_solved || 0}</span>
              </div>
              <div className={styles.diffRow}>
                <span className="badge badge-hard">Hard</span>
                <div className={styles.bar}>
                  <div className={styles.barFill} style={{
                    width: `${Math.min((stats?.hard_solved || 0) * 10, 100)}%`,
                    background: 'var(--color-error)'
                  }} />
                </div>
                <span className={styles.diffCount}>{stats?.hard_solved || 0}</span>
              </div>
            </div>
          </div>

          <div className="card">
            <h3 className={styles.sectionTitle}>Quick Actions</h3>
            <div className={styles.quickActions}>
              <Link to="/problems" className={styles.actionBtn}>
                <span className={styles.actionIcon}>💡</span>
                <div>
                  <div className={styles.actionTitle}>Solve Problems</div>
                  <div className={styles.actionDesc}>Practice individual coding problems</div>
                </div>
              </Link>
              <Link to="/oa" className={styles.actionBtn}>
                <span className={styles.actionIcon}>⏱️</span>
                <div>
                  <div className={styles.actionTitle}>Start OA Session</div>
                  <div className={styles.actionDesc}>Timed assessment simulation</div>
                </div>
              </Link>
              <Link to="/mock" className={styles.actionBtn}>
                <span className={styles.actionIcon}>👥</span>
                <div>
                  <div className={styles.actionTitle}>Mock Interview</div>
                  <div className={styles.actionDesc}>Practice with a peer</div>
                </div>
              </Link>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
