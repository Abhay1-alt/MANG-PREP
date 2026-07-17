import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import api, { type Problem, type PaginatedResponse } from '../api/client';
import styles from './Problems.module.css';

export default function Problems() {
  const [page, setPage] = useState(1);
  const [difficulty, setDifficulty] = useState('');
  const [search, setSearch] = useState('');

  const { data, isLoading } = useQuery<PaginatedResponse<Problem>>({
    queryKey: ['problems', page, difficulty, search],
    queryFn: async () => {
      const params = new URLSearchParams();
      params.set('page', String(page));
      params.set('page_size', '20');
      if (difficulty) params.set('difficulty', difficulty);
      if (search) params.set('search', search);
      const { data } = await api.get(`/problems?${params}`);
      return data;
    },
  });

  return (
    <div className="page">
      <div className="container">
        <div className={styles.header}>
          <h1 className={styles.title}>Problem Bank</h1>
          <p className={styles.subtitle}>
            {data?.total || 0} problems to sharpen your skills
          </p>
        </div>

        {/* Filters */}
        <div className={styles.filters}>
          <input
            type="text"
            className={`input ${styles.searchInput}`}
            placeholder="Search problems..."
            value={search}
            onChange={(e) => { setSearch(e.target.value); setPage(1); }}
          />
          <div className={styles.filterButtons}>
            {['', 'easy', 'medium', 'hard'].map((d) => (
              <button
                key={d}
                className={`btn ${difficulty === d ? 'btn-primary' : 'btn-secondary'} btn-sm`}
                onClick={() => { setDifficulty(d); setPage(1); }}
              >
                {d || 'All'}
              </button>
            ))}
          </div>
        </div>

        {/* Problem List */}
        <div className={styles.list}>
          {isLoading ? (
            Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className={`card ${styles.skeleton}`}>
                <div className="skeleton" style={{ height: 20, width: '60%' }} />
                <div className="skeleton" style={{ height: 14, width: '30%', marginTop: 8 }} />
              </div>
            ))
          ) : data?.data?.length ? (
            data.data.map((problem, i) => (
              <Link
                key={problem.id}
                to={`/problems/${problem.slug}`}
                className={`card ${styles.problemCard}`}
                style={{ animationDelay: `${i * 0.05}s` }}
              >
                <div className={styles.problemMain}>
                  <h3 className={styles.problemTitle}>{problem.title}</h3>
                  <div className={styles.problemTags}>
                    {problem.tags?.slice(0, 3).map((tag) => (
                      <span key={tag} className={styles.tag}>{tag}</span>
                    ))}
                  </div>
                </div>
                <span className={`badge badge-${problem.difficulty}`}>
                  {problem.difficulty}
                </span>
              </Link>
            ))
          ) : (
            <div className={styles.empty}>
              <p>No problems found. Try adjusting your filters.</p>
            </div>
          )}
        </div>

        {/* Pagination */}
        {data && data.total_pages > 1 && (
          <div className={styles.pagination}>
            <button
              className="btn btn-secondary btn-sm"
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={page <= 1}
            >
              ← Previous
            </button>
            <span className={styles.pageInfo}>
              Page {page} of {data.total_pages}
            </span>
            <button
              className="btn btn-secondary btn-sm"
              onClick={() => setPage((p) => Math.min(data.total_pages, p + 1))}
              disabled={page >= data.total_pages}
            >
              Next →
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
