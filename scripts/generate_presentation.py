import os
from fpdf import FPDF

class PresentationPDF(FPDF):
    def header(self):
        # Background color
        self.set_fill_color(10, 14, 26) # #0a0e1a
        self.rect(0, 0, 297, 210, "F")
        
        # Border glow line at top
        self.set_fill_color(99, 102, 241) # #6366f1
        self.rect(0, 0, 297, 3, "F")

    def footer(self):
        # Footer text
        self.set_y(-15)
        self.set_font("helvetica", "I", 8)
        self.set_text_color(148, 163, 184) # #94a3b8
        self.cell(0, 10, f"Page {self.page_no()} | Mango Prep Presentation - Confidential & Open Source", align="C")

def create_slide_title(pdf, title):
    pdf.set_font("helvetica", "B", 24)
    pdf.set_text_color(99, 102, 241) # Electric blue
    pdf.cell(0, 15, title, ln=True)
    pdf.ln(5)

def add_bullet_point(pdf, title, desc):
    pdf.set_font("helvetica", "B", 13)
    pdf.set_text_color(241, 245, 249) # White-ish
    pdf.cell(10)
    pdf.cell(0, 8, f"- {title}:", ln=True)
    pdf.set_font("helvetica", "", 11)
    pdf.set_text_color(148, 163, 184) # Gray
    pdf.cell(20)
    pdf.multi_cell(0, 6, desc)
    pdf.ln(3)

def generate_pdf():
    # Landscape A4 size (297x210 mm)
    pdf = PresentationPDF(orientation="landscape", unit="mm", format="A4")
    pdf.set_margins(20, 20, 20)
    pdf.set_auto_page_break(auto=True, margin=20)
    
    # ----------------------------------------------------
    # SLIDE 1: Title Slide
    # ----------------------------------------------------
    pdf.add_page()
    pdf.ln(30)
    pdf.set_font("helvetica", "B", 42)
    
    # Gradient glow emulation
    pdf.set_text_color(99, 102, 241)
    pdf.cell(0, 20, "Mango Prep", align="C", ln=True)
    
    pdf.set_font("helvetica", "B", 20)
    pdf.set_text_color(241, 245, 249)
    pdf.cell(0, 12, "Technical Interview Preparation Platform", align="C", ln=True)
    
    pdf.ln(10)
    pdf.set_font("helvetica", "I", 12)
    pdf.set_text_color(148, 163, 184)
    pdf.cell(0, 8, "Bridging Timed Online Assessments & Peer Mock Interviews", align="C", ln=True)
    
    pdf.ln(30)
    pdf.set_font("helvetica", "", 10)
    pdf.cell(0, 6, "Presented by the Mango Prep Engineering Team", align="C", ln=True)
    pdf.cell(0, 6, "Built using React, Go, PostgreSQL & Docker", align="C", ln=True)

    # ----------------------------------------------------
    # SLIDE 2: Problem Statement
    # ----------------------------------------------------
    pdf.add_page()
    create_slide_title(pdf, "The Preparation Gap")
    pdf.ln(5)
    
    add_bullet_point(pdf, "The Split Experience", "Students traditionally practice coding problems alone on LeetCode/Codeforces, or schedule mock interviews on Pramp. There is no unified system simulating timed OAs followed by live peer mock interviews.")
    add_bullet_point(pdf, "Realistic Time Pressure", "Screening rounds impose strict timers and auto-submissions. Without simulated assessments, students experience severe pressure during actual hiring rounds.")
    add_bullet_point(pdf, "Lack of Constructive Peer Evaluation", "Candidates lack structured rubrics to measure Communication, Problem Solving speed, and Code Quality metrics after practice mock rounds.")

    # ----------------------------------------------------
    # SLIDE 3: Architecture Overview
    # ----------------------------------------------------
    pdf.add_page()
    create_slide_title(pdf, "System Architecture")
    pdf.ln(5)
    
    add_bullet_point(pdf, "Frontend SPA", "React with TypeScript, Vite, Zustand global stores, and custom glassmorphism styles matching modern UI/UX design trends.")
    add_bullet_point(pdf, "API Server (Go)", "Lightweight Chi router handling routes, pgx pooled queries, JWT authorizations, token bucket rate limiters, and WebSocket room managers.")
    add_bullet_point(pdf, "Execution Sandbox", "Dynamic container runner client communicating with a dedicated worker node to isolate and judge untrusted user code.")
    add_bullet_point(pdf, "Database", "PostgreSQL database running Goose schema migrations with strict primary indexing and aggregates queries.")

    # ----------------------------------------------------
    # SLIDE 4: Key Platform Features
    # ----------------------------------------------------
    pdf.add_page()
    create_slide_title(pdf, "Key Features")
    pdf.ln(5)
    
    add_bullet_point(pdf, "Timed Online Assessments", "Configure custom difficulty, problem counts, and timer durations. Code locks automatically once the timer expires.")
    add_bullet_point(pdf, "Peer matching Queue", "FIFO matching queue considering role preferences (Interviewer, Candidate, Any) and question difficulties.")
    add_bullet_point(pdf, "Collaborative Monaco Workspace", "Real-time editor sharing and chat logs powered by full-duplex WebSocket channels.")
    add_bullet_point(pdf, "Structured Peer Feedback", "Standard evaluation rubrics scoring communication, quality, and logic on a 1-5 scale with constructive commentaries.")

    # ----------------------------------------------------
    # SLIDE 5: Code Execution Sandbox
    # ----------------------------------------------------
    pdf.add_page()
    create_slide_title(pdf, "Isolated Code Sandbox")
    pdf.ln(5)
    
    add_bullet_point(pdf, "Security Isolation", "Docker SDK executing code blocks inside read-only scratch filesystems with absolute network restrictions (`--network none`).")
    add_bullet_point(pdf, "Strict Resource Controls", "Configurable bounds ensuring runtime fits within memory limits (default 256MB) and single CPU capacity limits.")
    add_bullet_point(pdf, "Deterministic Timeouts", "Enforced time limits killing processes exceeding limits to guard against infinite loops.")
    add_bullet_point(pdf, "Supported Languages", "Complete configurations for Python (3.12), Node.js (20), Go (1.22), GCC (13), and Java (21).")

    # ----------------------------------------------------
    # SLIDE 6: Client-Side Fallback Mode
    # ----------------------------------------------------
    pdf.add_page()
    create_slide_title(pdf, "Client-Side Mock Fallback")
    pdf.ln(5)
    
    add_bullet_point(pdf, "Auto Local Detection", "If the Go API server is unreachable, the client transitions to Local Mode saving session states inside LocalStorage.")
    add_bullet_point(pdf, "Mock REST API", "Axios custom adapter overrides simulating registrations, problem detail fetches, code runner verdicts, and OA timers completely offline.")
    add_bullet_point(pdf, "Simulated Socket Peers", "Mock WebSocket interface matching users with AI bot peers that join collaborative chat lists and type suggestion notes during session mockups.")

    # ----------------------------------------------------
    # SLIDE 7: DevOps & CI/CD Pipeline
    # ----------------------------------------------------
    pdf.add_page()
    create_slide_title(pdf, "CI/CD & Deployment")
    pdf.ln(5)
    
    add_bullet_point(pdf, "Dockerization", "Multi-stage Docker builds minimizing image sizes for both the API server (Alpine-based) and Web (served via custom Nginx redirect rules).")
    add_bullet_point(pdf, "GitHub Actions", "Automated pipelines verifying linters (oxlint), TypeScript checks, frontend vitest test suites, and backend Go test suites on every pull request.")
    add_bullet_point(pdf, "Fly.io Target Platforms", "Configured deployment setup deploying the API service and the sandbox worker as separate Fly machines with target connection limits.")

    # ----------------------------------------------------
    # Save the PDF file
    # ----------------------------------------------------
    output_dir = "C:\\Users\\USER\\Downloads\\PROBLEM SLOVER"
    pdf_path = os.path.join(output_dir, "Mango_Prep_Presentation.pdf")
    pdf.output(pdf_path)
    print(f"Presentation saved successfully to: {pdf_path}")

if __name__ == "__main__":
    generate_pdf()
