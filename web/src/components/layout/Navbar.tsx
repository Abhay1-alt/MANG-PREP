import { Link, useNavigate } from 'react-router-dom';
import { useAuthStore } from '../../store/authStore';
import styles from './Navbar.module.css';

export default function Navbar() {
  const { isAuthenticated, user, logout } = useAuthStore();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/');
  };

  return (
    <nav className={styles.nav}>
      <div className={styles.container}>
        <Link to="/" className={styles.logo}>
          <span className={styles.logoIcon}>⚡</span>
          <span className={styles.logoText}>Mango Prep</span>
        </Link>

        <div className={styles.links}>
          <Link to="/problems" className={styles.link}>Problems</Link>
          {isAuthenticated && (
            <>
              <Link to="/dashboard" className={styles.link}>Dashboard</Link>
              <Link to="/oa" className={styles.link}>OA Practice</Link>
              <Link to="/mock" className={styles.link}>Mock Interview</Link>
            </>
          )}
        </div>

        <div className={styles.actions}>
          {isAuthenticated ? (
            <div className={styles.userMenu}>
              <Link to={`/profile/${user?.username}`} className={styles.avatar}>
                {user?.display_name?.charAt(0) || user?.username?.charAt(0) || '?'}
              </Link>
              <button onClick={handleLogout} className="btn btn-ghost btn-sm">
                Logout
              </button>
            </div>
          ) : (
            <div className={styles.authButtons}>
              <Link to="/auth" className="btn btn-ghost btn-sm">Login</Link>
              <Link to="/auth?mode=register" className="btn btn-primary btn-sm">Sign Up</Link>
            </div>
          )}
        </div>
      </div>
    </nav>
  );
}
