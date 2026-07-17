import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation } from '@tanstack/react-query';
import Editor from '@monaco-editor/react';
import api, { type Problem, type TestCase, type Submission } from '../api/client';
import { useAuthStore } from '../store/authStore';
import styles from './ProblemDetail.module.css';

interface ProblemDetailResponse {
  problem: Problem;
  test_cases: TestCase[];
}

export default function ProblemDetail() {
  const { slug } = useParams<{ slug: string }>();
  const { isAuthenticated } = useAuthStore();
  const navigate = useNavigate();

  const [language, setLanguage] = useState<string>('python');
  const [code, setCode] = useState<string>('');
  const [activeTab, setActiveTab] = useState<'description' | 'submissions'>('description');
  const [customInput, setCustomInput] = useState<string>('');
  const [outputTab, setOutputTab] = useState<'output' | 'testcases'>('testcases');
  
  // Execution state
  const [isRunning, setIsRunning] = useState(false);
  const [runResult, setRunResult] = useState<{
    stdout: string;
    stderr: string;
    exit_code: number;
    runtime_ms: number;
  } | null>(null);

  const [submitResult, setSubmitResult] = useState<Submission | null>(null);

  // Fetch problem details
  const { data, isLoading, error } = useQuery<ProblemDetailResponse>({
    queryKey: ['problemDetail', slug],
    queryFn: async () => {
      const { data } = await api.get(`/problems/${slug}`);
      return data;
    },
  });

  const problem = data?.problem;
  const testCases = data?.test_cases || [];

  // Set default language and code when problem loads
  useEffect(() => {
    if (problem) {
      const defaultLang = Object.keys(problem.starter_code)[0] || 'python';
      setLanguage(defaultLang);
      setCode(problem.starter_code[defaultLang] || '');
      if (testCases.length > 0) {
        setCustomInput(testCases[0].input);
      }
    }
  }, [problem]);

  // Handle language change
  const handleLanguageChange = (newLang: string) => {
    setLanguage(newLang);
    if (problem && problem.starter_code[newLang]) {
      setCode(problem.starter_code[newLang]);
    } else {
      setCode('');
    }
  };

  // Run Code mutation
  const runMutation = useMutation({
    mutationFn: async () => {
      setIsRunning(true);
      setRunResult(null);
      setSubmitResult(null);
      setOutputTab('output');
      const { data } = await api.post('/run', {
        language,
        code,
        stdin: customInput,
      });
      return data;
    },
    onSuccess: (data) => {
      setRunResult(data);
      setIsRunning(false);
    },
    onError: (err: any) => {
      setIsRunning(false);
      setRunResult({
        stdout: '',
        stderr: err.response?.data?.message || err.message || 'Execution error',
        exit_code: -1,
        runtime_ms: 0,
      });
    },
  });

  // Submit Code mutation
  const submitMutation = useMutation({
    mutationFn: async () => {
      if (!isAuthenticated) {
        navigate('/auth');
        return;
      }
      setIsRunning(true);
      setRunResult(null);
      setSubmitResult(null);
      setOutputTab('output');
      const { data } = await api.post('/submissions', {
        problem_id: problem?.id,
        language,
        code,
      });
      return data;
    },
    onSuccess: (data) => {
      setSubmitResult(data);
      setIsRunning(false);
    },
    onError: (err: any) => {
      setIsRunning(false);
      alert(err.response?.data?.message || err.message || 'Submission failed');
    },
  });

  // Fetch Submissions
  const { data: submissions, refetch: refetchSubmissions } = useQuery<Submission[]>({
    queryKey: ['mySubmissions', problem?.id],
    queryFn: async () => {
      const { data } = await api.get(`/submissions?problem_id=${problem?.id}`);
      // The endpoint returns a PaginatedResponse, we unpack it
      return data.data || [];
    },
    enabled: !!problem && isAuthenticated && activeTab === 'submissions',
  });

  if (isLoading) {
    return (
      <div className="page flex items-center justify-center">
        <div className="skeleton" style={{ width: '90%', height: '80vh' }} />
      </div>
    );
  }

  if (error || !problem) {
    return (
      <div className="page flex items-center justify-center">
        <div className="card text-center">
          <h2>Problem Not Found</h2>
          <p className="text-muted">The problem you are looking for does not exist.</p>
        </div>
      </div>
    );
  }

  return (
    <div className="split-pane">
      {/* Left Pane: Info, Description, Submissions */}
      <div className="split-pane-left">
        <div className={styles.leftContainer}>
          <div className={styles.tabs}>
            <button
              className={`${styles.tabBtn} ${activeTab === 'description' ? styles.activeTab : ''}`}
              onClick={() => setActiveTab('description')}
            >
              Description
            </button>
            {isAuthenticated && (
              <button
                className={`${styles.tabBtn} ${activeTab === 'submissions' ? styles.activeTab : ''}`}
                onClick={() => {
                  setActiveTab('submissions');
                  refetchSubmissions();
                }}
              >
                Submissions
              </button>
            )}
          </div>

          <div className={styles.tabContent}>
            {activeTab === 'description' ? (
              <div className={styles.descriptionSection}>
                <div className={styles.header}>
                  <h1 className={styles.title}>{problem.title}</h1>
                  <div className={styles.badges}>
                    <span className={`badge badge-${problem.difficulty}`}>{problem.difficulty}</span>
                    {problem.tags?.map((t) => (
                      <span key={t} className={styles.tagBadge}>{t}</span>
                    ))}
                  </div>
                </div>

                <div className={styles.markdownContent} dangerouslySetInnerHTML={{ __html: problem.description }} />

                {problem.constraints && (
                  <div className={styles.constraintsSection}>
                    <h3 className={styles.subheading}>Constraints</h3>
                    <div className={styles.markdownContent} dangerouslySetInnerHTML={{ __html: problem.constraints }} />
                  </div>
                )}
              </div>
            ) : (
              <div className={styles.submissionsSection}>
                <h3 className={styles.subheading}>My Submissions</h3>
                <div className={styles.submissionList}>
                  {submissions && submissions.length > 0 ? (
                    submissions.map((sub) => (
                      <div key={sub.id} className={styles.subRow}>
                        <div className={styles.subMeta}>
                          <span className={`badge ${sub.status === 'accepted' ? 'badge-easy' : 'badge-hard'}`}>
                            {sub.status.replace('_', ' ')}
                          </span>
                          <span className={styles.subTime}>{new Date(sub.created_at).toLocaleString()}</span>
                        </div>
                        <div className={styles.subStats}>
                          <span>Lang: {sub.language}</span>
                          {sub.runtime_ms !== null && <span>Runtime: {sub.runtime_ms} ms</span>}
                        </div>
                      </div>
                    ))
                  ) : (
                    <p className="text-muted">No submissions yet for this problem.</p>
                  )}
                </div>
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Right Pane: Code Editor and Console */}
      <div className="split-pane-right">
        {/* Editor Controls */}
        <div className={styles.editorControls}>
          <select
            value={language}
            onChange={(e) => handleLanguageChange(e.target.value)}
            className={`input ${styles.langSelect}`}
          >
            {Object.keys(problem.starter_code).map((lang) => (
              <option key={lang} value={lang}>
                {lang.toUpperCase()}
              </option>
            ))}
          </select>
        </div>

        {/* Monaco Editor */}
        <div className={styles.editorWrapper}>
          <Editor
            height="100%"
            language={language === 'cpp' ? 'cpp' : language === 'java' ? 'java' : language === 'javascript' ? 'javascript' : language === 'go' ? 'go' : 'python'}
            theme="vs-dark"
            value={code}
            onChange={(val) => setCode(val || '')}
            options={{
              minimap: { enabled: false },
              fontSize: 14,
              lineNumbers: 'on',
              roundedSelection: false,
              scrollBeyondLastLine: false,
              readOnly: isRunning,
              automaticLayout: true,
            }}
          />
        </div>

        {/* Console / Output Panel */}
        <div className={styles.consoleWrapper}>
          <div className={styles.consoleHeader}>
            <div className={styles.consoleTabs}>
              <button
                className={`${styles.consoleTabBtn} ${outputTab === 'testcases' ? styles.activeConsoleTab : ''}`}
                onClick={() => setOutputTab('testcases')}
              >
                Test Cases
              </button>
              <button
                className={`${styles.consoleTabBtn} ${outputTab === 'output' ? styles.activeConsoleTab : ''}`}
                onClick={() => setOutputTab('output')}
              >
                Result {isRunning && <span className={styles.pulseDot} />}
              </button>
            </div>
            <div className={styles.actions}>
              <button
                className="btn btn-secondary btn-sm"
                onClick={() => runMutation.mutate()}
                disabled={isRunning}
              >
                Run Code
              </button>
              <button
                className="btn btn-primary btn-sm"
                onClick={() => submitMutation.mutate()}
                disabled={isRunning}
              >
                Submit
              </button>
            </div>
          </div>

          <div className={styles.consoleBody}>
            {outputTab === 'testcases' ? (
              <div className={styles.testCasesContainer}>
                {testCases.map((tc, idx) => (
                  <div key={tc.id} className={styles.testCaseItem}>
                    <div className={styles.testCaseHeader}>Case {idx + 1}</div>
                    <div className={styles.testCaseBody}>
                      <div className={styles.testCaseIO}>
                        <span className={styles.ioLabel}>Input:</span>
                        <pre className={styles.ioVal}>{tc.input}</pre>
                      </div>
                      <div className={styles.testCaseIO}>
                        <span className={styles.ioLabel}>Expected:</span>
                        <pre className={styles.ioVal}>{tc.expected_output}</pre>
                      </div>
                    </div>
                  </div>
                ))}
                <div className={styles.customInputSection}>
                  <label className="label">Custom Test Input (stdin)</label>
                  <textarea
                    className="input"
                    rows={3}
                    value={customInput}
                    onChange={(e) => setCustomInput(e.target.value)}
                  />
                </div>
              </div>
            ) : (
              <div className={styles.outputContainer}>
                {isRunning && <p className="text-muted">Running test cases...</p>}
                
                {!isRunning && !runResult && !submitResult && (
                  <p className="text-muted">Run or submit code to view results.</p>
                )}

                {/* Test Run Result */}
                {runResult && (
                  <div className={styles.resultDetails}>
                    <h4 className={runResult.exit_code === 0 ? styles.successHeader : styles.errorHeader}>
                      {runResult.exit_code === 0 ? 'Run Finished' : 'Execution Failed'}
                    </h4>
                    <div className={styles.resultStats}>
                      <span>Exit Code: {runResult.exit_code}</span>
                      <span>Runtime: {runResult.runtime_ms} ms</span>
                    </div>
                    {runResult.stdout && (
                      <div className={styles.outputBox}>
                        <div className={styles.boxLabel}>Stdout:</div>
                        <pre className={styles.boxContent}>{runResult.stdout}</pre>
                      </div>
                    )}
                    {runResult.stderr && (
                      <div className={styles.outputBox}>
                        <div className={styles.boxLabel}>Stderr / Compiler Info:</div>
                        <pre className={styles.boxContentError}>{runResult.stderr}</pre>
                      </div>
                    )}
                  </div>
                )}

                {/* Submit Result */}
                {submitResult && (
                  <div className={styles.resultDetails}>
                    <h3 className={submitResult.status === 'accepted' ? styles.successHeader : styles.errorHeader}>
                      {submitResult.status.toUpperCase().replace('_', ' ')}
                    </h3>
                    <div className={styles.resultStats}>
                      {submitResult.runtime_ms !== null && <span>Runtime: {submitResult.runtime_ms} ms</span>}
                      {submitResult.memory_kb !== null && <span>Memory: {submitResult.memory_kb} KB</span>}
                    </div>

                    {submitResult.test_results && submitResult.test_results.length > 0 && (
                      <div className={styles.testResultList}>
                        <h4 className={styles.subheading}>Test Cases Verdicts</h4>
                        {submitResult.test_results.map((tr, idx) => (
                          <div key={idx} className={`${styles.verdictItem} ${tr.passed ? styles.verdictPassed : styles.verdictFailed}`}>
                            <span>Test Case {idx + 1}: {tr.passed ? 'PASSED' : 'FAILED'}</span>
                            <span className={styles.verdictRuntime}>{tr.runtime_ms} ms</span>
                          </div>
                        ))}
                      </div>
                    )}

                    {submitResult.stderr && (
                      <div className={styles.outputBox}>
                        <div className={styles.boxLabel}>Compilation/Error details:</div>
                        <pre className={styles.boxContentError}>{submitResult.stderr}</pre>
                      </div>
                    )}
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
