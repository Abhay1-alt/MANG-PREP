import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import { describe, it, expect } from 'vitest';
import Navbar from './Navbar';

describe('Navbar Component', () => {
  it('renders logo and default navigation links', () => {
    render(
      <BrowserRouter>
        <Navbar />
      </BrowserRouter>
    );

    // Assert branding/logo text is visible
    expect(screen.getByText('Mango Prep')).toBeInTheDocument();
    
    // Assert public problem list link is visible
    expect(screen.getByText('Problems')).toBeInTheDocument();
  });
});
