import os
from fpdf import FPDF

class PitchDeckPDF(FPDF):
    def header(self):
        # Premium dark theme background
        self.set_fill_color(10, 14, 26) # #0a0e1a
        self.rect(0, 0, 297, 210, "F")
        
        # Tech brand colored accent bar
        self.set_fill_color(59, 130, 246) # #3b82f6 (Electric Blue)
        self.rect(0, 0, 297, 3, "F")

    def footer(self):
        self.set_y(-15)
        self.set_font("helvetica", "I", 8)
        self.set_text_color(148, 163, 184) # #94a3b8
        self.cell(0, 10, f"Slide {self.page_no()} | Mango Prep Startup Pitch Deck", align="C")

def slide_title(pdf, title):
    pdf.set_font("helvetica", "B", 26)
    pdf.set_text_color(59, 130, 246) # Electric blue
    pdf.cell(0, 15, title, ln=True)
    pdf.ln(5)

def point_item(pdf, metric, text):
    pdf.set_font("helvetica", "B", 14)
    pdf.set_text_color(241, 245, 249) # White
    pdf.cell(10)
    pdf.cell(0, 8, f"{metric}:", ln=True)
    pdf.set_font("helvetica", "", 11)
    pdf.set_text_color(148, 163, 184) # Muted Gray
    pdf.cell(20)
    pdf.multi_cell(0, 6, text)
    pdf.ln(4)

def build_pitch_deck():
    pdf = PitchDeckPDF(orientation="landscape", unit="mm", format="A4")
    pdf.set_margins(20, 20, 20)
    pdf.set_auto_page_break(auto=True, margin=20)
    
    # ----------------------------------------------------
    # SLIDE 1: Title Slide (Cover)
    # ----------------------------------------------------
    pdf.add_page()
    pdf.ln(35)
    pdf.set_font("helvetica", "B", 46)
    pdf.set_text_color(59, 130, 246) # Primary Brand Blue
    pdf.cell(0, 20, "Mango Prep", align="C", ln=True)
    
    pdf.set_font("helvetica", "B", 18)
    pdf.set_text_color(241, 245, 249)
    pdf.cell(0, 12, "Disrupting Software Engineering Interview Prep", align="C", ln=True)
    
    pdf.ln(8)
    pdf.set_font("helvetica", "I", 12)
    pdf.set_text_color(148, 163, 184)
    pdf.cell(0, 8, "Simulated assessments + collaborative peer mock rounds.", align="C", ln=True)
    
    pdf.ln(30)
    pdf.set_font("helvetica", "", 10)
    pdf.cell(0, 6, "Investor Presentation | 2026 Seed Round", align="C", ln=True)

    # ----------------------------------------------------
    # SLIDE 2: The Problem
    # ----------------------------------------------------
    pdf.add_page()
    slide_title(pdf, "The Problem")
    pdf.ln(3)
    
    point_item(pdf, "Technical Screening is Broken", "The first hurdle in engineering hiring is a timed Online Assessment (OA). Most students fail here because they lack exposure to strict time controls, resource limits, and auto-expiry logic.")
    point_item(pdf, "Disconnected Practice Routines", "Students study problem banks in isolation (LeetCode) or schedule interview sessions on separate websites (Pramp). The correlation between metrics is lost.")
    point_item(pdf, "High Barrier to Mock Interviews", "Hiring commercial interview coaches is prohibitively expensive ($100-$300/hour) for college students and entry-level developers.")

    # ----------------------------------------------------
    # SLIDE 3: The Solution
    # ----------------------------------------------------
    pdf.add_page()
    slide_title(pdf, "The Solution: Mango Prep")
    pdf.ln(3)
    
    point_item(pdf, "Timed Online Assessments", "Offers an automated simulation mirroring corporate hiring screens, forcing candidates to solve challenges under strict time pressure.")
    point_item(pdf, "Live Peer Mock Exchanges", "An automated matching lobby pairs peers as Candidate and Interviewer. Features collaborative Monaco workspaces and WebSocket channels.")
    point_item(pdf, "Holistic Performance Profiles", "Provides comprehensive rating scorecards tracking communication, logic, and code quality alongside quantitative submission diagnostics.")

    # ----------------------------------------------------
    # SLIDE 4: Market Opportunity
    # ----------------------------------------------------
    pdf.add_page()
    slide_title(pdf, "Market Opportunity")
    pdf.ln(3)
    
    point_item(pdf, "Expanding CS Student Base", "Over 2 million Computer Science and STEM students graduate globally every year, all targeting tech hiring pipelines.")
    point_item(pdf, "Global Developer Ecosystem", "There are 26+ million professional software engineers worldwide looking to transition jobs or prepare for technical promotions.")
    point_item(pdf, "High Willingness to Pay", "The career preparation and tutoring market is estimated at $8B+, with candidates eager to pay for tools that accelerate landing high-paying software roles.")

    # ----------------------------------------------------
    # SLIDE 5: Product & Sandbox Isolation Technology
    # ----------------------------------------------------
    pdf.add_page()
    slide_title(pdf, "Product & Deep Isolation Tech")
    pdf.ln(3)
    
    point_item(pdf, "Secure Container Sandboxing", "Untrusted code executes safely inside clean Docker containers with strict CPU caps, cgroup memory ceilings (256MB), and network blocks.")
    point_item(pdf, "Real-time Collaboration Hub", "WebSocket architecture synchronizes code edits, cursor coordinates, and chat messages with sub-100ms latency.")
    point_item(pdf, "Automated Client-Side Fallback", "A unique Local Offline Mode lets users test and explore the entire platform without database backend configurations.")

    # ----------------------------------------------------
    # SLIDE 6: Business & Monetization Model
    # ----------------------------------------------------
    pdf.add_page()
    slide_title(pdf, "Business Model")
    pdf.ln(3)
    
    point_item(pdf, "Community Open Source (Free Tier)", "Access to standard problem sets, timed evaluations, and automated peer matching lobby rooms is free forever.")
    point_item(pdf, "Premium Pro Plan ($15/Month)", "Subscribers unlock AI-driven resume parsing, code-quality suggestions, structured company-specific OAs (e.g. Google, Meta), and verified expert peer matching.")
    point_item(pdf, "Enterprise University/Bootcamp SaaS", "White-labeled mock portal deployments for universities and coding schools to monitor student technical progress.")

    # ----------------------------------------------------
    # SLIDE 7: Go-To-Market Strategy
    # ----------------------------------------------------
    pdf.add_page()
    slide_title(pdf, "Go-To-Market & Growth")
    pdf.ln(3)
    
    point_item(pdf, "Grassroots CS Clubs", "Deploy matching nodes directly to university computer science clubs (ACM, IEEE) to foster peer study circles.")
    point_item(pdf, "Open-Source Contributions", "Encourage community problem seeding to expand the challenges catalog and build brand authority among developers.")
    point_item(pdf, "Viral Growth Loops", "Matching mechanics invite candidates to share invitation room codes with classmates, creating organic viral loop referral signups.")

    # ----------------------------------------------------
    # SLIDE 8: Call to Action (The Ask)
    # ----------------------------------------------------
    pdf.add_page()
    pdf.ln(25)
    pdf.set_font("helvetica", "B", 36)
    pdf.set_text_color(59, 130, 246)
    pdf.cell(0, 18, "Join the Prep Revolution", align="C", ln=True)
    
    pdf.ln(5)
    pdf.set_font("helvetica", "", 16)
    pdf.set_text_color(241, 245, 249)
    pdf.cell(0, 10, "Raising $1.5M Seed Round to Accelerate Platform Development", align="C", ln=True)
    
    pdf.ln(15)
    pdf.set_font("helvetica", "I", 12)
    pdf.set_text_color(148, 163, 184)
    pdf.cell(0, 8, "Contact: seed@mangoprep.dev | www.mangoprep.dev", align="C", ln=True)

    # ----------------------------------------------------
    # Save the Pitch Deck PDF
    # ----------------------------------------------------
    output_dir = "C:\\Users\\USER\\Downloads\\PROBLEM SLOVER"
    pdf_path = os.path.join(output_dir, "Mango_Prep_Pitch_Deck.pdf")
    pdf.output(pdf_path)
    print(f"Pitch deck saved successfully to: {pdf_path}")

if __name__ == "__main__":
    build_pitch_deck()
