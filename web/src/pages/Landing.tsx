import { Link } from 'react-router-dom';
import styles from './Landing.module.css';

export default function Landing() {
  return (
    <div className={styles.landing}>
      {/* Animated background */}
      <div className={styles.bgGrid} />
      <div className={styles.bgGlow1} />
      <div className={styles.bgGlow2} />

      {/* Hero Section */}
      <section className={styles.hero}>
        <div className="container">
          <div className={styles.heroContent}>
            <div className={styles.badge}>
              <span className={styles.badgeDot} />
              Open Source • Free Forever
            </div>
            <h1 className={styles.heroTitle}>
              Ace Your Tech Interviews<br />
              <span className={styles.gradient}>With Real Practice</span>
            </h1>
            <p className={styles.heroSubtitle}>
              The only platform that combines timed Online Assessments
              and peer-to-peer mock interviews. Practice like the real thing,
              not just toy problems.
            </p>
            <div className={styles.heroCTA}>
              <Link to="/auth?mode=register" className="btn btn-primary btn-lg">
                Get Started Free →
              </Link>
              <Link to="/problems" className="btn btn-secondary btn-lg">
                Browse Problems
              </Link>
            </div>
            <div className={styles.heroStats}>
              <div className={styles.stat}>
                <span className={styles.statNumber}>20+</span>
                <span className={styles.statLabel}>Curated Problems</span>
              </div>
              <div className={styles.statDivider} />
              <div className={styles.stat}>
                <span className={styles.statNumber}>5</span>
                <span className={styles.statLabel}>Languages</span>
              </div>
              <div className={styles.statDivider} />
              <div className={styles.stat}>
                <span className={styles.statNumber}>∞</span>
                <span className={styles.statLabel}>Mock Interviews</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section className={styles.features}>
        <div className="container">
          <h2 className={styles.sectionTitle}>
            Everything You Need to{' '}
            <span className={styles.gradient}>Land the Offer</span>
          </h2>
          <div className={`grid grid-3 ${styles.featureGrid}`}>
            <div className={`card ${styles.featureCard}`}>
              <div className={styles.featureIcon}>⏱️</div>
              <h3 className={styles.featureTitle}>Timed OA Practice</h3>
              <p className={styles.featureDesc}>
                Simulate real online assessments with countdown timers,
                multiple problems, and auto-submit. Just like the real thing.
              </p>
            </div>
            <div className={`card ${styles.featureCard}`}>
              <div className={styles.featureIcon}>👥</div>
              <h3 className={styles.featureTitle}>Peer Mock Interviews</h3>
              <p className={styles.featureDesc}>
                Get matched with other students for live coding interviews.
                Collaborative editor, real-time chat, and structured feedback.
              </p>
            </div>
            <div className={`card ${styles.featureCard}`}>
              <div className={styles.featureIcon}>🔒</div>
              <h3 className={styles.featureTitle}>Secure Sandbox</h3>
              <p className={styles.featureDesc}>
                Run code in isolated Docker containers. Python, JavaScript,
                Go, C++, and Java — all with resource limits and no network.
              </p>
            </div>
            <div className={`card ${styles.featureCard}`}>
              <div className={styles.featureIcon}>📊</div>
              <h3 className={styles.featureTitle}>Track Progress</h3>
              <p className={styles.featureDesc}>
                Dashboard with submission history, acceptance rates,
                difficulty breakdown, and mock interview ratings.
              </p>
            </div>
            <div className={`card ${styles.featureCard}`}>
              <div className={styles.featureIcon}>✨</div>
              <h3 className={styles.featureTitle}>Monaco Editor</h3>
              <p className={styles.featureDesc}>
                VS Code's editor engine in the browser. Syntax highlighting,
                autocomplete, and keyboard shortcuts you already know.
              </p>
            </div>
            <div className={`card ${styles.featureCard}`}>
              <div className={styles.featureIcon}>🚀</div>
              <h3 className={styles.featureTitle}>Open Source</h3>
              <p className={styles.featureDesc}>
                Built with Go, React, and PostgreSQL. Deploy on Fly.io in
                minutes. Fork it, contribute, make it yours.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.cta}>
        <div className="container text-center">
          <h2 className={styles.ctaTitle}>
            Ready to Start Practicing?
          </h2>
          <p className={styles.ctaDesc}>
            Join hundreds of students already preparing for their dream internships and full-time offers.
          </p>
          <Link to="/auth?mode=register" className="btn btn-primary btn-lg">
            Create Free Account →
          </Link>
        </div>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className="container">
          <div className={styles.footerContent}>
            <div className={styles.footerLogo}>
              <span>⚡</span> Mango Prep
            </div>
            <p className={styles.footerText}>
              Built with ❤️ for students, by students. MIT Licensed.
            </p>
            <div className={styles.footerLinks}>
              <a href="https://github.com/mango-prep/mango-prep" target="_blank" rel="noopener noreferrer">GitHub</a>
              <Link to="/problems">Problems</Link>
              <Link to="/auth">Get Started</Link>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}
