import os
import re

def rebrand_files():
    root_dir = "c:\\Users\\USER\\Downloads\\PROBLEM SLOVER"
    
    # Text replacements list (order matters, longer patterns first)
    replacements = [
        ("OA+Mock", "Mango Prep"),
        ("oa-mock", "mango-prep"),
        ("oamock", "mangoprep"),
    ]
    
    # Exclude directories
    exclude_dirs = {".git", "node_modules", "dist", "pgdata", "bin", ".gemini"}
    exclude_extensions = {".png", ".jpg", ".jpeg", ".ico", ".pdf", ".zip", ".tar", ".gz"}
    
    modified_count = 0
    
    for dirpath, dirnames, filenames in os.walk(root_dir):
        # Filter directories in place to avoid entering them
        dirnames[:] = [d for d in dirnames if d not in exclude_dirs]
        
        for fname in filenames:
            ext = os.path.splitext(fname)[1].lower()
            if ext in exclude_extensions:
                continue
                
            filepath = os.path.join(dirpath, fname)
            
            # Skip the rebrand script itself
            if "rebrand.py" in fname:
                continue
                
            try:
                with open(filepath, "r", encoding="utf-8", errors="ignore") as f:
                    content = f.read()
                
                # Check if any replacement pattern exists in the file
                needs_replacement = False
                for old, new in replacements:
                    if old in content:
                        needs_replacement = True
                        break
                
                if needs_replacement:
                    new_content = content
                    for old, new in replacements:
                        new_content = new_content.replace(old, new)
                    
                    with open(filepath, "w", encoding="utf-8") as f:
                        f.write(new_content)
                    
                    print(f"Rebranded: {os.path.relpath(filepath, root_dir)}")
                    modified_count += 1
            except Exception as e:
                print(f"Error processing {filepath}: {e}")
                
    print(f"Rebranding completed. Total files modified: {modified_count}")

if __name__ == "__main__":
    rebrand_files()
