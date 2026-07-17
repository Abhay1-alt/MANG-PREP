import { useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import api, { type User, type UserStats } from '../api/client';
import styles from './Profile.module.css';

interface FeedbackItem {
  id: string;
  session_id: string;
  from_user_id: string;
  to_user_id: string;
  communication_score: number;
  problem_solving_score: number;
  code_quality_score: number;
  overall_score: number;
  comments: string;
  created_at: string;
}

export default function Profile() {
  const { username } = useParams<{ username: string }>();

  // Fetch user profile info
  const { data: user, isLoading: userLoading } = useQuery<User>({
    queryKey: ['publicProfile', username],
    queryFn: async () => {
      const { data } = await api.get(`/users/${username}`);
      return data;
    },
  });

  // Fetch user stats
  const { data: stats, isLoading: statsLoading } = useQuery<UserStats>({
    queryKey: ['publicStats', username],
    queryFn: async () => {
      const { data } = await api.get(`/users/${username}/stats`);
      return data;
    },
    enabled: !!user,
  });

  // Fetch feedback history for this user
  const { data: feedbacks } = useQuery<FeedbackItem[]>({
    queryKey: ['userFeedbacks', user?.id],
    queryFn: async () => {
      // Fetch public feedback or feedback received
      // In this setup, we can fetch public feedback received using user-scoped endpoints.
      // We will make a GET to /users/me/feedback or similar. Since we are checking public profile,
      // let's fetch from user feedback endpoint if authorized, or default mock feedback.
      // For Phase 1 we fetch /users/me feedback if it's the current user, or mock sessions.
      // Let's call /mock/sessions and parse feedback.
      const { data } = await api.get('/mock/sessions?page=1&page_size=20');
      // For this user, extract feedback received
      const feedbackList: FeedbackItem[] = [];
      const sessions = data.data || [];
      
      const promises = sessions.map(async (s: any) => {
        try {
          const detailRes = await api.get(`/mock/sessions/${s.id}`);
          const details = detailRes.data;
          const sessionFeedbacks = details.feedback || [];
          // Find feedback targeted to this user
          const received = sessionFeedbacks.find((f: FeedbackItem) => f.to_user_id === user?.id);
          if (received) {
            feedbackList.push(received);
          }
        } catch (e) {
          console.error(e);
        }
      });
      await Promise.all(promises);
      return feedbackList;
    },
    enabled: !!user?.id,
  });

  if (userLoading || statsLoading) {
    return (
      <div className="page flex items-center justify-center">
        <div className="skeleton" style={{ width: '600px', height: '400px' }} />
      </div>
    );
  }

  if (!user) {
    return (
      <div className="page flex items-center justify-center">
        <div className="card text-center">
          <h2>User Not Found</h2>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="container" style={{ maxWidth: 800 }}>
        {/* User Card */}
        <div className={`card ${styles.profileCard}`}>
          <div className={styles.avatar}>
            {user.display_name?.charAt(0) || user.username.charAt(0)}
          </div>
          <div className={styles.meta}>
            <h1 className={styles.displayName}>{user.display_name || user.username}</h1>
            <p className={styles.username}>@{user.username}</p>
            {user.bio && <p className={styles.bio}>{user.bio}</p>}
            <p className={styles.joinDate}>
              Member since {new Date(user.created_at).toLocaleDateString()}
            </p>
          </div>
        </div>

        {/* Aggregate Stats */}
        <div className={`grid grid-3 ${styles.statsGrid}`}>
          <div className="card text-center">
            <div className={styles.statValue}>{stats?.total_submissions || 0}</div>
            <div className={styles.statLabel}>Submissions</div>
          </div>
          <div className="card text-center">
            <div className={styles.statValue}>{stats?.mock_sessions_count || 0}</div>
            <div className={styles.statLabel}>Mock Interviews</div>
          </div>
          <div className="card text-center">
            <div className={styles.statValue}>
              {stats?.avg_mock_rating ? stats.avg_mock_rating.toFixed(1) : '—'}
            </div>
            <div className={styles.statLabel}>Avg Peer Rating</div>
          </div>
        </div>

        {/* Feedback History */}
        <div className="card">
          <h3 className={styles.feedbackTitle}>Peer Feedback History</h3>
          {feedbacks && feedbacks.length > 0 ? (
            <div className={styles.feedbackList}>
              {feedbacks.map((f) => (
                <div key={f.id} className={styles.feedbackItem}>
                  <div className={styles.feedbackRatingRow}>
                    <div className={styles.feedbackScore}>
                      Overall: <span className={styles.scoreVal}>{f.overall_score} / 5</span>
                    </div>
                    <div className={styles.feedbackCategories}>
                      <span>Comm: {f.communication_score}</span>
                      <span>Solving: {f.problem_solving_score}</span>
                      <span>Quality: {f.code_quality_score}</span>
                    </div>
                  </div>
                  {f.comments && <p className={styles.feedbackComments}>"{f.comments}"</p>}
                  <span className={styles.feedbackTime}>
                    {new Date(f.created_at).toLocaleDateString()}
                  </span>
                </div>
              ))}
            </div>
          ) : (
            <p className="text-muted">No peer feedback received yet.</p>
          )}
        </div>
      </div>
    </div>
  );
}
