import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery, useMutation } from '@tanstack/react-query';
import api, { type MockSession } from '../api/client';
import styles from './MockLobby.module.css';

interface QueueStatusResponse {
  in_queue: boolean;
  queue_entry?: {
    id: string;
    preferred_role: string;
    difficulty_pref: string;
    topics: string[];
    status: string;
  };
}

export default function MockLobby() {
  const navigate = useNavigate();

  // Settings state
  const [role, setRole] = useState<'interviewer' | 'interviewee' | 'any'>('any');
  const [difficulty, setDifficulty] = useState<'easy' | 'medium' | 'hard'>('medium');
  const [topicInput, setTopicInput] = useState('');
  const [topics, setTopics] = useState<string[]>([]);
  const [error, setError] = useState('');

  // Queue status state
  const [inQueue, setInQueue] = useState(false);

  // Fetch current queue status
  const { data: queueData, refetch: refetchQueueStatus } = useQuery<QueueStatusResponse>({
    queryKey: ['queueStatus'],
    queryFn: async () => {
      const { data } = await api.get('/mock/queue/status');
      return data;
    },
    refetchInterval: (query) => {
      // If we are currently in queue, poll status every 3 seconds to check for match
      return query.state.data?.in_queue ? 3000 : false;
    },
  });

  // Watch queue status shifts (e.g. if we get matched)
  useEffect(() => {
    if (queueData) {
      setInQueue(queueData.in_queue);
      
      // If queue status returned NOT in_queue but we previously thought we were, 
      // let's check if we matched by fetching active mock sessions
      if (!queueData.in_queue && inQueue) {
        checkForMatch();
      }
    }
  }, [queueData]);

  // Check if we have any active mock sessions
  const checkForMatch = async () => {
    try {
      const { data } = await api.get('/mock/sessions?page=1&page_size=5');
      const activeSession = (data.data || []).find((s: MockSession) => s.status === 'pending' || s.status === 'active');
      if (activeSession) {
        navigate(`/mock/${activeSession.room_code}`);
      }
    } catch (err) {
      console.error('Error checking for match', err);
    }
  };

  // Join Queue Mutation
  const joinQueueMutation = useMutation({
    mutationFn: async () => {
      setError('');
      const { data } = await api.post('/mock/queue', {
        preferred_role: role,
        difficulty_pref: difficulty,
        topics,
      });
      return data;
    },
    onSuccess: (data) => {
      setInQueue(true);
      refetchQueueStatus();
      if (data.matched && data.session) {
        navigate(`/mock/${data.session.room_code}`);
      }
    },
    onError: (err: any) => {
      setError(err.response?.data?.message || err.message || 'Failed to join queue');
    },
  });

  // Leave Queue Mutation
  const leaveQueueMutation = useMutation({
    mutationFn: async () => {
      const { data } = await api.delete('/mock/queue');
      return data;
    },
    onSuccess: () => {
      setInQueue(false);
      refetchQueueStatus();
    },
    onError: (err: any) => {
      alert(err.response?.data?.message || err.message || 'Failed to leave queue');
    },
  });

  const handleAddTopic = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && topicInput.trim()) {
      e.preventDefault();
      if (!topics.includes(topicInput.trim())) {
        setTopics([...topics, topicInput.trim()]);
      }
      setTopicInput('');
    }
  };

  const handleRemoveTopic = (idx: number) => {
    setTopics(topics.filter((_, i) => i !== idx));
  };

  return (
    <div className="page">
      <div className="container">
        <div className={styles.header}>
          <h1 className={styles.title}>Peer-to-Peer Mock Interviews</h1>
          <p className={styles.subtitle}>
            Practice coding interviews live with peers. Take turns as interviewer and candidate.
          </p>
        </div>

        <div className={styles.content}>
          {inQueue ? (
            /* Waiting / Queue Status Screen */
            <div className="card text-center" style={{ maxWidth: 500, margin: '0 auto' }}>
              <div className={styles.radarWrapper}>
                <div className={styles.radarRing} />
                <div className={styles.radarRingDelay1} />
                <div className={styles.radarRingDelay2} />
                <div className={styles.radarDot} />
              </div>
              <h3 className={styles.queueTitle}>Finding your match...</h3>
              <p className="text-muted" style={{ marginBottom: 'var(--space-6)' }}>
                Matching you with a peer of similar preferences. This usually takes less than 2 minutes.
              </p>
              
              <div className={styles.queueSpecs}>
                <div className={styles.specItem}>
                  <span className={styles.specLabel}>Role</span>
                  <span className={styles.specVal}>{queueData?.queue_entry?.preferred_role.toUpperCase() || role.toUpperCase()}</span>
                </div>
                <div className={styles.specItem}>
                  <span className={styles.specLabel}>Difficulty</span>
                  <span className={styles.specVal}>{queueData?.queue_entry?.difficulty_pref.toUpperCase() || difficulty.toUpperCase()}</span>
                </div>
              </div>

              <button
                className="btn btn-secondary"
                style={{ width: '100%', marginTop: 'var(--space-6)' }}
                onClick={() => leaveQueueMutation.mutate()}
                disabled={leaveQueueMutation.isPending}
              >
                Cancel Matching
              </button>
            </div>
          ) : (
            /* Configure Match Panel */
            <div className="card" style={{ maxWidth: 600, margin: '0 auto' }}>
              <h3 className={styles.sectionTitle}>Set Match Preferences</h3>
              {error && <div className={styles.error}>{error}</div>}

              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  joinQueueMutation.mutate();
                }}
                className={styles.form}
              >
                <div className={styles.field}>
                  <label className="label">Preferred Interview Role</label>
                  <div className={styles.selectorGrid}>
                    <button
                      type="button"
                      className={`btn ${role === 'any' ? 'btn-primary' : 'btn-secondary'} btn-sm`}
                      onClick={() => setRole('any')}
                    >
                      ANY ROLE
                    </button>
                    <button
                      type="button"
                      className={`btn ${role === 'interviewer' ? 'btn-primary' : 'btn-secondary'} btn-sm`}
                      onClick={() => setRole('interviewer')}
                    >
                      INTERVIEWER
                    </button>
                    <button
                      type="button"
                      className={`btn ${role === 'interviewee' ? 'btn-primary' : 'btn-secondary'} btn-sm`}
                      onClick={() => setRole('interviewee')}
                    >
                      CANDIDATE
                    </button>
                  </div>
                </div>

                <div className={styles.field}>
                  <label className="label">Question Difficulty</label>
                  <div className={styles.selectorGrid}>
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

                <div className={styles.field}>
                  <label className="label" htmlFor="topic-input">Topics / Algorithms (Optional)</label>
                  <input
                    id="topic-input"
                    type="text"
                    className="input"
                    placeholder="Type topic (e.g. Trees, DP) and press Enter"
                    value={topicInput}
                    onChange={(e) => setTopicInput(e.target.value)}
                    onKeyDown={handleAddTopic}
                  />
                  <div className={styles.tagList}>
                    {topics.map((tag, idx) => (
                      <span key={tag} className={styles.tag}>
                        {tag}
                        <button
                          type="button"
                          className={styles.tagRemove}
                          onClick={() => handleRemoveTopic(idx)}
                        >
                          ×
                        </button>
                      </span>
                    ))}
                  </div>
                </div>

                <button
                  type="submit"
                  className="btn btn-primary btn-lg"
                  style={{ width: '100%', marginTop: 'var(--space-4)' }}
                  disabled={joinQueueMutation.isPending}
                >
                  {joinQueueMutation.isPending ? 'Joining Queue...' : 'Find Interview Match →'}
                </button>
              </form>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
